package domaine

import (
	"errors"
	"fmt"
	"slices"
)

// ReglesDesCommandes dit ce que les villes commandent. Nulle, personne ne commande rien.
type ReglesDesCommandes struct {
	Intervalle int // jours entre deux offres, en moyenne
	Offres     int // en attente à la fois
	Attente    int // jours pour accepter
	Duree      int // jours pour livrer, même acceptée le dernier jour
	Ouverture  int // jours de plus pour un produit que le joueur ne fait pas encore
	Avance     int // jours d'avance que vise une commande, pour absorber une panne
	// Des pourcentages : la part des offres sur ces produits-là, ce qui s'ajoute au prix habituel, et ce que coûte un échec.
	Nouveaute, Prime, Penalite int
	// La taille est un pourcentage de ce que fait un atelier de niveau 1 pendant Duree.
	TailleMin, TailleMax int
	// JourRival est le premier jour où un concurrent peut prendre une offre, et ChanceRival le pourcentage de chances qu'il le fasse, chaque jour.
	JourRival, ChanceRival int
}

// Commande est une offre d'une ville, puis la promesse de la maison qui l'a prise. Elle n'a ni nœud ni lien (décision 0020).
type Commande struct {
	Parue    int // le jour où elle a paru. Il n'en paraît qu'une par jour : c'est aussi son numéro
	Ville    string
	Produit  string
	Quantite int
	Prix     Centimes // le prix habituel d'une unité, payé pour ce qui est livré quand la date est manquée
	Montant  Centimes // ce que rapporte toute la commande, livrée à temps
	Penalite Centimes
	Expire   int    // le jour où l'offre n'est plus là
	Echeance int    // le jour où il est trop tard : la dernière livraison est celle de la veille
	Maison   string // vide tant que personne ne l'a prise
	Livre    int
	Valeur   Centimes // ce qu'a vraiment coûté ce qui est livré, compté quand elle est payée
	Hier     int      // ce qui a été livré la veille
	Vite     bool     // elle prend tout ce qui sort, au lieu de suivre son rythme
	Reglee   int      // le jour où elle a été payée, à temps ou non. Elle disparaît le lendemain
}

// Les refus des commandes.
var (
	ErrCommande  = errors.New("cette commande n'est plus à prendre")
	ErrLivraison = errors.New("cette commande n'est plus à livrer")
)

// Libre dit si l'offre attend encore quelqu'un.
func (x Commande) Libre() bool { return x.Maison == "" }

// Reste est ce qu'il faut encore livrer.
func (x Commande) Reste() int { return x.Quantite - x.Livre }

// Reglement est ce qu'elle rapporte et ce qu'elle coûte, selon ce qui a été livré à la date.
func (x Commande) Reglement() (ventes, penalite Centimes) {
	if x.Reste() == 0 {
		return x.Montant, 0
	}
	return Centimes(x.Livre) * x.Prix, x.Penalite
}

// sortDesCommandes donne un hasard à part de ceux de la météo et des événements (décision 0020).
func sortDesCommandes(graine uint64) uint64 { return graine ^ 0x2545f4914f6cdd1d }

// DonnerUnCarnet prépare aux commandes une partie commencée avant elles.
func (m *Monde) DonnerUnCarnet() { m.SortCommandes = sortDesCommandes(m.Graine) }

// tirerUneCommande donne un rang parmi n, sans toucher aux autres hasards.
func (m *Monde) tirerUneCommande(n int) int {
	var valeur float64
	valeur, m.SortCommandes = Tirer(m.SortCommandes)
	return int(valeur * float64(n))
}

// Accepter engage le joueur à livrer une offre.
func Accepter(c Catalogue, avant Monde, parue int) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	i := slices.IndexFunc(avant.Commandes, func(x Commande) bool { return x.Parue == parue && x.Libre() })
	if i < 0 {
		return avant, ErrCommande
	}
	m := avant.Copie()
	x := &m.Commandes[i]
	x.Maison = m.Carte.joueur()
	m.noter("%s : vous acceptez la commande, %s, avant le jour %d.", m.client(*x), x.compter(c, x.Quantite), x.Echeance)
	return m, nil
}

// Presser fait livrer une commande du joueur au plus vite, ou la rend à son rythme.
func Presser(avant Monde, parue int, vite bool) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	i := slices.IndexFunc(avant.Commandes, func(x Commande) bool { return x.Parue == parue && x.Maison == avant.Carte.joueur() && x.Reglee == 0 })
	if i < 0 {
		return avant, ErrLivraison
	}
	m := avant.Copie()
	m.Commandes[i].Vite = vite
	return m, nil
}

// changerLesCommandes retire celles qui sont finies, laisse les concurrents se servir, puis en propose peut-être une.
func (m *Monde) changerLesCommandes(c Catalogue) {
	m.Commandes = slices.DeleteFunc(m.Commandes, func(x Commande) bool {
		if x.Libre() {
			return m.Jour >= x.Expire
		}
		return x.Reglee > 0 || m.maison(x.Maison).Faillite
	})
	r := c.Commandes
	if r == (ReglesDesCommandes{}) {
		return
	}
	for i := range m.Commandes {
		if x := &m.Commandes[i]; x.Libre() && m.Jour >= x.Parue+r.JourRival-1 {
			m.disputer(c, x)
		}
	}
	m.proposer(c)
}

// disputer laisse une offre aux concurrents qui font déjà ce produit dans la ville, et qui ont le temps de la livrer.
func (m *Monde) disputer(c Catalogue, x *Commande) {
	for _, a := range m.Maisons {
		capacite := 0
		for _, b := range m.Livreurs(*x, a.Id) {
			capacite += b.Capacite(c)
		}
		// Ce qui se fait la veille de la date ne part plus.
		if a.Joueur || a.Faillite || capacite*(x.Echeance-m.Jour-1) < x.Quantite || m.tirerUneCommande(100) >= c.Commandes.ChanceRival {
			continue
		}
		x.Maison = a.Id
		m.noter("%s : %s prend la commande, %s.", m.client(*x), a.Nom, x.compter(c, x.Quantite))
		return
	}
}

// proposer tire au sort une offre de plus, certains jours.
func (m *Monde) proposer(c Catalogue) {
	r, attendent := c.Commandes, 0
	for _, x := range m.Commandes {
		if x.Libre() {
			attendent++
		}
	}
	if m.tirerUneCommande(r.Intervalle) > 0 || attendent >= r.Offres {
		return
	}
	neuf := m.tirerUneCommande(100) < r.Nouveaute
	clients := m.clientsPossibles(c, neuf)
	if len(clients) == 0 {
		return
	}
	x := clients[m.tirerUneCommande(len(clients))]
	p, _ := c.Produit(x.Produit)
	part := r.TailleMin + m.tirerUneCommande(r.TailleMax-r.TailleMin+1)
	x.Quantite = arrondir(c.parAtelier(x.Produit) * r.Duree * part / 100)
	if x.Quantite == 0 {
		return
	}
	x.Parue, x.Expire = m.Jour, m.Jour+r.Attente
	x.Echeance = x.Expire + r.Duree
	if neuf {
		x.Echeance += r.Ouverture
	}
	x.Prix = p.PrixReference
	x.Montant = Centimes(x.Quantite) * x.Prix * Centimes(100+r.Prime) / 100
	x.Penalite = x.Montant * Centimes(r.Penalite) / 100
	m.Commandes = append(m.Commandes, x)
	m.noter("%s : une commande à prendre, %s avant le jour %d, pour %v.", m.client(x), x.compter(c, x.Quantite), x.Echeance, x.Montant)
}

// parAtelier est ce qu'un atelier de niveau 1 fait d'un produit en un jour.
func (c Catalogue) parAtelier(produit string) int {
	return Batiment{Genre: Atelier, Produit: produit, Niveau: 1}.Capacite(c)
}

// arrondir garde une quantité facile à lire, sans jamais l'augmenter.
func arrondir(n int) int {
	if n >= 10 {
		n -= n % 10
	}
	return n
}

// lieu est un produit sur un plateau : une ville, ou toute la map quand elle n'a qu'un niveau.
type lieu struct{ plateau, produit string }

// clientsPossibles donne qui peut commander quoi : une ville où le joueur a un bâtiment, et un produit qui s'y fabrique pour être vendu. neuf
// choisit ceux que le joueur n'y fait pas encore, mais qu'il a la place d'ouvrir. Un plateau n'a qu'une commande à la fois d'un produit : ses
// ateliers n'ont donc jamais à choisir.
func (m *Monde) clientsPossibles(c Catalogue, neuf bool) []Commande {
	villes, niveaux := m.Plateaux(), m.Carte.DeuxNiveaux()
	present, faits, fixes, libres := map[string]bool{}, map[lieu]bool{}, map[lieu]bool{}, map[string]int{}
	for _, b := range m.maison(m.Carte.joueur()).Batiments {
		present[villes[b.Id]] = true
		if b.Genre != Boutique && b.Etat != Vide {
			faits[lieu{villes[b.Id], b.Produit}] = true
		}
	}
	var sols map[string]*sol
	if neuf {
		sols = m.sols(c, villes)
		for _, n := range m.Terrains(c) {
			if n.Genre == Libre {
				libres[n.Ville]++
			} else if n.Genre != Boutique {
				fixes[lieu{n.Ville, n.Produit}] = true
			}
		}
	}
	prises := map[lieu]bool{}
	for _, x := range m.Commandes {
		prises[lieu{m.Carte.plateau(x.Ville, niveaux), x.Produit}] = true
	}
	var tous []Commande
	for _, v := range m.Villes {
		plateau := m.Carte.plateau(v.Id, niveaux)
		if !present[plateau] {
			continue
		}
		for _, p := range c.Produits {
			ici := lieu{plateau, p.Id}
			if p.Besoin == 0 || len(p.Recette) == 0 || faits[ici] == neuf || prises[ici] {
				continue
			}
			if neuf {
				pris := map[string]bool{}
				fait := func(produit string) bool { return faits[lieu{plateau, produit}] }
				fixe := func(produit string) bool { return fixes[lieu{plateau, produit}] }
				if !c.ouvrir(p, fait, fixe, pris) {
					continue
				}
				if s := sols[plateau]; s != nil && !s.accueille(c, pris) || s == nil && len(pris) > libres[plateau] {
					continue
				}
			}
			tous = append(tous, Commande{Ville: v.Id, Produit: p.Id})
		}
	}
	return tous
}

// accueille dit si une ville a encore la place d'ouvrir tout cela : sous sa limite, et sur son sol.
func (s *sol) accueille(c Catalogue, produits map[string]bool) bool {
	var deja []Place
	comptes := 0
	for _, p := range c.Produits { // dans l'ordre du catalogue : jamais celui d'une map de Go
		if !produits[p.Id] {
			continue
		}
		genre := Atelier
		if len(p.Recette) == 0 {
			genre = Ferme
		}
		if genre.compte() {
			comptes++
		}
		ici, existe := s.trouver(genre, deja)
		if !existe {
			return false
		}
		deja = append(deja, ici.Place)
	}
	return comptes <= s.libres
}

// ouvrir dit si le joueur peut faire ici ce produit et tous ses ingrédients, et note dans pris ceux qui demandent un terrain libre ou une place. fait dit ce
// qu'il y fait déjà, et fixe ce qu'un terrain à vendre permet de faire. Une matière première peut aussi s'acheter ailleurs.
func (c Catalogue) ouvrir(p Produit, fait, fixe func(string) bool, pris map[string]bool) bool {
	switch {
	case fait(p.Id) || pris[p.Id]:
		return true
	case len(p.Recette) == 0 && (c.Fournisseurs != Fournisseurs{} || fixe(p.Id)):
		return true
	case p.Site != "":
		return false
	case !fixe(p.Id):
		pris[p.Id] = true
	}
	for _, i := range p.Recette {
		if ingredient, _ := c.Produit(i.Produit); !c.ouvrir(ingredient, fait, fixe, pris) {
			return false
		}
	}
	return true
}

// plateau est celui où se livre une commande d'une ville : le sien, ou toute la map quand elle n'a qu'un niveau.
func (k Carte) plateau(ville string, niveaux bool) string {
	if niveaux {
		return ville
	}
	return ""
}

// Livreurs donne les ateliers d'une maison qui livrent une commande, ou qui la livreraient.
func (m Monde) Livreurs(x Commande, maison string) []*Batiment {
	a, plateau := m.maison(maison), m.Carte.plateau(x.Ville, m.Carte.DeuxNiveaux())
	var ateliers []*Batiment
	for i := range a.Batiments {
		if b := &a.Batiments[i]; b.Genre == Atelier && b.Produit == x.Produit && m.Noeud(b.Id).Ville == plateau {
			ateliers = append(ateliers, b)
		}
	}
	return ateliers
}

// Part est ce qu'une commande demande ce jour-là à des ateliers qui en font tant par jour : de quoi finir avec un peu d'avance, en parts égales. Quand ils sont
// trop lents pour cela, elle prend aussi dans leur réserve ce qu'ils n'auront pas le temps de faire.
func (r ReglesDesCommandes) Part(x Commande, jour, parJour int) int {
	if x.Vite {
		return x.Reste()
	}
	livraisons := max(1, x.Echeance-jour-r.Avance) // celle de ce jour comprise
	egale := (x.Reste() + livraisons - 1) / livraisons
	return min(x.Reste(), max(egale, x.Reste()-parJour*(livraisons-1)))
}

// honorer livre les commandes d'une maison, avant ses boutiques. Chaque atelier donne selon ce qu'il a : les boutiques d'aucun n'attendent plus que les autres. Elle paie et règle celles qui sont complètes, ou dont la date est passée.
func (m *Monde) honorer(c Catalogue, a *Maison) {
	for i := range m.Commandes {
		x := &m.Commandes[i]
		if x.Maison != a.Id {
			continue
		}
		x.Hier = 0
		if m.Jour < x.Echeance {
			ateliers, parJour, reserve := m.Livreurs(*x, a.Id), 0, 0
			for _, b := range ateliers {
				parJour += b.Fait
				reserve += b.Sortie.Quantite
			}
			part := min(c.Commandes.Part(*x, m.Jour, parJour), reserve)
			for _, b := range ateliers {
				if part == 0 {
					break
				}
				n := (part*b.Sortie.Quantite + reserve - 1) / reserve
				part, reserve = part-n, reserve-b.Sortie.Quantite
				x.Valeur += b.Sortie.retirer(n)
				b.Honore += n
				x.Livre += n
				x.Hier += n
			}
			if x.Reste() > 0 {
				continue
			}
		}
		x.Reglee = m.Jour
		ventes, penalite := x.Reglement()
		a.Tresorerie += ventes - penalite
		a.Ventes += ventes
		a.Depenses += penalite
		switch {
		case !a.Joueur:
		case x.Reste() == 0:
			m.Honorees++
			m.noter("%s : commande livrée, %s, pour %v.", m.client(*x), x.compter(c, x.Quantite), ventes)
		default:
			m.noter("%s : commande manquée, il manquait %s sur %d. Payé pour le reste : %v. Pénalité : %v.", m.client(*x), x.compter(c, x.Reste()), x.Quantite, ventes, penalite)
		}
	}
}

// Prevision dit si une commande sera livrée à temps, quand rien ne change.
type Prevision struct {
	ParJour int // ce que les ateliers ont fait la veille
	Pleins  int // ce qu'ils feraient à pleine capacité
	Jours   int // les livraisons qui restent avant la date
	Voulu   int // ce qu'il faudrait livrer chaque jour
	Part    int // ce qu'elle demandera demain, avec son avance
	Suffit  bool
}

// Prevoir suit le rythme de la veille jusqu'à la date, avec ce qui attend déjà dans les ateliers. Ce qui se fait un jour part le lendemain.
func (m Monde) Prevoir(c Catalogue, x Commande, maison string) Prevision {
	p, reserve := Prevision{Jours: max(0, x.Echeance-1-m.Jour)}, 0
	for _, b := range m.Livreurs(x, maison) {
		p.ParJour += b.Fait
		p.Pleins += b.Capacite(c)
		reserve += b.Sortie.Quantite
	}
	p.Voulu, p.Part = x.Reste(), c.Commandes.Part(x, m.Jour+1, p.ParJour)
	if p.Jours > 0 {
		p.Voulu = (x.Reste() + p.Jours - 1) / p.Jours
		p.Suffit = reserve+p.ParJour*(p.Jours-1) >= x.Reste()
	}
	return p
}

// Accueil est un terrain où ouvrir l'atelier qui manque à une commande : un qui est déjà prévu pour son produit, sinon un terrain libre.
func (m Monde) Accueil(c Catalogue, x Commande) (n Noeud, existe bool) {
	plateau := m.Carte.plateau(x.Ville, m.Carte.DeuxNiveaux())
	for _, t := range m.Terrains(c) {
		if t.Ville != plateau {
			continue
		}
		if t.Genre == Atelier && t.Produit == x.Produit {
			return t, true
		}
		if t.Genre == Libre && !existe {
			n, existe = t, true
		}
	}
	return n, existe
}

// client nomme la ville qui commande.
func (m *Monde) client(x Commande) string { return m.Carte.Noeud(x.Ville).Nom }

// compter écrit une quantité de ce qui est commandé.
func (x Commande) compter(c Catalogue, n int) string {
	p, _ := c.Produit(x.Produit)
	if n == 1 {
		return fmt.Sprintf("1 unité (%s)", minuscule(p.Nom))
	}
	return fmt.Sprintf("%d unités (%s)", n, minuscule(p.Nom))
}

func (r ReglesDesCommandes) verifier(f Fournisseurs) error {
	if r == (ReglesDesCommandes{}) {
		return nil
	}
	pourcentage := func(n int) bool { return n >= 0 && n <= 100 }
	switch {
	case r.Intervalle < 1 || r.Offres < 1 || r.Attente < 1:
		return errors.New("commandes : il faut un intervalle, un nombre d'offres et une attente d'au moins 1")
	case r.Duree < 2 || r.Ouverture < 0:
		return errors.New("commandes : il faut une durée d'au moins 2 jours, et une ouverture positive ou nulle")
	case r.Avance < 0 || r.Avance >= r.Duree:
		return errors.New("commandes : l'avance est positive ou nulle, et plus courte que la durée")
	case r.Prime < 0 || !pourcentage(r.Nouveaute) || !pourcentage(r.Penalite) || !pourcentage(r.ChanceRival):
		return errors.New("commandes : nouveaute, penalite et chance vont de 0 à 100, et la prime n'est pas négative")
	case r.JourRival < 1:
		return errors.New("commandes : le jour d'un rival commence à 1")
	case r.TailleMin < 1 || r.TailleMax < r.TailleMin:
		return errors.New("commandes : la taille va d'un min d'au moins 1 à un max")
	case r.TailleMax*r.Duree > 100*(r.Duree-1):
		return errors.New("commandes : un atelier de niveau 1 n'aurait pas le temps de livrer la plus grande taille")
	case f != (Fournisseurs{}) && r.Ouverture < f.Delai:
		return fmt.Errorf("commandes : une ouverture laisse arriver une importation, il faut au moins %d jours", f.Delai)
	}
	return nil
}
