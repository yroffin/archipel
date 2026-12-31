package domaine

const (
	joursEntrePrix            = 7
	joursEntreInvestissements = 30
	// margeMinimale est le plancher de prix de la régie, en pourcentage de son coût de revient.
	margeMinimale = 115
)

// decider fait agir un concurrent. Il ne connaît que ses propres comptes et les prix affichés en boutique.
func (m *Monde) decider(c Catalogue, a *Maison) {
	if m.Jour%joursEntrePrix == 0 {
		m.revoirPrix(c, a)
	}
	if m.Jour%joursEntreInvestissements == 0 {
		m.investir(a)
	}
}

// revoirPrix : la régie casse les prix. Elle passe sous le moins cher des autres, sauf quand elle manque de marchandise.
func (m *Monde) revoirPrix(c Catalogue, a *Maison) {
	for i := range a.Batiments {
		b := &a.Batiments[i]
		if b.Genre != Boutique {
			continue
		}
		p, _ := c.Produit(b.Produit)
		voulu := b.Prix
		if b.Etat == Manque || b.Etat == Sature {
			voulu = b.Prix * 104 / 100
		} else if autre, existe := m.prixLePlusBas(a.Id, b.Produit); existe {
			voulu = autre * 97 / 100
		}
		voulu = max(c.Cout(b.Produit)*margeMinimale/100, min(voulu, p.PrixReference*3/2))
		if voulu != b.Prix {
			m.noter("%s passe son %s de %v à %v.", a.Nom, minuscule(p.Nom), b.Prix, voulu)
			b.Prix = voulu
		}
	}
}

func (m *Monde) prixLePlusBas(saufMaison, produit string) (prix Centimes, existe bool) {
	for _, a := range m.Maisons {
		if a.Id == saufMaison || a.Faillite {
			continue
		}
		for _, b := range a.Batiments {
			if b.Genre == Boutique && b.Produit == produit && (!existe || b.Prix < prix) {
				prix, existe = b.Prix, true
			}
		}
	}
	return prix, existe
}

// investir agrandit le maillon le plus faible quand il freine la boutique et que la caisse le permet.
func (m *Monde) investir(a *Maison) {
	freine := false
	faible := &a.Batiments[0]
	for i := range a.Batiments {
		b := &a.Batiments[i]
		freine = freine || (b.Genre == Boutique && b.Etat != Marche)
		if b.Niveau < faible.Niveau {
			faible = b
		}
	}
	prix, possible := faible.PrixAgrandir()
	if !freine || !possible || a.Tresorerie < prix*3/2 {
		return
	}
	a.Tresorerie -= prix
	faible.Niveau++
	m.noter("%s investit : %s au niveau %d.", a.Nom, faible.Genre, faible.Niveau)
}
