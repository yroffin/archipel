package domaine

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
)

// ordreMinimal est le plus petit achat d'un concurrent, en pourcentage d'une maison : il ne ramasse pas de miettes.
const ordreMinimal = 1

// Les refus de qui veut prendre une maison.
var (
	ErrFondateur  = errors.New("le fondateur ne vend qu'à celui qui a plus de la moitié de sa maison")
	ErrReste      = errors.New("le fondateur n'a plus autant d'actions")
	ErrAbsorption = errors.New("vous n'avez pas assez de cette maison pour l'absorber")
)

// Filiale dit si le joueur a plus de la moitié d'une autre maison. Elle continue seule, avec sa caisse à elle.
func (m Monde) Filiale(maison string) bool {
	x := m.cotation(maison)
	return x != nil && x.PourLaMoitie(x.Porteur(m.Carte.joueur()).Actions) == 0
}

// Acquereur est le rival qui a plus de la moitié de la maison du joueur, s'il y en a un : la partie est perdue.
func (m Monde) Acquereur() *Maison {
	if x := m.cotation(m.Carte.joueur()); x != nil {
		for _, p := range x.Porteurs {
			if x.PourLaMoitie(p.Actions) == 0 {
				return m.maison(p.Maison)
			}
		}
	}
	return nil
}

// AuDessusDuCours est le prix d'actions vendues hors de la bourse, par un fondateur ou par les derniers actionnaires d'une maison absorbée.
func (b Bourse) AuDessusDuCours(x Cotation, actions int) Centimes {
	return Centimes(math.Ceil(float64(x.Valeur) * float64(actions) / float64(x.Actions) * float64(100+b.Prime) / 100))
}

// Negocier chiffre un achat au fondateur d'une filiale, sans le donner. Il ne passe pas par la bourse : ni frais, ni limite par jour, et le cours ne bouge pas.
func (m Monde) Negocier(c Catalogue, maison string, actions int) (Ordre, error) {
	x := m.enBourse(c, maison)
	switch {
	case x == nil:
		return Ordre{}, ErrCotation
	case !m.Filiale(maison):
		return Ordre{}, ErrFondateur
	case actions < 1 || actions > x.Actions:
		return Ordre{}, ErrActions
	}
	prix := c.Bourse.AuDessusDuCours(*x, actions)
	o := Ordre{Actions: actions, Montant: prix, Total: prix, Avant: x.Valeur, Apres: x.Valeur}
	switch {
	case actions > x.Fondateur:
		return o, fmt.Errorf("%w : il en a %d", ErrReste, x.Fondateur)
	case prix > m.maison(m.Carte.joueur()).Tresorerie:
		return o, ErrArgent
	}
	return o, nil
}

// AuPlusDuFondateur donne ce que le joueur peut acheter aujourd'hui au fondateur d'une filiale, et ce qui l'arrête.
func (m Monde) AuPlusDuFondateur(c Catalogue, maison string) (actions int, limite Limite) {
	x := m.enBourse(c, maison)
	if x == nil || !m.Filiale(maison) {
		return 0, LimiteFondateur
	}
	return m.payables(x.Fondateur, LimiteFondateur, func(n int) Centimes { return c.Bourse.AuDessusDuCours(*x, n) })
}

// AcheterAuFondateur prend au joueur ce qu'il en coûte, et lui donne les actions du fondateur d'une filiale.
func AcheterAuFondateur(c Catalogue, avant Monde, maison string, actions int) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	o, err := avant.Negocier(c, maison, actions)
	if err != nil {
		return avant, err
	}
	m := avant.Copie()
	a, x := m.maison(m.Carte.joueur()), m.cotation(maison)
	p := &x.Porteurs[slices.IndexFunc(x.Porteurs, func(p Porteur) bool { return p.Maison == a.Id })]
	a.placer(o.Total)
	x.Fondateur -= actions
	p.Actions += actions
	p.Paye += o.Total
	x.retenir(Mouvement{Jour: m.Jour, Maison: a.Id, Actions: actions, Montant: o.Total, Avant: o.Avant, Apres: o.Apres})
	m.noter("Bourse : le fondateur de %s vous vend %s, pour %v.", m.maison(maison).Nom, compterLesActions(actions), o.Total)
	return m, nil
}

// ChiffrerAbsorption donne ce que coûte tout ce qui manque au joueur d'une maison, au prix de son fondateur. Un refus vient avec ce prix, quand la maison est cotée.
func (m Monde) ChiffrerAbsorption(c Catalogue, maison string) (Centimes, error) {
	a, x := m.maison(m.Carte.joueur()), m.enBourse(c, maison)
	if x == nil || maison == a.Id {
		return 0, ErrCotation
	}
	tenues := x.Porteur(a.Id).Actions
	prix := c.Bourse.AuDessusDuCours(*x, x.Actions-tenues)
	switch {
	case 100*tenues < c.Bourse.Absorption*x.Actions:
		return prix, fmt.Errorf("%w : il en faut %d %%", ErrAbsorption, c.Bourse.Absorption)
	case prix > a.Tresorerie:
		return prix, ErrArgent
	}
	return prix, nil
}

// Absorber paie tous ceux qui ont encore des actions d'une maison, et la joint à celle du joueur : ses bâtiments, leurs liens, sa caisse, sa dette, et ce qu'elle a
// promis. Elle sort de la partie, et de la bourse. Les actions qu'elle avait du joueur lui reviennent.
func Absorber(c Catalogue, avant Monde, maison string) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	prix, err := avant.ChiffrerAbsorption(c, maison)
	if err != nil {
		return avant, err
	}
	m := avant.Copie()
	moi, lui, x := m.maison(m.Carte.joueur()), m.maison(maison), m.cotation(maison)
	moi.placer(prix)
	restent := x.Actions - x.Porteur(moi.Id).Actions
	for _, p := range x.Porteurs {
		if p.Maison != moi.Id {
			m.maison(p.Maison).placer(-prix * Centimes(p.Actions) / Centimes(restent))
		}
	}
	m.Cotations = slices.DeleteFunc(m.Cotations, func(y Cotation) bool { return y.Maison == maison })
	m.noter("Bourse : vous absorbez %s, pour %v. À vous ses %d bâtiments, sa caisse de %v et sa dette de %v.", lui.Nom, prix, len(lui.Batiments), lui.Tresorerie, lui.Dette())
	m.reunir(moi, lui)
	return m, nil
}

// reunir donne tout ce qu'a une maison à une autre, et la laisse vide.
func (m *Monde) reunir(moi, lui *Maison) {
	moi.placer(-lui.Tresorerie)
	for _, e := range lui.Emprunts {
		e.Numero = moi.prochainEmprunt()
		moi.Emprunts = append(moi.Emprunts, e)
	}
	aLui := make(map[string]bool, len(lui.Batiments))
	for i := range lui.Batiments {
		b := &lui.Batiments[i]
		aLui[b.Id] = true
		b.Alerte = max(1, m.Jour-i%joursEntreAlertes) // une grande maison ne raconte pas tous ses ennuis le même jour
	}
	for _, b := range moi.Batiments {
		aLui[b.Id] = true
	}
	moi.Batiments = append(moi.Batiments, lui.Batiments...)
	moi.Flux = slices.Concat(moi.Flux, lui.Flux)
	for i := range m.Trajets {
		if m.Trajets[i].Maison == lui.Id {
			m.Trajets[i].Maison = moi.Id
		}
	}
	for i := range m.Commandes {
		if m.Commandes[i].Maison == lui.Id {
			m.Commandes[i].Maison = moi.Id
		}
	}
	for i := range moi.Batiments {
		for j := range moi.Batiments[i].Rayons {
			moi.Batiments[i].Rayons[j].Achete = false // au joueur de décider de ce qu'il en fait
		}
	}
	// Ce que les deux s'achetaient en gros passe maintenant par un lien, ou par une route si leurs villes sont différentes.
	m.Negoces = slices.DeleteFunc(m.Negoces, func(x Negoce) bool {
		if !aLui[x.De] || !aLui[x.A] {
			return false
		}
		if x.Km > 0 {
			t := m.tracer(moi, x.De, x.A, x.Produit, x.ParJour)
			t.Fermee, t.EnRoute = x.ParJour == 0, append(t.EnRoute, x.EnRoute...)
			return true
		}
		if l := (Lien{De: x.De, A: x.A}); !slices.Contains(m.LiensOuverts(), l) {
			m.Liens = append(m.Liens, l)
		}
		return true
	})
	for i := range m.Villes {
		m.Villes[i].Notorietes = slices.DeleteFunc(m.Villes[i].Notorietes, func(n Notoriete) bool { return n.Maison == lui.Id })
	}
	if x := m.cotation(moi.Id); x != nil {
		if n := x.retirer(lui.Id); n > 0 {
			x.Fondateur += n
			x.partager(m.Jour)
		}
	}
	*lui = Maison{Id: lui.Id, Nom: lui.Nom, Absorbee: true}
}

// retirer enlève une maison de celles qui ont des actions de celle-ci, et dit combien elle en avait.
func (x *Cotation) retirer(maison string) int {
	n := x.Porteur(maison).Actions
	x.Porteurs = slices.DeleteFunc(x.Porteurs, func(p Porteur) bool { return p.Maison == maison })
	return n
}

// liquider rend au public les actions du joueur qu'avait une maison en faillite.
func (m *Monde) liquider(a *Maison) {
	x := m.cotation(m.Carte.joueur())
	if x == nil {
		return
	}
	if n := x.retirer(a.Id); n > 0 {
		x.partager(m.Jour)
		m.noter("Bourse : les %s de votre maison qu'avait %s reviennent au public.", compterLesActions(n), a.Nom)
	}
}

// convoiter laisse chaque concurrent acheter au public des actions du joueur, le jour où il décide. Une filiale ne le fait plus.
func (m *Monde) convoiter(c Catalogue) {
	x := m.enBourse(c, m.Carte.joueur())
	if x == nil {
		return
	}
	for i := range m.Maisons {
		a := &m.Maisons[i]
		y := m.caractere(c, a.Id)
		if a.Joueur || a.HorsJeu() || m.Finie() || m.Filiale(a.Id) || y.Rythme == 0 || m.Jour%y.Rythme != 0 {
			continue
		}
		n := m.vouloir(c, a, *x, y)
		if n == 0 {
			continue
		}
		avant := x.copie()
		m.prendre(c, a, x, c.Bourse.Chiffrer(*x, n))
		x.partager(m.Jour)
		m.noter("Bourse : %s achète %d de vos actions, et a %s de votre maison.", a.Nom, n, x.DirePart(x.Porteur(a.Id).Actions))
		m.avertir(c, avant)
	}
}

// vouloir est ce qu'un concurrent achète ce soir des actions du joueur : jusqu'à la part que vise son caractère, sans toucher à sa réserve, et sans pousser le cours
// au-dessus de ce qu'il accepte. Il ne lit que sa caisse, et ce que la bourse montre à tous.
func (m *Monde) vouloir(c Catalogue, a *Maison, x Cotation, y Caractere) int {
	b := c.Bourse
	n := min(y.Convoite*x.Actions/100-x.Porteur(a.Id).Actions, x.Public(), b.ParJourAuPlus(x)-x.Echangees)
	caisse, sommet := m.disponible(c, a, y), b.Estimer(x)*Centimes(y.Offre)/100
	n = sort.Search(max(0, n), func(n int) bool {
		o := b.Chiffrer(x, n+1)
		return o.Total > caisse || o.Apres > sommet
	})
	if 100*n < ordreMinimal*x.Actions {
		return 0
	}
	return n
}
