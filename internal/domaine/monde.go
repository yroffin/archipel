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
	// Absorbee dit que le joueur l'a réunie à la sienne (décision 0032). Elle n'a plus rien.
	Absorbee bool
	// Les comptes de la veille.
	Ventes   Centimes
	Depenses Centimes
	// Investi est ce qu'elle a payé en terrains et en travaux depuis la veille au soir.
	Investi Centimes
	// Emprunts est ce qu'elle rembourse à la banque (décision 0022). Depuis la veille au soir, Interets est ce qu'elle lui a payé, et Emprunte ce
	// qu'elle en a reçu, moins ce qu'elle a rendu.
	Emprunts []Emprunt
	Interets Centimes
	Emprunte Centimes
	// Place est ce qu'elle a mis en actions depuis la veille au soir, frais compris, moins ce que les siennes lui ont rendu, dividendes compris.
	Place Centimes
	// Leve est ce que le public lui a payé d'actions neuves depuis la veille au soir, moins ce qu'elle lui a rendu en rachats et en dividendes.
	Leve Centimes
	// Historique n'a chez un concurrent que les JoursDuCredit derniers jours, sans le détail. Le plus récent est à la fin.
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
	// Ce qui a changé au graphe de la map (décision 0013).
	Liens    []Lien   // ceux qui se sont ouverts en plus, entre les bâtiments d'une même maison
	Coupes   []Lien   // ceux que le joueur a coupés, de la map ou de Liens
	Revendus []string // ses bâtiments du début qu'il a vendus : leur terrain est à vendre
	// Priorites donne, pour un bâtiment du joueur, l'atelier qu'il livre avant les autres (décision 0016). Un au plus par bâtiment.
	Priorites []Lien
	// Gisements est ce qui est sorti du sol (décision 0014). Il manque celui dont rien n'est sorti, et celui qui est sans fin.
	Gisements []Gisement
	// Poses sont les bâtiments dont une maison a choisi la place, et Posees combien il y en a eu : un id ne sert qu'une fois (décision 0035).
	Poses  []Pose
	Posees int
	// Sort est un hasard à part de celui de la météo, et Aleas les événements annoncés ou en cours (décision 0018).
	Sort  uint64
	Aleas []Alea
	// Achats est ce que les ateliers du joueur achètent ailleurs (décision 0019).
	Achats []Achat
	// Trajets sont les routes des maisons entre leurs villes (décision 0023).
	Trajets []Trajet
	// Negoces est ce que les maisons s'achètent entre elles, en gros (décision 0024).
	Negoces []Negoce
	// Exclues sont les villes où le joueur ne vend rien en gros aux boutiques des autres maisons (décision 0036).
	Exclues []string
	// Commandes réunit les offres des villes et celles qui ont été prises, et SortCommandes est leur hasard à elles (décision 0020).
	Commandes     []Commande
	SortCommandes uint64
	// Honorees compte les commandes que le joueur a livrées à temps, et Issue dit comment l'objectif de la map a fini (décision 0027).
	Honorees int
	Issue    Issue
	// Cotations sont les maisons vues de la bourse, et SortBourse le hasard de leurs cours (décision 0028). Celle du joueur n'y est que s'il y est entré.
	Cotations  []Cotation
	SortBourse uint64
}

// NouveauMonde commence une partie sur une map vérifiée, dont chaque nœud a sa place.
func NouveauMonde(c Catalogue, k Carte, graine uint64) Monde {
	m := Monde{Jour: 1, Graine: graine, Hasard: graine, Sort: sortDepart(graine), SortCommandes: sortDesCommandes(graine), SortBourse: sortDeLaBourse(graine), Carte: k}
	for _, a := range k.Maisons {
		m.Maisons = append(m.Maisons, Maison{Id: a.Id, Nom: a.Nom, Joueur: a.Joueur, Tresorerie: a.Tresorerie, Reputation: reputationDepart})
	}
	m.noter("%s : la partie commence.", k.Nom)
	m.apparaitre(c)
	m.FaireConnaitre()
	m.ouvrirLesComptes(0)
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

// Terrains donne les nœuds que n'importe quelle maison peut acheter aujourd'hui, chacun avec son prix. Là où l'on
// choisit sa place, il ne reste que des gisements.
func (m Monde) Terrains(c Catalogue) []Noeud {
	var terrains []Noeud
	la, choisies := m.Presents(), m.PlacesLibres(c)
	for _, n := range m.Carte.Noeuds {
		enVente := (n.AVendre > 0 && n.Apparait <= m.Jour) || slices.Contains(m.Revendus, n.Id)
		if choisies && n.Genre != Extraction {
			continue
		}
		if enVente && !la[n.Id] {
			n.AVendre = prixDuTerrain(c, n)
			terrains = append(terrains, n)
		}
	}
	return terrains
}

// prixDuTerrain est celui de la map, ou celui du genre pour un bâtiment du début.
func prixDuTerrain(c Catalogue, n Noeud) Centimes {
	if n.AVendre > 0 {
		return n.AVendre
	}
	return c.Fiche(n.Genre).Terrain
}

// apparaitre fait entrer dans la partie les nœuds dont le jour est venu.
func (m *Monde) apparaitre(c Catalogue) {
	la, neuf := m.Presents(), false
	for _, n := range m.Carte.Noeuds {
		if n.Apparait > m.Jour || la[n.Id] || slices.Contains(m.Revendus, n.Id) {
			continue
		}
		if n.AVendre > 0 {
			if n.Apparait == m.Jour && m.Jour > 1 && !(n.libere() && m.PlacesLibres(c)) {
				m.noter("Terrain à vendre : %s, pour %v.", m.localiser(n, n.Titre(c)), n.AVendre)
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

// poser ajoute un nœud, sans ouvrir ses routes. Une maison qui n'est plus dans la partie ne construit plus.
func (m *Monde) poser(c Catalogue, n Noeud, maison string) bool {
	if n.Genre == CentreVille {
		m.Villes = append(m.Villes, Ville{Id: n.Id, Nom: n.Nom, Habitants: n.Habitants})
	} else {
		a := m.maison(maison)
		if a.HorsJeu() {
			return false
		}
		a.Batiments = append(a.Batiments, NouveauBatiment(c, n, m.Jour == 1))
	}
	return true
}

// ouvrirRoutes complète les routes des villes avec les liens dont les deux bouts sont maintenant là.
func (m *Monde) ouvrirRoutes() {
	boutiques := map[string]*Batiment{}
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			if b := &m.Maisons[i].Batiments[j]; b.Genre == Boutique {
				boutiques[b.Id] = b
			}
		}
	}
	liens := m.versLesVilles()
	for i := range m.Villes {
		v := &m.Villes[i]
		for _, l := range liens {
			if l.A != v.Id { // d'abord : il y a des milliers de liens, et des dizaines de villes
				continue
			}
			b := boutiques[l.De]
			if b == nil {
				continue
			}
			for _, r := range b.Rayons {
				if !slices.ContainsFunc(v.Routes, func(x Route) bool { return x.Boutique == b.Id && x.Produit == r.Produit }) {
					v.Routes = append(v.Routes, Route{Boutique: b.Id, Produit: r.Produit, Distance: l.Distance})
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

// Titre est le nom à montrer. Celui d'une extraction suit ce qu'elle sort du sol.
func (n Noeud) Titre(c Catalogue) string {
	if n.Nom != "" {
		return n.Nom
	}
	if n.Genre == Extraction {
		p, _ := c.Produit(n.Produit)
		return p.Site
	}
	return titres[n.Genre]
}

// situer donne le nom d'un bâtiment ouvert pour le journal. Il vient de lui, car le joueur a pu choisir ce qu'il a construit.
func (m *Monde) situer(id string) string {
	return m.localiser(m.Noeud(id), m.batiment(id).Nom)
}

// localiser ajoute la ville d'un nœud à son nom, quand la map a plusieurs plateaux.
func (m *Monde) localiser(n Noeud, nom string) string {
	if n.Ville == "" {
		return nom
	}
	return nom + ", " + m.Carte.Noeud(n.Ville).Nom
}

func (m *Monde) batiment(id string) *Batiment {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			if b := &m.Maisons[i].Batiments[j]; b.Id == id {
				return b
			}
		}
	}
	return nil
}

var titres = map[Genre]string{Ferme: "Ferme", Atelier: "Atelier", Boutique: "Boutique", Libre: "Terrain libre"}

// NouveauBatiment ouvre vide. Avec de l'avance, il a déjà une journée de stock.
func NouveauBatiment(c Catalogue, n Noeud, avance bool) Batiment {
	b := Batiment{Id: n.Id, Nom: n.Titre(c), Genre: n.Genre, Niveau: max(1, n.Niveau), Etat: Marche}
	if n.Genre == Boutique {
		produits := n.EnRayon()
		for _, produit := range produits {
			p, _ := c.Produit(produit)
			r := nouveauRayon(p)
			if avance {
				n := p.parTaille(b.Capacite(c) * 5 / 6 / len(produits))
				r.ajouter(n, 0.5, Centimes(n)*c.Cout(p.Id))
			}
			b.Rayons = append(b.Rayons, r)
		}
		return b
	}
	p, _ := c.Produit(n.Produit)
	b.equiper(p)
	if avance {
		for i := range b.Entrees {
			n := p.Recette[i].Quantite * b.Capacite(c)
			b.Entrees[i].ajouter(n, 0.5, Centimes(n)*c.Cout(p.Recette[i].Produit))
		}
	}
	return b
}

func nouveauRayon(p Produit) Rayon {
	return Rayon{Stock: Stock{Produit: p.Id}, Prix: p.PrixReference}
}

// equiper prépare une ferme, une extraction ou un atelier pour un produit, avec des réserves vides.
func (b *Batiment) equiper(p Produit) {
	b.Produit, b.Sortie, b.Entrees = p.Id, Stock{Produit: p.Id}, nil
	for _, i := range p.Recette {
		b.Entrees = append(b.Entrees, Stock{Produit: i.Produit})
	}
}

// Estimer donne une valeur aux stocks d'une partie d'avant les achats, et à ce qui a été livré à une commande avant la décision 0021 : celle
// du catalogue. Ce qui était en route avant la décision 0023 prend la qualité d'un achat.
func (m Monde) Estimer(c Catalogue) Monde {
	m = m.Copie()
	estimer := func(s *Stock) {
		if s.Quantite > 0 && s.Valeur == 0 {
			s.Cout = c.Cout(s.Produit)
			s.Valeur = Centimes(s.Quantite) * s.Cout
		}
	}
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			b := &m.Maisons[i].Batiments[j]
			estimer(&b.Sortie)
			for k := range b.Entrees {
				estimer(&b.Entrees[k])
			}
			for k := range b.Rayons {
				estimer(&b.Rayons[k].Stock)
			}
		}
	}
	for i := range m.Achats {
		for j := range m.Achats[i].EnRoute {
			if e := &m.Achats[i].EnRoute[j]; e.Qualite == 0 {
				e.Qualite = qualiteAchetee
			}
		}
	}
	for i := range m.Commandes {
		if x := &m.Commandes[i]; x.Valeur == 0 {
			x.Valeur = Centimes(x.Livre) * c.Cout(x.Produit)
		}
	}
	return m
}

// Reprendre met sur une map une partie enregistrée avant que les maps existent. Les deux ont les mêmes bâtiments de départ.
func Reprendre(c Catalogue, ancien Monde, k Carte) Monde {
	m := NouveauMonde(c, k, ancien.Hasard)
	m.Jour, m.Journal = ancien.Jour, ancien.Journal
	m.Cotations = nil
	m.ouvrirLesComptes(m.Jour) // leurs comptes d'avant n'ont pas été gardés
	for _, a := range ancien.Maisons {
		if b := m.maison(a.Id); b != nil {
			*b = a
		}
	}
	m = m.Copie()
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			b := &m.Maisons[i].Batiments[j]
			b.Nom = k.Noeud(b.Id).Titre(c)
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

// HorsJeu dit si une maison n'est plus dans la partie : en faillite, ou absorbée.
func (a Maison) HorsJeu() bool { return a.Faillite || a.Absorbee }

// Finie dit si le joueur a perdu sa maison : en faillite, ou rachetée par un rival.
func (m Monde) Finie() bool {
	return m.Acquereur() != nil || slices.ContainsFunc(m.Maisons, func(a Maison) bool { return a.Joueur && a.Faillite })
}

// Copie donne un monde que l'on peut changer sans toucher à celui-ci.
func (m Monde) Copie() Monde {
	m.Journal = slices.Clone(m.Journal)
	m.Liens, m.Coupes, m.Revendus = slices.Clone(m.Liens), slices.Clone(m.Coupes), slices.Clone(m.Revendus)
	m.Priorites = slices.Clone(m.Priorites)
	m.Gisements = slices.Clone(m.Gisements)
	m.Poses = slices.Clone(m.Poses)
	m.Aleas = slices.Clone(m.Aleas)
	m.Commandes = slices.Clone(m.Commandes)
	m.Achats = slices.Clone(m.Achats)
	for i := range m.Achats {
		m.Achats[i].EnRoute = slices.Clone(m.Achats[i].EnRoute)
	}
	m.Exclues = slices.Clone(m.Exclues)
	m.Negoces = slices.Clone(m.Negoces)
	for i := range m.Negoces {
		m.Negoces[i].EnRoute = slices.Clone(m.Negoces[i].EnRoute)
	}
	m.Cotations = slices.Clone(m.Cotations)
	for i := range m.Cotations {
		m.Cotations[i] = m.Cotations[i].copie()
	}
	m.Trajets = slices.Clone(m.Trajets)
	for i := range m.Trajets {
		m.Trajets[i].EnRoute = slices.Clone(m.Trajets[i].EnRoute)
	}
	m.Villes = copierVilles(m.Villes)
	m.Maisons = slices.Clone(m.Maisons)
	for i := range m.Maisons {
		m.Maisons[i].Emprunts = slices.Clone(m.Maisons[i].Emprunts)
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
		villes[i].Routes, villes[i].Notorietes = slices.Clone(villes[i].Routes), slices.Clone(villes[i].Notorietes)
	}
	return villes
}
