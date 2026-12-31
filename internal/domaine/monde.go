// Package domaine contient le monde et ses règles. Il ne lit rien, n'écrit rien, et ne connaît ni l'heure ni le hasard
// extérieur.
package domaine

import (
	"fmt"
	"slices"
)

const (
	tresorerieDepart = 20_000
	reputationDepart = 0.3
	// decouvertPermis est la dette à partir de laquelle une maison fait faillite.
	decouvertPermis = 10_000
	// pagesDuJournal est le nombre d'événements gardés.
	pagesDuJournal = 60
)

// Maison est une entreprise, celle du joueur ou celle d'un concurrent.
type Maison struct {
	Id         string
	Nom        string
	Joueur     bool
	Tresorerie Centimes
	Reputation float64 // de 0 à 1
	Batiments  []Batiment
	Faillite   bool
	// Les comptes de la veille.
	Ventes   Centimes
	Depenses Centimes
}

// Evenement est une ligne du journal.
type Evenement struct {
	Jour  int    `json:"jour"`
	Texte string `json:"texte"`
}

// Monde est toute la partie.
type Monde struct {
	Jour    int
	Hasard  uint64
	Maisons []Maison
	Journal []Evenement // le plus récent à la fin
}

// NouveauMonde commence une partie : Port-Sauge, une chaîne du pain pour le joueur et une autre pour son rival.
func NouveauMonde(c Catalogue, graine uint64) Monde {
	m := Monde{Jour: 1, Hasard: graine, Maisons: []Maison{
		nouvelleMaison(c, "joueur", "Votre maison", true),
		nouvelleMaison(c, "brumeval", "Régie Brumeval", false),
	}}
	m.noter("Votre maison ouvre à Port-Sauge, face à la Régie Brumeval.")
	return m
}

func nouvelleMaison(c Catalogue, id, nom string, joueur bool) Maison {
	pain, _ := c.Produit("pain")
	atelier := Batiment{Id: id + "-atelier", Genre: Atelier, Produit: "pain", Niveau: 1, Etat: Marche, Sortie: Stock{Produit: "pain"}}
	for _, i := range pain.Recette {
		atelier.Entrees = append(atelier.Entrees, Stock{Produit: i.Produit, Quantite: i.Quantite * atelier.Capacite(), Qualite: 0.5})
	}
	return Maison{Id: id, Nom: nom, Joueur: joueur, Tresorerie: Ecus(tresorerieDepart), Reputation: reputationDepart, Batiments: []Batiment{
		{Id: id + "-ferme", Genre: Ferme, Produit: "ble", Niveau: 1, Etat: Marche, Sortie: Stock{Produit: "ble"}},
		atelier,
		{Id: id + "-boutique", Genre: Boutique, Produit: "pain", Niveau: 1, Etat: Marche, Prix: pain.PrixReference,
			Entrees: []Stock{{Produit: "pain", Quantite: 500, Qualite: 0.5}}},
	}}
}

func (m *Monde) noter(format string, valeurs ...any) {
	m.Journal = append(m.Journal, Evenement{Jour: m.Jour, Texte: fmt.Sprintf(format, valeurs...)})
	if trop := len(m.Journal) - pagesDuJournal; trop > 0 {
		m.Journal = m.Journal[trop:]
	}
}

// Finie dit si le joueur a fait faillite.
func (m Monde) Finie() bool {
	return slices.ContainsFunc(m.Maisons, func(a Maison) bool { return a.Joueur && a.Faillite })
}

// Copie donne un monde que l'on peut changer sans toucher à celui-ci.
func (m Monde) Copie() Monde {
	m.Journal = slices.Clone(m.Journal)
	m.Maisons = slices.Clone(m.Maisons)
	for i := range m.Maisons {
		m.Maisons[i].Batiments = slices.Clone(m.Maisons[i].Batiments)
		for j := range m.Maisons[i].Batiments {
			m.Maisons[i].Batiments[j].Entrees = slices.Clone(m.Maisons[i].Batiments[j].Entrees)
		}
	}
	return m
}
