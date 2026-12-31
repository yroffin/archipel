package application

import (
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// Etat est tout ce que reçoit la page, prêt à afficher.
type Etat struct {
	Jour     int                 `json:"jour"`
	Vitesse  int                 `json:"vitesse"`
	Vitesses []int               `json:"vitesses"`
	Finie    bool                `json:"finie"`
	Maisons  []VueMaison         `json:"maisons"`
	Journal  []domaine.Evenement `json:"journal"` // le plus récent d'abord
}

// VueMaison montre une maison. Les comptes d'un concurrent restent secrets.
type VueMaison struct {
	Id        string        `json:"id"`
	Nom       string        `json:"nom"`
	Joueur    bool          `json:"joueur"`
	Faillite  bool          `json:"faillite"`
	Comptes   *VueComptes   `json:"comptes"`
	Batiments []VueBatiment `json:"batiments"`
}

// VueComptes sont ceux de la veille, sauf la caisse et la réputation.
type VueComptes struct {
	Tresorerie domaine.Centimes `json:"tresorerie"`
	Ventes     domaine.Centimes `json:"ventes"`
	Depenses   domaine.Centimes `json:"depenses"`
	Reputation float64          `json:"reputation"`
}

// VueBatiment montre un bâtiment.
type VueBatiment struct {
	Id      string        `json:"id"`
	Genre   domaine.Genre `json:"genre"`
	Produit string        `json:"produit"`
	Niveau  int           `json:"niveau"`
	// Ce qui suit est nul chez un concurrent.
	Details *VueDetails `json:"details"`
	// Etal est nul ailleurs que dans une boutique.
	Etal *VueEtal `json:"etal"`
}

// VueDetails est ce que seul le propriétaire connaît.
type VueDetails struct {
	Etat         domaine.Etat      `json:"etat"`
	Fait         int               `json:"fait"`
	Capacite     int               `json:"capacite"`
	Frais        domaine.Centimes  `json:"frais"`
	Stocks       []VueStock        `json:"stocks"`
	PrixAgrandir *domaine.Centimes `json:"prixAgrandir"` // nul au niveau maximal
	PeutPayer    bool              `json:"peutPayer"`
}

// VueStock est une ligne de stock.
type VueStock struct {
	Produit  string  `json:"produit"`
	Quantite int     `json:"quantite"`
	Place    int     `json:"place"`
	Qualite  float64 `json:"qualite"`
}

// VueEtal est ce que voit n'importe quel client.
type VueEtal struct {
	Prix          domaine.Centimes `json:"prix"`
	PrixReference domaine.Centimes `json:"prixReference"`
	PrixMaximal   domaine.Centimes `json:"prixMaximal"`
	Cout          domaine.Centimes `json:"cout"`
	Demande       int              `json:"demande"`
	Part          float64          `json:"part"`
}

func (v *MondeVivant) voir() Etat {
	journal := slices.Clone(v.monde.Journal)
	slices.Reverse(journal)
	e := Etat{Jour: v.monde.Jour, Vitesse: v.vitesse, Vitesses: Vitesses, Finie: v.monde.Finie(), Journal: journal}
	for _, m := range v.monde.Maisons {
		e.Maisons = append(e.Maisons, v.voirMaison(m))
	}
	return e
}

func (v *MondeVivant) voirMaison(m domaine.Maison) VueMaison {
	vue := VueMaison{Id: m.Id, Nom: m.Nom, Joueur: m.Joueur, Faillite: m.Faillite}
	if m.Joueur {
		vue.Comptes = &VueComptes{Tresorerie: m.Tresorerie, Ventes: m.Ventes, Depenses: m.Depenses, Reputation: m.Reputation}
	}
	for _, b := range m.Batiments {
		p, _ := v.catalogue.Produit(b.Produit)
		vb := VueBatiment{Id: b.Id, Genre: b.Genre, Produit: p.Nom, Niveau: b.Niveau}
		if m.Joueur {
			vb.Details = v.voirDetails(m, b)
		}
		if b.Genre == domaine.Boutique {
			vb.Etal = &VueEtal{Prix: b.Prix, PrixReference: p.PrixReference, PrixMaximal: domaine.PrixMaximal * p.PrixReference,
				Cout: v.catalogue.Cout(b.Produit), Demande: b.Demande, Part: b.Part}
		}
		vue.Batiments = append(vue.Batiments, vb)
	}
	return vue
}

func (v *MondeVivant) voirDetails(m domaine.Maison, b domaine.Batiment) *VueDetails {
	d := &VueDetails{Etat: b.Etat, Fait: b.Fait, Capacite: b.Capacite(), Frais: b.Frais(), Stocks: []VueStock{}}
	if prix, possible := b.PrixAgrandir(); possible {
		d.PrixAgrandir, d.PeutPayer = &prix, m.Tresorerie >= prix
	}
	stock := func(s domaine.Stock, place int) {
		p, _ := v.catalogue.Produit(s.Produit)
		d.Stocks = append(d.Stocks, VueStock{Produit: p.Nom, Quantite: s.Quantite, Place: place, Qualite: s.Qualite})
	}
	for _, s := range b.Entrees {
		stock(s, b.PlaceEntree(v.catalogue, s.Produit))
	}
	if b.Sortie.Produit != "" {
		stock(b.Sortie, b.PlaceSortie())
	}
	return d
}
