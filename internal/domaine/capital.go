package domaine

import (
	"errors"
	"fmt"
	"slices"
)

// partagesGardes est le nombre de changements gardés de qui a la maison du joueur.
const partagesGardes = 500

// Partage dit à qui sont les actions du joueur à partir d'un soir, jusqu'au partage suivant. Ce qui n'est ni à lui ni aux autres maisons est au public.
type Partage struct {
	Jour               int
	Actions, Fondateur int
	Parts              []Part
}

// Part est ce qu'une autre maison a de celle du joueur.
type Part struct {
	Maison  string
	Actions int
}

// Les refus que le joueur peut recevoir pour sa propre maison.
var (
	ErrSansBourse = errors.New("il n'y a pas de bourse sur cette map")
	ErrDejaCotee  = errors.New("votre maison est déjà en bourse")
	ErrEmission   = errors.New("vous ne pouvez pas créer autant d'actions d'un coup")
	ErrTrimestre  = errors.New("votre dernière émission est trop récente")
	ErrRival      = errors.New("ce rachat donnerait plus de la moitié de votre maison à un rival")
	ErrDividende  = errors.New("un dividende va de 0 à 100 % du résultat")
	ErrPasAVous   = errors.New("vous ne choisissez que le dividende de votre maison et de vos filiales")
)

// Presenter donne la maison du joueur telle qu'elle entrerait en bourse ce soir. Son résultat est celui de la dernière période entière : avant le début de la
// partie, les jours ne rapportent rien.
func (m Monde) Presenter(c Catalogue) (Cotation, error) {
	b, a := m.Bourse(c), m.maison(m.Carte.joueur())
	switch {
	case b == (Bourse{}):
		return Cotation{}, ErrSansBourse
	case m.cotation(a.Id) != nil:
		return Cotation{}, ErrDejaCotee
	}
	resultat := Centimes(0)
	for _, j := range a.Historique {
		if j.Jour > m.Jour-b.Publication {
			resultat += j.Resultat()
		}
	}
	p := m.dresser(c, a, b.Publication, resultat)
	p.Actions = b.Actions
	x := Cotation{Maison: a.Id, Debut: m.Jour, Actions: b.Actions, Fondateur: b.Actions, Publications: []Publication{p}}
	x.Valeur = b.Estimer(x)
	x.Publications[0].Apres = x.Valeur
	x.noterLeCours(m.Jour)
	x.partager(m.Jour)
	return x, nil
}

// EntrerEnBourse met la maison du joueur en bourse. Il en a toutes les actions, et rien ne change dans sa caisse.
func EntrerEnBourse(c Catalogue, avant Monde) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	x, err := avant.Presenter(c)
	if err != nil {
		return avant, err
	}
	m := avant.Copie()
	m.Cotations = append(m.Cotations, x)
	m.noter("Bourse : votre maison entre en bourse, à %v l'action. Ses %d actions sont toutes à vous.", x.ParAction(x.Valeur), x.Actions)
	return m, nil
}

// ProchaineEmission est le premier jour où le joueur pourra créer des actions.
func (b Bourse) ProchaineEmission(x Cotation) int {
	if x.Emission == 0 {
		return 0
	}
	return x.Emission + b.Publication
}

func (m Monde) bornesDuneEmission(b Bourse, x Cotation) []borne {
	if prochaine := b.ProchaineEmission(x); m.Jour < prochaine {
		return []borne{{0, LimiteTrimestre, fmt.Errorf("%w : la prochaine est possible le jour %d", ErrTrimestre, prochaine)}}
	}
	n := x.Actions * b.Emission / 100
	return []borne{{n, LimiteEmission, fmt.Errorf("%w : %d au plus", ErrEmission, n)}}
}

// borneDuRival évite un rachat qui perdrait la partie : moins il reste d'actions, plus celles d'un rival pèsent.
func (m Monde) borneDuRival(x Cotation) borne {
	n, qui := x.Actions, ""
	for _, p := range x.Porteurs {
		if reste := x.Actions - 2*p.Actions; reste < n {
			n, qui = reste, m.maison(p.Maison).Nom
		}
	}
	return borne{n, LimiteRival, fmt.Errorf("%w, %s : %d au plus", ErrRival, qui, max(0, n))}
}

// changerLeCapital crée les actions d'une émission, vendues au public, ou fait disparaître celles d'un rachat.
func (m *Monde) changerLeCapital(c Catalogue, a *Maison, x *Cotation, o Ordre) {
	avant, recu := x.copie(), o.Total
	if o.Actions > 0 {
		recu = -o.Total
	} else {
		x.Emission = m.Jour
	}
	a.Tresorerie += recu
	a.Leve += recu
	x.Leve += recu
	x.Apport += recu
	x.bouger(m.Jour, a.Id, o)
	x.partager(m.Jour)
	hier, soir := avant.DirePart(avant.Fondateur), x.DirePart(x.Fondateur)
	if o.Actions > 0 {
		m.noter("Bourse : vous rachetez %s pour %v. Elles disparaissent, et votre part passe de %s à %s.", compterLesActions(o.Actions), o.Total, hier, soir)
	} else {
		m.noter("Bourse : vous émettez %s, pour %v. Votre part passe de %s à %s.", compterLesActions(-o.Actions), o.Total, hier, soir)
	}
	m.avertir(c, avant)
}

// Apport est ce que le public a mis dans la maison du joueur, et qu'elle ne lui a pas rendu en rachats et en dividendes.
func (m Monde) Apport() Centimes {
	if x := m.cotation(m.Carte.joueur()); x != nil {
		return max(0, x.Apport)
	}
	return 0
}

// DirePart écrit ce que pèsent des actions dans toute la maison.
func (x Cotation) DirePart(actions int) string {
	return Pourcentage(actions * tauxEntier / max(1, x.Actions))
}

// partager retient à qui est la maison du joueur, chaque fois que cela change.
func (x *Cotation) partager(jour int) {
	neuf := Partage{Jour: jour, Actions: x.Actions, Fondateur: x.Fondateur}
	for _, p := range x.Porteurs {
		neuf.Parts = append(neuf.Parts, Part{p.Maison, p.Actions})
	}
	if i := len(x.Partages) - 1; i >= 0 && x.Partages[i].Jour == jour {
		x.Partages[i] = neuf
		return
	}
	x.Partages = append(x.Partages, neuf)
	if trop := len(x.Partages) - partagesGardes; trop > 0 {
		x.Partages = x.Partages[trop:]
	}
}

// Dividende est la part de son résultat qu'une maison verse, en pourcentage. Le joueur choisit celle de sa maison et de ses filiales.
func (m Monde) Dividende(c Catalogue, x Cotation) int {
	if x.Maison == m.Carte.joueur() || m.Filiale(x.Maison) {
		return x.Dividende
	}
	return c.Bourse.Dividende
}

// FixerDividende choisit ce que verseront la maison du joueur, ou une de ses filiales, à partir de la prochaine publication.
func FixerDividende(c Catalogue, avant Monde, maison string, pourcentage int) (Monde, error) {
	chezLui := maison == avant.Carte.joueur()
	switch x := avant.enBourse(c, maison); {
	case avant.Finie():
		return avant, ErrFinie
	case x == nil:
		return avant, ErrCotation
	case !chezLui && !avant.Filiale(maison):
		return avant, ErrPasAVous
	case pourcentage < 0 || pourcentage > 100:
		return avant, ErrDividende
	case x.Dividende == pourcentage:
		return avant, nil
	}
	m := avant.Copie()
	m.cotation(maison).Dividende = pourcentage
	if chezLui {
		m.noter("Bourse : votre maison versera %d %% de son résultat.", pourcentage)
	} else {
		m.noter("Bourse : %s versera %d %% de son résultat, à votre demande.", m.maison(maison).Nom, pourcentage)
	}
	return m, nil
}

// avertir prévient le joueur quand la part d'un rival dans sa maison atteint une de celles que l'on surveille, et quand elle passe la moitié. Une filiale ne le
// menace pas.
func (m *Monde) avertir(c Catalogue, avant Cotation) {
	x := m.cotation(m.Carte.joueur())
	for _, p := range x.Porteurs {
		qui := m.maison(p.Maison).Nom
		if x.PourLaMoitie(p.Actions) == 0 {
			m.noter("Bourse : %s a plus de la moitié de votre maison, et en prend la tête. La partie est perdue.", qui)
			return
		}
		if m.Filiale(p.Maison) {
			continue
		}
		for _, part := range slices.Backward(c.Bourse.Alertes[:]) {
			if 100*p.Actions < part*x.Actions {
				continue
			}
			if hier := avant.Porteur(p.Maison).Actions; 100*hier < part*avant.Actions {
				m.noter("Attention : %s a maintenant %s de votre maison. Au-dessus de la moitié, la partie serait perdue.", qui, x.DirePart(p.Actions))
			}
			break
		}
	}
}
