package domaine

import (
	"errors"
	"math"
	"slices"
)

// echelleHabituelle est le nombre de kilomètres par unité de position d'une map qui ne le dit pas : celui de la France.
const echelleHabituelle = 8

// Transport dit ce que coûte une livraison entre deux villes, et le temps qu'elle prend (décision 0023). Nul, aucune route ne s'ouvre.
type Transport struct {
	Prix    Centimes // pour 100 km et une unité de taille 1
	Vitesse int      // en km par jour
}

// Trajet est une route payante entre deux bâtiments d'une maison, dans deux villes. Les liens, gratuits, restent dans une ville.
type Trajet struct {
	Maison  string
	De, A   string
	Produit string
	Km      int // mesurés à l'ouverture : la map ne change pas
	ParJour int // au plus
	// Une route fermée n'envoie plus rien, mais ce qui est parti arrive. Son départ peut alors ne plus exister.
	Fermee  bool
	EnRoute []Envoi // le plus ancien d'abord
	Bloquee bool    // la caisse n'a pas suffi la veille
	// La veille : ce qui est entré en réserve, ce qui est parti, ce que cela avait coûté à produire, et ce qu'a coûté le transport.
	Recu   int
	Parti  int
	Valeur Centimes
	Cout   Centimes
}

// Attendu est tout ce qui est en route.
func (x Trajet) Attendu() int { return attendus(x.EnRoute) }

// Les refus d'une route.
var (
	ErrRoute    = errors.New("une route va d'un de vos bâtiments à un autre, dans une autre ville, qui a besoin de ce qu'il fait")
	ErrSansPrix = errors.New("personne ne transporte rien")
)

// Distance est celle de deux villes, en kilomètres, entre leurs places sur la map.
func (k Carte) Distance(de, a string) int {
	return k.separer(k.Noeud(de).Place, k.Noeud(a).Place)
}

func (k Carte) separer(x, y *Place) int {
	if x == nil || y == nil {
		return 0
	}
	echelle := k.KmParUnite
	if echelle == 0 {
		echelle = echelleHabituelle
	}
	return max(1, int(math.Round(math.Hypot(x.X-y.X, x.Z-y.Z)*echelle)))
}

// Jours est ce que dure une livraison : un jour par tranche commencée.
func (t Transport) Jours(km int) int { return max(1, (km+t.Vitesse-1)/t.Vitesse) }

// Cout est celui d'une livraison, au centime le plus proche.
func (t Transport) Cout(p Produit, km, quantite int) Centimes {
	return (Centimes(quantite*max(1, p.Taille)*km)*t.Prix + 50) / 100
}

// auPlus est le transport d'une unité, arrondi au centime du dessus : ce qu'une maison doit avoir en caisse pour chacune.
func (t Transport) auPlus(p Produit, km int) Centimes {
	return (Centimes(max(1, p.Taille)*km)*t.Prix + 99) / 100
}

// TrajetsDe donne les routes d'une maison. Celles d'un concurrent ne se montrent pas.
func (m Monde) TrajetsDe(maison string) []Trajet {
	var siens []Trajet
	for _, x := range m.Trajets {
		if x.Maison == maison {
			siens = append(siens, x)
		}
	}
	return siens
}

// RendreLesRoutes donne au joueur les routes d'une partie d'avant les concurrents qui s'étendent : elles étaient toutes à lui.
func (m *Monde) RendreLesRoutes() {
	for i := range m.Trajets {
		m.Trajets[i].Maison = m.Carte.joueur()
	}
}

func (m *Monde) trajet(de, a, produit string) *Trajet {
	for i := range m.Trajets {
		if x := &m.Trajets[i]; x.De == de && x.A == a && x.Produit == produit {
			return x
		}
	}
	return nil
}

// Destinations donne les bâtiments du joueur, dans d'autres villes, qui ont besoin de ce que fait celui-ci.
func (m Monde) Destinations(c Catalogue, de string) []Batiment {
	a, ou := m.maison(m.Carte.joueur()), m.Plateaux()
	i := slices.IndexFunc(a.Batiments, func(b Batiment) bool { return b.Id == de })
	if i < 0 || c.Transport == (Transport{}) || a.Batiments[i].Sortie.Produit == "" {
		return nil
	}
	return slices.DeleteFunc(slices.Clone(a.Batiments), func(b Batiment) bool {
		return ou[b.Id] == ou[de] || !b.Recoit(a.Batiments[i].Sortie.Produit)
	})
}

// Expedier ouvre une route, en change la quantité, ou la ferme avec une quantité nulle.
func Expedier(c Catalogue, avant Monde, de, a string, parJour int) (Monde, error) {
	return agir(avant, de, func(m *Monde, maison *Maison, b *Batiment) error {
		p, _ := c.Produit(b.Sortie.Produit)
		deja := m.trajet(de, a, p.Id)
		switch {
		case c.Transport == Transport{}:
			return ErrSansPrix
		case parJour < 0 || parJour > quantiteMaxi:
			return ErrQuantite
		case parJour == 0 && (deja == nil || deja.Fermee):
			return ErrQuantite
		case parJour == 0:
			deja.Fermee, deja.Bloquee = true, false
			m.noter("Route fermée : de %s à %s (%s).", m.situer(de), m.situer(a), minuscule(p.Nom))
			m.rangerTrajets()
			return nil
		case !slices.ContainsFunc(m.Destinations(c, de), func(x Batiment) bool { return x.Id == a }):
			return ErrRoute
		}
		if deja != nil && !deja.Fermee {
			if deja.ParJour != parJour {
				deja.ParJour = parJour
				m.noter("Route de %s à %s : jusqu'à %d par jour (%s).", m.situer(de), m.situer(a), parJour, minuscule(p.Nom))
			}
			return nil
		}
		x := m.tracer(maison, de, a, p.Id, parJour)
		m.noter("Route ouverte : de %s à %s, jusqu'à %d par jour (%s), %d km.", m.situer(de), m.situer(a), parJour, minuscule(p.Nom), x.Km)
		return nil
	})
}

// tracer ouvre une route, ou rouvre celle qui se vidait, pour n'importe quelle maison.
func (m *Monde) tracer(maison *Maison, de, a, produit string, parJour int) *Trajet {
	x := m.trajet(de, a, produit)
	if x == nil {
		m.Trajets = append(m.Trajets, Trajet{Maison: maison.Id, De: de, A: a, Produit: produit, Km: m.Carte.Distance(m.Noeud(de).Ville, m.Noeud(a).Ville)})
		x = &m.Trajets[len(m.Trajets)-1]
	}
	x.ParJour, x.Fermee = parJour, false
	return x
}

// transporter range ce qui arrive par la route, puis fait partir ce que les liens de la ville ont laissé. La route la plus ancienne se sert d'abord.
func (m *Monde) transporter(c Catalogue, a *Maison) {
	var siens []*Trajet
	for i := range m.Trajets {
		if x := &m.Trajets[i]; x.Maison == a.Id {
			siens = append(siens, x)
		}
	}
	if len(siens) == 0 {
		return
	}
	batiments, livres := make(map[string]*Batiment, len(a.Batiments)), make(map[cle]int, len(a.Flux))
	for i := range a.Batiments {
		batiments[a.Batiments[i].Id] = &a.Batiments[i]
	}
	for _, f := range a.Flux {
		livres[cle{f.A, f.Produit}] += f.Quantite
	}
	for _, x := range siens {
		s, place := batiments[x.A].reserve(c, x.Produit)
		x.EnRoute, x.Recu = recevoir(x.EnRoute, m.Jour, s, place)
		x.Parti, x.Valeur, x.Cout = 0, 0, 0
	}
	for _, x := range siens {
		if x.Fermee {
			continue
		}
		de, vers := batiments[x.De], batiments[x.A]
		p, _ := c.Produit(x.Produit)
		jours := c.Transport.Jours(x.Km)
		n := min(x.ParJour, de.Sortie.Quantite, m.placeALArrivee(c, vers, siens, x.Produit, jours, livres[cle{x.A, x.Produit}]))
		if vers.Etat == Arret || n <= 0 {
			x.Bloquee = false
			continue
		}
		cout := c.Transport.Cout(p, x.Km, n)
		if a.Tresorerie < cout {
			if a.Joueur && !x.Bloquee {
				m.noter("%s : la caisse ne suffit pas au transport, rien ne part vers %s (%s).", m.situer(x.De), m.situer(x.A), minuscule(p.Nom))
			}
			x.Bloquee = true
			continue
		}
		x.Bloquee = false
		// Le transport n'est la dépense d'aucun bâtiment : compterParVille le donne à la ville qui reçoit.
		a.Tresorerie -= cout
		a.Depenses += cout
		qualite := de.Sortie.Qualite
		valeur, etapes := de.Sortie.detacher(n)
		x.Parti, x.Valeur, x.Cout = n, valeur, cout
		x.EnRoute = append(x.EnRoute, Envoi{Arrivee: m.Jour + jours, Quantite: n, Valeur: valeur + cout, Qualite: qualite, Etapes: reunir(detail(p.Id, valeur, etapes), []Etape{{Valeur: cout}})})
	}
	m.rangerTrajets()
}

// placeALArrivee est ce qui peut encore partir vers une réserve sans la faire déborder : sa place libre, et ce qui en sortira pendant le voyage,
// moins ce qui y entrera d'ici là. livre est ce que les liens y ont amené aujourd'hui.
func (m *Monde) placeALArrivee(c Catalogue, b *Batiment, trajets []*Trajet, produit string, jours, livre int) int {
	s, place := b.reserve(c, produit)
	parJour := 0
	if b.Genre == Atelier {
		parJour = b.besoinDuJour(c, produit)
	} else {
		for _, r := range b.Rayons {
			if r.Produit == produit {
				parJour = r.Demande
			}
		}
	}
	parJour -= livre
	if contrat := m.achat(b.Id, produit, Contrat); contrat != nil {
		parJour -= contrat.ParJour
	}
	libre := place - s.Quantite + jours*max(0, parJour)
	avant := func(envois []Envoi) {
		for _, e := range envois {
			if e.Arrivee <= m.Jour+jours {
				libre -= e.Quantite
			}
		}
	}
	for _, x := range trajets {
		if x.A == b.Id && x.Produit == produit {
			avant(x.EnRoute)
		}
	}
	for _, x := range m.Achats {
		if x.Atelier == b.Id && x.Produit == produit {
			avant(x.EnRoute)
		}
	}
	for _, x := range m.Negoces {
		if x.A == b.Id && x.Produit == produit {
			avant(x.EnRoute)
		}
	}
	return max(0, libre)
}

// rangerTrajets oublie les routes fermées dont tout est arrivé.
func (m *Monde) rangerTrajets() {
	avant := len(m.Trajets)
	m.Trajets = slices.DeleteFunc(m.Trajets, func(x Trajet) bool { return x.Fermee && len(x.EnRoute) == 0 })
	if len(m.Trajets) < avant {
		m.oublierPoses()
	}
}

// quitterLaRoute ferme les routes qui partent d'un bâtiment vendu ou transformé, et perd celles qui y mènent avec ce qu'elles portent. Un produit
// les limite à lui.
func (m *Monde) quitterLaRoute(id, produit string) {
	m.Trajets = slices.DeleteFunc(m.Trajets, func(x Trajet) bool { return x.A == id && (produit == "" || x.Produit == produit) })
	for i := range m.Trajets {
		if x := &m.Trajets[i]; x.De == id {
			x.Fermee, x.Bloquee = true, false
		}
	}
	m.rangerTrajets()
}

// bonus est ce qu'une ferme récolte de plus dans cette ville, en pourcentage. La liste est celle des villes qui en ont un.
func bonus(terres []Noeud, ville, produit string) int {
	for _, v := range terres {
		if v.Id == ville {
			return v.bonus(produit)
		}
	}
	return 0
}

// bonus est celui d'une ville pour un produit, 0 si elle n'en a pas.
func (n Noeud) bonus(produit string) int {
	for _, r := range n.Recoltes {
		if r.Produit == produit {
			return r.Bonus
		}
	}
	return 0
}

// Bonus est ce que la ville d'un nœud fait récolter de plus d'un produit, en pourcentage.
func (k Carte) Bonus(n Noeud, produit string) int { return k.Noeud(n.Ville).bonus(produit) }

// bonnesTerres donne les villes où l'on récolte mieux quelque chose.
func (k Carte) bonnesTerres() []Noeud {
	var terres []Noeud
	for _, n := range k.Noeuds {
		if len(n.Recoltes) > 0 {
			terres = append(terres, n)
		}
	}
	return terres
}

func (t Transport) verifier() error {
	if t == (Transport{}) {
		return nil
	}
	if t.Prix <= 0 || t.Vitesse < 1 {
		return errors.New("transport : il faut un prix, et une vitesse d'au moins 1 km par jour")
	}
	return nil
}
