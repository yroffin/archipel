package domaine

// JoursDAlerte est le temps laissé au joueur pour remplacer un gisement qui s'épuise.
const JoursDAlerte = 90

// Gisement est ce qu'une extraction a sorti du sol. Il tient au terrain : revendre le site ne le remplit pas.
type Gisement struct {
	Noeud   string
	Extrait int
	Annonce bool // le journal a déjà dit qu'il s'épuise
}

// Reste est ce qu'un terrain contient encore. fini est faux s'il est sans fin, ou si l'on n'y extrait rien.
func (m Monde) Reste(n Noeud) (reste int, fini bool) {
	if n.Gisement == 0 {
		return 0, false
	}
	for _, g := range m.Gisements {
		if g.Noeud == n.Id {
			return n.Gisement - g.Extrait, true
		}
	}
	return n.Gisement, true
}

func (m Monde) epuise(n Noeud) bool {
	reste, fini := m.Reste(n)
	return fini && reste == 0
}

// JoursRestants est ce que dure un reste à un rythme, en jours entiers. connu est faux si rien ne sort.
func JoursRestants(reste, parJour int) (jours int, connu bool) {
	if parJour <= 0 {
		return 0, false
	}
	return reste / parJour, true
}

// extraire sort du sol ce que permettent la place et le gisement. Le temps qu'il fait n'y change rien.
func (m *Monde) extraire(c Catalogue, a *Maison, b *Batiment, rendement int) {
	voulu := b.Capacite(c) * rendement / 100
	b.Etat = Marche
	if place := b.PlaceSortie(c) - b.Sortie.Quantite; place < voulu {
		voulu, b.Etat = place, Plein
	}
	n := m.Carte.noeud(b.Id)
	reste, fini := m.Reste(*n)
	if fini {
		voulu = min(voulu, reste)
	}
	a.produire(c, b, voulu, b.savoirFaire(), 0)
	if !fini || b.Fait == 0 {
		return
	}
	g := m.entamer(b.Id)
	g.Extrait += b.Fait
	reste -= b.Fait
	if reste == 0 {
		b.Etat = Vide
		if a.Joueur {
			m.noter("%s : le gisement est vide, le site ferme.", m.situer(b.Id))
		}
		return
	}
	if jours, _ := JoursRestants(reste, b.Fait); a.Joueur && !g.Annonce && jours < JoursDAlerte {
		g.Annonce = true
		p, _ := c.Produit(b.Produit)
		m.noter("%s : le gisement s'épuise (%s), il reste moins de %d jours au rythme actuel.", m.situer(b.Id), minuscule(p.Nom), JoursDAlerte)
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
