package domaine

import (
	"errors"
	"fmt"
	"math"
	"slices"
)

// Sorte dit ce qui arrive.
type Sorte string

const (
	Foire    Sorte = "foire"    // une ville veut plus d'une famille
	Mode     Sorte = "mode"     // toutes les villes veulent plus d'un produit
	Canicule Sorte = "canicule" // les fermes d'une ville récoltent moins
	EnPanne  Sorte = "panne"    // les extractions d'une ville s'arrêtent
)

// Sortes les donne toutes.
var Sortes = []Sorte{Foire, Mode, Canicule, EnPanne}

// surLaDemande dit si elle change ce que veulent les clients. Les autres changent ce que font les bâtiments.
func (s Sorte) surLaDemande() bool { return s == Foire || s == Mode }

// Regle est ce que le catalogue dit d'une sorte d'événement.
type Regle struct {
	Sorte   Sorte
	Annonce int // jours avant le début
	Duree   int
	// Familles sert à une foire et à une mode, Genre aux autres.
	Familles []Famille
	Genre    Genre
	// Effet est un pourcentage de la demande habituelle, ou de ce que feraient les bâtiments.
	Effet int
}

// Alea est un événement annoncé ou en cours. « Evenement » est déjà une ligne du journal. Il garde son effet : changer le réglage ne
// change pas ce qui est annoncé.
type Alea struct {
	Sorte   Sorte
	Ville   string // vide pour une mode, et pour les bâtiments d'une map à un niveau
	Famille Famille
	Produit string
	Genre   Genre
	Effet   int
	Debut   int // le premier jour où il compte
	Fin     int // le dernier
}

// EnCours dit s'il compte ce jour-là.
func (a Alea) EnCours(jour int) bool { return a.Debut <= jour && jour <= a.Fin }

// sortDepart donne un hasard à part de celui de la météo (décision 0018).
func sortDepart(graine uint64) uint64 { return graine ^ 0x5deece66d1ce4e5b }

// DonnerUnSort prépare aux événements une partie commencée avant eux.
func (m *Monde) DonnerUnSort() { m.Sort = sortDepart(m.Graine) }

// Demande est ce que veut une ville d'un produit aujourd'hui : son besoin habituel, plus les foires et les modes.
func (m Monde) Demande(v Ville, p Produit) int {
	n := v.Besoin(p)
	for _, a := range m.Aleas {
		if a.EnCours(m.Jour) && ((a.Sorte == Foire && a.Ville == v.Id && a.Famille == p.Famille) || (a.Sorte == Mode && a.Produit == p.Id)) {
			n = int(math.Round(float64(n) * float64(a.Effet) / 100))
		}
	}
	return n
}

// villesUtiles donne la ville de chaque nœud, ou rien les jours où ni un événement ni une bonne terre n'y change quelque chose.
func (m *Monde) villesUtiles(terres []Noeud) map[string]string {
	if len(terres) == 0 && !slices.ContainsFunc(m.Aleas, func(a Alea) bool { return a.EnCours(m.Jour) && !a.Sorte.surLaDemande() }) {
		return nil
	}
	return m.Carte.villes()
}

func (k Carte) villes() map[string]string {
	ou := make(map[string]string, len(k.Noeuds))
	for _, n := range k.Noeuds {
		ou[n.Id] = n.Ville
	}
	return ou
}

// rendement est ce que peut faire aujourd'hui un bâtiment, en pourcentage de ce qu'il ferait sans événement.
func (m *Monde) rendement(b *Batiment, villes map[string]string) int {
	total := 100
	for _, a := range m.Aleas {
		if a.EnCours(m.Jour) && !a.Sorte.surLaDemande() && a.Genre == b.Genre && (a.Ville == "" || a.Ville == villes[b.Id]) {
			total = total * a.Effet / 100
		}
	}
	return total
}

// Retour est le jour où un bâtiment en panne reprend, s'il n'y a pas d'autre événement d'ici là.
func (m Monde) Retour(b Batiment) int {
	retour, villes := 0, m.Carte.villes()
	for _, a := range m.Aleas {
		if a.EnCours(m.Jour) && a.Effet == 0 && a.Genre == b.Genre && (a.Ville == "" || a.Ville == villes[b.Id]) {
			retour = max(retour, a.Fin+1)
		}
	}
	return retour
}

// changerLeSort finit, commence et annonce les événements du jour, avant que les bâtiments travaillent.
func (m *Monde) changerLeSort(c Catalogue) {
	m.Aleas = slices.DeleteFunc(m.Aleas, func(a Alea) bool {
		if a.Fin < m.Jour {
			m.noter("%s", m.raconterLaFin(c, a))
		}
		return a.Fin < m.Jour
	})
	for _, a := range m.Aleas {
		if a.Debut == m.Jour {
			m.noter("%s : %s commence.", m.lieu(a), nomsDesSortes[a.Sorte])
		}
	}
	if c.Intervalle == 0 {
		return
	}
	if m.tirerAuSort(c.Intervalle) > 0 {
		return
	}
	if a, possible := m.choisirUnAlea(c); possible {
		m.Aleas = append(m.Aleas, a)
		m.noter("%s", m.annoncer(c, a))
	}
}

// tirerAuSort donne un rang parmi n, sans toucher au hasard de la météo.
func (m *Monde) tirerAuSort(n int) int {
	var valeur float64
	valeur, m.Sort = Tirer(m.Sort)
	return int(valeur * float64(n))
}

// choisirUnAlea tire une sorte parmi celles qui peuvent arriver, puis l'endroit et ce qu'elle touche.
func (m *Monde) choisirUnAlea(c Catalogue) (Alea, bool) {
	var regles []Regle
	var tous [][]Alea
	for _, r := range c.Regles {
		if possibles := m.possibles(c, r); len(possibles) > 0 {
			regles, tous = append(regles, r), append(tous, possibles)
		}
	}
	if len(regles) == 0 {
		return Alea{}, false
	}
	i := m.tirerAuSort(len(regles))
	r, a := regles[i], tous[i][m.tirerAuSort(len(tous[i]))]
	a.Sorte, a.Effet = r.Sorte, r.Effet
	a.Debut = m.Jour + r.Annonce
	a.Fin = a.Debut + r.Duree - 1
	return a, true
}

// possibles donne les endroits où une sorte d'événement peut arriver. Une foire ou une mode porte sur ce qui se vend déjà, et une canicule
// ou une panne arrive là où elle gêne quelqu'un. Une ville n'en a qu'un à la fois, même annoncé, et il n'y a qu'une mode à la fois.
func (m *Monde) possibles(c Catalogue, r Regle) []Alea {
	var tous []Alea
	switch {
	case r.Sorte == Mode:
		if slices.ContainsFunc(m.Aleas, func(a Alea) bool { return a.Sorte == Mode }) {
			return nil
		}
		vendus := map[string]bool{}
		for _, v := range m.Villes {
			for _, x := range v.Routes {
				vendus[x.Produit] = true
			}
		}
		for _, p := range c.Produits {
			if vendus[p.Id] && slices.Contains(r.Familles, p.Famille) {
				tous = append(tous, Alea{Produit: p.Id})
			}
		}
	case r.Sorte == Foire:
		for _, v := range m.Villes {
			if m.occupee(v.Id) {
				continue
			}
			vendues := map[Famille]bool{}
			for _, x := range v.Routes {
				p, _ := c.Produit(x.Produit)
				vendues[p.Famille] = true
			}
			for _, f := range r.Familles {
				if vendues[f] {
					tous = append(tous, Alea{Ville: v.Id, Famille: f})
				}
			}
		}
	default:
		presentes, villes := map[string]bool{}, m.Carte.villes()
		for _, a := range m.Maisons {
			for _, b := range a.Batiments {
				if b.Genre == r.Genre && b.Etat != Vide && !a.Faillite {
					presentes[villes[b.Id]] = true
				}
			}
		}
		// Sur une map à un niveau, les bâtiments ne sont à aucune ville : tous sont touchés.
		lieux := []string{""}
		for _, v := range m.Villes {
			lieux = append(lieux, v.Id)
		}
		for _, lieu := range lieux {
			if presentes[lieu] && !m.occupee(lieu) {
				tous = append(tous, Alea{Ville: lieu, Genre: r.Genre})
			}
		}
	}
	return tous
}

// occupee dit si une ville a déjà son événement, même seulement annoncé. Ce qui touche toute la map les occupe toutes.
func (m *Monde) occupee(ville string) bool {
	return slices.ContainsFunc(m.Aleas, func(a Alea) bool { return a.Sorte != Mode && (a.Ville == ville || a.Ville == "" || ville == "") })
}

var (
	nomsDesSortes   = map[Sorte]string{Foire: "la foire", Mode: "la mode", Canicule: "la canicule", EnPanne: "la panne"}
	nomsDesFamilles = map[Famille]string{Alimentation: "alimentation", Foyer: "maison", Habillement: "habillement", Loisirs: "loisirs", Equipement: "équipement"}
)

func (m *Monde) lieu(a Alea) string {
	if a.Ville == "" {
		return "Partout"
	}
	return m.Carte.Noeud(a.Ville).Nom
}

// annoncer dit ce qui arrive, où, et jusqu'à quand.
func (m *Monde) annoncer(c Catalogue, a Alea) string {
	quand := fmt.Sprintf("du jour %d au jour %d", a.Debut, a.Fin)
	if a.Debut == m.Jour {
		quand = fmt.Sprintf("jusqu'au jour %d", a.Fin)
	}
	switch a.Sorte {
	case Foire:
		return fmt.Sprintf("%s : foire %s, demande %+d %% (%s).", m.lieu(a), quand, a.Effet-100, nomsDesFamilles[a.Famille])
	case Mode:
		p, _ := c.Produit(a.Produit)
		return fmt.Sprintf("Mode : %s, demande %+d %% partout, %s.", minuscule(p.Nom), a.Effet-100, quand)
	case Canicule:
		return fmt.Sprintf("%s : canicule %s, récoltes %+d %%.", m.lieu(a), quand, a.Effet-100)
	default:
		return fmt.Sprintf("%s : panne %s, les extractions sont arrêtées.", m.lieu(a), quand)
	}
}

func (m *Monde) raconterLaFin(c Catalogue, a Alea) string {
	if a.Sorte == Mode {
		p, _ := c.Produit(a.Produit)
		return fmt.Sprintf("La mode est passée : %s.", minuscule(p.Nom))
	}
	return fmt.Sprintf("%s : %s est finie.", m.lieu(a), nomsDesSortes[a.Sorte])
}

func (c Catalogue) verifierRegles() error {
	var fautes []error
	refuser := func(r Regle, format string, valeurs ...any) {
		fautes = append(fautes, fmt.Errorf("%s : "+format, append([]any{r.Sorte}, valeurs...)...))
	}
	if c.Intervalle < 0 || (c.Intervalle == 0 && len(c.Regles) > 0) {
		fautes = append(fautes, errors.New("intervalle : il faut au moins 1 jour"))
	}
	for i, r := range c.Regles {
		if !slices.Contains(Sortes, r.Sorte) {
			fautes = append(fautes, fmt.Errorf("la sorte %q n'existe pas : foire, mode, canicule ou panne", r.Sorte))
			continue
		}
		if slices.ContainsFunc(c.Regles[:i], func(autre Regle) bool { return autre.Sorte == r.Sorte }) {
			refuser(r, "déclarée deux fois")
		}
		if r.Annonce < 0 || r.Duree < 1 {
			refuser(r, "il faut une annonce positive ou nulle, et une durée d'au moins 1 jour")
		}
		if r.Sorte.surLaDemande() {
			if len(r.Familles) == 0 {
				refuser(r, "il faut au moins une famille")
			}
			for _, f := range r.Familles {
				if !slices.Contains(Familles, f) {
					refuser(r, "la famille %q n'existe pas", f)
				}
			}
			if r.Genre != "" {
				refuser(r, "genre ne sert qu'à une canicule ou à une panne")
			}
			if r.Effet <= 0 {
				refuser(r, "il faut une demande d'au moins 1 %%")
			}
			continue
		}
		if r.Genre != Ferme && r.Genre != Extraction {
			refuser(r, "le genre %q est impossible : ferme ou extraction", r.Genre)
		}
		if len(r.Familles) > 0 {
			refuser(r, "familles ne sert qu'à une foire ou à une mode")
		}
		if r.Effet < 0 {
			refuser(r, "une production ne peut pas être négative")
		}
	}
	return errors.Join(fautes...)
}
