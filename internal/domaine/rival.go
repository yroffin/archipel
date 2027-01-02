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
func (m *Monde) decider(c Catalogue, h marche, a *Maison) {
	if m.Jour%joursEntrePrix == 0 {
		m.revoirPublicite(c, h, a) // selon les ventes du jour, donc avant de changer les prix
		m.revoirPrix(c, h, a)
	}
	if m.Jour%joursEntreInvestissements == 0 {
		m.investir(c, a)
	}
}

// changement est un prix revu face au joueur.
type changement struct {
	boutique, produit string
	avant, apres      Centimes
}

// revoirPrix : la régie casse les prix. Dans chaque ville, elle passe sous le moins cher des autres, produit par produit, sauf
// quand elle manque de marchandise. Le journal ne raconte que ce qui se passe face au joueur.
func (m *Monde) revoirPrix(c Catalogue, h marche, a *Maison) {
	var vus []changement
	for i := range a.Batiments {
		b := &a.Batiments[i]
		for j := range b.Rayons {
			r := &b.Rayons[j]
			p, _ := c.Produit(r.Produit)
			voulu := r.Prix
			autre, existe, joueur := h.prixLePlusBas(h.etals[cle{b.Id, r.Produit}])
			if r.EnRupture() || b.Etat == Sature {
				voulu = r.Prix * 104 / 100
			} else if existe {
				voulu = autre * 97 / 100
			}
			voulu = max(r.CoutDeRevient(c)*margeMinimale/100, min(voulu, p.PrixReference*3/2))
			if voulu == r.Prix {
				continue
			}
			if joueur {
				vus = append(vus, changement{b.Id, minuscule(p.Nom), r.Prix, voulu})
			}
			r.Prix = voulu
		}
	}
	switch len(vus) {
	case 0:
	case 1:
		m.noter("%s passe son %s de %v à %v (%s).", a.Nom, vus[0].produit, vus[0].avant, vus[0].apres, m.situer(vus[0].boutique))
	default:
		fort := slices.MinFunc(vus, func(x, y changement) int { return cmp.Compare(x.apres*y.avant, y.apres*x.avant) })
		m.noter("%s change %d prix face à vous. Par exemple, %s : de %v à %v (%s).", a.Nom, len(vus), fort.produit, fort.avant, fort.apres, m.situer(fort.boutique))
	}
}

// investir agrandit le maillon le plus faible qui sert encore, quand il freine la boutique et que la caisse le permet.
func (m *Monde) investir(c Catalogue, a *Maison) {
	freine := false
	var faible *Batiment
	for i := range a.Batiments {
		b := &a.Batiments[i]
		freine = freine || (b.Genre == Boutique && b.Etat != Marche)
		if b.Etat != Vide && (faible == nil || b.Niveau < faible.Niveau) {
			faible = b
		}
	}
	if faible == nil {
		return
	}
	prix, possible := faible.PrixAgrandir(c)
	if !freine || !possible || a.Tresorerie < prix*3/2 {
		return
	}
	a.payer(prix)
	faible.Niveau++
	m.noter("%s investit : %s au niveau %d.", a.Nom, m.situer(faible.Id), faible.Niveau)
}
