package application

import (
	"cmp"
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// VueCommande est une offre d'une ville, ou une commande que le joueur a acceptée.
type VueCommande struct {
	Numero   int              `json:"numero"`
	Ville    string           `json:"ville"`    // vide si l'on ne peut pas y entrer
	NomVille string           `json:"nomVille"` // celui de la ville
	Produit  string           `json:"produit"`  // son nom
	Quantite int              `json:"quantite"`
	Montant  domaine.Centimes `json:"montant"`  // ce qu'elle rapporte, livrée à temps
	Prime    domaine.Centimes `json:"prime"`    // ce que ce montant ajoute au prix habituel
	Penalite domaine.Centimes `json:"penalite"` // ce que coûte une date manquée
	Echeance int              `json:"echeance"` // il faut avoir tout livré avant ce jour
	Acceptee bool             `json:"acceptee"`
	Expire   int              `json:"expire"` // les jours qui restent pour accepter, aujourd'hui compris ; 0 une fois acceptée
	Livre    int              `json:"livre"`
	// Ses ateliers de la ville qui font ce produit : ce qu'ils ont fait la veille, et ce qu'ils feraient à plein.
	Ateliers int `json:"ateliers"`
	ParJour  int `json:"parJour"`
	Pleins   int `json:"pleins"`
	// Jours est ce qui reste pour livrer, Voulu ce qu'il faudrait livrer chaque jour, et Suffit dit si le rythme de la veille y arrive.
	Jours  int  `json:"jours"`
	Voulu  int  `json:"voulu"`
	Suffit bool `json:"suffit"`
	// Part est ce qu'elle demandera demain aux ateliers, et Vite dit que le joueur lui fait tout prendre.
	Part int  `json:"part"`
	Vite bool `json:"vite"`
	// Ou mène à l'atelier, sinon au terrain où l'ouvrir, sinon au centre de la ville.
	Ou string `json:"ou"`
	// APoser est l'id du produit, quand il reste à choisir la place de son atelier. Vide s'il existe, ou si la map a des terrains.
	APoser string `json:"aPoser"`
}

// Accepter engage le joueur à livrer une offre.
func (v *MondeVivant) Accepter(numero int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Accepter(v.catalogue, m, numero) })
}

// Presser fait livrer une commande au plus vite, ou la rend à son rythme.
func (v *MondeVivant) Presser(numero int, vite bool) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Presser(m, numero, vite) })
}

// voirCommandes donne celles du joueur, la plus pressée d'abord, puis les offres, celle qui part le plus tôt d'abord. Elles sont les mêmes vues de
// partout. Ce que les concurrents ont pris reste leur affaire.
func (v *MondeVivant) voirCommandes() []VueCommande {
	vues := []VueCommande{}
	for _, x := range v.monde.Commandes {
		if vue, sienne := v.voirCommande(x); sienne {
			vues = append(vues, vue)
		}
	}
	slices.SortStableFunc(vues, func(a, b VueCommande) int {
		return cmp.Or(cmp.Compare(a.Expire, b.Expire), cmp.Compare(a.Echeance, b.Echeance))
	})
	return vues
}

// voirCommande donne une commande du joueur ou une offre. sienne est faux pour celle d'un concurrent, ou si elle est déjà payée.
func (v *MondeVivant) voirCommande(x domaine.Commande) (vue VueCommande, sienne bool) {
	joueur := v.joueur().Id
	if (!x.Libre() && x.Maison != joueur) || x.Reglee > 0 {
		return vue, false
	}
	p := v.monde.Prevoir(v.catalogue, x, joueur)
	vue = VueCommande{Numero: x.Parue, NomVille: v.monde.Carte.Noeud(x.Ville).Nom, Produit: v.nommer(x.Produit), Quantite: x.Quantite, Montant: x.Montant,
		Prime: x.Montant - domaine.Centimes(x.Quantite)*x.Prix, Penalite: x.Penalite, Echeance: x.Echeance, Acceptee: !x.Libre(), Livre: x.Livre,
		ParJour: p.ParJour, Pleins: p.Pleins, Jours: p.Jours, Voulu: p.Voulu, Suffit: p.Suffit, Part: p.Part, Vite: x.Vite}
	if v.monde.Carte.DeuxNiveaux() {
		vue.Ville = x.Ville
	}
	if x.Libre() {
		vue.Expire = x.Expire - v.monde.Jour
	}
	vue.Ou = x.Ville
	ateliers := v.monde.Livreurs(x, joueur)
	if vue.Ateliers = len(ateliers); vue.Ateliers > 0 {
		vue.Ou = plusLent(v.catalogue, ateliers).Id
	} else if v.monde.PlacesLibres(v.catalogue) {
		vue.APoser = x.Produit
	} else if n, existe := v.monde.Accueil(v.catalogue, x); existe {
		vue.Ou = n.Id
	}
	return vue, true
}

// plusLent donne celui qui travaille le moins pour sa taille.
func plusLent(c domaine.Catalogue, batiments []*domaine.Batiment) *domaine.Batiment {
	return slices.MinFunc(batiments, func(x, y *domaine.Batiment) int { return cmp.Compare(x.Fait*y.Capacite(c), y.Fait*x.Capacite(c)) })
}

// enRetard donne les commandes du joueur que le rythme de la veille ne finira pas à temps, sur ce plateau ou partout.
func (v *MondeVivant) enRetard(pl plateau) []VueAlerte {
	var retards []VueAlerte
	for _, c := range v.voirCommandes() {
		if !c.Acceptee || c.Suffit || (pl.ville != "" && c.Ville != pl.ville) {
			continue
		}
		a := VueAlerte{Souci: Retard, Produit: c.Produit, Ville: c.Ville, Batiment: c.Ou, Nom: c.NomVille, Fait: c.ParJour, Voulu: c.Voulu, Fournisseurs: c.Ateliers, Touches: []string{}}
		if c.Ville != "" {
			a.NomVille = c.NomVille
		}
		if b := batiment(v.joueur(), c.Ou); b != nil {
			a.Nom = b.Nom
		}
		retards = append(retards, a)
	}
	return retards
}

// livres donne ce que les commandes du joueur ont pris la veille aux ateliers d'un quartier, par produit.
func (v *MondeVivant) livres(quartier string) map[string]int {
	tous, joueur, niveaux := map[string]int{}, v.joueur().Id, v.monde.Carte.DeuxNiveaux()
	for _, x := range v.monde.Commandes {
		if x.Maison == joueur && (!niveaux || x.Ville == quartier) {
			tous[x.Produit] += x.Hier
		}
	}
	return tous
}
