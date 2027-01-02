package domaine

import (
	"cmp"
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

// Bourse dit comment se fixe le cours d'une maison, et ce que l'on peut faire de ses actions (décisions 0028 et 0032). Nulle, personne n'est coté.
type Bourse struct {
	Actions     int // par maison, à son entrée
	Fondateur   int // en pourcentage : ce que garde celui d'un concurrent
	Publication int // jours entre deux résultats publiés, et au moins entre deux émissions
	Demarrage   int // jours qu'un concurrent passe dans la partie avant que ses comptes commencent : il remplit ses réserves, et son résultat ne dit rien
	Annees      int // de résultat comptées dans la valeur
	Approche    int // en pourcentage de l'écart entre le cours et la valeur, chaque jour
	ParJour     int // en pourcentage d'une maison, achats et ventes ensemble
	Dividende   int // en pourcentage du résultat publié, tant que le joueur ne le choisit pas
	Emission    int // en pourcentage des actions : ce que le joueur peut créer d'un coup
	Absorption  int // en pourcentage d'une maison : la part qui permet de l'absorber
	Prime       int // en pourcentage au-dessus du cours : ce que demandent un fondateur, puis les derniers actionnaires
	// Alertes sont les parts de sa maison, en pourcentage, où le joueur est averti de ce qu'un rival a.
	Alertes [2]int
	// En centièmes de pour cent : ce que le cours bouge au plus par hasard chaque jour, ce que coûte un ordre, et ce que gagne le cours pour chaque
	// pour cent acheté.
	Hasard, Frais, Poussee int
}

// Cotation est une maison vue de la bourse. Un concurrent est coté à partir de sa première publication, et le joueur quand il le veut.
type Cotation struct {
	Maison string
	// Debut est le soir où ses comptes en cours ont commencé, et Resultat ce qu'ils donnent depuis : un secret jusqu'à la publication. Avant la première, Debut
	// est le soir de son arrivée, et ses comptes commencent après son démarrage.
	Debut    int
	Resultat Centimes
	// Actions est leur nombre en tout. Le fondateur et les porteurs ont les leurs, le reste est au public. Le joueur est le fondateur de sa maison.
	Actions, Fondateur int
	Porteurs           []Porteur
	// Dividende est ce que le joueur a choisi d'en verser, en pourcentage du résultat. Il ne compte que pour sa maison et pour ses filiales.
	Dividende int
	// Emission est le jour de la dernière, nul sans aucune. Leve est ce que le public a payé d'actions neuves depuis la dernière publication, moins ce que des
	// rachats lui ont rendu : tout le monde le sait, et la valeur en tient compte. Apport est le même compte depuis l'entrée, dividendes déduits.
	Emission     int
	Leve, Apport Centimes
	// Partages dit à qui est la maison du joueur, d'un changement au suivant. Il est vide pour les autres.
	Partages []Partage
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
	Titres    Centimes // ce que valent ce soir-là les actions qu'elle a des autres
	Dette     Centimes
	Dividende Centimes // pour toutes les actions, celles du fondateur comprises
	Actions   int      // leur nombre quand il est versé
	// La valeur de toutes les actions la veille, nulle le jour de l'entrée, et ce soir-là.
	Avant, Apres Centimes
}

// Cours est la valeur de toutes les actions un soir, et leur nombre ce soir-là.
type Cours struct {
	Jour    int
	Valeur  Centimes
	Actions int
}

// Mouvement réunit les ordres d'une maison dans la même journée et le même sens. Sur ses propres actions, un achat les fait disparaître, et une vente en crée.
type Mouvement struct {
	Jour    int
	Maison  string
	Actions int      // négatif pour une vente
	Montant Centimes // payé ou reçu, frais compris
	// La valeur des actions d'avant l'ordre, avant et après lui.
	Avant, Apres Centimes
}

// Ordre est un achat ou une vente, chiffré.
type Ordre struct {
	Actions int // négatif pour une vente
	Montant Centimes
	Frais   Centimes
	Total   Centimes // ce qui quitte la caisse, ou ce qui y entre
	// La valeur des actions d'avant l'ordre, avant et après lui.
	Avant, Apres Centimes
}

// Limite dit ce qui empêche un ordre d'être plus grand.
type Limite string

const (
	LimiteJour         Limite = "jour"         // ce qui s'échange en une journée
	LimitePublic       Limite = "public"       // ce que le public a encore
	LimiteFondateur    Limite = "fondateur"    // ce que le fondateur a encore
	LimiteCaisse       Limite = "caisse"       // ce que le joueur peut payer
	LimitePortefeuille Limite = "portefeuille" // ce qu'il a à vendre
	LimiteEmission     Limite = "emission"     // ce qu'il peut créer d'un coup
	LimiteTrimestre    Limite = "trimestre"    // sa dernière émission est trop récente
	LimiteRival        Limite = "rival"        // un rachat plus grand donnerait plus de la moitié de sa maison à un rival
)

// Limites les donne toutes.
var Limites = []Limite{LimiteJour, LimitePublic, LimiteFondateur, LimiteCaisse, LimitePortefeuille, LimiteEmission, LimiteTrimestre, LimiteRival}

// Les refus de la bourse.
var (
	ErrCotation = errors.New("cette maison n'est pas en bourse")
	ErrActions  = errors.New("il faut au moins une action")
	ErrPublic   = errors.New("le public n'a pas autant d'actions à vendre")
	ErrVolume   = errors.New("il ne s'échange pas autant d'actions en un jour")
	ErrSansElle = errors.New("vous n'avez pas autant d'actions de cette maison")
)

// Bourse donne les règles de la bourse sur cette map, nulles si elle y est fermée.
func (m Monde) Bourse(c Catalogue) Bourse {
	if m.Carte.SansBourse {
		return Bourse{}
	}
	return c.Bourse
}

// sortDeLaBourse donne un hasard à part de tous les autres (décision 0028).
func sortDeLaBourse(graine uint64) uint64 { return graine ^ 0x6a09e667f3bcc909 }

// OuvrirLaBourse prépare une partie commencée avant elle : les concurrents y arrivent ce soir, rien n'est inventé sur leur passé.
func (m *Monde) OuvrirLaBourse() {
	m.SortBourse = sortDeLaBourse(m.Graine)
	m.ouvrirLesComptes(m.Jour)
}

// CompterLesActions complète une partie d'avant la décision 0032 : le nombre d'actions d'une maison n'y avait jamais changé.
func (m *Monde) CompterLesActions() {
	for i := range m.Cotations {
		x := &m.Cotations[i]
		for j := range x.Cours {
			x.Cours[j].Actions = x.Actions
		}
		for j := range x.Publications {
			x.Publications[j].Actions = x.Actions
		}
	}
}

// ouvrirLesComptes commence à compter pour les concurrents qui ont un bâtiment.
func (m *Monde) ouvrirLesComptes(debut int) {
	if m.Carte.SansBourse {
		return
	}
	for _, a := range m.Maisons {
		if !a.Joueur && !a.HorsJeu() && len(a.Batiments) > 0 && m.cotation(a.Id) == nil {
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
	x.Partages = slices.Clone(x.Partages)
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

// parAction ramène à une action une somme qui vaut pour toutes, au centime le plus proche.
func parAction(total Centimes, actions int) Centimes {
	n := Centimes(max(1, actions))
	if total < 0 {
		return -((-total + n/2) / n)
	}
	return (total + n/2) / n
}

// ParAction ramène une somme à une action, avec leur nombre d'aujourd'hui.
func (x Cotation) ParAction(total Centimes) Centimes { return parAction(total, x.Actions) }

// ParAction est le dividende qu'a reçu chaque action.
func (p Publication) ParAction() Centimes { return parAction(p.Dividende, p.Actions) }

// ParAction ramène une somme à une action, avec leur nombre de ce soir-là.
func (y Cours) ParAction(total Centimes) Centimes { return parAction(total, y.Actions) }

// PourLaMoitie est ce qui manque à celui qui a tant d'actions pour en avoir plus de la moitié. À 0, la maison est à lui.
func (x Cotation) PourLaMoitie(actions int) int { return max(0, x.Actions/2+1-actions) }

// LeveEntre est ce que le public a payé d'actions neuves ces jours-là, compris, moins ce que des rachats lui ont rendu.
func (x Cotation) LeveEntre(debut, fin int) (leve Centimes) {
	for _, o := range x.Mouvements {
		if o.Maison != x.Maison || o.Jour < debut || o.Jour > fin {
			continue
		}
		if o.Actions < 0 {
			leve += o.Montant
		} else {
			leve -= o.Montant
		}
	}
	return leve
}

// ValeurDe est celle de tant d'actions, au cours du soir.
func (x Cotation) ValeurDe(actions int) Centimes {
	return Centimes(float64(x.Valeur) * float64(actions) / float64(max(1, x.Actions)))
}

// PartDuResultat est ce que les années de résultat comptent dans la valeur. Une perte ne retire rien : la maison vaut au moins ce qu'elle possède.
func (b Bourse) PartDuResultat(p Publication) Centimes {
	return max(0, p.Resultat) * Centimes(b.Annees*joursDeLAnnee) / Centimes(max(1, p.Jours))
}

// Possede est la caisse, les bâtiments et les actions des autres, moins la dette.
func (p Publication) Possede() Centimes { return p.Caisse + p.Batiments + p.Titres - p.Dette }

// Estimer donne la valeur que rejoint le cours, d'après les seuls comptes publiés et l'argent que le public a mis ou repris depuis. Une action vaut toujours un
// centime, sauf après une faillite.
func (b Bourse) Estimer(x Cotation) Centimes {
	p := x.Publications[len(x.Publications)-1]
	return max(Centimes(x.Actions), p.Possede()+x.Leve+b.PartDuResultat(p))
}

// ouverture est le soir où commencent les comptes de sa prochaine publication.
func (b Bourse) ouverture(x Cotation) int {
	if x.Cotee() {
		return x.Debut
	}
	return x.Debut + b.Demarrage
}

// Prochaine est le jour de la prochaine publication d'une maison.
func (b Bourse) Prochaine(x Cotation) int { return b.ouverture(x) + b.Publication }

// coter vit la journée de la bourse, une fois tous les comptes faits : les publications, puis les cours.
func (m *Monde) coter(c Catalogue) {
	b := m.Bourse(c)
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
		if m.Jour > b.ouverture(*x) {
			x.Resultat += a.Ventes - a.Depenses
		} else {
			x.Resultat = 0 // son démarrage ne compte pas, même commencé avant que cette règle existe
		}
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
	x.Cours = append(x.Cours, Cours{Jour: jour, Valeur: x.Valeur, Actions: x.Actions})
	vieux := jour - joursDeCours
	if vieux%7 != 0 && !slices.ContainsFunc(x.Publications, func(p Publication) bool { return p.Jour == vieux }) {
		x.Cours = slices.DeleteFunc(x.Cours, func(y Cours) bool { return y.Jour == vieux })
	}
}

// publier ouvre les comptes d'une maison, et verse son dividende. La première fois, elle entre en bourse.
func (m *Monde) publier(c Catalogue, a *Maison, x *Cotation) {
	b, resultat, jours, dividende := c.Bourse, x.Resultat, m.Jour-c.Bourse.ouverture(*x), Centimes(0)
	if !x.Cotee() {
		x.Actions = b.Actions
		x.Fondateur = b.Actions * b.Fondateur / 100
		m.noter("Bourse : %s entre en bourse, avec un résultat de %v en %d jours.", a.Nom, resultat, jours)
	} else {
		dividende = m.verser(c, a, x)
		qui, verbe := a.Nom+" publie", "verse"
		if a.Joueur {
			qui, verbe = "vous publiez", "versez"
		}
		m.noter("Bourse : %s un résultat de %v en %d jours, et %s %v par action.", qui, resultat, jours, verbe, x.ParAction(dividende))
	}
	p := m.dresser(c, a, jours, resultat)
	p.Dividende, p.Actions = dividende, x.Actions
	x.Publications = append(x.Publications, p)
	x.Debut, x.Resultat, x.Leve = m.Jour, 0, 0
}

// dresser fait les comptes qu'une maison publie ce soir.
func (m *Monde) dresser(c Catalogue, a *Maison, jours int, resultat Centimes) Publication {
	p := Publication{Jour: m.Jour, Jours: jours, Resultat: resultat, Caisse: a.Tresorerie, Dette: a.Dette()}
	for _, batiment := range a.Batiments {
		p.Batiments += m.PrixDeRevente(c, batiment)
	}
	for _, x := range m.Cotations {
		p.Titres += x.ValeurDe(x.Porteur(a.Id).Actions)
	}
	return p
}

// verser paie le dividende. La part du fondateur reste dans la maison, et ce que les divisions laissent va au public. Rien ne se verse à découvert.
func (m *Monde) verser(c Catalogue, a *Maison, x *Cotation) Centimes {
	total := min(max(0, x.Resultat)*Centimes(m.Dividende(c, *x))/100, max(0, a.Tresorerie))
	part := func(actions int) Centimes { return total * Centimes(actions) / Centimes(x.Actions) }
	sorti := total - part(x.Fondateur)
	a.Tresorerie -= sorti
	a.Leve -= sorti
	x.Apport -= sorti
	for i := range x.Porteurs {
		p := &x.Porteurs[i]
		recu, porteur := part(p.Actions), m.maison(p.Maison)
		p.Dividendes += recu
		porteur.placer(-recu)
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

// borne est le plus grand ordre que permet une règle, et ce qu'elle répond à un plus grand.
type borne struct {
	actions int
	limite  Limite
	refus   error
}

// bornes donne celles d'un ordre du joueur avec le public, hors de sa caisse. Sur sa propre maison, un achat est un rachat, et une vente une émission.
func (m Monde) bornes(b Bourse, x Cotation, vente bool) []borne {
	joueur, public := m.Carte.joueur(), x.Public()
	libres := max(0, b.ParJourAuPlus(x)-x.Echangees)
	aVendre := borne{public, LimitePublic, fmt.Errorf("%w : il en a %d", ErrPublic, public)}
	duJour := borne{libres, LimiteJour, fmt.Errorf("%w : encore %d aujourd'hui, sur %d", ErrVolume, libres, b.ParJourAuPlus(x))}
	switch {
	case x.Maison == joueur && vente:
		return m.bornesDuneEmission(b, x)
	case x.Maison == joueur:
		return []borne{m.borneDuRival(x), aVendre, duJour}
	case vente:
		tenues := x.Porteur(joueur).Actions
		return []borne{{tenues, LimitePortefeuille, fmt.Errorf("%w : vous en avez %d", ErrSansElle, tenues)}, duJour}
	}
	return []borne{aVendre, duJour}
}

// enBourse donne une maison dont les actions s'échangent, ou rien.
func (m Monde) enBourse(c Catalogue, maison string) *Cotation {
	x := m.cotation(maison)
	if m.Bourse(c) == (Bourse{}) || x == nil || !x.Cotee() || x.Valeur == 0 {
		return nil
	}
	return x
}

// Passer chiffre un ordre du joueur avec le public, sans le donner. Un refus vient avec les chiffres, quand la maison est cotée.
func (m Monde) Passer(c Catalogue, maison string, actions int) (Ordre, error) {
	b, x := c.Bourse, m.enBourse(c, maison)
	if x == nil {
		return Ordre{}, ErrCotation
	}
	if actions == 0 || actions > x.Actions || actions < -x.Actions {
		return Ordre{}, ErrActions
	}
	o := b.Chiffrer(*x, actions)
	for _, y := range m.bornes(b, *x, actions < 0) {
		if max(actions, -actions) > y.actions {
			return o, y.refus
		}
	}
	if actions > 0 && o.Total > m.maison(m.Carte.joueur()).Tresorerie {
		return o, ErrArgent
	}
	return o, nil
}

// AuPlus donne le plus grand ordre possible aujourd'hui avec le public, et ce qui l'arrête.
func (m Monde) AuPlus(c Catalogue, maison string, vente bool) (actions int, limite Limite) {
	b, x := c.Bourse, m.enBourse(c, maison)
	if x == nil {
		return 0, LimiteJour
	}
	actions, limite = laPlusPetite(m.bornes(b, *x, vente))
	if vente {
		return actions, limite
	}
	return m.payables(actions, limite, func(n int) Centimes { return b.Chiffrer(*x, n).Total })
}

// laPlusPetite est la borne qui arrête un ordre. À égalité, c'est la première.
func laPlusPetite(bornes []borne) (actions int, limite Limite) {
	y := slices.MinFunc(bornes, func(x, y borne) int { return cmp.Compare(x.actions, y.actions) })
	return max(0, y.actions), y.limite
}

// payables réduit un achat du joueur à ce que sa caisse permet : le premier nombre trop cher, moins un.
func (m Monde) payables(actions int, limite Limite, cout func(int) Centimes) (int, Limite) {
	caisse := m.maison(m.Carte.joueur()).Tresorerie
	if n := sort.Search(actions, func(n int) bool { return cout(n+1) > caisse }); n < actions {
		return n, LimiteCaisse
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
	switch {
	case maison == a.Id:
		m.changerLeCapital(c, a, x, o)
	case actions > 0:
		m.prendre(c, a, x, o)
		m.noter("Bourse : vous achetez %s de %s, pour %v.", compterLesActions(actions), nom, o.Total)
	default:
		cout := m.ceder(a, x, o)
		ecart, sens := o.Total-cout, "plus"
		if ecart < 0 {
			ecart, sens = -ecart, "moins"
		}
		m.noter("Bourse : vous vendez %s de %s, pour %v : %v de %s qu'à l'achat.", compterLesActions(-actions), nom, o.Total, ecart, sens)
	}
	return m, nil
}

// prendre achète des actions pour une maison, la même chose pour le joueur et pour un concurrent.
func (m *Monde) prendre(c Catalogue, a *Maison, x *Cotation, o Ordre) {
	i := slices.IndexFunc(x.Porteurs, func(p Porteur) bool { return p.Maison == a.Id })
	if i < 0 {
		i = len(x.Porteurs)
		x.Porteurs = append(x.Porteurs, Porteur{Maison: a.Id})
	}
	filiale := m.Filiale(x.Maison)
	a.placer(o.Total)
	x.Porteurs[i].Actions += o.Actions
	x.Porteurs[i].Paye += o.Total
	if !filiale && m.Filiale(x.Maison) {
		x.Dividende = c.Bourse.Dividende // il continue, jusqu'à ce que le joueur en choisisse un autre
	}
	x.bouger(m.Jour, a.Id, o)
}

// ceder vend des actions d'une maison au public, et dit ce qu'elles avaient coûté.
func (m *Monde) ceder(a *Maison, x *Cotation, o Ordre) (cout Centimes) {
	i := slices.IndexFunc(x.Porteurs, func(p Porteur) bool { return p.Maison == a.Id })
	p := &x.Porteurs[i]
	vendues, tenues := Centimes(-o.Actions), Centimes(p.Actions)
	cout = p.Paye * vendues / tenues
	a.placer(-o.Total)
	p.Dividendes -= p.Dividendes * vendues / tenues
	p.Paye -= cout
	p.Actions += o.Actions
	if p.Actions == 0 {
		x.Porteurs = slices.Delete(x.Porteurs, i, i+1)
	}
	x.bouger(m.Jour, a.Id, o)
	return cout
}

// bouger met le cours à ce que donne un ordre avec le public. Quand une maison change le nombre de ses propres actions, chacune vaut ce cours : la valeur de
// toutes suit leur nombre.
func (x *Cotation) bouger(jour int, maison string, o Ordre) {
	x.Echangees += max(o.Actions, -o.Actions)
	x.Valeur = o.Apres
	if maison == x.Maison {
		x.Valeur = Centimes(math.Round(float64(o.Apres) * float64(x.Actions-o.Actions) / float64(x.Actions)))
		x.Actions -= o.Actions
	}
	soir := &x.Cours[len(x.Cours)-1]
	soir.Valeur, soir.Actions = x.Valeur, x.Actions
	x.retenir(Mouvement{Jour: jour, Maison: maison, Actions: o.Actions, Montant: o.Total, Avant: o.Avant, Apres: o.Apres})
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
			d.Apres = Centimes(math.Round(float64(d.Apres) * float64(n.Apres) / float64(n.Avant))) // entre les deux, le nombre d'actions a pu changer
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
	case b.Publication < 1 || b.Annees < 0 || b.Demarrage < 0:
		return errors.New("bourse : il faut au moins un jour entre deux publications, et un nombre d'années et un démarrage positifs ou nuls")
	case !pourcentage(b.Fondateur) || !pourcentage(b.Approche) || !pourcentage(b.Dividende):
		return errors.New("bourse : fondateur, approche et dividende vont de 0 à 100")
	case b.ParJour < 1 || b.ParJour > 100 || b.Emission < 1 || b.Emission > 100:
		return errors.New("bourse : par_jour et emission vont de 1 à 100")
	case b.Absorption <= 50 || b.Absorption > 100 || b.Prime < 0:
		return errors.New("bourse : absorption va de 51 à 100, et prime n'est pas négative")
	case b.Alertes[0] < 1 || b.Alertes[1] <= b.Alertes[0] || b.Alertes[1] > 50:
		return errors.New("bourse : il faut deux alertes, la plus petite d'abord, de 1 à 50")
	case b.Hasard < 0 || b.Hasard >= tauxEntier || b.Frais < 0 || b.Frais > tauxEntier:
		return errors.New("bourse : hasard et frais vont de 0 à 100")
	case b.Poussee <= 0 || b.Poussee > tauxEntier:
		return errors.New("bourse : la poussée est positive, et de 100 au plus")
	}
	return nil
}
