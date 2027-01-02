package application

import (
	"cmp"
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// Souci est ce qui cloche chez le joueur.
type Souci string

const (
	Retard  Souci = "retard"  // une commande ne sera pas livrée à temps
	Rupture Souci = "rupture" // des clients repartent sans rien : le rayon est vide
	Matiere Souci = "matiere" // un atelier s'arrête, faute d'un ingrédient
	Taille  Souci = "taille"  // une boutique a plus de clients qu'elle ne peut en servir
	Epuise  Souci = "epuise"  // un gisement sera bientôt épuisé
	Trop    Souci = "trop"    // un atelier fait plus que ses boutiques ne vendent
)

// Soucis les donne tous, le plus grave d'abord.
var Soucis = []Souci{Retard, Rupture, Matiere, Taille, Epuise, Trop}

// VueAlerte est un problème en cours, avec sa cause et deux chiffres. Elle se lit dans l'état du jour : rien n'en est gardé (décision 0017).
type VueAlerte struct {
	Souci    Souci  `json:"souci"`
	Produit  string `json:"produit"`  // le nom de celui qui manque, ou qui est de trop ; vide pour une question de taille
	Ville    string `json:"ville"`    // vide sur une map à un niveau
	NomVille string `json:"nomVille"` // celui de la ville
	Batiment string `json:"batiment"` // l'id de celui qui est en cause
	Nom      string `json:"nom"`      // son nom
	// Fait et Voulu sont ce qui est produit ou acheté en un jour, et ce qui est demandé. Quand il y en a trop : ce qui attend en réserve et ce qui se
	// vend en un jour. Pour un gisement : ce qui en sort en un jour, et les jours qui lui restent. Pour une commande : ce que ses ateliers ont fait la
	// veille, et ce qu'il faudrait livrer chaque jour.
	Fait  int `json:"fait"`
	Voulu int `json:"voulu"`
	// Fournisseurs est le nombre de bâtiments reliés qui font ce produit : les chiffres les comptent tous. À 0, aucun n'en livre.
	Fournisseurs int `json:"fournisseurs"`
	// ParRoute dit qu'une route ouverte en amène d'une autre ville.
	ParRoute bool `json:"parRoute"`
	EnGros   bool `json:"enGros"` // une autre maison en vend à l'un d'eux
	Suffit   bool `json:"suffit"` // ils en font assez : les réserves se remplissent
	// Commande est ce qu'une commande a pris la veille, avant les boutiques dont le rayon est vide.
	Commande int `json:"commande"`
	// Filon est ce que donnera chaque jour un gisement, une fois épuisé. Atelier est le nom de celui d'Ailleurs, et Manquera ce qu'il lui faudra alors trouver
	// chaque jour.
	Filon    int    `json:"filon"`
	Atelier  string `json:"atelier"`
	Manquera int    `json:"manquera"`
	// Touches donne les bâtiments qui en souffrent, sans celui qui est en cause.
	Touches []string `json:"touches"`
	// Ailleurs est l'atelier qui peut acheter ce produit ailleurs, vide si rien ne s'achète.
	Ailleurs string `json:"ailleurs"`
}

// VueChaine suit un produit vendu dans une ville, de la matière à la boutique. Sans nom, elle réunit ce qui ne sert à aucune autre.
type VueChaine struct {
	Nom      string       `json:"nom"`
	Maillons []VueMaillon `json:"maillons"`
}

// VueMaillon réunit les bâtiments du joueur qui font la même chose dans une ville.
type VueMaillon struct {
	Nom       string        `json:"nom"` // celui du produit ; vide pour les boutiques
	Genre     domaine.Genre `json:"genre"`
	Batiments []string      `json:"batiments"` // vide s'il reste à ouvrir
	// ParRoute dit qu'une route relie ici ce maillon à une autre ville : elle en amène le produit, ou l'emporte vers d'autres boutiques.
	ParRoute bool         `json:"parRoute"`
	EnGros   bool         `json:"enGros"` // une autre maison livre ici ce produit, qu'aucun de ses bâtiments ne fait
	Etat     domaine.Etat `json:"etat"`   // le pire des leurs ; pour des boutiques, celui de ce rayon
	Fait     int          `json:"fait"`   // produit ou vendu la veille
	Vides    int          `json:"vides"`  // les rayons vides
}

// quartier est ce que le joueur a dans une ville, ou partout sur une map à un niveau.
type quartier struct {
	id, nom   string
	batiments []*domaine.Batiment
}

// quartiers range les bâtiments du joueur par ville, dans l'ordre de la map. Une ville choisie les limite à elle.
func (v *MondeVivant) quartiers(pl plateau) []quartier {
	joueur, ou := v.joueur(), v.monde.Plateaux()
	var tous []quartier
	for _, ville := range append([]domaine.Ville{{}}, v.monde.Villes...) {
		if pl.ville != "" && ville.Id != pl.ville {
			continue
		}
		q := quartier{id: ville.Id, nom: ville.Nom}
		for i := range joueur.Batiments {
			if b := &joueur.Batiments[i]; ou[b.Id] == ville.Id {
				q.batiments = append(q.batiments, b)
			}
		}
		if len(q.batiments) > 0 {
			tous = append(tous, q)
		}
	}
	return tous
}

// voirAlertes donne ce qui cloche, le plus grave d'abord. La carte ne garde que ce qui fait perdre des clients, arrête un atelier ou retarde une commande.
func (v *MondeVivant) voirAlertes(pl plateau) []VueAlerte {
	type pesee struct {
		VueAlerte
		perte int
	}
	var tout []pesee
	liens := v.monde.LiensOuverts()
	for _, a := range v.enRetard(pl) {
		tout = append(tout, pesee{a, a.Voulu - a.Fait})
	}
	for _, q := range v.quartiers(pl) {
		g := reseau{v.catalogue, q.batiments, liens, v.monde.Achats, v.trajets(), v.monde.Negoces, v.livres(q.id)}
		ajouter := func(a VueAlerte, perte int) {
			a.Ville, a.NomVille = q.id, q.nom
			tout = append(tout, pesee{a, perte})
		}
		rompus := map[string]bool{}
		for _, p := range v.catalogue.Produits {
			var rayons, ateliers []*domaine.Batiment
			perdus := 0
			for _, b := range q.batiments {
				if r := rayon(b, p.Id); r != nil && r.EnRupture() {
					rayons = append(rayons, b)
					perdus += r.Demande - r.Fait
				}
				if slices.Contains(b.Manquants(v.catalogue), p.Id) {
					ateliers = append(ateliers, b)
				}
			}
			if len(rayons) > 0 {
				rompus[p.Id] = true
				ajouter(g.expliquer(Rupture, p, rayons), perdus)
			}
			if len(ateliers) > 0 {
				a := g.expliquer(Matiere, p, ateliers)
				if v.vendu(p) {
					a.Ailleurs = ateliers[0].Id
				}
				ajouter(a, a.Voulu-a.Fait)
			}
		}
		if pl.niveaux == 2 && pl.ville == "" {
			continue
		}
		for _, b := range q.batiments {
			p, _ := v.catalogue.Produit(b.Produit)
			switch {
			case b.Etat == domaine.Sature:
				voulu := clients(b)
				ajouter(VueAlerte{Souci: Taille, Batiment: b.Id, Nom: b.Nom, Fait: b.Capacite(v.catalogue), Voulu: voulu, Touches: []string{}}, voulu-b.Fait)
			case b.Genre == domaine.Extraction:
				if a, oui := v.epuiser(g, b); oui {
					ajouter(a, 0)
				}
			case b.Genre == domaine.Atelier && b.Etat == domaine.Plein && p.Besoin > 0 && !rompus[p.Id]:
				vendus := b.Gros.Vendu
				for _, a := range g.clients([]*domaine.Batiment{b}, p.Id) {
					if r := rayon(a, p.Id); r != nil {
						vendus += r.Fait
					}
				}
				for _, x := range v.trajets() {
					if x.De == b.Id {
						vendus += x.Parti
					}
				}
				ajouter(VueAlerte{Souci: Trop, Produit: p.Nom, Batiment: b.Id, Nom: b.Nom, Fait: b.Sortie.Quantite, Voulu: vendus, Touches: []string{}}, 0)
			}
		}
	}
	slices.SortStableFunc(tout, func(a, b pesee) int {
		return cmp.Or(cmp.Compare(slices.Index(Soucis, a.Souci), slices.Index(Soucis, b.Souci)), cmp.Compare(b.perte, a.perte))
	})
	alertes := []VueAlerte{}
	for _, a := range tout {
		alertes = append(alertes, a.VueAlerte)
	}
	return alertes
}

// vendu dit si ce produit s'achète ailleurs : une matière première, et quelqu'un pour la vendre.
func (v *MondeVivant) vendu(p domaine.Produit) bool {
	return len(p.Recette) == 0 && v.catalogue.Fournisseurs != (domaine.Fournisseurs{})
}

// epuiser prévient qu'un gisement ne donnera bientôt plus que son filon, tant qu'il manquera de quoi travailler à l'un des ateliers qu'il livre, et que celui-ci n'achète
// rien ailleurs.
func (v *MondeVivant) epuiser(g reseau, b *domaine.Batiment) (VueAlerte, bool) {
	p, _ := v.catalogue.Produit(b.Produit)
	if !v.monde.SEpuise(v.catalogue, *b) {
		return VueAlerte{}, false
	}
	reste, _ := v.monde.Reste(v.catalogue, v.monde.Noeud(b.Id))
	jours, _ := domaine.JoursRestants(reste, b.Fait)
	a := VueAlerte{Souci: Epuise, Produit: p.Nom, Batiment: b.Id, Nom: b.Nom, Fait: b.Fait, Voulu: jours, Filon: b.Filon(v.catalogue), Touches: []string{}}
	clients := g.clients([]*domaine.Batiment{b}, p.Id)
	for _, x := range clients {
		a.Touches = append(a.Touches, x.Id)
		achete := slices.ContainsFunc(v.monde.Achats, func(y domaine.Achat) bool { return y.Atelier == x.Id && y.Produit == p.Id && !y.Arretee }) ||
			slices.ContainsFunc(v.monde.Negoces, func(y domaine.Negoce) bool { return y.A == x.Id && y.Produit == p.Id })
		manquera := v.monde.Manquera(v.catalogue, *x, p.Id)
		if a.Manquera == 0 && !achete && manquera > 0 {
			a.Atelier, a.Manquera = x.Nom, manquera
			if v.vendu(p) {
				a.Ailleurs = x.Id
			}
		}
	}
	return a, len(clients) == 0 || a.Manquera > 0
}

// reseau relie les bâtiments d'un quartier.
type reseau struct {
	catalogue domaine.Catalogue
	batiments []*domaine.Batiment
	liens     []domaine.Lien
	achats    []domaine.Achat
	trajets   []domaine.Trajet
	negoces   []domaine.Negoce
	livres    map[string]int // ce que les commandes ont pris la veille de chaque produit
}

// recu est ce qu'un bâtiment a reçu la veille de ce qu'il achète, en gros ou ailleurs, et par la route.
func (g reseau) recu(atelier, produit string) (n int) {
	for _, x := range g.trajets {
		if x.A == atelier && x.Produit == produit {
			n += x.Recu
		}
	}
	for _, x := range g.negoces {
		if x.A == atelier && x.Produit == produit {
			n += x.Recu
		}
	}
	for _, a := range g.achats {
		if a.Atelier == atelier && a.Produit == produit {
			n += a.Recu
		}
	}
	return n
}

// fournisseurs donne ceux qui livrent ce produit à l'un de ces bâtiments.
func (g reseau) fournisseurs(a []*domaine.Batiment, produit string) []*domaine.Batiment {
	return g.garder(func(b *domaine.Batiment) bool {
		return b.Sortie.Produit == produit && slices.ContainsFunc(a, func(x *domaine.Batiment) bool { return slices.ContainsFunc(g.liens, lie(b, x)) })
	})
}

// clients donne ceux que l'un de ces bâtiments livre en ce produit.
func (g reseau) clients(de []*domaine.Batiment, produit string) []*domaine.Batiment {
	return g.garder(func(b *domaine.Batiment) bool {
		return b.Recoit(produit) && slices.ContainsFunc(de, func(x *domaine.Batiment) bool { return slices.ContainsFunc(g.liens, lie(x, b)) })
	})
}

func (g reseau) garder(si func(*domaine.Batiment) bool) []*domaine.Batiment {
	var gardes []*domaine.Batiment
	for _, b := range g.batiments {
		if si(b) {
			gardes = append(gardes, b)
		}
	}
	return gardes
}

func lie(de, a *domaine.Batiment) func(domaine.Lien) bool {
	return func(l domaine.Lien) bool { return l.De == de.Id && l.A == a.Id }
}

// expliquer cherche qui n'en livre pas assez à ces bâtiments. De plusieurs fournisseurs, il nomme celui qui travaille le moins.
func (g reseau) expliquer(souci Souci, p domaine.Produit, touches []*domaine.Batiment) VueAlerte {
	a := VueAlerte{Souci: souci, Produit: p.Nom, Batiment: touches[0].Id, Nom: touches[0].Nom, Touches: []string{}}
	fournisseurs, demandeurs := g.fournisseurs(touches, p.Id), touches
	if a.Fournisseurs = len(fournisseurs); a.Fournisseurs > 0 {
		demandeurs = g.clients(fournisseurs, p.Id)
		lent := plusLent(g.catalogue, fournisseurs)
		a.Batiment, a.Nom = lent.Id, lent.Nom
	}
	for _, b := range fournisseurs {
		a.Fait += b.Fait
	}
	for _, b := range demandeurs {
		a.Voulu += g.besoin(b, p.Id)
		a.Fait += g.recu(b.Id, p.Id)
	}
	if souci == Rupture && a.Fournisseurs > 0 {
		a.Commande = g.livres[p.Id]
	}
	a.ParRoute = slices.ContainsFunc(g.trajets, func(x domaine.Trajet) bool {
		return !x.Fermee && x.Produit == p.Id && slices.ContainsFunc(touches, func(b *domaine.Batiment) bool { return b.Id == x.A })
	})
	a.EnGros = slices.ContainsFunc(g.negoces, func(x domaine.Negoce) bool {
		return x.Produit == p.Id && slices.ContainsFunc(touches, func(b *domaine.Batiment) bool { return b.Id == x.A })
	})
	a.Suffit = a.Fait > 0 && a.Fait-a.Commande >= a.Voulu
	for _, b := range touches {
		if b.Id != a.Batiment {
			a.Touches = append(a.Touches, b.Id)
		}
	}
	return a
}

// besoin est ce qu'un bâtiment demande d'un produit en un jour : ses clients de la veille, ou de quoi travailler à plein.
func (g reseau) besoin(b *domaine.Batiment, produit string) int {
	if r := rayon(b, produit); r != nil {
		return r.Demande
	}
	if b.Etat == domaine.Arret {
		return 0
	}
	p, _ := g.catalogue.Produit(b.Produit)
	for _, i := range p.Recette {
		if i.Produit == produit {
			return i.Quantite * b.Capacite(g.catalogue)
		}
	}
	return 0
}

func rayon(b *domaine.Batiment, produit string) *domaine.Rayon {
	for i := range b.Rayons {
		if b.Rayons[i].Produit == produit {
			return &b.Rayons[i]
		}
	}
	return nil
}

// clients compte ceux qui sont venus la veille dans une boutique.
func clients(b *domaine.Batiment) int {
	n := 0
	for _, r := range b.Rayons {
		n += r.Demande
	}
	return n
}

// pires range les états, le plus grave d'abord.
var pires = []domaine.Etat{domaine.Manque, domaine.Sature, domaine.Panne, domaine.Arret, domaine.Epuise, domaine.Plein, domaine.Marche}

// voirChaines donne, sur le plateau d'une ville, une chaîne par produit que le joueur y vend ou y fabrique pour le vendre. Chacun de ses
// bâtiments y est au moins une fois.
func (v *MondeVivant) voirChaines(pl plateau) []VueChaine {
	chaines := []VueChaine{}
	if pl.niveaux == 2 && pl.ville == "" {
		return chaines
	}
	for _, q := range v.quartiers(pl) {
		ranges := map[string]bool{}
		arrivent, partent := v.parLaRoute(q)
		enGros, tous := v.achetesEnGros(q), map[string]bool{}
		for _, p := range v.catalogue.Produits {
			tous[p.Id] = arrivent[p.Id] || enGros[p.Id]
		}
		for _, p := range v.catalogue.Produits {
			if p.Besoin == 0 || !slices.ContainsFunc(q.batiments, func(b *domaine.Batiment) bool { return b.Produit == p.Id || rayon(b, p.Id) != nil }) {
				continue
			}
			c, utiles := VueChaine{Nom: p.Nom}, v.recettes(p.Id, tous)
			for _, etape := range v.catalogue.Produits {
				if utiles[etape.Id] {
					ranges[etape.Id] = true
					m := v.maillon(q, etape)
					m.ParRoute, m.EnGros = arrivent[etape.Id], enGros[etape.Id]
					c.Maillons = append(c.Maillons, m)
				}
			}
			b := boutiques(q, p.Id)
			b.ParRoute = partent[p.Id]
			c.Maillons = append(c.Maillons, b)
			chaines = append(chaines, c)
		}
		reste := VueChaine{}
		for _, p := range v.catalogue.Produits {
			if m := v.maillon(q, p); !ranges[p.Id] && len(m.Batiments) > 0 {
				reste.Maillons = append(reste.Maillons, m)
			}
		}
		if len(reste.Maillons) > 0 {
			chaines = append(chaines, reste)
		}
	}
	return chaines
}

// parLaRoute donne les produits qu'une route ouverte amène dans un quartier sans que rien ne les y fasse, et ceux qu'elle en emporte.
func (v *MondeVivant) parLaRoute(q quartier) (arrivent, partent map[string]bool) {
	arrivent, partent = map[string]bool{}, map[string]bool{}
	for _, x := range v.trajets() {
		if x.Fermee {
			continue
		}
		for _, b := range q.batiments {
			partent[x.Produit] = partent[x.Produit] || b.Id == x.De
			arrivent[x.Produit] = arrivent[x.Produit] || b.Id == x.A
		}
	}
	for _, b := range q.batiments {
		delete(arrivent, b.Produit)
	}
	return arrivent, partent
}

// achetesEnGros donne les produits qu'une autre maison amène dans un quartier sans que rien ne les y fasse.
func (v *MondeVivant) achetesEnGros(q quartier) map[string]bool {
	arrivent := map[string]bool{}
	for _, x := range v.monde.Negoces {
		for _, b := range q.batiments {
			arrivent[x.Produit] = arrivent[x.Produit] || b.Id == x.A
		}
	}
	for _, b := range q.batiments {
		delete(arrivent, b.Produit)
	}
	return arrivent
}

// recettes donne un produit et tout ce qu'il faut pour le faire ici, jusqu'aux matières. Ce qui arrive tout fait n'a besoin de rien.
func (v *MondeVivant) recettes(produit string, arrivent map[string]bool) map[string]bool {
	tous := map[string]bool{produit: true}
	for _, p := range slices.Backward(v.catalogue.Produits) { // un ingrédient vient avant ce qui l'utilise
		if tous[p.Id] && !arrivent[p.Id] {
			for _, i := range p.Recette {
				tous[i.Produit] = true
			}
		}
	}
	return tous
}

// maillon réunit ceux qui font ce produit.
func (v *MondeVivant) maillon(q quartier, p domaine.Produit) VueMaillon {
	m := VueMaillon{Nom: p.Nom, Genre: domaine.Ferme, Batiments: []string{}, Etat: domaine.Marche}
	for _, g := range domaine.Genres {
		if g != domaine.Boutique && v.catalogue.PeutFaire(g, p.Id) {
			m.Genre = g
		}
	}
	for _, b := range q.batiments {
		if b.Produit == p.Id && b.Genre != domaine.Boutique {
			m.ajouter(b.Id, b.Etat, b.Fait)
		}
	}
	return m
}

// boutiques réunit celles qui vendent ce produit. Leur état est celui de ce rayon : un autre, vide, ne le change pas.
func boutiques(q quartier, produit string) VueMaillon {
	m := VueMaillon{Genre: domaine.Boutique, Batiments: []string{}, Etat: domaine.Marche}
	for _, b := range q.batiments {
		r := rayon(b, produit)
		if r == nil {
			continue
		}
		etat := domaine.Marche
		if r.EnRupture() {
			etat = domaine.Manque
			m.Vides++
		} else if b.Etat == domaine.Sature {
			etat = domaine.Sature
		}
		m.ajouter(b.Id, etat, r.Fait)
	}
	return m
}

func (m *VueMaillon) ajouter(id string, etat domaine.Etat, fait int) {
	m.Batiments = append(m.Batiments, id)
	m.Fait += fait
	if slices.Index(pires, etat) < slices.Index(pires, m.Etat) {
		m.Etat = etat
	}
}
