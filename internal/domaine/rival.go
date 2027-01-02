package domaine

import (
	"cmp"
	"slices"
)

const (
	joursEntrePrix = 7
	// pressionSurLesPrix est le prix d'un concurrent face au moins cher des autres, en pourcentage.
	pressionSurLesPrix = 97
)

// decider fait agir un concurrent. Il ne connaît que ses propres comptes et les prix affichés en boutique.
func (m *Monde) decider(c Catalogue, h marche, a *Maison) {
	if m.Jour%joursEntrePrix == 0 {
		m.revoirPublicite(c, h, a) // selon les ventes du jour, donc avant de changer les prix
		m.revoirPrix(c, h, a)
	}
}

// changement est un prix revu face au joueur.
type changement struct {
	boutique, produit string
	avant, apres      Centimes
}

// revoirPrix : un concurrent casse les prix, jusqu'à la marge de son caractère. Dans chaque ville, il passe sous le moins cher des autres, produit par produit, sauf
// quand il manque de marchandise. Une filiale du joueur ne regarde pas les siens, et revient au prix habituel là où il n'y a personne d'autre. Le journal ne raconte
// que ce qui se passe face au joueur.
func (m *Monde) revoirPrix(c Catalogue, h marche, a *Maison) {
	var vus []changement
	marge, filiale := Centimes(m.caractere(c, a.Id).Marge), m.Filiale(a.Id)
	for i := range a.Batiments {
		b := &a.Batiments[i]
		for j := range b.Rayons {
			r := &b.Rayons[j]
			p, _ := c.Produit(r.Produit)
			voulu := r.Prix
			autre, existe, joueur := h.prixLePlusBas(h.etals[cle{b.Id, r.Produit}], filiale)
			switch {
			case r.EnRupture() || b.Etat == Sature:
				voulu = r.Prix * 104 / 100
			case existe:
				voulu = autre * pressionSurLesPrix / 100
			case filiale:
				voulu = p.PrixReference
			}
			voulu = max(r.CoutDeRevient(c)*marge/100, min(voulu, p.PrixReference*3/2))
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
