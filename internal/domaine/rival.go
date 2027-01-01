package domaine

import (
	"cmp"
	"slices"
)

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

// revoirPrix : la régie casse les prix. Dans chaque ville, elle passe sous le moins cher des autres, sauf quand elle manque de
// marchandise. Le journal ne raconte que ce qui se passe face au joueur.
func (m *Monde) revoirPrix(c Catalogue, a *Maison) {
	var vus []Batiment
	var avant Centimes // l'ancien prix du dernier vu
	for i := range a.Batiments {
		b := &a.Batiments[i]
		if b.Genre != Boutique {
			continue
		}
		p, _ := c.Produit(b.Produit)
		voulu := b.Prix
		autre, existe, joueur := m.prixLePlusBas(a.Id, b)
		if b.Etat == Manque || b.Etat == Sature {
			voulu = b.Prix * 104 / 100
		} else if existe {
			voulu = autre * 97 / 100
		}
		voulu = max(c.Cout(b.Produit)*margeMinimale/100, min(voulu, p.PrixReference*3/2))
		if voulu == b.Prix {
			continue
		}
		if joueur {
			avant = b.Prix
			vus = append(vus, *b)
			vus[len(vus)-1].Prix = voulu
		}
		b.Prix = voulu
	}
	switch len(vus) {
	case 0:
	case 1:
		p, _ := c.Produit(vus[0].Produit)
		m.noter("%s passe son %s de %v à %v (%s).", a.Nom, minuscule(p.Nom), avant, vus[0].Prix, m.situer(vus[0].Id))
	default:
		bas := slices.MinFunc(vus, func(x, y Batiment) int { return cmp.Compare(x.Prix, y.Prix) })
		m.noter("%s change %d prix face à vous. Le plus bas : %v (%s).", a.Nom, len(vus), bas.Prix, m.situer(bas.Id))
	}
}

// prixLePlusBas est celui des autres maisons, pour le même produit, dans les villes où mène cette boutique. joueur dit si le
// joueur y vend aussi.
func (m *Monde) prixLePlusBas(maison string, b *Batiment) (prix Centimes, existe, joueur bool) {
	for i := range m.Villes {
		v := &m.Villes[i]
		if !v.sert(b.Id) {
			continue
		}
		for _, r := range v.Routes {
			a, autre := m.boutique(r.Boutique)
			if autre == nil || a.Id == maison || a.Faillite || autre.Produit != b.Produit {
				continue
			}
			joueur = joueur || a.Joueur
			if !existe || autre.Prix < prix {
				prix, existe = autre.Prix, true
			}
		}
	}
	return prix, existe, joueur
}

// investir agrandit le maillon le plus faible quand il freine la boutique et que la caisse le permet.
func (m *Monde) investir(a *Maison) {
	if len(a.Batiments) == 0 {
		return
	}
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
	m.noter("%s investit : %s au niveau %d.", a.Nom, m.situer(faible.Id), faible.Niveau)
}
