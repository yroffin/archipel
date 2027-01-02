package application

import (
	"cmp"
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

const (
	// unAn est celui des comptes publiés.
	unAn = 360
	// grosOrdre est la part d'une maison, en pourcentage, à partir de laquelle un ordre se voit sur la courbe.
	grosOrdre = 1
	// pasDePrix est le nombre de traits de la courbe du prix.
	pasDePrix = 20
	// nouvellesMax est ce que la page raconte de la bourse.
	nouvellesMax = 12
)

// Mouvement est ce qui a fait bouger un cours.
type Mouvement string

const (
	MouvementEntree   Mouvement = "entree"
	MouvementResultat Mouvement = "resultat"
	MouvementAchat    Mouvement = "achat"
	MouvementVente    Mouvement = "vente"
	MouvementFaillite Mouvement = "faillite"
)

// Mouvements les donne tous.
var Mouvements = []Mouvement{MouvementEntree, MouvementResultat, MouvementAchat, MouvementVente, MouvementFaillite}

// VueBourse est toute la bourse. Ce qui vient d'un concurrent est ce qu'il a publié, et rien de plus récent.
type VueBourse struct {
	Jour    int          `json:"jour"`
	Jours   int          `json:"jours"`   // ceux que couvrent les courbes, 0 pour toute la partie
	Maisons []VueCotee   `json:"maisons"` // celles qui sont cotées, même ruinées, dans l'ordre de la partie
	Avenir  []VueACoter  `json:"avenir"`  // celles qui le seront
	Regles  VueReglement `json:"regles"`
	// Portefeuille réunit les actions du joueur.
	Portefeuille VuePortefeuille `json:"portefeuille"`
	// Nouvelles est ce qui a fait bouger les cours, le plus récent d'abord.
	Nouvelles []VueNouvelle `json:"nouvelles"`
}

// VueACoter est une maison qui n'a encore rien publié.
type VueACoter struct {
	Nom    string `json:"nom"`
	Teinte Teinte `json:"teinte"`
	Jour   int    `json:"jour"` // celui de son entrée
}

// VueReglement rappelle les règles de la bourse, en pourcentages sauf mention contraire.
type VueReglement struct {
	Publication int    `json:"publication"` // jours entre deux résultats
	Annees      int    `json:"annees"`      // de résultat dans la valeur d'une maison
	ParJour     int    `json:"parJour"`
	Plafond     int    `json:"plafond"`
	Dividende   int    `json:"dividende"`
	Frais       string `json:"frais"`
}

// VuePortefeuille est ce que le joueur a placé.
type VuePortefeuille struct {
	Actions    int              `json:"actions"`
	Valeur     domaine.Centimes `json:"valeur"` // au cours du jour
	Paye       domaine.Centimes `json:"paye"`   // frais compris
	Hausse     domaine.Centimes `json:"hausse"` // la valeur, moins ce qui a été payé
	Dividendes domaine.Centimes `json:"dividendes"`
	Gain       *float64         `json:"gain"`      // en pourcentage de ce qui a été payé, dividendes compris ; nul sans action
	Prochaine  *int             `json:"prochaine"` // le jour du prochain résultat publié, nul s'il n'y en a plus
}

// VueCotee est une maison en bourse.
type VueCotee struct {
	Id       string           `json:"id"`
	Nom      string           `json:"nom"`
	Teinte   Teinte           `json:"teinte"`
	Faillite bool             `json:"faillite"`
	Cours    domaine.Centimes `json:"cours"`  // d'une action
	Valeur   domaine.Centimes `json:"valeur"` // de toutes
	// De combien le cours a bougé, en pourcentage. Nul quand la maison n'était pas encore cotée.
	Mois      *float64 `json:"mois"`
	Trimestre *float64 `json:"trimestre"`
	Periode   float64  `json:"periode"` // depuis le début de la courbe
	Actions   int      `json:"actions"`
	// Ses trois sortes de propriétaires.
	Fondateur VuePartDActions `json:"fondateur"`
	Joueur    VuePartDActions `json:"joueur"`
	Public    VuePartDActions `json:"public"`
	// Gain est ce qu'ont donné les actions du joueur, dividendes compris. Nul s'il n'en a pas.
	Gain      *domaine.Centimes `json:"gain"`
	Dividende domaine.Centimes  `json:"dividende"` // par action, sur un an
	Prochaine int               `json:"prochaine"` // le jour du prochain résultat publié
	Courbe    []VueCours        `json:"courbe"`
	Reperes   []VueNouvelle     `json:"reperes"`   // du plus ancien au plus récent, sur les jours de la courbe
	Resultats []VueResultat     `json:"resultats"` // tous, du plus ancien au plus récent
	// Morceaux font la valeur d'une action, que rejoint le cours.
	Morceaux VueMorceaux `json:"morceaux"`
	Achat    VueSens     `json:"achat"`
	Vente    VueSens     `json:"vente"`
}

// VuePartDActions est ce qu'a un propriétaire.
type VuePartDActions struct {
	Actions int              `json:"actions"`
	Part    float64          `json:"part"` // en pourcentage
	Valeur  domaine.Centimes `json:"valeur"`
}

// VueCours est un point de la courbe.
type VueCours struct {
	Jour    int              `json:"jour"`
	Cours   domaine.Centimes `json:"cours"`
	Indice  float64          `json:"indice"`  // 100 au début de la courbe
	Possede domaine.Centimes `json:"possede"` // la caisse et les bâtiments, moins la dette, par action, d'après les comptes connus ce jour-là
}

// VueNouvelle est ce qui a fait bouger un cours.
type VueNouvelle struct {
	Jour    int              `json:"jour"`
	Nom     string           `json:"nom"` // la maison
	Teinte  Teinte           `json:"teinte"`
	Sorte   Mouvement        `json:"sorte"`
	Actions int              `json:"actions"` // échangées, 0 pour un résultat
	Montant domaine.Centimes `json:"montant"` // le résultat, ou ce que l'ordre a coûté ou rendu
	Jours   int              `json:"jours"`   // ceux que couvre un résultat
	Effet   *float64         `json:"effet"`   // sur le cours, en pourcentage ; nul pour une entrée
}

// VueResultat est un résultat publié.
type VueResultat struct {
	Jour      int              `json:"jour"`
	Jours     int              `json:"jours"`
	Resultat  domaine.Centimes `json:"resultat"`
	Dividende domaine.Centimes `json:"dividende"` // par action
}

// VueMorceaux dit de quoi est faite la valeur d'une action. Les quatre premiers font le total, au centime.
type VueMorceaux struct {
	Resultat  domaine.Centimes `json:"resultat"`
	Caisse    domaine.Centimes `json:"caisse"`
	Batiments domaine.Centimes `json:"batiments"`
	Dette     domaine.Centimes `json:"dette"` // négative
	Valeur    domaine.Centimes `json:"valeur"`
}

// VueSens dit jusqu'où l'on peut acheter, ou vendre.
type VueSens struct {
	AuPlus int            `json:"auPlus"`
	Limite domaine.Limite `json:"limite"` // ce qui empêche d'aller plus loin
	Prix   []VuePrix      `json:"prix"`   // de 0 à ce qui s'échange en une journée
}

// VuePrix est le prix moyen d'une action dans un ordre de cette taille.
type VuePrix struct {
	Actions int              `json:"actions"`
	Prix    domaine.Centimes `json:"prix"`
}

// VueOrdre est ce que donnerait un ordre, avant de le passer.
type VueOrdre struct {
	Actions int              `json:"actions"`
	Cours   domaine.Centimes `json:"cours"` // avant l'ordre
	Prix    domaine.Centimes `json:"prix"`  // moyen, par action
	Frais   domaine.Centimes `json:"frais"`
	Total   domaine.Centimes `json:"total"` // à payer ou à recevoir, frais compris
	Apres   domaine.Centimes `json:"apres"` // le cours après l'ordre
	Caisse  domaine.Centimes `json:"caisse"`
	Part    float64          `json:"part"` // de la maison, en pourcentage, après l'ordre
}

// Echanger achète des actions d'un concurrent, ou en vend si le nombre est négatif.
func (v *MondeVivant) Echanger(maison string, actions int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Echanger(v.catalogue, m, maison, actions) })
}

// ChiffrerActions dit ce que donnerait un ordre, ou pourquoi il serait refusé. Rien ne change.
func (v *MondeVivant) ChiffrerActions(maison string, actions int) (VueOrdre, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	o, err := v.monde.Passer(v.catalogue, maison, actions)
	if err != nil {
		return VueOrdre{}, err
	}
	a := v.joueur()
	x := v.monde.Cotations[slices.IndexFunc(v.monde.Cotations, func(x domaine.Cotation) bool { return x.Maison == maison })]
	caisse := a.Tresorerie - o.Total
	if actions < 0 {
		caisse = a.Tresorerie + o.Total
	}
	return VueOrdre{Actions: actions, Cours: x.ParAction(o.Avant), Prix: prixMoyen(o), Frais: o.Frais, Total: o.Total, Apres: x.ParAction(o.Apres), Caisse: caisse,
		Part: pourcents(x.Porteur(a.Id).Actions+actions, x.Actions)}, nil
}

func prixMoyen(o domaine.Ordre) domaine.Centimes {
	n := domaine.Centimes(max(o.Actions, -o.Actions))
	return (o.Montant + n/2) / n
}

func pourcents(n, total int) float64 { return 100 * float64(n) / float64(total) }

// ecart est l'évolution d'une valeur à l'autre, en pourcentage. Nul si la première l'est.
func ecart(avant, apres domaine.Centimes) *float64 {
	if avant == 0 {
		return nil
	}
	e := 100 * float64(apres-avant) / float64(avant)
	return &e
}

// VoirBourse montre la bourse, avec des courbes sur ces derniers jours, ou toute la partie avec 0.
func (v *MondeVivant) VoirBourse(jours int) VueBourse {
	v.mu.Lock()
	defer v.mu.Unlock()
	b, moi := v.catalogue.Bourse, v.joueur().Id
	vue := VueBourse{Jour: v.monde.Jour, Jours: jours, Maisons: []VueCotee{}, Avenir: []VueACoter{}, Nouvelles: []VueNouvelle{},
		Regles: VueReglement{Publication: b.Publication, Annees: b.Annees, ParJour: b.ParJour, Plafond: b.Plafond, Dividende: b.Dividende, Frais: domaine.Pourcentage(b.Frais)}}
	if b == (domaine.Bourse{}) {
		return vue
	}
	pf := &vue.Portefeuille
	for _, x := range v.monde.Cotations {
		a := v.monde.Maisons[slices.IndexFunc(v.monde.Maisons, func(a domaine.Maison) bool { return a.Id == x.Maison })]
		if !x.Cotee() {
			if !a.Faillite {
				vue.Avenir = append(vue.Avenir, VueACoter{Nom: a.Nom, Teinte: v.teinte(a.Id), Jour: b.Prochaine(x)})
			}
			continue
		}
		p := x.Porteur(moi)
		pf.Actions += p.Actions
		pf.Valeur += x.ValeurDe(p.Actions)
		pf.Paye += p.Paye
		pf.Dividendes += p.Dividendes
		if n := b.Prochaine(x); !a.Faillite && (pf.Prochaine == nil || n < *pf.Prochaine) {
			pf.Prochaine = &n
		}
		nouvelles := v.raconter(a, x)
		vue.Nouvelles = append(vue.Nouvelles, nouvelles...)
		vue.Maisons = append(vue.Maisons, v.voirCotee(a, x, p, nouvelles, jours))
	}
	pf.Hausse = pf.Valeur - pf.Paye
	pf.Gain = ecart(pf.Paye, pf.Valeur+pf.Dividendes)
	slices.SortStableFunc(vue.Nouvelles, func(x, y VueNouvelle) int { return cmp.Compare(y.Jour, x.Jour) })
	vue.Nouvelles = vue.Nouvelles[:min(nouvellesMax, len(vue.Nouvelles))]
	return vue
}

func (v *MondeVivant) voirCotee(a domaine.Maison, x domaine.Cotation, p domaine.Porteur, nouvelles []VueNouvelle, jours int) VueCotee {
	b := v.catalogue.Bourse
	part := func(n int) VuePartDActions {
		return VuePartDActions{Actions: n, Part: pourcents(n, x.Actions), Valeur: x.ValeurDe(n)}
	}
	vue := VueCotee{Id: a.Id, Nom: a.Nom, Teinte: v.teinte(a.Id), Faillite: a.Faillite, Cours: x.ParAction(x.Valeur), Valeur: x.Valeur, Actions: x.Actions,
		Mois: depuis(x, v.monde.Jour-30), Trimestre: depuis(x, v.monde.Jour-90), Fondateur: part(x.Fondateur), Joueur: part(p.Actions), Public: part(x.Public()),
		Prochaine: b.Prochaine(x), Courbe: []VueCours{}, Reperes: []VueNouvelle{}, Resultats: []VueResultat{}}
	if p.Actions > 0 {
		gain := x.ValeurDe(p.Actions) + p.Dividendes - p.Paye
		vue.Gain = &gain
	}
	for _, r := range x.Publications {
		vue.Resultats = append(vue.Resultats, VueResultat{Jour: r.Jour, Jours: r.Jours, Resultat: r.Resultat, Dividende: x.ParAction(r.Dividende)})
		if r.Jour > v.monde.Jour-unAn {
			vue.Dividende += x.ParAction(r.Dividende)
		}
	}
	// Une maison ruinée avant le début garde son dernier cours : il en faut au moins un pour dire où elle en est.
	premier := 0
	for premier < len(x.Cours)-1 && jours > 0 && x.Cours[premier].Jour < v.monde.Jour-jours {
		premier++
	}
	connue := 0
	for _, c := range x.Cours[premier:] {
		for connue < len(x.Publications)-1 && x.Publications[connue+1].Jour <= c.Jour {
			connue++
		}
		point := VueCours{Jour: c.Jour, Cours: x.ParAction(c.Valeur), Possede: x.ParAction(x.Publications[connue].Possede())}
		if depart := x.Cours[premier].Valeur; depart > 0 {
			point.Indice = 100 * float64(c.Valeur) / float64(depart)
		}
		vue.Courbe = append(vue.Courbe, point)
	}
	if e := ecart(x.Cours[premier].Valeur, x.Valeur); e != nil {
		vue.Periode = *e
	}
	for _, n := range nouvelles {
		if n.Jour >= vue.Courbe[0].Jour {
			vue.Reperes = append(vue.Reperes, n)
		}
	}
	vue.Morceaux = decouper(b, x)
	vue.Achat, vue.Vente = v.voirSens(x, false), v.voirSens(x, true)
	return vue
}

// depuis donne l'évolution du cours depuis un jour, nul si la maison n'était pas encore cotée. Les vieux cours sont un par semaine.
func depuis(x domaine.Cotation, jour int) *float64 {
	for i := len(x.Cours) - 1; i >= 0; i-- {
		if x.Cours[i].Jour <= jour {
			return ecart(x.Cours[i].Valeur, x.Valeur)
		}
	}
	return nil
}

// decouper arrondit les morceaux d'une valeur sans perdre de centime : chacun est l'écart entre deux totaux arrondis.
func decouper(b domaine.Bourse, x domaine.Cotation) VueMorceaux {
	p := x.Publications[len(x.Publications)-1]
	cumul, lu := domaine.Centimes(0), domaine.Centimes(0)
	morceau := func(montant domaine.Centimes) domaine.Centimes {
		cumul += montant
		avant := lu
		lu = x.ParAction(cumul)
		return lu - avant
	}
	return VueMorceaux{Resultat: morceau(b.PartDuResultat(p)), Caisse: morceau(p.Caisse), Batiments: morceau(p.Batiments), Dette: morceau(-p.Dette), Valeur: x.ParAction(b.Estimer(x))}
}

func (v *MondeVivant) voirSens(x domaine.Cotation, vente bool) VueSens {
	b := v.catalogue.Bourse
	vue := VueSens{Prix: []VuePrix{{Prix: x.ParAction(x.Valeur)}}}
	vue.AuPlus, vue.Limite = v.monde.AuPlus(v.catalogue, x.Maison, vente)
	if x.Valeur == 0 {
		return vue
	}
	for i := 1; i <= pasDePrix; i++ {
		n := b.ParJourAuPlus(x) * i / pasDePrix
		if n == 0 {
			continue
		}
		ordre := n
		if vente {
			ordre = -n
		}
		vue.Prix = append(vue.Prix, VuePrix{Actions: n, Prix: prixMoyen(b.Chiffrer(x, ordre))})
	}
	return vue
}

// raconter dit ce qui a fait bouger le cours d'une maison, du plus ancien au plus récent : ses résultats, les gros ordres et sa faillite.
func (v *MondeVivant) raconter(a domaine.Maison, x domaine.Cotation) []VueNouvelle {
	teinte := v.teinte(a.Id)
	var l []VueNouvelle
	for i, p := range x.Publications {
		n := VueNouvelle{Jour: p.Jour, Nom: a.Nom, Teinte: teinte, Sorte: MouvementResultat, Montant: p.Resultat, Jours: p.Jours}
		if i == 0 {
			n.Sorte = MouvementEntree
		} else {
			n.Effet = ecart(p.Avant, p.Apres)
		}
		l = append(l, n)
	}
	for _, o := range x.Mouvements {
		taille, sorte := o.Actions, MouvementAchat
		if taille < 0 {
			taille, sorte = -taille, MouvementVente
		}
		if taille*100 >= grosOrdre*x.Actions {
			l = append(l, VueNouvelle{Jour: o.Jour, Nom: a.Nom, Teinte: teinte, Sorte: sorte, Actions: taille, Montant: o.Montant, Effet: ecart(o.Avant, o.Apres)})
		}
	}
	slices.SortStableFunc(l, func(x, y VueNouvelle) int { return cmp.Compare(x.Jour, y.Jour) })
	if x.Valeur == 0 {
		tout := -100.0
		l = append(l, VueNouvelle{Jour: x.Cours[len(x.Cours)-1].Jour, Nom: a.Nom, Teinte: teinte, Sorte: MouvementFaillite, Effet: &tout})
	}
	return l
}
