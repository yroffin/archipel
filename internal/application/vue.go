package application

import (
	"cmp"
	"math"
	"slices"
	"strconv"
	"strings"

	"github.com/yroffin/archipel/internal/domaine"
)

// Etat est tout ce que reçoit la page, prêt à afficher. Sur une map à deux niveaux, il ne contient que le plateau qu'elle
// regarde : la carte avec toutes les villes, ou une seule ville avec ses bâtiments.
type Etat struct {
	Partie   string       `json:"partie"`  // change à chaque nouvelle partie
	Carte    string       `json:"carte"`   // le nom de la map
	Niveaux  int          `json:"niveaux"` // 2 si l'on peut entrer dans les villes
	Ville    string       `json:"ville"`   // celle où l'on est entré, vide sur la carte
	Fond     []VueContour `json:"fond"`
	Relief   *VueRelief   `json:"relief"` // nul si les terres sont plates, et dans une ville
	Cadre    VueCadre     `json:"cadre"`
	Terrains []VueTerrain `json:"terrains"`
	// Placement est nul là où l'on ne construit que sur des terrains, et sur la carte à deux niveaux.
	Placement *VuePlacement `json:"placement"`
	Jour      int           `json:"jour"`
	Vitesse   int           `json:"vitesse"`
	Vitesses  []int         `json:"vitesses"`
	Finie     bool          `json:"finie"`
	// Acquereur est le rival qui a pris la maison du joueur, vide si aucun ne l'a : une partie finit aussi par une faillite.
	Acquereur string              `json:"acquereur"`
	Maisons   []VueMaison         `json:"maisons"`
	Villes    []VueVille          `json:"villes"`
	Liens     []VueLien           `json:"liens"`
	Journal   []domaine.Evenement `json:"journal"` // le plus récent d'abord
	// Ce que le joueur produit et ce qu'il a en rayon, dans toutes ses villes : des id de produits.
	Fabriques []string `json:"fabriques"`
	EnRayon   []string `json:"enRayon"`
	// Couts donne ce que coûtent vraiment ses stocks, pour les produits où ce n'est pas ce que dit le catalogue.
	Couts []VueCout `json:"couts"`
	// Ce qui cloche chez lui, sur ce plateau ou dans toutes ses villes, et ses chaînes, vides sur la carte à deux niveaux.
	Alertes []VueAlerte `json:"alertes"`
	Chaines []VueChaine `json:"chaines"`
	// Evenements sont ceux qui touchent ce plateau, annoncés ou en cours, le plus proche d'abord. La carte les a tous.
	Evenements []VueAlea `json:"evenements"`
	// Commandes sont celles du joueur, puis les offres, dans toutes les villes.
	Commandes []VueCommande `json:"commandes"`
	// Banque est la même vue de partout.
	Banque VueBanque `json:"banque"`
	// Routes sont celles du joueur entre ses villes, les mêmes sur tous les plateaux, de la plus ancienne à la plus récente.
	Routes []VueRoute `json:"routes"`
	// Objectif est nul dans une partie libre.
	Objectif *VueObjectif `json:"objectif"`
	// Menace est un rival qui a passé un avertissement, tant que le public a de quoi lui vendre la tête de la maison. Nulle sinon, et quand la partie est finie.
	Menace *VueMenace `json:"menace"`
}

// VueContour est le tour d'une terre, à dessiner sous les villes.
type VueContour struct {
	Points []VuePoint `json:"points"`
}

// VuePoint est un endroit du plateau.
type VuePoint struct {
	X float64 `json:"x"`
	Z float64 `json:"z"`
}

// VueRelief est le décor des terres : deux images de « /api/images/ », sur le même rectangle du plateau.
type VueRelief struct {
	Altitudes string  `json:"altitudes"` // en gris : l'altitude est le carré du gris, de 0 à hauteur
	Image     string  `json:"image"`
	Ouest     float64 `json:"ouest"`
	Nord      float64 `json:"nord"`
	Est       float64 `json:"est"`
	Sud       float64 `json:"sud"`
	Hauteur   float64 `json:"hauteur"`
}

// VueCadre entoure tous les nœuds du plateau, ceux à venir compris : la caméra n'a pas à bouger quand il en apparaît.
type VueCadre struct {
	X     float64 `json:"x"`
	Z     float64 `json:"z"`
	Rayon float64 `json:"rayon"`
}

// VueTerrain est un nœud que le joueur peut acheter.
type VueTerrain struct {
	Id        string           `json:"id"`
	Nom       string           `json:"nom"`
	Genre     domaine.Genre    `json:"genre"` // « libre » si le joueur choisit
	X         float64          `json:"x"`
	Z         float64          `json:"z"`
	Prix      domaine.Centimes `json:"prix"`
	PeutPayer bool             `json:"peutPayer"`
	Usages    []VueUsage       `json:"usages"`    // ce que l'on peut y construire : un seul, sauf s'il est libre
	RayonsMax int              `json:"rayonsMax"` // ce qu'une boutique peut vendre, sur un terrain libre
	Gisement  *VueGisement     `json:"gisement"`  // nul s'il n'y a rien à extraire
}

// VueGisement dit ce qu'il y a encore sous une extraction.
type VueGisement struct {
	Reste *int `json:"reste"` // nul s'il est sans fin
	// Jours est ce qu'il dure au rythme de la veille, ou à pleine capacité pour un terrain. Nul s'il est sans fin, ou si rien n'est sorti.
	Jours *int `json:"jours"`
	// Filon est ce que le site en sort chaque jour, une fois épuisé. 0 s'il est sans fin.
	Filon int `json:"filon"`
}

// VueUsage est un bâtiment que l'on peut construire.
type VueUsage struct {
	Genre    domaine.Genre    `json:"genre"`
	Produit  string           `json:"produit"`  // son id
	Nom      string           `json:"nom"`      // celui du produit
	Famille  *domaine.Famille `json:"famille"`  // celle du produit, nulle s'il ne se vend pas
	Capacite int              `json:"capacite"` // avec ce qu'y ajoute la terre
	Bonus    int              `json:"bonus"`    // ce qu'elle ajoute à une ferme, en pourcentage
	Frais    domaine.Centimes `json:"frais"`
	Devis    VueDevis         `json:"devis"`
}

// VueDevis dit ce qu'un terrain ou des travaux coûteront après l'achat.
type VueDevis struct {
	Remplissage domaine.Centimes `json:"remplissage"` // ses réserves neuves, au plus
	Attente     domaine.Centimes `json:"attente"`     // celles des bâtiments neufs, encore à remplir
	Risque      bool             `json:"risque"`      // la caisse ne suffit pas à tout
}

// VueProduit est un produit que l'on peut choisir.
type VueProduit struct {
	Id      string           `json:"id"`
	Nom     string           `json:"nom"`
	Famille *domaine.Famille `json:"famille"` // nulle pour ce que les clients n'achètent pas
	Bonus   int              `json:"bonus"`   // ce que la terre d'ici ajoute à une ferme, en pourcentage
}

// VuePriorite est un des ateliers qui se partagent ce que fait un bâtiment.
type VuePriorite struct {
	Atelier string `json:"atelier"` // son id
	Nom     string `json:"nom"`
	Produit string `json:"produit"` // ce qu'il fabrique
	Premier bool   `json:"premier"` // il est livré avant les autres
}

// VueLiaison est un lien possible avec un autre bâtiment du joueur, ouvert ou coupé.
type VueLiaison struct {
	De      string `json:"de"`
	A       string `json:"a"`
	Autre   string `json:"autre"`  // le nom du bâtiment à l'autre bout
	Arrive  bool   `json:"arrive"` // le produit vient de l'autre
	Produit string `json:"produit"`
	Ouverte bool   `json:"ouverte"`
}

// VueCarte est une map que l'on peut choisir.
type VueCarte struct {
	Id          string `json:"id"`
	Nom         string `json:"nom"`
	Description string `json:"description"`
	Objectif    string `json:"objectif"` // vide pour une partie libre
	Erreur      string `json:"erreur"`   // vide si elle est jouable
}

// VueBesoin est ce qu'une ville veut chaque jour.
type VueBesoin struct {
	Produit  string          `json:"produit"`
	Famille  domaine.Famille `json:"famille"`
	Quantite float64         `json:"quantite"` // moins de 1 quand il s'en vend une tous les quelques jours
	Habituel float64         `json:"habituel"` // sans foire ni mode
	// Qui le vend, et au prix le plus bas de chacun. Vide ou nul sur la carte à deux niveaux.
	Parts []VuePart         `json:"parts"`
	Prix  *domaine.Centimes `json:"prix"`  // le vôtre, nul si vous n'en vendez pas ici
	Rival *domaine.Centimes `json:"rival"` // celui du concurrent le moins cher, nul s'il n'y en a pas
	// Gros est le prix du concurrent le moins cher qui en vend en gros ici, nul si personne n'en a, ou si vous en vendez déjà.
	Gros *domaine.Centimes `json:"gros"`
}

// VueVille est un centre-ville.
type VueVille struct {
	Id        string      `json:"id"`
	Nom       string      `json:"nom"`
	Habitants int         `json:"habitants"`
	X         float64     `json:"x"`
	Z         float64     `json:"z"`
	Besoins   []VueBesoin `json:"besoins"`
	Parts     []VuePart   `json:"parts"`     // une par maison qui a des clients ici
	Boutiques int         `json:"boutiques"` // celles du joueur
	Alertes   int         `json:"alertes"`   // ses boutiques où des clients repartent sans rien
	Terrains  int         `json:"terrains"`  // à vendre dans cette ville
	// Prises compte les boutiques et les ateliers de toutes les maisons, et Limite ce que les habitants permettent. Nulles si l'on n'y choisit pas sa place, et sur la carte.
	Prises int        `json:"prises"`
	Limite int        `json:"limite"`
	Offres []VueOffre `json:"offres"` // vide sur la carte à deux niveaux
	// Gros est ce que les maisons y vendent en gros, les offres réservées exceptées. Vide sur la carte à deux niveaux.
	Gros []VueOffreEnGros `json:"gros"`
	// Evenement est celui de cette ville, annoncé ou en cours, nul s'il n'y en a pas.
	Evenement *domaine.Sorte `json:"evenement"`
	Recoltes  []VueRecolte   `json:"recoltes"` // ce que les fermes y récoltent mieux qu'ailleurs
	// Notorietes est vide et Publicite nulle sur la carte à deux niveaux. Publicite l'est aussi là où le joueur ne vend rien.
	Notorietes []VueNotoriete `json:"notorietes"`
	Publicite  *VuePublicite  `json:"publicite"`
}

// VuePart est la part des clients d'une ville que sert une maison.
type VuePart struct {
	Teinte Teinte  `json:"teinte"`
	Part   float64 `json:"part"`
}

// VueOffre est une boutique vue depuis une ville.
type VueOffre struct {
	Boutique string           `json:"boutique"`
	Nom      string           `json:"nom"`
	Maison   string           `json:"maison"`
	Teinte   Teinte           `json:"teinte"`
	Produit  string           `json:"produit"`
	Distance int              `json:"distance"`
	Prix     domaine.Centimes `json:"prix"`
	Part     float64          `json:"part"`
}

// VueLien est une arête du graphe : ce qui a circulé la veille d'un nœud à un autre. Entre deux villes, c'est tout ce qui est en chemin.
type VueLien struct {
	De       string `json:"de"`
	A        string `json:"a"`
	Teinte   Teinte `json:"teinte"`
	Produit  string `json:"produit"`
	Quantite *int   `json:"quantite"` // nul entre les bâtiments d'un concurrent : c'est son secret
}

// Teinte est la couleur d'une maison, la même partout.
type Teinte string

// Teintes commence par celle du joueur, puis en donne une à chaque concurrent.
var Teintes = []Teinte{"joueur", "rival", "rival-2", "rival-3", "rival-4"}

func (v *MondeVivant) teinte(maison string) Teinte {
	rang := 0
	for _, m := range v.monde.Maisons {
		if !m.Joueur {
			rang++
		}
		if m.Id == maison {
			if m.Joueur {
				return Teintes[0]
			}
			return Teintes[rang]
		}
	}
	return Teintes[0]
}

// VueMaison montre une maison. Les comptes d'un concurrent restent secrets.
type VueMaison struct {
	Id        string        `json:"id"`
	Nom       string        `json:"nom"`
	Joueur    bool          `json:"joueur"`
	Teinte    Teinte        `json:"teinte"`
	Faillite  bool          `json:"faillite"`
	Absorbee  bool          `json:"absorbee"` // elle fait maintenant partie de celle du joueur
	Comptes   *VueComptes   `json:"comptes"`
	Batiments []VueBatiment `json:"batiments"`
}

// VueComptes sont ceux de la veille, sauf la caisse et la réputation.
type VueComptes struct {
	Tresorerie domaine.Centimes `json:"tresorerie"`
	Ventes     domaine.Centimes `json:"ventes"`
	Depenses   domaine.Centimes `json:"depenses"`
	Reputation float64          `json:"reputation"`
	// AvantFaillite est ce que l'on peut encore perdre, nul tant que la caisse n'est pas négative.
	AvantFaillite *domaine.Centimes `json:"avantFaillite"`
	Bilan         VueBilan          `json:"bilan"`
}

// VueBilan montre où se gagne l'argent, et si la tendance est bonne. Il est vide le premier jour.
type VueBilan struct {
	Jours  int              `json:"jours"`  // ce que couvrent les comptes par ville
	Villes []VueCompteVille `json:"villes"` // dans l'ordre de la map
	Total  VueCompteVille   `json:"total"`  // toute la maison, sur les mêmes jours
	// ParProduit dit quels produits gagnent cet argent.
	ParProduit VueBilanProduits `json:"parProduit"`
	Investi    domaine.Centimes `json:"investi"` // terrains, travaux et contrats soldés sur ces jours, moins les reventes, hors du résultat
	// Interets est la part des dépenses payée à la banque : elle n'est à aucune ville. Emprunte est ce qu'elle a prêté, moins ce qui lui a été
	// rendu, hors du résultat.
	Interets domaine.Centimes `json:"interets"`
	Emprunte domaine.Centimes `json:"emprunte"`
	// Place est ce qui a été mis en actions, moins ce que les ventes et les dividendes ont rendu, hors du résultat. Leve est ce que le public a payé
	// d'actions de cette maison, moins ce que des rachats et des dividendes lui ont rendu.
	Place domaine.Centimes `json:"place"`
	Leve  domaine.Centimes `json:"leve"`
	// Les courbes : une valeur par jour, à partir de PremierJour.
	PremierJour int                `json:"premierJour"`
	Caisses     []domaine.Centimes `json:"caisses"`
	Resultats   []domaine.Centimes `json:"resultats"`
}

// VueCompteVille est ce que les bâtiments du joueur ont rapporté dans une ville.
type VueCompteVille struct {
	Id       string           `json:"id"` // vide si l'on ne peut pas y entrer
	Nom      string           `json:"nom"`
	Ventes   domaine.Centimes `json:"ventes"`
	Depenses domaine.Centimes `json:"depenses"`
	Achats   domaine.Centimes `json:"achats"` // la part des dépenses payée à d'autres, pour des matières ou des marchandises
	// Transport est la part payée pour ce que les routes y ont amené. La marchandise est dans les dépenses de la ville où elle va.
	Transport domaine.Centimes `json:"transport"`
	Publicite domaine.Centimes `json:"publicite"` // la part payée pour s'y faire connaître
	Resultat  domaine.Centimes `json:"resultat"`
}

// VueBilanProduits partage le même résultat entre les produits vendus.
type VueBilanProduits struct {
	Jours int `json:"jours"` // moins que par ville dans une partie commencée avant ces comptes
	// Depuis est le jour où ils ont commencé, nul s'ils couvrent autant de jours que par ville.
	Depuis      *int               `json:"depuis"`
	Produits    []VueCompteProduit `json:"produits"`    // du meilleur résultat au pire
	NonAttribue VueCompteProduit   `json:"nonAttribue"` // ce qui ne revient à aucun produit vendu sur ces jours
	Total       VueCompteProduit   `json:"total"`
}

// VueCompteProduit est ce qu'un produit a rapporté au joueur.
type VueCompteProduit struct {
	Id       string           `json:"id"` // vide pour une ligne qui n'est pas un produit
	Nom      string           `json:"nom"`
	Famille  *domaine.Famille `json:"famille"`
	Vendus   int              `json:"vendus"`
	Ventes   domaine.Centimes `json:"ventes"`
	Cout     domaine.Centimes `json:"cout"` // ce qu'a vraiment coûté ce qui est vendu
	Frais    domaine.Centimes `json:"frais"`
	Resultat domaine.Centimes `json:"resultat"`
	// Villes est vide pour une ligne qui n'est pas un produit, et sur une map à un niveau.
	Villes []VueProduitEnVille `json:"villes"`
}

// VueProduitEnVille est ce qu'un produit a rapporté dans une ville.
type VueProduitEnVille struct {
	Nom      string           `json:"nom"`
	Vendus   int              `json:"vendus"`
	Resultat domaine.Centimes `json:"resultat"`
}

// VueBatiment montre un bâtiment.
type VueBatiment struct {
	Id      string        `json:"id"`
	Nom     string        `json:"nom"`
	X       float64       `json:"x"`
	Z       float64       `json:"z"`
	Genre   domaine.Genre `json:"genre"`
	Produit string        `json:"produit"`
	// Produits donne les ids de ce qu'il fait, ou de tout ce qu'il a en rayon.
	Produits []string `json:"produits"`
	Niveau   int      `json:"niveau"`
	// Ce qui suit est nul chez un concurrent.
	Details *VueDetails `json:"details"`
	// Rayons est vide ailleurs que dans une boutique.
	Rayons []VueRayon `json:"rayons"`
}

// VueDetails est ce que seul le propriétaire connaît.
type VueDetails struct {
	Etat         domaine.Etat      `json:"etat"`
	Fait         int               `json:"fait"`
	Capacite     int               `json:"capacite"` // avec ce qu'y ajoute la terre
	Bonus        int               `json:"bonus"`    // ce qu'elle ajoute à une ferme, en pourcentage
	Clients      int               `json:"clients"`  // venus la veille, pour une boutique
	Perdus       int               `json:"perdus"`   // ceux qui sont repartis sans rien
	Frais        domaine.Centimes  `json:"frais"`
	Ventes       domaine.Centimes  `json:"ventes"` // de la veille, comme les dépenses
	Depenses     domaine.Centimes  `json:"depenses"`
	Stocks       []VueStock        `json:"stocks"`
	PrixAgrandir *domaine.Centimes `json:"prixAgrandir"` // nul au niveau maximal
	PeutPayer    bool              `json:"peutPayer"`
	Frein        domaine.Frein     `json:"frein"`    // ce qui le bride : agrandir ne change que la place
	Devis        *VueDevis         `json:"devis"`    // celui des travaux, nul au niveau maximal
	Arret        int               `json:"arret"`    // les jours de fermeture d'un changement de produit
	Reprise      int               `json:"reprise"`  // le jour où il rouvre, 0 s'il n'est ni à l'arrêt ni en panne
	Revente      domaine.Centimes  `json:"revente"`  // ce que rend sa vente
	Produits     []VueProduit      `json:"produits"` // ce qu'il peut faire d'autre, ou mettre en rayon de plus
	Liens        []VueLiaison      `json:"liens"`
	Priorites    []VuePriorite     `json:"priorites"` // vide s'il ne se partage pas entre plusieurs ateliers
	Manques      []string          `json:"manques"`   // les matières qui ont arrêté un atelier
	Amont        []VueAmont        `json:"amont"`     // ce qui manque plus haut dans la chaîne d'un atelier
	Revient      *VueRevient       `json:"revient"`   // nul ailleurs que dans un atelier
	Gisement     *VueGisement      `json:"gisement"`  // nul ailleurs que dans une extraction
	Matieres     []VueMatiere      `json:"matieres"`  // celles qu'un atelier peut acheter ailleurs
	// Ce qu'il achète ou peut acheter en gros à une autre maison, et ce qu'il leur vend, nul pour une boutique.
	Fournisseurs []VueFournisseur `json:"fournisseurs"`
	EnGros       *VueVenteEnGros  `json:"enGros"`
	// Ce que perd un bâtiment qui se vend ou change de produit : ce qu'il doit encore à ses contrats, et ce qui est en route pour lui.
	Du      domaine.Centimes `json:"du"`
	EnRoute int              `json:"enRoute"`
}

// VueStock est une ligne de stock.
type VueStock struct {
	Produit  string  `json:"produit"`
	Quantite int     `json:"quantite"`
	Place    int     `json:"place"`
	Qualite  float64 `json:"qualite"`
}

// VueRayon est un produit en vente, comme le voit n'importe quel client.
type VueRayon struct {
	Id            string           `json:"id"` // celui du produit
	Produit       string           `json:"produit"`
	Regard        domaine.Regard   `json:"regard"`
	Famille       domaine.Famille  `json:"famille"`
	Prix          domaine.Centimes `json:"prix"`
	PrixReference domaine.Centimes `json:"prixReference"`
	PrixMaximal   domaine.Centimes `json:"prixMaximal"`
	Pas           domaine.Centimes `json:"pas"`  // entre deux prix du réglage
	Cout          domaine.Centimes `json:"cout"` // ce qu'a vraiment coûté ce qui est en rayon
	Demande       int              `json:"demande"`
	Part          float64          `json:"part"`
	Rival         *VueRival        `json:"rival"` // le moins cher des concurrents dans les villes où mène la boutique, nul s'il n'y en a pas
}

// VueRival est un prix affiché par un concurrent.
type VueRival struct {
	Maison string           `json:"maison"`
	Prix   domaine.Centimes `json:"prix"`
}

// plateau est ce que regarde une page : les nœuds qui s'y trouvent, et où.
type plateau struct {
	niveaux int
	ville   string // vide sur la carte, ou quand la map n'a qu'un niveau
	places  map[string]domaine.Place
}

// plateau donne celui d'une ville, ou la carte si cette ville n'est pas dans la partie.
func (v *MondeVivant) plateau(ville string) plateau {
	p := plateau{niveaux: 1, places: map[string]domaine.Place{}}
	if v.monde.Carte.DeuxNiveaux() {
		p.niveaux = 2
		if slices.ContainsFunc(v.monde.Villes, func(x domaine.Ville) bool { return x.Id == ville }) {
			p.ville = ville
		}
	}
	for _, b := range v.monde.Poses {
		if b.Ville == p.ville && p.ville != "" {
			p.places[b.Id] = b.Place
		}
	}
	for _, n := range v.monde.Carte.Noeuds {
		switch {
		case n.Id == p.ville:
			p.places[n.Id] = domaine.Place{} // le centre de son propre plateau
		case n.Ville == p.ville && (p.ville == "" || n.Genre != domaine.CentreVille) && n.Place != nil:
			p.places[n.Id] = *n.Place
		}
	}
	return p
}

func (p plateau) montre(id string) bool {
	_, oui := p.places[id]
	return oui
}

// voir donne l'état à une page qui regarde cette ville, ou la carte.
func (v *MondeVivant) voir(ville string) Etat {
	journal := slices.Clone(v.monde.Journal)
	slices.Reverse(journal)
	p := v.plateau(ville)
	e := Etat{Partie: strconv.FormatUint(v.monde.Graine, 36), Carte: v.monde.Carte.Nom, Niveaux: p.niveaux, Ville: p.ville, Fond: []VueContour{},
		Cadre: v.cadre(p), Terrains: v.voirTerrains(p), Villes: v.voirVilles(p), Jour: v.monde.Jour, Vitesse: v.vitesse, Vitesses: Vitesses,
		Finie: v.monde.Finie(), Journal: journal}
	if p.ville == "" {
		for _, c := range v.monde.Carte.Fond {
			tour := VueContour{}
			for _, ou := range c {
				tour.Points = append(tour.Points, VuePoint{X: ou.X, Z: ou.Z})
			}
			e.Fond = append(e.Fond, tour)
		}
		if r := v.monde.Carte.Relief; r != nil {
			e.Relief = &VueRelief{Altitudes: r.Altitudes, Image: r.Image, Ouest: r.Ouest, Nord: r.Nord, Est: r.Est, Sud: r.Sud, Hauteur: r.Hauteur}
		}
	}
	for _, m := range v.monde.Maisons {
		e.Maisons = append(e.Maisons, v.voirMaison(p, m))
	}
	e.Liens = v.voirLiens(p)
	e.Fabriques, e.EnRayon = v.voirFabriques()
	e.Alertes, e.Chaines = v.voirAlertes(p), v.voirChaines(p)
	e.Evenements = v.voirAleas(p)
	e.Couts = v.voirCouts()
	e.Commandes = v.voirCommandes()
	e.Banque = v.voirBanque()
	e.Routes = v.voirRoutes()
	e.Objectif = v.voirObjectif()
	e.Placement = v.voirPlacement(p)
	if a := v.monde.Acquereur(); a != nil {
		e.Acquereur = a.Nom
	}
	if x := v.voirMenace(); x != nil && x.Alerte > 0 && x.Public >= x.Manque && !e.Finie {
		e.Menace = x
	}
	return e
}

// deviser dit si la caisse du joueur suffit à un prix, à ce qu'il faudra remplir ensuite, et à ce qui attend déjà.
func deviser(m domaine.Maison, prix, remplissage, attente domaine.Centimes) VueDevis {
	return VueDevis{Remplissage: remplissage, Attente: attente, Risque: m.Risque(prix + remplissage + attente)}
}

// deviserTerrain fait le devis d'un terrain dont l'usage est choisi.
func (v *MondeVivant) deviserTerrain(n domaine.Noeud) VueDevis {
	joueur := v.joueur()
	return deviser(joueur, n.AVendre, domaine.NouveauBatiment(v.catalogue, n, false).Remplissage(v.catalogue), v.monde.ResteARemplir(v.catalogue, joueur))
}

func (v *MondeVivant) joueur() domaine.Maison {
	for _, m := range v.monde.Maisons {
		if m.Joueur {
			return m
		}
	}
	return domaine.Maison{}
}

func (v *MondeVivant) voirMaison(pl plateau, m domaine.Maison) VueMaison {
	var liaisons []domaine.Liaison
	var offres []domaine.OffreEnGros
	var sources amont
	var attente domaine.Centimes
	vue := VueMaison{Id: m.Id, Nom: m.Nom, Joueur: m.Joueur, Teinte: v.teinte(m.Id), Faillite: m.Faillite, Absorbee: m.Absorbee}
	if m.Joueur {
		vue.Comptes = &VueComptes{Tresorerie: m.Tresorerie, Ventes: m.Ventes, Depenses: m.Depenses, Reputation: m.Reputation, Bilan: v.voirBilan(m)}
		if reste, menacee := m.AvantFaillite(); menacee {
			vue.Comptes.AvantFaillite = &reste
		}
		attente, sources = v.monde.ResteARemplir(v.catalogue, m), v.remonter(m)
		if pl.niveaux == 1 || pl.ville != "" {
			liaisons, offres = v.monde.Liaisons(pl.ville), v.monde.OffresEnGros(pl.ville)
		}
	}
	comptoirs := v.comptoirs()
	vue.Batiments = []VueBatiment{} // un concurrent peut arriver plus tard
	for _, b := range m.Batiments {
		ou, ici := pl.places[b.Id]
		if !ici {
			continue
		}
		vb := VueBatiment{Id: b.Id, Nom: b.Nom, X: ou.X, Z: ou.Z, Genre: b.Genre, Produit: v.nommer(b.Produit), Produits: []string{b.Produit}, Niveau: b.Niveau, Rayons: []VueRayon{}}
		if m.Joueur {
			vb.Details = v.voirDetails(m, b, attente, liaisons, offres, sources)
		}
		if b.Genre == domaine.Boutique {
			produits := []string{}
			for _, r := range b.Rayons {
				p, _ := v.catalogue.Produit(r.Produit)
				produits = append(produits, p.Id)
				var rival *VueRival
				if m.Joueur {
					rival = v.moinsCher(b.Id, p.Id, comptoirs)
				}
				vb.Rayons = append(vb.Rayons, VueRayon{Rival: rival, Id: p.Id, Produit: p.Nom, Regard: p.Regard, Famille: p.Famille, Prix: r.Prix, PrixReference: p.PrixReference,
					PrixMaximal: domaine.PrixMaximal * p.PrixReference, Pas: p.PasDePrix(), Cout: r.CoutDeRevient(v.catalogue), Demande: r.Demande, Part: r.Part})
			}
			vb.Produit, vb.Produits = v.nommer(produits...), produits
		}
		vue.Batiments = append(vue.Batiments, vb)
	}
	return vue
}

// moinsCher cherche le prix le plus bas des concurrents, pour ce produit, dans les villes où mène une boutique du joueur.
func (v *MondeVivant) moinsCher(boutique, produit string, comptoirs map[string]comptoir) *VueRival {
	var rival *VueRival
	for _, ville := range v.monde.Villes {
		if !slices.ContainsFunc(ville.Routes, func(r domaine.Route) bool { return r.Boutique == boutique && r.Produit == produit }) {
			continue
		}
		for _, r := range ville.Routes {
			c, existe := comptoirs[r.Boutique]
			if r.Produit != produit || !existe || c.maison.Joueur || c.maison.Faillite {
				continue
			}
			if x := rayon(c.boutique, produit); x != nil && (rival == nil || x.Prix < rival.Prix) {
				rival = &VueRival{Maison: c.maison.Nom, Prix: x.Prix}
			}
		}
	}
	return rival
}

// nommer donne les noms de ces produits, à la suite.
func (v *MondeVivant) nommer(produits ...string) string {
	var noms []string
	for _, id := range produits {
		p, _ := v.catalogue.Produit(id)
		noms = append(noms, p.Nom)
	}
	return strings.Join(noms, ", ")
}

func (v *MondeVivant) voirDetails(m domaine.Maison, b domaine.Batiment, attente domaine.Centimes, liaisons []domaine.Liaison, offres []domaine.OffreEnGros, sources amont) *VueDetails {
	noeud := v.monde.Noeud(b.Id)
	terre := v.bonus(noeud, b.Genre, b.Produit)
	d := &VueDetails{Etat: b.Etat, Fait: b.Fait, Capacite: b.Capacite(v.catalogue) * (100 + terre) / 100, Bonus: terre, Frais: b.Frais(v.catalogue), Ventes: b.Ventes, Depenses: b.Depenses, Stocks: []VueStock{},
		Arret: domaine.JoursDArret, Revente: v.monde.PrixDeRevente(v.catalogue, b), Produits: []VueProduit{}, Liens: []VueLiaison{}, Priorites: []VuePriorite{},
		Manques: append([]string{}, b.Manques(v.catalogue)...), Matieres: v.voirMatieres(b), Fournisseurs: v.voirFournisseurs(b, offres), EnGros: v.voirVenteEnGros(b),
		Amont: v.voirAmont(sources, b), Revient: v.voirRevient(b), Frein: v.monde.Frein(v.catalogue, b)}
	d.Du, d.EnRoute = v.monde.ResteDu(b.Id)
	if b.Genre == domaine.Boutique {
		d.Clients = clients(&b)
		d.Perdus = max(0, d.Clients-b.Fait)
	}
	if b.Genre == domaine.Extraction {
		d.Gisement = v.voirGisement(noeud, b, b.Fait)
	}
	if prix, possible := b.PrixAgrandir(v.catalogue); possible {
		devis := deviser(m, prix, b.RemplissageDesTravaux(v.catalogue), attente)
		d.PrixAgrandir, d.PeutPayer, d.Devis = &prix, m.Tresorerie >= prix, &devis
	}
	if b.Etat == domaine.Arret {
		d.Reprise = b.Reprise
	}
	if b.Etat == domaine.Panne {
		d.Reprise = v.monde.Retour(b)
	}
	if b.Genre != domaine.Extraction && len(b.Rayons) < domaine.RayonsMax {
		for _, p := range v.catalogue.Produits {
			if p.Id != b.Produit && !slices.ContainsFunc(b.Rayons, func(r domaine.Rayon) bool { return r.Produit == p.Id }) && v.catalogue.PeutFaire(b.Genre, p.Id) {
				d.Produits = append(d.Produits, VueProduit{Id: p.Id, Nom: p.Nom, Famille: famille(p), Bonus: v.bonus(noeud, b.Genre, p.Id)})
			}
		}
	}
	for _, l := range liaisons {
		if l.De != b.Id && l.A != b.Id {
			continue
		}
		vue := VueLiaison{De: l.De, A: l.A, Arrive: l.A == b.Id, Produit: v.nommer(l.Produit), Ouverte: l.Ouverte}
		autre := l.A
		if vue.Arrive {
			autre = l.De
		}
		vue.Autre = batiment(m, autre).Nom
		d.Liens = append(d.Liens, vue)
	}
	ateliers, premier := v.monde.Choix(b.Id, liaisons)
	for _, id := range ateliers {
		a := batiment(m, id)
		d.Priorites = append(d.Priorites, VuePriorite{Atelier: id, Nom: a.Nom, Produit: v.nommer(a.Produit), Premier: id == premier})
	}
	stock := func(s domaine.Stock, place int) {
		p, _ := v.catalogue.Produit(s.Produit)
		d.Stocks = append(d.Stocks, VueStock{Produit: p.Nom, Quantite: s.Quantite, Place: place, Qualite: s.Qualite})
	}
	for _, s := range b.Entrees {
		stock(s, b.PlaceEntree(v.catalogue, s.Produit))
	}
	for _, r := range b.Rayons {
		stock(r.Stock, b.PlaceRayon(v.catalogue, r.Produit))
	}
	if b.Sortie.Produit != "" {
		stock(b.Sortie, b.PlaceSortie(v.catalogue))
	}
	return d
}

// famille donne celle d'un produit, ou rien s'il ne se vend pas.
func famille(p domaine.Produit) *domaine.Famille {
	if p.Famille == "" {
		return nil
	}
	return &p.Famille
}

// voirGisement mesure un gisement à ce rythme, sous ce site.
func (v *MondeVivant) voirGisement(n domaine.Noeud, b domaine.Batiment, parJour int) *VueGisement {
	g := &VueGisement{}
	if reste, fini := v.monde.Reste(v.catalogue, n); fini {
		g.Reste, g.Filon = &reste, b.Filon(v.catalogue)
		if jours, connu := domaine.JoursRestants(reste, parJour); connu {
			g.Jours = &jours
		}
	}
	return g
}

func (v *MondeVivant) voirBilan(m domaine.Maison) VueBilan {
	recents := m.Historique[max(0, len(m.Historique)-domaine.JoursDuBilan):]
	b := VueBilan{Jours: len(recents), Villes: []VueCompteVille{}, Total: VueCompteVille{Nom: "Toute la maison"}, Investi: m.Investi, Emprunte: m.Emprunte, Place: m.Place, Leve: m.Leve,
		Caisses: []domaine.Centimes{}, Resultats: []domaine.Centimes{}}
	if len(m.Historique) > 0 {
		b.PremierJour = m.Historique[0].Jour
	}
	for _, j := range m.Historique {
		b.Caisses, b.Resultats = append(b.Caisses, j.Caisse), append(b.Resultats, j.Resultat())
	}
	b.ParProduit = v.voirBilanProduits(recents)
	comptes := map[string]*VueCompteVille{}
	for _, j := range recents {
		b.Investi += j.Investi
		b.Interets += j.Interets
		b.Emprunte += j.Emprunte
		b.Place += j.Place
		b.Leve += j.Leve
		b.Total.ajouter(j.Ventes, j.Depenses, j.Achats, 0, 0)
		for _, c := range j.Villes {
			if comptes[c.Ville] == nil {
				comptes[c.Ville] = &VueCompteVille{}
			}
			comptes[c.Ville].ajouter(c.Ventes, c.Depenses, c.Achats, c.Transport, c.Publicite)
			b.Total.Transport += c.Transport
			b.Total.Publicite += c.Publicite
		}
	}
	if c := comptes[""]; c != nil { // une map à un niveau : ses bâtiments ne sont à aucune ville
		c.Nom = v.monde.Carte.Nom
		b.Villes = append(b.Villes, *c)
	}
	for _, ville := range v.monde.Villes {
		if c := comptes[ville.Id]; c != nil {
			c.Id, c.Nom = ville.Id, ville.Nom
			b.Villes = append(b.Villes, *c)
		}
	}
	return b
}

// voirBilanProduits réunit les comptes par produit de ces jours. Ceux d'avant la décision 0021 n'en ont pas : il ne les invente pas.
func (v *MondeVivant) voirBilanProduits(jours []domaine.JourDeCompte) VueBilanProduits {
	b := VueBilanProduits{Produits: []VueCompteProduit{}, NonAttribue: VueCompteProduit{Nom: "Non attribué", Villes: []VueProduitEnVille{}},
		Total: VueCompteProduit{Nom: "Toute la maison", Villes: []VueProduitEnVille{}}}
	type lieu struct{ produit, ville string }
	comptes, parVille := map[string]*VueCompteProduit{}, map[lieu]*VueProduitEnVille{}
	for _, j := range jours {
		if !j.ParProduit() {
			continue
		}
		if b.Jours++; b.Jours == 1 && j.Jour != jours[0].Jour {
			b.Depuis = &j.Jour
		}
		banque := domaine.CompteDeProduit{Frais: j.Interets} // ses intérêts ne sont à aucun produit
		b.Total.ajouter(banque)
		b.NonAttribue.ajouter(banque)
		for _, ville := range j.Villes {
			for _, c := range ville.Produits {
				b.Total.ajouter(c)
				if c.Produit == "" {
					b.NonAttribue.ajouter(c)
					continue
				}
				ici := lieu{c.Produit, ville.Ville}
				if comptes[c.Produit] == nil {
					comptes[c.Produit] = &VueCompteProduit{Villes: []VueProduitEnVille{}}
				}
				if parVille[ici] == nil {
					parVille[ici] = &VueProduitEnVille{}
				}
				comptes[c.Produit].ajouter(c)
				parVille[ici].Vendus += c.Vendus
				parVille[ici].Resultat += c.Resultat()
			}
		}
	}
	for _, p := range v.catalogue.Produits {
		c := comptes[p.Id]
		if c == nil {
			continue
		}
		if c.Vendus == 0 { // rien de vendu sur ces jours : il n'a pas de ligne, et ce qu'il a coûté ne revient à aucun produit vendu
			b.NonAttribue.Frais += c.Frais
			b.NonAttribue.Resultat += c.Resultat
			continue
		}
		c.Id, c.Nom, c.Famille = p.Id, p.Nom, famille(p)
		for _, ville := range v.monde.Villes {
			if x := parVille[lieu{p.Id, ville.Id}]; x != nil {
				x.Nom = ville.Nom
				c.Villes = append(c.Villes, *x)
			}
		}
		b.Produits = append(b.Produits, *c)
	}
	slices.SortStableFunc(b.Produits, func(x, y VueCompteProduit) int { return cmp.Compare(y.Resultat, x.Resultat) })
	return b
}

func (c *VueCompteProduit) ajouter(x domaine.CompteDeProduit) {
	c.Vendus += x.Vendus
	c.Ventes += x.Ventes
	c.Cout += x.Cout
	c.Frais += x.Frais
	c.Resultat += x.Resultat()
}

func (c *VueCompteVille) ajouter(ventes, depenses, achats, transport, publicite domaine.Centimes) {
	c.Transport += transport
	c.Publicite += publicite
	c.Ventes += ventes
	c.Achats += achats
	c.Depenses += depenses
	c.Resultat += ventes - depenses
}

// comptoir est une boutique et la maison à qui elle est.
type comptoir struct {
	maison   *domaine.Maison
	boutique *domaine.Batiment
}

// comptoirs range les boutiques par id : les villes en cherchent des centaines.
func (v *MondeVivant) comptoirs() map[string]comptoir {
	tous := map[string]comptoir{}
	for i := range v.monde.Maisons {
		m := &v.monde.Maisons[i]
		for j := range m.Batiments {
			if b := &m.Batiments[j]; b.Genre == domaine.Boutique {
				tous[b.Id] = comptoir{m, b}
			}
		}
	}
	return tous
}

func (v *MondeVivant) voirVilles(pl plateau) []VueVille {
	// Ce que le joueur a dans chaque ville, sur une map à deux niveaux.
	alertes, terrains := map[string]int{}, map[string]int{}
	if pl.niveaux == 2 {
		ou := v.monde.Plateaux()
		for _, m := range v.monde.Maisons {
			for _, b := range m.Batiments {
				if m.Joueur && b.Genre == domaine.Boutique && (b.Etat == domaine.Manque || b.Etat == domaine.Sature) {
					alertes[ou[b.Id]]++
				}
			}
		}
		for _, n := range v.monde.Terrains(v.catalogue) {
			terrains[n.Ville]++
		}
	}
	vues, comptoirs, gros := []VueVille{}, v.comptoirs(), []VueOffreEnGros{}
	if pl.niveaux == 1 || pl.ville != "" {
		gros = v.voirOffresEnGros(pl.ville)
	}
	for _, ville := range v.monde.Villes {
		if !pl.montre(ville.Id) {
			continue
		}
		vue := v.voirVille(ville, comptoirs)
		vue.X, vue.Z = pl.places[ville.Id].X, pl.places[ville.Id].Z
		vue.Alertes, vue.Terrains, vue.Gros = alertes[ville.Id], terrains[ville.Id], gros
		if pl.niveaux == 2 && pl.ville == "" {
			vue.Offres, vue.Notorietes = []VueOffre{}, []VueNotoriete{}
			for i := range vue.Besoins {
				b := &vue.Besoins[i]
				b.Parts, b.Prix, b.Rival = []VuePart{}, nil, nil
			}
		} else {
			vue.Notorietes, vue.Publicite = v.voirNotorietes(ville)
			for i := range vue.Besoins {
				if b := &vue.Besoins[i]; b.Prix == nil {
					b.Gros = prixDeGros(gros, b.Produit)
				}
			}
		}
		if v.monde.PlacesLibres(v.catalogue) && pl.ville != "" {
			vue.Prises, vue.Limite = v.monde.Occupation(v.catalogue, ville.Id)
		}
		vues = append(vues, vue)
	}
	return vues
}

// lisible garde ce qu'il faut de décimales à un besoin : aucune à partir de 10, une à partir de 1, deux en dessous.
func lisible(besoin float64) float64 {
	pas := 100.0
	if besoin >= 10 {
		pas = 1
	} else if besoin >= 1 {
		pas = 10
	}
	return math.Round(besoin*pas) / pas
}

func (v *MondeVivant) voirVille(ville domaine.Ville, comptoirs map[string]comptoir) VueVille {
	vue := VueVille{Id: ville.Id, Nom: ville.Nom, Habitants: ville.Habitants, Besoins: []VueBesoin{}, Parts: []VuePart{}, Offres: []VueOffre{}, Recoltes: v.voirRecoltes(ville.Id)}
	for _, a := range v.monde.Aleas {
		if a.Ville == ville.Id {
			vue.Evenement = &a.Sorte
		}
	}
	clients, servi := map[string]float64{}, 0.0 // servi : ce que veut la ville des produits que quelqu'un y vend
	vues := map[string]bool{}
	for _, p := range v.catalogue.Produits {
		besoin, vendu := v.monde.Demande(ville, p), false
		if besoin == 0 {
			continue
		}
		ici := VueBesoin{Produit: p.Nom, Famille: p.Famille, Quantite: lisible(besoin), Habituel: lisible(ville.Besoin(p)), Parts: []VuePart{}}
		parts := map[string]float64{}
		for _, r := range ville.Routes {
			c, existe := comptoirs[r.Boutique]
			if r.Produit != p.Id || !existe || c.maison.Faillite {
				continue
			}
			for _, rayon := range c.boutique.Rayons {
				if rayon.Produit == p.Id {
					parts[c.maison.Id] += r.Part
					bas := &ici.Rival
					if c.maison.Joueur {
						bas = &ici.Prix
					}
					if *bas == nil || rayon.Prix < **bas {
						prix := rayon.Prix
						*bas = &prix
					}
					vue.Offres = append(vue.Offres, VueOffre{Boutique: r.Boutique, Nom: c.boutique.Nom, Maison: c.maison.Nom, Teinte: v.teinte(c.maison.Id), Produit: p.Nom, Distance: r.Distance, Prix: rayon.Prix, Part: r.Part})
				}
			}
			vendu = true
			clients[c.maison.Id] += r.Part * besoin
			if c.maison.Joueur && !vues[r.Boutique] {
				vues[r.Boutique] = true
				vue.Boutiques++
			}
		}
		if vendu {
			servi += besoin
		}
		for _, m := range v.monde.Maisons {
			if part, vend := parts[m.Id]; vend {
				ici.Parts = append(ici.Parts, VuePart{Teinte: v.teinte(m.Id), Part: part})
			}
		}
		vue.Besoins = append(vue.Besoins, ici)
	}
	for _, m := range v.monde.Maisons {
		if n := clients[m.Id]; n > 0 {
			vue.Parts = append(vue.Parts, VuePart{Teinte: v.teinte(m.Id), Part: n / servi})
		}
	}
	return vue
}

// voirLiens donne toutes les arêtes, même celles où rien n'a encore circulé.
func (v *MondeVivant) voirLiens(pl plateau) []VueLien {
	if pl.niveaux == 2 && pl.ville == "" {
		return v.relierLesVilles()
	}
	liens, ouverts := v.relierEnGros(pl), v.monde.LiensOuverts()
	for _, m := range v.monde.Maisons {
		for _, l := range ouverts {
			if !pl.montre(l.De) || !pl.montre(l.A) {
				continue
			}
			de, a := batiment(m, l.De), batiment(m, l.A)
			if de == nil || a == nil {
				continue
			}
			if !a.Recoit(de.Sortie.Produit) {
				continue
			}
			lien := VueLien{De: de.Id, A: a.Id, Teinte: v.teinte(m.Id), Produit: v.nommer(de.Sortie.Produit)}
			if m.Joueur {
				lien.Quantite = new(int)
				for _, f := range m.Flux {
					if f.De == de.Id && f.A == a.Id {
						*lien.Quantite += f.Quantite
					}
				}
			}
			liens = append(liens, lien)
		}
	}
	comptoirs := v.comptoirs()
	for _, ville := range v.monde.Villes {
		fait := map[string]int{} // le lien de chaque boutique : tous ses rayons y passent
		for _, r := range ville.Routes {
			c, existe := comptoirs[r.Boutique]
			if !existe || !pl.montre(ville.Id) || !pl.montre(r.Boutique) {
				continue
			}
			if i, deja := fait[r.Boutique]; deja {
				liens[i].Produit += ", " + v.nommer(r.Produit)
				*liens[i].Quantite += r.Ventes
				continue
			}
			ventes := r.Ventes
			fait[r.Boutique] = len(liens)
			liens = append(liens, VueLien{De: r.Boutique, A: ville.Id, Teinte: v.teinte(c.maison.Id), Produit: v.nommer(r.Produit), Quantite: &ventes})
		}
	}
	return liens
}

func batiment(m domaine.Maison, id string) *domaine.Batiment {
	for i := range m.Batiments {
		if m.Batiments[i].Id == id {
			return &m.Batiments[i]
		}
	}
	return nil
}

func (v *MondeVivant) cadre(pl plateau) VueCadre {
	if pl.ville != "" && v.monde.PlacesLibres(v.catalogue) { // jusqu'où l'on peut construire, et jusqu'où on l'a fait avant les zones
		zones, batis := v.monde.Zones(v.catalogue, pl.ville), v.monde.Presents()
		rayon := zones[len(zones)-1].Rayon
		for id, ou := range pl.places {
			if batis[id] {
				rayon = max(rayon, math.Hypot(ou.X, ou.Z))
			}
		}
		return VueCadre{Rayon: rayon + 3}
	}
	ouest, est, nord, sud := math.Inf(1), math.Inf(-1), math.Inf(1), math.Inf(-1)
	entourer := func(ou domaine.Place) {
		ouest, est, nord, sud = min(ouest, ou.X), max(est, ou.X), min(nord, ou.Z), max(sud, ou.Z)
	}
	for _, ou := range pl.places {
		entourer(ou)
	}
	if pl.ville == "" {
		for _, c := range v.monde.Carte.Fond {
			for _, ou := range c {
				entourer(ou)
			}
		}
	}
	return VueCadre{X: (ouest + est) / 2, Z: (nord + sud) / 2, Rayon: math.Hypot(est-ouest, sud-nord)/2 + 3}
}

func (v *MondeVivant) voirTerrains(pl plateau) []VueTerrain {
	terrains := []VueTerrain{}
	joueur := v.joueur()
	for _, n := range v.monde.Terrains(v.catalogue) {
		ou, ici := pl.places[n.Id]
		if !ici {
			continue
		}
		vue := VueTerrain{Id: n.Id, Nom: n.Titre(v.catalogue), Genre: n.Genre, X: ou.X, Z: ou.Z, Prix: n.AVendre, PeutPayer: joueur.Tresorerie >= n.AVendre, RayonsMax: domaine.RayonsMax}
		for _, choix := range v.usages(n) {
			futur := domaine.NouveauBatiment(v.catalogue, choix, false)
			p, _ := v.catalogue.Produit(choix.EnRayon()[0])
			terre := v.bonus(n, choix.Genre, choix.Produit)
			vue.Usages = append(vue.Usages, VueUsage{Genre: choix.Genre, Produit: choix.Produit, Nom: v.nommer(choix.EnRayon()...), Famille: famille(p),
				Capacite: futur.Capacite(v.catalogue) * (100 + terre) / 100, Bonus: terre, Frais: futur.Frais(v.catalogue),
				Devis: v.deviserTerrain(choix)})
			if n.Genre == domaine.Extraction {
				vue.Gisement = v.voirGisement(n, futur, futur.Capacite(v.catalogue))
			}
		}
		terrains = append(terrains, vue)
	}
	return terrains
}

// usages donne ce que l'on peut construire sur un terrain : ce que dit la map, ou tout s'il est libre, un produit à la fois. Une extraction n'en fait pas partie.
func (v *MondeVivant) usages(n domaine.Noeud) []domaine.Noeud {
	if n.Genre != domaine.Libre {
		return []domaine.Noeud{n}
	}
	var tous []domaine.Noeud
	for _, g := range domaine.Genres {
		for _, p := range v.catalogue.Produits {
			if choix, err := n.Choisir(v.catalogue, g, []string{p.Id}); err == nil {
				tous = append(tous, choix)
			}
		}
	}
	return tous
}

// VoirCartes donne les maps à choisir, et les erreurs des fichiers qui en ont.
func (v *MondeVivant) VoirCartes() []VueCarte {
	vues := []VueCarte{}
	for _, l := range v.cartes.Lister() {
		vue := VueCarte{Id: l.Carte.Id, Nom: l.Carte.Nom, Description: l.Carte.Description}
		if l.Carte.Objectif != nil {
			vue.Objectif = l.Carte.Objectif.Dire(v.catalogue)
		}
		if l.Erreur != nil {
			vue.Erreur = l.Erreur.Error()
		}
		vues = append(vues, vue)
	}
	return vues
}
