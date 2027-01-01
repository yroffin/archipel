// Package domaine contient le monde et ses règles. Il ne lit rien, n'écrit rien, et ne connaît ni l'heure ni le hasard
// extérieur.
package domaine

import (
	"fmt"
	"slices"
)

const (
	reputationDepart = 0.3
	// decouvertPermis est la dette à partir de laquelle une maison fait faillite.
	decouvertPermis = 2_000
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
	// Investi est ce qu'elle a payé en terrains et en travaux depuis la veille au soir.
	Investi Centimes
	// Historique est vide chez un concurrent. Le plus récent est à la fin.
	Historique []JourDeCompte
	// Flux est ce qui a circulé la veille entre ses bâtiments.
	Flux []Flux
}

// Flux est une livraison d'un bâtiment à un autre.
type Flux struct {
	De, A    string
	Produit  string
	Quantite int
}

// Evenement est une ligne du journal.
type Evenement struct {
	Jour  int    `json:"jour"`
	Texte string `json:"texte"`
}

// Monde est toute la partie.
type Monde struct {
	Carte   Carte  // partagée entre les copies : elle ne change pas
	Graine  uint64 // celle du départ, qui reconnaît la partie
	Jour    int
	Hasard  uint64 // l'état du tirage suivant
	Maisons []Maison
	Villes  []Ville
	Journal []Evenement // le plus récent à la fin
}

// NouveauMonde commence une partie sur une map vérifiée, dont chaque nœud a sa place.
func NouveauMonde(c Catalogue, k Carte, graine uint64) Monde {
	m := Monde{Jour: 1, Graine: graine, Hasard: graine, Carte: k}
	for _, a := range k.Maisons {
		m.Maisons = append(m.Maisons, Maison{Id: a.Id, Nom: a.Nom, Joueur: a.Joueur, Tresorerie: a.Tresorerie, Reputation: reputationDepart})
	}
	m.noter("%s : la partie commence.", k.Nom)
	m.apparaitre(c)
	return m
}

// Presents donne les nœuds qui sont déjà dans la partie.
func (m Monde) Presents() map[string]bool {
	la := make(map[string]bool, len(m.Carte.Noeuds))
	for _, v := range m.Villes {
		la[v.Id] = true
	}
	for _, a := range m.Maisons {
		for _, b := range a.Batiments {
			la[b.Id] = true
		}
	}
	return la
}

// Terrains donne les nœuds que le joueur peut acheter aujourd'hui.
func (m Monde) Terrains() []Noeud {
	var terrains []Noeud
	la := m.Presents()
	for _, n := range m.Carte.Noeuds {
		if n.AVendre > 0 && n.Apparait <= m.Jour && !la[n.Id] {
			terrains = append(terrains, n)
		}
	}
	return terrains
}

// apparaitre fait entrer dans la partie les nœuds dont le jour est venu.
func (m *Monde) apparaitre(c Catalogue) {
	la, neuf := m.Presents(), false
	for _, n := range m.Carte.Noeuds {
		if n.Apparait > m.Jour || la[n.Id] {
			continue
		}
		if n.AVendre > 0 {
			if n.Apparait == m.Jour && m.Jour > 1 {
				m.noter("Terrain à vendre : %s, pour %v.", m.situer(n.Id), n.AVendre)
			}
			continue
		}
		if !m.poser(c, n, n.Maison) {
			continue
		}
		neuf = true
		if m.Jour > 1 {
			if n.Genre == CentreVille {
				m.noter("Une ville sort de terre : %s, %d habitants.", n.Nom, n.Habitants)
			} else {
				m.noter("%s ouvre : %s.", m.maison(n.Maison).Nom, m.situer(n.Id))
			}
		}
	}
	if neuf {
		m.ouvrirRoutes()
	}
}

// poser ajoute un nœud, sans ouvrir ses routes. Une maison en faillite ne construit plus.
func (m *Monde) poser(c Catalogue, n Noeud, maison string) bool {
	if n.Genre == CentreVille {
		m.Villes = append(m.Villes, Ville{Id: n.Id, Nom: n.Nom, Habitants: n.Habitants})
	} else {
		a := m.maison(maison)
		if a.Faillite {
			return false
		}
		a.Batiments = append(a.Batiments, nouveauBatiment(c, n, m.Jour == 1))
	}
	return true
}

// ouvrirRoutes complète les routes des villes avec les liens dont les deux bouts sont maintenant là.
func (m *Monde) ouvrirRoutes() {
	la := m.Presents()
	for i := range m.Villes {
		v := &m.Villes[i]
		for _, l := range m.Carte.Liens {
			if l.A == v.Id && la[l.De] && !slices.ContainsFunc(v.Routes, func(r Route) bool { return r.Boutique == l.De }) {
				for _, produit := range m.Carte.Noeud(l.De).EnRayon() {
					v.Routes = append(v.Routes, Route{Boutique: l.De, Produit: produit, Distance: l.Distance})
				}
			}
		}
	}
}

func (m *Monde) maison(id string) *Maison {
	for i := range m.Maisons {
		if m.Maisons[i].Id == id {
			return &m.Maisons[i]
		}
	}
	return nil
}

// titre est le nom à montrer.
func (n Noeud) titre() string {
	if n.Nom != "" {
		return n.Nom
	}
	return titres[n.Genre]
}

// situer donne le nom d'un nœud pour le journal, avec sa ville quand la map en a plusieurs plateaux.
func (m *Monde) situer(id string) string {
	n := m.Carte.Noeud(id)
	if n.Ville == "" {
		return n.titre()
	}
	return n.titre() + ", " + m.Carte.Noeud(n.Ville).Nom
}

// Titre est le nom à montrer.
func (n Noeud) Titre() string { return n.titre() }

var titres = map[Genre]string{Ferme: "Ferme", Atelier: "Atelier", Boutique: "Boutique"}

// nouveauBatiment ouvre vide, sauf au début de la partie où il a une journée d'avance.
func nouveauBatiment(c Catalogue, n Noeud, avance bool) Batiment {
	b := Batiment{Id: n.Id, Nom: n.titre(), Genre: n.Genre, Niveau: max(1, n.Niveau), Etat: Marche}
	if n.Genre == Boutique {
		produits := n.EnRayon()
		for _, produit := range produits {
			p, _ := c.Produit(produit)
			r := Rayon{Stock: Stock{Produit: p.Id}, Prix: p.PrixReference}
			if avance {
				r.ajouter(p.parTaille(b.Capacite(c)*5/6/len(produits)), 0.5)
			}
			b.Rayons = append(b.Rayons, r)
		}
		return b
	}
	p, _ := c.Produit(n.Produit)
	b.Produit, b.Sortie = p.Id, Stock{Produit: p.Id}
	for _, i := range p.Recette {
		s := Stock{Produit: i.Produit}
		if avance {
			s.ajouter(i.Quantite*b.Capacite(c), 0.5)
		}
		b.Entrees = append(b.Entrees, s)
	}
	return b
}

// Reprendre met sur une map une partie enregistrée avant que les maps existent. Les deux ont les mêmes bâtiments de départ.
func Reprendre(c Catalogue, ancien Monde, k Carte) Monde {
	m := NouveauMonde(c, k, ancien.Hasard)
	m.Jour, m.Journal = ancien.Jour, ancien.Journal
	for _, a := range ancien.Maisons {
		if b := m.maison(a.Id); b != nil {
			*b = a
		}
	}
	m = m.Copie()
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			b := &m.Maisons[i].Batiments[j]
			b.Nom = k.Noeud(b.Id).titre()
		}
	}
	return m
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
	m.Villes = copierVilles(m.Villes)
	m.Maisons = slices.Clone(m.Maisons)
	for i := range m.Maisons {
		m.Maisons[i].Historique = slices.Clone(m.Maisons[i].Historique)
		m.Maisons[i].Batiments = slices.Clone(m.Maisons[i].Batiments)
		for j := range m.Maisons[i].Batiments {
			m.Maisons[i].Batiments[j].Entrees = slices.Clone(m.Maisons[i].Batiments[j].Entrees)
			m.Maisons[i].Batiments[j].Rayons = slices.Clone(m.Maisons[i].Batiments[j].Rayons)
		}
	}
	return m
}

func copierVilles(villes []Ville) []Ville {
	villes = slices.Clone(villes)
	for i := range villes {
		villes[i].Routes = slices.Clone(villes[i].Routes)
	}
	return villes
}
