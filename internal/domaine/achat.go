package domaine

import (
	"errors"
	"hash/fnv"
	"math"
	"slices"
)

// Voie est une façon d'acheter une matière première ailleurs que chez soi.
type Voie string

const (
	Contrat     Voie = "contrat"     // un producteur indépendant de la ville
	Importation Voie = "importation" // l'étranger
)

// Voies les donne toutes.
var Voies = []Voie{Contrat, Importation}

const (
	// qualiteAchetee est celle d'une ferme ou d'une extraction de niveau 1.
	qualiteAchetee = 0.5
	// joursDeSemaine est ce que dure un prix d'importation.
	joursDeSemaine = 7
	// quantiteMaxi borne ce qu'on peut demander par jour.
	quantiteMaxi = 1_000_000
)

// Fournisseurs donne les règles des deux voies. Les prix et l'écart sont des pourcentages du coût de revient d'une matière.
type Fournisseurs struct {
	PrixContrat int
	Part        int // de ce qu'un atelier de niveau 1 consomme, pour toute une ville
	Duree       int
	Avis        int
	PrixImport  int
	Ecart       int
	Delai       int
}

// Achat est ce qu'un atelier du joueur achète ailleurs. Il n'a ni nœud ni lien (décision 0019).
type Achat struct {
	Atelier string
	Produit string
	Voie    Voie
	ParJour int
	// Un contrat garde son prix jusqu'à son dernier jour.
	Prix Centimes
	Fin  int
	// Reconduit dit qu'un contrat repart tout seul après son dernier jour.
	Reconduit bool
	// Une importation arrêtée n'envoie plus rien, mais ce qui est en route arrive.
	Arretee bool
	EnRoute []Envoi // le plus ancien d'abord
	Bloquee bool    // la caisse n'a pas suffi la veille
	// La veille.
	Recu  int
	Perdu int // payé à un contrat, sans place pour le ranger
}

// Envoi est ce qui est en route, par une importation ou entre deux villes, et déjà payé. Ce qui ne tient pas en réserve le jour dit attend la place.
type Envoi struct {
	Arrivee  int
	Quantite int
	Valeur   Centimes
	Qualite  float64
	Etapes   []Etape `json:",omitempty"` // comme celles d'un stock
}

// Attendu est tout ce qui est en route.
func (a Achat) Attendu() int { return attendus(a.EnRoute) }

func attendus(envois []Envoi) (n int) {
	for _, e := range envois {
		n += e.Quantite
	}
	return n
}

// Les refus d'un achat.
var (
	ErrMatiere     = errors.New("cet atelier n'achète que les matières premières de sa recette")
	ErrVendeur     = errors.New("personne n'en vend")
	ErrFerme       = errors.New("ce bâtiment est fermé pour l'instant")
	ErrQuantite    = errors.New("cette quantité n'est pas possible")
	ErrOffre       = errors.New("le producteur de la ville n'en offre pas autant")
	ErrRare        = errors.New("aucun producteur de la ville n'en a : il faut un gisement ici")
	ErrContrat     = errors.New("ce contrat court encore : il se reconduit tel quel, ou finit le jour dit")
	ErrEngage      = errors.New("un contrat ne se rompt pas")
	ErrSansContrat = errors.New("cet atelier n'a pas de contrat pour cette matière")
)

// Achetable dit si un atelier peut acheter ce produit : une matière première de sa recette.
func (b Batiment) Achetable(c Catalogue, produit string) bool {
	p, connu := c.Produit(produit)
	return connu && b.Genre == Atelier && len(p.Recette) == 0 && b.Recoit(produit)
}

// Consommation est ce qu'il faut d'un ingrédient pour travailler un jour à plein.
func (b Batiment) Consommation(c Catalogue, produit string) int {
	return b.PlaceEntree(c, produit) / joursDeStock
}

// PrixContrat est celui que propose aujourd'hui le producteur d'une ville.
func (c Catalogue) PrixContrat(produit string) Centimes {
	return c.Cout(produit) * Centimes(c.Fournisseurs.PrixContrat) / 100
}

// PrixImport est celui de la semaine, le même partout. Il se tire de la graine, sans toucher aux autres hasards : le connaître ou acheter ne
// change ni la météo ni les événements.
func (m Monde) PrixImport(c Catalogue, produit string) Centimes {
	h := fnv.New64a()
	_, _ = h.Write([]byte(produit))
	_, etat := Tirer(m.Graine ^ h.Sum64())
	valeur, _ := Tirer(etat + uint64(m.Jour/joursDeSemaine))
	f := c.Fournisseurs
	pour := float64(f.PrixImport) * (1 + float64(f.Ecart)/100*(2*valeur-1))
	return Centimes(math.Round(float64(c.Cout(produit)) * pour / 100))
}

// Produite dit si un producteur de la ville d'un atelier peut avoir cette matière. Une matière rare demande un gisement dans la ville, à n'importe qui.
func (m Monde) Produite(c Catalogue, atelier, produit string) bool {
	p, _ := c.Produit(produit)
	if !p.Rare {
		return true
	}
	ville := m.Noeud(atelier).Ville
	return slices.ContainsFunc(m.Carte.Noeuds, func(n Noeud) bool {
		return n.Genre == Extraction && n.Produit == produit && n.Ville == ville && n.Apparait <= m.Jour
	})
}

// Offre est ce que le producteur d'une ville peut encore livrer chaque jour d'une matière, sans compter le contrat de cet atelier.
func (m Monde) Offre(c Catalogue, atelier, produit string) int {
	if !m.Produite(c, atelier, produit) {
		return 0
	}
	plein := 0
	for _, p := range c.Produits {
		for _, i := range p.Recette {
			if i.Produit == produit {
				plein = max(plein, i.Quantite*Batiment{Genre: Atelier, Produit: p.Id, Niveau: 1}.Capacite(c))
			}
		}
	}
	reste, ville := plein*c.Fournisseurs.Part/100, m.Noeud(atelier).Ville
	for _, a := range m.Achats {
		if a.Voie == Contrat && a.Produit == produit && a.Atelier != atelier && m.Noeud(a.Atelier).Ville == ville {
			reste -= a.ParJour
		}
	}
	return max(0, reste)
}

func (m *Monde) achat(atelier, produit string, voie Voie) *Achat {
	for i := range m.Achats {
		if a := &m.Achats[i]; a.Atelier == atelier && a.Produit == produit && a.Voie == voie {
			return a
		}
	}
	return nil
}

// Reconduire dit si un contrat du joueur repartira tout seul à sa fin. Cela se change tant qu'il court.
func Reconduire(avant Monde, atelier, produit string, oui bool) (Monde, error) {
	return agir(avant, atelier, func(m *Monde, _ *Maison, _ *Batiment) error {
		x := m.achat(atelier, produit, Contrat)
		if x == nil {
			return ErrSansContrat
		}
		x.Reconduit = oui
		return nil
	})
}

// Fournir signe un contrat, qui se reconduira, commande une importation, en change la quantité, ou l'arrête avec une quantité nulle.
func Fournir(c Catalogue, avant Monde, atelier, produit string, voie Voie, parJour int) (Monde, error) {
	return agir(avant, atelier, func(m *Monde, _ *Maison, b *Batiment) error {
		deja := m.achat(atelier, produit, voie)
		p, _ := c.Produit(produit)
		switch {
		case !b.Achetable(c, produit):
			return ErrMatiere
		case c.Fournisseurs == Fournisseurs{} || !slices.Contains(Voies, voie):
			return ErrVendeur
		case parJour < 0 || parJour > quantiteMaxi || (parJour == 0 && deja == nil):
			return ErrQuantite
		case parJour == 0 && voie == Contrat:
			return ErrEngage
		case b.Etat == Arret && parJour > 0:
			return ErrFerme
		}
		if voie == Contrat {
			if deja != nil {
				return ErrContrat
			}
			if !m.Produite(c, atelier, produit) {
				return ErrRare
			}
			if parJour > m.Offre(c, atelier, produit) {
				return ErrOffre
			}
			x := Achat{Atelier: atelier, Produit: produit, Voie: voie, ParJour: parJour, Prix: c.PrixContrat(produit), Fin: m.Jour + c.Fournisseurs.Duree, Reconduit: true}
			m.Achats = append(m.Achats, x)
			m.noter("%s : contrat signé, %d par jour à %v (%s), reconduit tout seul le jour %d.", m.situer(atelier), parJour, x.Prix, minuscule(p.Nom), x.Fin)
			return nil
		}
		if parJour == 0 {
			if !deja.Arretee {
				deja.Arretee, deja.Bloquee = true, false
				m.noter("%s : importation arrêtée (%s).", m.situer(atelier), minuscule(p.Nom))
				m.rangerAchats()
			}
			return nil
		}
		if deja == nil {
			m.Achats = append(m.Achats, Achat{Atelier: atelier, Produit: produit, Voie: voie})
			deja = &m.Achats[len(m.Achats)-1]
		}
		deja.ParJour, deja.Arretee = parJour, false
		m.noter("%s : importation commandée, jusqu'à %d par jour (%s).", m.situer(atelier), parJour, minuscule(p.Nom))
		return nil
	})
}

// approvisionner livre aux ateliers du joueur ce qu'ils achètent, après ce que ses propres bâtiments leur ont livré.
func (m *Monde) approvisionner(c Catalogue, a *Maison) {
	for i := range m.Achats {
		x := &m.Achats[i]
		b := m.batiment(x.Atelier)
		p, _ := c.Produit(x.Produit)
		s, place := b.reserve(c, x.Produit)
		x.Recu, x.Perdu = 0, 0
		if x.Voie == Contrat {
			x.Recu = min(x.ParJour, max(0, place-s.Quantite))
			x.Perdu = x.ParJour - x.Recu
			s.ajouter(x.Recu, qualiteAchetee, Centimes(x.Recu)*x.Prix)
			a.acheter(b, Centimes(x.ParJour)*x.Prix)
			if m.Jour == x.Fin-c.Fournisseurs.Avis {
				if !x.Reconduit {
					m.noter("%s : le contrat finit dans %d jours (%s).", m.situer(b.Id), c.Fournisseurs.Avis, minuscule(p.Nom))
				} else if x.Perdu > 0 {
					m.noter("%s : le contrat se reconduit dans %d jours (%s), et %d payés se sont perdus aujourd'hui, faute de place.", m.situer(b.Id), c.Fournisseurs.Avis, minuscule(p.Nom), x.Perdu)
				}
			}
			continue
		}
		x.EnRoute, x.Recu = recevoir(x.EnRoute, m.Jour, s, place)
		if x.Arretee {
			continue
		}
		n := min(x.ParJour, m.manque(c, b, *x, place-s.Quantite))
		prix := Centimes(n) * m.PrixImport(c, x.Produit)
		if n <= 0 {
			x.Bloquee = false
			continue
		}
		if a.Tresorerie < prix {
			if !x.Bloquee {
				m.noter("%s : la caisse ne suffit pas, rien ne part de l'étranger (%s).", m.situer(b.Id), minuscule(p.Nom))
			}
			x.Bloquee = true
			continue
		}
		x.Bloquee = false
		a.acheter(b, prix)
		// Commandé la veille, c'est parti dans la nuit : le délai se compte depuis la veille.
		x.EnRoute = append(x.EnRoute, Envoi{Arrivee: m.Jour - 1 + c.Fournisseurs.Delai, Quantite: n, Valeur: prix, Qualite: qualiteAchetee})
	}
	m.rangerAchats()
}

// recevoir range ce qui est arrivé, dans la limite de la place. Le reste attend.
func recevoir(envois []Envoi, jour int, s *Stock, place int) (reste []Envoi, recu int) {
	for i := range envois {
		e := &envois[i]
		if n := min(e.Quantite, place-s.Quantite); e.Arrivee <= jour && n > 0 {
			valeur := e.Valeur * Centimes(n) / Centimes(e.Quantite)
			etapes := repartir(e.Etapes, valeur)
			s.ajouter(n, e.Qualite, valeur, etapes...)
			e.Quantite -= n
			e.Valeur -= valeur
			e.Etapes = enlever(e.Etapes, etapes)
			recu += n
		}
	}
	return slices.DeleteFunc(envois, func(e Envoi) bool { return e.Quantite == 0 }), recu
}

// Livre est ce que les bâtiments du joueur ont livré la veille à un atelier, par un lien ou par la route.
func (m Monde) Livre(atelier, produit string) int { return m.livrePar("", atelier, produit) }

// livrePar ne compte que ce qui vient de ce bâtiment, ou de tous sans id.
func (m Monde) livrePar(de, atelier, produit string) (n int) {
	for _, f := range m.maison(m.Carte.joueur()).Flux {
		if f.A == atelier && f.Produit == produit && (de == "" || f.De == de) {
			n += f.Quantite
		}
	}
	for _, x := range m.Trajets {
		if x.A == atelier && x.Produit == produit && (de == "" || x.De == de) {
			n += x.Recu
		}
	}
	return n
}

// Manque est ce qu'il faudrait acheter de plus par jour pour qu'un atelier travaille à plein : ni ce qu'on lui livre ou qu'il achète en gros, ni son contrat.
// Tant que sa réserve tient plus d'un jour, rien ne manque : pleine, elle ne reçoit plus rien, même d'une ferme qui suffit.
func (m Monde) Manque(c Catalogue, b Batiment, produit string) int {
	besoin := b.Consommation(c, produit)
	if s, _ := b.reserve(c, produit); s != nil && s.Quantite >= besoin {
		return 0
	}
	besoin -= m.Livre(b.Id, produit) + m.RecuEnGros(b.Id, produit)
	if contrat := m.achat(b.Id, produit, Contrat); contrat != nil {
		besoin -= contrat.ParJour
	}
	return max(0, besoin)
}

// Manquera est ce qui manquera chaque jour à un atelier, à son rythme, quand les sites du joueur qui le livrent ne donneront plus que leur filon. Rien, tant
// qu'aucun n'est épuisé ni près de l'être.
func (m Monde) Manquera(c Catalogue, b Batiment, produit string) int {
	besoin, baisse := b.besoinDuJour(c, produit)-m.RecuEnGros(b.Id, produit), false
	if contrat := m.achat(b.Id, produit, Contrat); contrat != nil {
		besoin -= contrat.ParJour
	}
	for _, x := range m.maison(m.Carte.joueur()).Batiments {
		clients := m.clientsDe(x, produit)
		if !slices.Contains(clients, b.Id) {
			continue
		}
		if reste, fini := m.Reste(c, m.Carte.Noeud(x.Id)); fini && reste == 0 || m.SEpuise(c, x) {
			baisse = true
			besoin -= x.Filon(c) / len(clients)
			continue
		}
		besoin -= m.livrePar(x.Id, b.Id, produit)
	}
	if !baisse {
		return 0
	}
	return max(0, besoin)
}

// clientsDe donne les bâtiments du joueur que celui-ci livre en ce produit, par un lien ou par une route.
func (m Monde) clientsDe(b Batiment, produit string) []string {
	if b.Sortie.Produit != produit {
		return nil
	}
	var clients []string
	ajouter := func(id string) {
		if a, client := m.chez(id); client != nil && a.Joueur && client.Recoit(produit) {
			clients = append(clients, id)
		}
	}
	for _, l := range m.LiensOuverts() {
		if l.De == b.Id {
			ajouter(l.A)
		}
	}
	for _, x := range m.Trajets {
		if x.De == b.Id && !x.Fermee {
			ajouter(x.A)
		}
	}
	return clients
}

// besoinDuJour est ce qu'un atelier consomme d'un ingrédient en un jour. Quand ses boutiques le freinent, ce n'est que pour ce qu'il fait.
func (b Batiment) besoinDuJour(c Catalogue, produit string) int {
	n := b.Consommation(c, produit)
	if b.Etat == Plein {
		n = n / max(1, b.Capacite(c)) * b.Fait
	}
	return n
}

// manque est ce qu'il faut faire partir aujourd'hui : ce que l'atelier consomme, moins ce que le joueur lui a livré lui-même, et ce que le
// gros et son contrat lui apportent. Il ne part jamais plus que ce qui tiendra en réserve à l'arrivée.
func (m *Monde) manque(c Catalogue, b *Batiment, x Achat, libre int) int {
	besoin := b.besoinDuJour(c, x.Produit) - m.Livre(b.Id, x.Produit) - m.RecuEnGros(b.Id, x.Produit) // le gros de la veille : celui du jour passe après
	if contrat := m.achat(b.Id, x.Produit, Contrat); contrat != nil {
		besoin -= contrat.ParJour
	}
	return min(besoin, libre+(c.Fournisseurs.Delai-1)*max(0, besoin)-x.Attendu())
}

// rangerAchats oublie les importations arrêtées dont tout est arrivé.
func (m *Monde) rangerAchats() {
	m.Achats = slices.DeleteFunc(m.Achats, func(a Achat) bool {
		return a.Voie == Importation && a.Arretee && len(a.EnRoute) == 0
	})
}

// reconduireLesContrats fait repartir ceux du joueur dont c'est le dernier jour, au prix d'aujourd'hui, ou les oublie. La caisse se juge le soir, une fois les
// ventes encaissées : c'est celle que le joueur voit.
func (m *Monde) reconduireLesContrats(c Catalogue, a *Maison) {
	gardes := m.Achats[:0]
	for _, x := range m.Achats {
		if x.Voie != Contrat || x.Fin > m.Jour {
			gardes = append(gardes, x)
			continue
		}
		p, _ := c.Produit(x.Produit)
		prix := c.PrixContrat(x.Produit)
		switch {
		case !x.Reconduit:
			m.noter("%s : le contrat est fini (%s).", m.situer(x.Atelier), minuscule(p.Nom))
			continue
		case a.Tresorerie < 0:
			m.noter("%s : la caisse est négative, le contrat s'arrête (%s).", m.situer(x.Atelier), minuscule(p.Nom))
			continue
		}
		x.Fin = m.Jour + c.Fournisseurs.Duree
		if prix != x.Prix {
			m.noter("%s : le contrat est reconduit jusqu'au jour %d, à %v au lieu de %v (%s).", m.situer(x.Atelier), x.Fin, prix, x.Prix, minuscule(p.Nom))
			x.Prix = prix
		}
		gardes = append(gardes, x)
	}
	m.Achats = gardes
}

// ResteDu est ce qu'il faut encore payer aux contrats d'un bâtiment, et ce qui est en route pour lui.
func (m Monde) ResteDu(atelier string) (du Centimes, enRoute int) {
	for _, a := range m.Achats {
		if a.Atelier != atelier {
			continue
		}
		if a.Voie == Contrat {
			du += Centimes((a.Fin-m.Jour)*a.ParJour) * a.Prix
		}
		enRoute += a.Attendu()
	}
	for _, x := range m.Trajets {
		if x.A == atelier {
			enRoute += x.Attendu()
		}
	}
	return du, enRoute
}

// solder paie ce qui reste dû par un atelier qui se vend ou change de produit, et arrête ses importations. Comme un terrain, cela se compte à
// part du résultat.
func (m *Monde) solder(a *Maison, atelier string) error {
	du, _ := m.ResteDu(atelier)
	if du > 0 {
		if a.Tresorerie < du {
			return ErrArgent
		}
		a.payer(du)
		m.noter("%s : contrats soldés, pour %v.", m.situer(atelier), du)
	}
	m.Achats = slices.DeleteFunc(m.Achats, func(x Achat) bool { return x.Atelier == atelier })
	return nil
}

func (f Fournisseurs) verifier() error {
	if f == (Fournisseurs{}) {
		return nil
	}
	if f.PrixContrat <= 0 || f.PrixImport <= 0 {
		return errors.New("fournisseurs : il faut un prix pour chaque voie")
	}
	if f.Part <= 0 || f.Duree < 1 || f.Avis < 0 || f.Avis >= f.Duree {
		return errors.New("fournisseurs : un contrat a une part, une durée, et un avis plus court qu'elle")
	}
	if f.Delai < 1 || f.Ecart < 0 || f.Ecart >= 100 {
		return errors.New("fournisseurs : une importation a un délai d'au moins 1 jour, et un écart de 0 à 99")
	}
	return nil
}

// CoutAvec estime ce que coûtera une unité de ce que fait un atelier, s'il achète tant d'une matière par jour à ce prix et s'en sert en entier. Ce que
// le joueur lui a livré lui-même la veille, ou qu'il achète en gros, complète, au prix de sa réserve. Les autres matières gardent le leur.
func (m Monde) CoutAvec(c Catalogue, b Batiment, matiere string, prix Centimes, parJour int) Centimes {
	besoin := b.Consommation(c, matiere)
	achete := min(parJour, besoin)
	siennes := min(m.Livre(b.Id, matiere)+m.RecuEnGros(b.Id, matiere), besoin-achete)
	p, _ := c.Produit(b.Produit)
	cout := p.Travail
	for i, s := range b.Entrees {
		unite := s.CoutDeRevient(c)
		if total := Centimes(achete + siennes); s.Produit == matiere && total > 0 {
			unite = (Centimes(achete)*prix + Centimes(siennes)*unite + total/2) / total
		}
		cout += Centimes(p.Recette[i].Quantite) * unite
	}
	return cout
}
