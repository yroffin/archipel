package domaine

import (
	"errors"
	"slices"
)

const (
	// notorieteDepart est celle d'une maison là où elle vend déjà, au début d'une partie ou à la reprise d'une partie d'avant la publicité.
	notorieteDepart = 0.2
	// ReputationMoyenne sépare les bonnes réputations des mauvaises : être connu attire au-dessus, et fait fuir en dessous (décision 0029).
	ReputationMoyenne = 0.5
	// joursDePublicite est le nombre de jours de publicité qu'un concurrent garde en caisse.
	joursDePublicite = 30
)

// Publicite dit comment une maison se fait connaître d'une ville, et ce que cela change (décision 0029). Nulle, rien ne bouge et rien ne compte.
type Publicite struct {
	// En centièmes de pour cent, chaque jour : ce que gagne au mieux une maison inconnue, et ce que perd une maison de sa notoriété.
	Gain, Oubli int
	// Par jour pour 1 000 habitants : le budget qui donne la moitié de ce gain, et le plus grand que la ville accepte.
	DemiEffet, Maximum Centimes
	// Effet est, pour une maison connue de tous, le nombre de fois où l'écart entre sa réputation et la moyenne compte en plus.
	Effet int
}

// Notoriete est ce qu'une ville sait d'une maison.
type Notoriete struct {
	Maison string
	Part   float64  // des habitants qui la connaissent, de 0 à 1
	Budget Centimes // ce qu'elle veut dépenser chaque jour dans cette ville
	Paye   Centimes // la veille
	// Bloquee dit que la caisse n'a pas suffi la veille.
	Bloquee bool
}

// Les refus de la publicité.
var (
	ErrInconnu = errors.New("vous ne vendez rien dans cette ville")
	ErrBudget  = errors.New("ce budget n'est pas possible")
)

func (p Publicite) verifier() error {
	switch {
	case p == (Publicite{}):
		return nil
	case p.Gain <= 0 || p.Gain > tauxEntier || p.Oubli <= 0 || p.Oubli > tauxEntier:
		return errors.New("publicité : gain et oubli vont de 0 à 100 %, sans être nuls")
	case p.DemiEffet <= 0 || p.Maximum < p.DemiEffet:
		return errors.New("publicité : il faut un demi_effet, et un maximum qui le permet")
	case p.Effet <= 0:
		return errors.New("publicité : il faut un effet")
	}
	return nil
}

// Notoriete donne celle d'une maison dans la ville, peut-être nulle.
func (v Ville) Notoriete(maison string) Notoriete {
	for _, n := range v.Notorietes {
		if n.Maison == maison {
			return n
		}
	}
	return Notoriete{Maison: maison}
}

// connaitre donne à changer ce que la ville sait d'une maison, et l'ouvre la première fois.
func (v *Ville) connaitre(maison string) *Notoriete {
	i := slices.IndexFunc(v.Notorietes, func(n Notoriete) bool { return n.Maison == maison })
	if i < 0 {
		i = len(v.Notorietes)
		v.Notorietes = append(v.Notorietes, Notoriete{Maison: maison})
	}
	return &v.Notorietes[i]
}

// Renommee est ce que la notoriété ajoute à l'attrait d'une maison : elle amplifie sa réputation, bonne ou mauvaise.
func (p Publicite) Renommee(notoriete, reputation float64) float64 {
	return float64(p.Effet) * notoriete * (reputation - ReputationMoyenne)
}

// BudgetMaximal est le plus grand budget par jour dans une ville.
func (p Publicite) BudgetMaximal(v Ville) Centimes { return p.Maximum * Centimes(v.Habitants) / 1000 }

// gain est ce que gagne en un jour une maison inconnue. Il plafonne : doubler un budget ne double jamais le gain.
func (p Publicite) gain(v Ville, budget Centimes) float64 {
	if budget <= 0 {
		return 0
	}
	demi := float64(p.DemiEffet) * float64(v.Habitants) / 1000
	return float64(p.Gain) / tauxEntier * float64(budget) / (float64(budget) + demi)
}

// demain est la notoriété d'une maison après un jour à ce budget. Seuls ceux qui ne la connaissent pas encore s'ajoutent.
func (p Publicite) demain(v Ville, part float64, budget Centimes) float64 {
	return min(1, max(0, part+p.gain(v, budget)*(1-part)-float64(p.Oubli)/tauxEntier*part))
}

// Prevoir donne la notoriété d'une maison après tant de jours au même budget, et celle qu'elle finit par atteindre.
func (p Publicite) Prevoir(v Ville, part float64, budget Centimes, jours int) (alors, aTerme float64) {
	for range jours {
		part = p.demain(v, part, budget)
	}
	gain := p.gain(v, budget)
	return part, gain / max(gain+float64(p.Oubli)/tauxEntier, 1e-9)
}

// VendA dit si une maison a une boutique qui mène à cette ville.
func (m Monde) VendA(maison string, v Ville) bool {
	a := m.maison(maison)
	return a != nil && !a.Faillite && slices.ContainsFunc(a.Batiments, func(b Batiment) bool {
		return b.Genre == Boutique && slices.ContainsFunc(v.Routes, func(r Route) bool { return r.Boutique == b.Id })
	})
}

// FaireConnaitre rend chaque maison connue là où elle vend déjà. Une ville où elle arrive plus tard ne la connaît pas.
func (m *Monde) FaireConnaitre() {
	for i := range m.Villes {
		v := &m.Villes[i]
		for _, a := range m.Maisons {
			if m.VendA(a.Id, *v) {
				v.connaitre(a.Id).Part = notorieteDepart
			}
		}
	}
}

// Promouvoir fixe ce que le joueur dépense chaque jour pour se faire connaître d'une ville. 0 arrête tout.
func Promouvoir(c Catalogue, avant Monde, ville string, budget Centimes) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	m := avant.Copie()
	i, joueur := slices.IndexFunc(m.Villes, func(v Ville) bool { return v.Id == ville }), m.Carte.joueur()
	if i < 0 || !m.VendA(joueur, m.Villes[i]) {
		return avant, ErrInconnu
	}
	v := &m.Villes[i]
	if budget < 0 || budget > c.Publicite.BudgetMaximal(*v) {
		return avant, ErrBudget
	}
	n := v.connaitre(joueur)
	if n.Budget == budget {
		return avant, nil
	}
	n.Budget, n.Bloquee = budget, false
	if budget == 0 {
		m.noter("%s : vous arrêtez votre publicité.", v.Nom)
	} else {
		m.noter("%s : vous mettez %v par jour en publicité.", v.Nom, budget)
	}
	return m, nil
}

// promouvoir paie la publicité du jour, et fait bouger toutes les notoriétés. Elles comptent dès le lendemain. Une maison qui ne vend plus rien
// dans une ville y arrête sa publicité.
func (m *Monde) promouvoir(c Catalogue, h marche) {
	for i := range m.Villes {
		v := &m.Villes[i]
		for j := range v.Notorietes {
			n := &v.Notorietes[j]
			n.Paye = 0
			a := m.maison(n.Maison)
			if n.Budget > 0 && (a.Faillite || !h.vend(i, a)) {
				n.Budget, n.Bloquee = 0, false
			}
			bloquee := n.Budget > 0 && a.Tresorerie < n.Budget
			if bloquee && !n.Bloquee && a.Joueur {
				m.noter("%s : la caisse ne suffit pas, votre publicité s'arrête.", v.Nom)
			}
			if n.Bloquee = bloquee; n.Budget > 0 && !bloquee {
				n.Paye = n.Budget
				a.Tresorerie -= n.Paye
				a.Depenses += n.Paye
			}
			n.Part = c.Publicite.demain(*v, n.Part, n.Paye)
		}
	}
}

// vend dit si une maison a un étal dans cette ville.
func (h marche) vend(ville int, a *Maison) bool {
	return slices.ContainsFunc(h.offres[ville], func(offres []offre) bool {
		return slices.ContainsFunc(offres, func(o offre) bool { return o.maison == a })
	})
}

// revoirPublicite : un concurrent se fait connaître là où il vend, selon ce que la ville lui achète et son caractère. Ce qui dort dans sa caisse, au-delà de sa
// réserve, s'y ajoute en un mois. Il s'arrête partout quand sa réputation passe sous la moyenne, ou quand sa caisse ne paierait pas un mois. Il ne regarde que ses
// propres comptes.
func (m *Monde) revoirPublicite(c Catalogue, h marche, a *Maison) {
	x := m.caractere(c, a.Id)
	reste, dort := max(0, a.Tresorerie)/joursDePublicite, Centimes(0)
	if x.Rythme > 0 {
		dort = max(0, m.disponible(c, a, x)) / joursDePublicite
	}
	ventes, vend, total := make([]Centimes, len(m.Villes)), make([]bool, len(m.Villes)), Centimes(0)
	for i := range m.Villes {
		for _, offres := range h.offres[i] {
			for _, o := range offres {
				if o.maison == a {
					ventes[i], vend[i] = ventes[i]+Centimes(o.route.Ventes)*o.rayon.Prix, true
				}
			}
		}
		total += ventes[i]
	}
	for i := range m.Villes {
		if !vend[i] {
			continue
		}
		v, budget := &m.Villes[i], Centimes(0)
		if a.Reputation > ReputationMoyenne {
			budget = min(ventes[i]*Centimes(x.Publicite)/100+dort*ventes[i]/max(1, total), c.Publicite.BudgetMaximal(*v), reste)
		}
		reste -= budget
		v.connaitre(a.Id).Budget = budget
	}
}
