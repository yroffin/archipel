package domaine

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"sort"
)

const (
	// joursDeLAnnee est l'année des comptes publiés, celle de la banque.
	joursDeLAnnee = joursDuMois * moisDeLAnnee
	// joursDeCours est le nombre de jours où chaque cours est gardé. Avant, il en reste un par semaine, et un par publication.
	joursDeCours = 365
	// mouvementsGardes est le nombre d'ordres gardés par maison.
	mouvementsGardes = 100
)

// Bourse dit comment se fixe le cours d'un concurrent, et ce que l'on peut en acheter (décision 0028). Nulle, personne n'est coté.
type Bourse struct {
	Actions     int // par maison, à son entrée
	Fondateur   int // en pourcentage : ce qu'il garde, et ne vend pas
	Publication int // jours entre deux résultats publiés
	Annees      int // de résultat comptées dans la valeur
	Approche    int // en pourcentage de l'écart entre le cours et la valeur, chaque jour
	ParJour     int // en pourcentage d'une maison, achats et ventes ensemble
	Dividende   int // en pourcentage du résultat publié
	Plafond     int // en pourcentage d'une maison, pour le joueur
	// En centièmes de pour cent : ce que le cours bouge au plus par hasard chaque jour, ce que coûte un ordre, et ce que gagne le cours pour chaque
	// pour cent acheté.
	Hasard, Frais, Poussee int
}

// Cotation est la maison d'un concurrent vue de la bourse. Elle est cotée à partir de sa première publication.
type Cotation struct {
	Maison string
	// Debut est le soir où ses comptes en cours ont commencé, et Resultat ce qu'ils donnent depuis : un secret jusqu'à la publication.
	Debut    int
	Resultat Centimes
	// Actions est leur nombre en tout. Le fondateur et les porteurs ont les leurs, le reste est au public.
	Actions, Fondateur int
	Porteurs           []Porteur
	// Valeur est celle de toutes les actions ensemble. Le cours d'une seule s'en déduit : gardé au centime, il ne bougerait pas pour une petite maison.
	Valeur       Centimes
	Publications []Publication // la dernière à la fin, comme tout ce qui suit
	Cours        []Cours
	Mouvements   []Mouvement
	Echangees    int // aujourd'hui, achats et ventes ensemble
}

// Porteur est une maison qui a des actions d'une autre.
type Porteur struct {
	Maison  string
	Actions int
	// Ce qu'elles ont coûté, frais compris, et les dividendes qu'elles ont reçus. Une vente emporte sa part des deux.
	Paye, Dividendes Centimes
}

// Publication est ce qu'une maison dit de ses comptes. Entre deux, ils restent secrets.
type Publication struct {
	Jour      int
	Jours     int // ceux que couvre le résultat
	Resultat  Centimes
	Caisse    Centimes // une fois le dividende versé
	Batiments Centimes // à la revente
	Dette     Centimes
	Dividende Centimes // pour toutes les actions, celles du fondateur comprises
	// La valeur de toutes les actions la veille, nulle le jour de l'entrée, et ce soir-là.
	Avant, Apres Centimes
}

// Cours est la valeur de toutes les actions un soir.
type Cours struct {
	Jour   int
	Valeur Centimes
}

// Mouvement réunit les ordres d'une maison dans la même journée et le même sens.
type Mouvement struct {
	Jour    int
	Maison  string
	Actions int      // négatif pour une vente
	Montant Centimes // payé ou reçu, frais compris
	// La valeur de toutes les actions, avant et après.
	Avant, Apres Centimes
}

// Ordre est un achat ou une vente, chiffré.
type Ordre struct {
	Actions int // négatif pour une vente
	Montant Centimes
	Frais   Centimes
	Total   Centimes // ce qui quitte la caisse, ou ce qui y entre
	// La valeur de toutes les actions, avant et après.
	Avant, Apres Centimes
}

// Limite dit ce qui empêche un ordre d'être plus grand.
type Limite string

const (
	LimiteJour         Limite = "jour"         // ce qui s'échange en une journée
	LimiteMoitie       Limite = "moitie"       // ce que le joueur peut avoir d'une maison
	LimiteCaisse       Limite = "caisse"       // ce qu'il peut payer
	LimitePortefeuille Limite = "portefeuille" // ce qu'il a à vendre
)

// Limites les donne toutes.
var Limites = []Limite{LimiteJour, LimiteMoitie, LimiteCaisse, LimitePortefeuille}

// Les refus de la bourse.
var (
	ErrCotation = errors.New("cette maison n'est pas en bourse")
	ErrActions  = errors.New("il faut au moins une action")
	ErrMoitie   = errors.New("le public ne vous laisse pas dépasser cette part d'une maison")
	ErrVolume   = errors.New("il ne s'échange pas autant d'actions en un jour")
	ErrSansElle = errors.New("vous n'avez pas autant d'actions de cette maison")
)

// sortDeLaBourse donne un hasard à part de tous les autres (décision 0028).
func sortDeLaBourse(graine uint64) uint64 { return graine ^ 0x6a09e667f3bcc909 }

// OuvrirLaBourse prépare une partie commencée avant elle : les comptes des concurrents partent de ce soir, rien n'est inventé sur leur passé.
func (m *Monde) OuvrirLaBourse() {
	m.SortBourse = sortDeLaBourse(m.Graine)
	m.ouvrirLesComptes(m.Jour)
}

// ouvrirLesComptes commence à compter pour les concurrents qui ont un bâtiment.
func (m *Monde) ouvrirLesComptes(debut int) {
	for _, a := range m.Maisons {
		if !a.Joueur && !a.Faillite && len(a.Batiments) > 0 && m.cotation(a.Id) == nil {
			m.Cotations = append(m.Cotations, Cotation{Maison: a.Id, Debut: debut})
		}
	}
}

func (m *Monde) cotation(maison string) *Cotation {
	for i := range m.Cotations {
		if m.Cotations[i].Maison == maison {
			return &m.Cotations[i]
		}
	}
	return nil
}

func (x Cotation) copie() Cotation {
	x.Porteurs, x.Publications = slices.Clone(x.Porteurs), slices.Clone(x.Publications)
	x.Cours, x.Mouvements = slices.Clone(x.Cours), slices.Clone(x.Mouvements)
	return x
}

// Cotee dit si la maison est entrée en bourse.
func (x Cotation) Cotee() bool { return len(x.Publications) > 0 }

// Public est le nombre d'actions que personne d'autre n'a.
func (x Cotation) Public() int {
	reste := x.Actions - x.Fondateur
	for _, p := range x.Porteurs {
		reste -= p.Actions
	}
	return reste
}

// Porteur donne ce qu'une maison a d'elle, peut-être rien.
func (x Cotation) Porteur(maison string) Porteur {
	for _, p := range x.Porteurs {
		if p.Maison == maison {
			return p
		}
	}
	return Porteur{Maison: maison}
}

// ParAction ramène à une action une somme qui vaut pour toutes, au centime le plus proche.
func (x Cotation) ParAction(total Centimes) Centimes {
	n := Centimes(max(1, x.Actions))
	if total < 0 {
		return -((-total + n/2) / n)
	}
	return (total + n/2) / n
}

// ValeurDe est celle de tant d'actions, au cours du soir.
func (x Cotation) ValeurDe(actions int) Centimes {
	return Centimes(float64(x.Valeur) * float64(actions) / float64(max(1, x.Actions)))
}

// PartDuResultat est ce que les années de résultat comptent dans la valeur. Une perte ne retire rien : la maison vaut au moins ce qu'elle possède.
func (b Bourse) PartDuResultat(p Publication) Centimes {
	return max(0, p.Resultat) * Centimes(b.Annees*joursDeLAnnee) / Centimes(max(1, p.Jours))
}

// Possede est la caisse et les bâtiments, moins la dette.
func (p Publication) Possede() Centimes { return p.Caisse + p.Batiments - p.Dette }

// Estimer donne la valeur que rejoint le cours, d'après les seuls comptes publiés. Une action vaut toujours un centime, sauf après une faillite.
func (b Bourse) Estimer(x Cotation) Centimes {
	p := x.Publications[len(x.Publications)-1]
	return max(Centimes(x.Actions), p.Possede()+b.PartDuResultat(p))
}

// Prochaine est le jour de la prochaine publication d'une maison.
func (b Bourse) Prochaine(x Cotation) int { return x.Debut + b.Publication }

// coter vit la journée de la bourse, une fois tous les comptes faits : les publications, puis les cours.
func (m *Monde) coter(c Catalogue) {
	b := c.Bourse
	if b == (Bourse{}) {
		return
	}
	for i := range m.Cotations {
		x := &m.Cotations[i]
		a := m.maison(x.Maison)
		x.Echangees = 0
		if a.Faillite {
			m.radier(a, x)
			continue
		}
		x.Resultat += a.Ventes - a.Depenses
		publie, veille := m.Jour >= b.Prochaine(*x), x.Valeur
		if publie {
			m.publier(c, a, x)
		}
		if !x.Cotee() {
			continue
		}
		if publie && len(x.Publications) == 1 {
			x.Valeur = b.Estimer(*x)
		} else {
			var tirage float64
			tirage, m.SortBourse = Tirer(m.SortBourse)
			x.Valeur += (b.Estimer(*x) - x.Valeur) * Centimes(b.Approche) / 100
			x.Valeur = max(Centimes(x.Actions), Centimes(math.Round(float64(x.Valeur)*(1+float64(b.Hasard)/tauxEntier*(2*tirage-1)))))
		}
		if publie {
			p := &x.Publications[len(x.Publications)-1]
			p.Avant, p.Apres = veille, x.Valeur
		}
		x.noterLeCours(m.Jour)
	}
	m.ouvrirLesComptes(m.Jour) // celles qui viennent d'arriver
}

// noterLeCours garde le cours du soir, et ne laisse au-delà d'un an qu'un cours par semaine, et ceux des jours de publication.
func (x *Cotation) noterLeCours(jour int) {
	x.Cours = append(x.Cours, Cours{Jour: jour, Valeur: x.Valeur})
	vieux := jour - joursDeCours
	if vieux%7 != 0 && !slices.ContainsFunc(x.Publications, func(p Publication) bool { return p.Jour == vieux }) {
		x.Cours = slices.DeleteFunc(x.Cours, func(y Cours) bool { return y.Jour == vieux })
	}
}

// publier ouvre les comptes d'une maison, et verse son dividende. La première fois, elle entre en bourse.
func (m *Monde) publier(c Catalogue, a *Maison, x *Cotation) {
	b := c.Bourse
	p := Publication{Jour: m.Jour, Jours: m.Jour - x.Debut, Resultat: x.Resultat, Dette: a.Dette()}
	if !x.Cotee() {
		x.Actions = b.Actions
		x.Fondateur = b.Actions * b.Fondateur / 100
		m.noter("Bourse : %s entre en bourse, avec un résultat de %v en %d jours.", a.Nom, p.Resultat, p.Jours)
	} else {
		p.Dividende = m.verser(c, a, x)
		m.noter("Bourse : %s publie un résultat de %v en %d jours, et verse %v par action.", a.Nom, p.Resultat, p.Jours, x.ParAction(p.Dividende))
	}
	p.Caisse = a.Tresorerie
	for _, batiment := range a.Batiments {
		p.Batiments += m.PrixDeRevente(c, batiment)
	}
	x.Publications = append(x.Publications, p)
	x.Debut, x.Resultat = m.Jour, 0
}

// verser paie le dividende. La part du fondateur reste dans la maison, et ce que les divisions laissent va au public. Rien ne se verse à découvert.
func (m *Monde) verser(c Catalogue, a *Maison, x *Cotation) Centimes {
	total := min(max(0, x.Resultat)*Centimes(c.Bourse.Dividende)/100, max(0, a.Tresorerie))
	part := func(actions int) Centimes { return total * Centimes(actions) / Centimes(x.Actions) }
	a.Tresorerie -= total - part(x.Fondateur)
	for i := range x.Porteurs {
		p := &x.Porteurs[i]
		recu, porteur := part(p.Actions), m.maison(p.Maison)
		p.Dividendes += recu
		porteur.Tresorerie += recu
		porteur.Place -= recu
		if porteur.Joueur {
			m.noter("Bourse : vos %d actions de %s vous rapportent %v.", p.Actions, a.Nom, recu)
		}
	}
	return total
}

// radier sort de la bourse une maison en faillite : ses actions ne valent plus rien.
func (m *Monde) radier(a *Maison, x *Cotation) {
	if !x.Cotee() || x.Valeur == 0 {
		return
	}
	x.Valeur = 0
	x.noterLeCours(m.Jour)
	for _, p := range x.Porteurs {
		if p.Maison == m.Carte.joueur() {
			m.noter("Bourse : vos %d actions de %s ne valent plus rien.", p.Actions, a.Nom)
		}
	}
}

// Chiffrer dit ce que coûte ou rapporte un ordre. Chaque action achetée fait monter le cours de la suivante, et une vente fait le chemin inverse : l'aller
// et retour ne coûte que les frais et les arrondis, toujours contre celui qui ordonne.
func (b Bourse) Chiffrer(x Cotation, actions int) Ordre {
	pente := math.Log1p(float64(b.Poussee) / tauxEntier)
	facteur := math.Exp(pente * 100 * float64(actions) / float64(x.Actions))
	somme := float64(x.Valeur) / 100 * (facteur - 1) / pente
	o := Ordre{Actions: actions, Avant: x.Valeur, Apres: max(1, Centimes(math.Round(float64(x.Valeur)*facteur)))}
	if actions > 0 {
		o.Montant = Centimes(math.Ceil(somme))
	} else {
		o.Montant = Centimes(math.Floor(-somme))
	}
	o.Frais = (o.Montant*Centimes(b.Frais) + tauxEntier - 1) / tauxEntier
	o.Total = o.Montant + o.Frais
	if actions < 0 {
		o.Total = max(0, o.Montant-o.Frais)
	}
	return o
}

// ParJourAuPlus est ce qui s'échange d'une maison en une journée.
func (b Bourse) ParJourAuPlus(x Cotation) int { return x.Actions * b.ParJour / 100 }

// Passer chiffre un ordre du joueur sans le donner. Un refus vient avec les chiffres, quand la maison est cotée.
func (m Monde) Passer(c Catalogue, maison string, actions int) (Ordre, error) {
	b, x, a := c.Bourse, m.cotation(maison), m.maison(m.Carte.joueur())
	if b == (Bourse{}) || x == nil || !x.Cotee() || x.Valeur == 0 {
		return Ordre{}, ErrCotation
	}
	if actions == 0 || actions > x.Actions || actions < -x.Actions {
		return Ordre{}, ErrActions
	}
	o, tenues, moitie := b.Chiffrer(*x, actions), x.Porteur(a.Id).Actions, x.Actions*b.Plafond/100
	libres := max(0, b.ParJourAuPlus(*x)-x.Echangees)
	switch {
	case -actions > tenues:
		return o, fmt.Errorf("%w : vous en avez %d", ErrSansElle, tenues)
	case actions > 0 && tenues+actions > moitie:
		return o, fmt.Errorf("%w : c'est %d %% au plus, et vous pouvez encore en acheter %d", ErrMoitie, b.Plafond, max(0, moitie-tenues))
	case max(actions, -actions) > libres:
		return o, fmt.Errorf("%w : encore %d aujourd'hui, sur %d", ErrVolume, libres, b.ParJourAuPlus(*x))
	case actions > 0 && o.Total > a.Tresorerie:
		return o, ErrArgent
	}
	return o, nil
}

// AuPlus donne le plus grand ordre possible aujourd'hui, et ce qui l'arrête.
func (m Monde) AuPlus(c Catalogue, maison string, vente bool) (actions int, limite Limite) {
	b, x, a := c.Bourse, m.cotation(maison), m.maison(m.Carte.joueur())
	if b == (Bourse{}) || x == nil || !x.Cotee() || x.Valeur == 0 {
		return 0, LimiteJour
	}
	tenues := x.Porteur(a.Id).Actions
	actions, limite = max(0, b.ParJourAuPlus(*x)-x.Echangees), LimiteJour
	if vente {
		if tenues <= actions {
			return tenues, LimitePortefeuille
		}
		return actions, limite
	}
	if reste := max(0, x.Actions*b.Plafond/100-tenues); reste <= actions {
		actions, limite = reste, LimiteMoitie
	}
	// Le premier nombre trop cher, moins un.
	if possible := sort.Search(actions, func(n int) bool { return b.Chiffrer(*x, n+1).Total > a.Tresorerie }); possible < actions {
		actions, limite = possible, LimiteCaisse
	}
	return actions, limite
}

// Echanger achète des actions au public, ou lui en vend si le nombre est négatif.
func Echanger(c Catalogue, avant Monde, maison string, actions int) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	o, err := avant.Passer(c, maison, actions)
	if err != nil {
		return avant, err
	}
	m := avant.Copie()
	a, x, nom := m.maison(m.Carte.joueur()), m.cotation(maison), m.maison(maison).Nom
	x.Echangees += max(actions, -actions)
	x.Valeur = o.Apres
	x.Cours[len(x.Cours)-1].Valeur = o.Apres
	i := slices.IndexFunc(x.Porteurs, func(p Porteur) bool { return p.Maison == a.Id })
	if i < 0 {
		i = len(x.Porteurs)
		x.Porteurs = append(x.Porteurs, Porteur{Maison: a.Id})
	}
	p := &x.Porteurs[i]
	if actions > 0 {
		a.placer(o.Total)
		p.Actions += actions
		p.Paye += o.Total
		m.noter("Bourse : vous achetez %s de %s, pour %v.", compterLesActions(actions), nom, o.Total)
	} else {
		a.placer(-o.Total)
		vendues, tenues := Centimes(-actions), Centimes(p.Actions)
		cout, recus := p.Paye*vendues/tenues, p.Dividendes*vendues/tenues
		p.Actions += actions
		p.Paye -= cout
		p.Dividendes -= recus
		ecart, sens := o.Total-cout, "plus"
		if ecart < 0 {
			ecart, sens = -ecart, "moins"
		}
		m.noter("Bourse : vous vendez %s de %s, pour %v : %v de %s qu'à l'achat.", compterLesActions(-actions), nom, o.Total, ecart, sens)
		if p.Actions == 0 {
			x.Porteurs = slices.Delete(x.Porteurs, i, i+1)
		}
	}
	x.retenir(Mouvement{Jour: m.Jour, Maison: a.Id, Actions: actions, Montant: o.Total, Avant: o.Avant, Apres: o.Apres})
	return m, nil
}

// placer met de l'argent en actions. Ce n'est ni une dépense ni une vente de la journée, et le résultat n'en dépend pas.
func (a *Maison) placer(montant Centimes) {
	a.Tresorerie -= montant
	a.Place += montant
}

// retenir garde un ordre, avec ceux du même jour et du même sens.
func (x *Cotation) retenir(n Mouvement) {
	if i := len(x.Mouvements) - 1; i >= 0 {
		if d := &x.Mouvements[i]; d.Jour == n.Jour && d.Maison == n.Maison && (d.Actions > 0) == (n.Actions > 0) {
			d.Actions += n.Actions
			d.Montant += n.Montant
			d.Apres = n.Apres
			return
		}
	}
	x.Mouvements = append(x.Mouvements, n)
	if trop := len(x.Mouvements) - mouvementsGardes; trop > 0 {
		x.Mouvements = x.Mouvements[trop:]
	}
}

func compterLesActions(n int) string {
	if n == 1 {
		return "1 action"
	}
	return fmt.Sprintf("%d actions", n)
}

func (b Bourse) verifier() error {
	if b == (Bourse{}) {
		return nil
	}
	pourcentage := func(n int) bool { return n >= 0 && n <= 100 }
	switch {
	case b.Actions < 100 || b.Actions%100 != 0:
		return errors.New("bourse : il faut un nombre d'actions par centaines")
	case b.Publication < 1 || b.Annees < 0:
		return errors.New("bourse : il faut au moins un jour entre deux publications, et un nombre d'années positif ou nul")
	case !pourcentage(b.Fondateur) || !pourcentage(b.Approche) || !pourcentage(b.Dividende):
		return errors.New("bourse : fondateur, approche et dividende vont de 0 à 100")
	case b.ParJour < 1 || b.ParJour > 100 || b.Plafond < 1 || b.Plafond > 100-b.Fondateur:
		return errors.New("bourse : par_jour va de 1 à 100, et plafond de 1 à ce que laisse le fondateur")
	case b.Hasard < 0 || b.Hasard >= tauxEntier || b.Frais < 0 || b.Frais > tauxEntier:
		return errors.New("bourse : hasard et frais vont de 0 à 100")
	case b.Poussee <= 0 || b.Poussee > tauxEntier:
		return errors.New("bourse : la poussée est positive, et de 100 au plus")
	}
	return nil
}
