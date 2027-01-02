package domaine

import "errors"

// JoursDAlerte est le temps laissé au joueur pour remplacer un gisement qui s'épuise.
const JoursDAlerte = 90

// ReglesDesGisements dit ce que donne le sol : Richesse en pourcentage de ce que dit la map, Filon en pourcentage de la capacité du site.
type ReglesDesGisements struct{ Richesse, Filon int }

func (g ReglesDesGisements) verifier() error {
	if g == (ReglesDesGisements{}) {
		return nil
	}
	if g.Richesse < 1 || g.Filon < 0 || g.Filon > 100 {
		return errors.New("gisements : il faut une richesse d'au moins 1 %, et un filon de 0 à 100 %")
	}
	return nil
}

// Gisement est ce qu'une extraction a sorti du sol, sans ce que le filon donne ensuite. Il tient au terrain : revendre le site ne le remplit pas.
type Gisement struct {
	Noeud   string
	Extrait int
	Annonce bool // le journal a déjà dit qu'il s'épuise
}

// Reste est ce qu'un terrain contient encore. fini est faux s'il est sans fin, ou si l'on n'y extrait rien.
func (m Monde) Reste(c Catalogue, n Noeud) (reste int, fini bool) {
	if n.Gisement == 0 {
		return 0, false
	}
	reste = n.Gisement * c.Gisements.Richesse / 100
	for _, g := range m.Gisements {
		if g.Noeud == n.Id {
			reste -= g.Extrait
		}
	}
	return max(0, reste), true // une richesse baissée en cours de partie ne doit rien
}

// Filon est ce qu'un site sort encore chaque jour d'un gisement épuisé, à son niveau.
func (b Batiment) Filon(c Catalogue) int { return b.Capacite(c) * c.Gisements.Filon / 100 }

// JoursRestants est ce que dure un reste à un rythme, en jours entiers. connu est faux si rien ne sort.
func JoursRestants(reste, parJour int) (jours int, connu bool) {
	if parJour <= 0 {
		return 0, false
	}
	return reste / parJour, true
}

// SEpuise dit si un site sort plus que son filon, et n'en a plus pour longtemps.
func (m Monde) SEpuise(c Catalogue, b Batiment) bool {
	reste, fini := m.Reste(c, m.Carte.Noeud(b.Id))
	jours, connu := JoursRestants(reste, b.Fait)
	return fini && connu && reste > 0 && jours < JoursDAlerte && b.Fait > b.Filon(c)
}

// extraire sort du sol ce que permettent la place et le gisement, ou le filon quand il est épuisé. Le temps qu'il fait n'y change rien.
func (m *Monde) extraire(c Catalogue, a *Maison, b *Batiment, rendement int) {
	voulu, filon := b.Capacite(c)*rendement/100, b.Filon(c)*rendement/100
	reste, fini := m.Reste(c, *m.Carte.noeud(b.Id))
	if fini {
		voulu = min(voulu, max(reste, filon))
	}
	b.Etat = Marche
	if place := b.PlaceSortie(c) - b.Sortie.Quantite; place < voulu {
		voulu, b.Etat = place, Plein
	}
	a.produire(c, b, voulu, b.savoirFaire(), 0)
	if !fini {
		return
	}
	if sorti := min(b.Fait, reste); sorti > 0 {
		m.entamer(b.Id).Extrait += sorti
		if reste -= sorti; reste == 0 && a.Joueur {
			m.noter("%s : le gisement est épuisé, il n'en sortira plus que %d par jour.", m.situer(b.Id), b.Filon(c))
		}
	}
	if reste == 0 && b.Etat == Marche {
		b.Etat = Epuise
	}
	if a.Joueur && m.SEpuise(c, *b) {
		if g := m.entamer(b.Id); !g.Annonce {
			g.Annonce = true
			p, _ := c.Produit(b.Produit)
			m.noter("%s : le gisement s'épuise (%s), il reste moins de %d jours au rythme actuel. Il en sortira ensuite %d par jour, au lieu de %d.", m.situer(b.Id), minuscule(p.Nom), JoursDAlerte, b.Filon(c), b.Fait)
		}
	}
}

// entamer donne le compte d'un gisement, et l'ouvre la première fois.
func (m *Monde) entamer(id string) *Gisement {
	for i := range m.Gisements {
		if m.Gisements[i].Noeud == id {
			return &m.Gisements[i]
		}
	}
	m.Gisements = append(m.Gisements, Gisement{Noeud: id})
	return &m.Gisements[len(m.Gisements)-1]
}

// Rouvrir rend au travail les sites qu'un gisement vide avait fermés, avant qu'il ne garde un filon. Le journal pourra de nouveau prévenir de chacun.
func (m *Monde) Rouvrir() {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			if b := &m.Maisons[i].Batiments[j]; b.Etat == "vide" {
				b.Etat = Marche
			}
		}
	}
	for i := range m.Gisements {
		m.Gisements[i].Annonce = false
	}
}
