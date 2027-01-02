package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// chezMoi joue jusqu'à l'entrée du concurrent, puis met aussi la maison du joueur en bourse. Elle est la seconde cotée.
func chezMoi(t *testing.T, c Catalogue) Monde {
	t.Helper()
	m := reussir(t)(EntrerEnBourse(c, enBourse(c)))
	if x := m.Cotations[1]; x.Maison != "joueur" || x.Fondateur != x.Actions || x.Public() != 0 || len(x.Porteurs) != 0 {
		t.Fatalf("%+v", x)
	}
	return m
}

// donner met des actions du joueur entre les mains du concurrent, sans passer par la bourse.
func donner(m *Monde, maison string, actions int) {
	x := m.cotation("joueur")
	x.retirer(maison)
	x.Porteurs = append(x.Porteurs, Porteur{Maison: maison, Actions: actions})
	x.partager(m.Jour)
}

func part(x Cotation, actions int) float64 { return float64(actions) / float64(x.Actions) }

func TestLeJoueurEntreEnBourseQuandIlLeVeut(t *testing.T) {
	c := cotee()
	for _, jour := range []int{1, 4, 3 * publierTous} {
		m := NouveauMonde(c, carte, 5)
		m.Maisons[0].Tresorerie = Euros(300_000)
		m = jouer(c, m, jour-1)
		a := m.Maisons[0]
		// La dernière période entière : les jours d'avant la partie ne rapportent rien.
		resultat, batiments := Centimes(0), Centimes(0)
		for _, j := range a.Historique[max(0, len(a.Historique)-publierTous):] {
			resultat += j.Resultat()
		}
		for _, b := range a.Batiments {
			batiments += m.PrixDeRevente(c, b)
		}
		n := reussir(t)(EntrerEnBourse(c, m))
		x := *n.cotation("joueur")
		if attendue := a.Tresorerie + batiments + max(0, resultat)*3*360/publierTous; x.Valeur != attendue || x.Cours[0] != (Cours{m.Jour, attendue, 100_000}) {
			t.Errorf("jour %d : vaut %v, attendu %v", jour, x.Valeur, attendue)
		}
		if x.Fondateur != 100_000 || x.Public() != 0 || n.Maisons[0].Tresorerie != a.Tresorerie || !auJournal(n, "votre maison entre en bourse") || m.cotation("joueur") != nil {
			t.Errorf("jour %d : %+v", jour, x)
		}
		if _, err := EntrerEnBourse(c, n); !errors.Is(err, ErrDejaCotee) {
			t.Errorf("deux fois : %v", err)
		}
		// Ses comptes restent secrets jusqu'à sa publication, une période plus tard.
		if n = jouer(c, n, publierTous-1); len(n.cotation("joueur").Publications) != 1 {
			t.Errorf("jour %d : publié trop tôt", jour)
		}
		if n = Journee(c, n); len(n.cotation("joueur").Publications) != 2 || !auJournal(n, "vous publiez un résultat de") {
			t.Errorf("jour %d : rien n'est publié le jour %d", jour, n.Jour)
		}
	}
}

// Critère : quand une maison émet des actions, sa caisse monte et la part des autres baisse.
func TestUneEmissionRemplitLaCaisseEtReduitLesParts(t *testing.T) {
	c := cotee()
	m := reussir(t)(Echanger(c, chezMoi(t, c), "joueur", -20_000))
	donner(&m, "brumeval", 6_000)
	m = jouer(c, m, publierTous)
	x, caisse := *m.cotation("joueur"), m.Maisons[0].Tresorerie
	o, err := m.Passer(c, "joueur", -24_000)
	if err != nil || o.Total <= 0 || o.Frais <= 0 || o.Total != o.Montant-o.Frais {
		t.Fatalf("%+v, %v", o, err)
	}
	n := reussir(t)(Echanger(c, m, "joueur", -24_000))
	y := *n.cotation("joueur")
	if n.Maisons[0].Tresorerie != caisse+o.Total || n.Maisons[0].Leve != m.Maisons[0].Leve+o.Total || y.Actions != 144_000 || y.Public() != x.Public()+24_000 {
		t.Errorf("caisse %v, attendu %v ; %+v", n.Maisons[0].Tresorerie, caisse+o.Total, y)
	}
	if y.Fondateur != x.Fondateur || part(y, y.Fondateur) >= part(x, x.Fondateur) || y.Porteur("brumeval").Actions != 6_000 || part(y, 6_000) >= part(x, 6_000) {
		t.Errorf("les parts : %+v, puis %+v", x, y)
	}
	// Chaque action se vend moins cher que la précédente, et vaut le même cours que les autres ensuite.
	if y.ParAction(y.Valeur) >= x.ParAction(x.Valeur) || o.Montant >= x.ValeurDe(24_000) || y.Cours[len(y.Cours)-1] != (Cours{m.Jour, y.Valeur, 144_000}) {
		t.Errorf("%v l'action, puis %v ; %v pour 24 000", x.ParAction(x.Valeur), y.ParAction(y.Valeur), o.Montant)
	}
	// L'argent levé est dans la maison : le cours y revient, sans attendre la publication.
	if valeur := c.Bourse.Estimer(y); valeur != c.Bourse.Estimer(x)+o.Total || valeur <= y.Valeur {
		t.Errorf("vaut %v, puis %v", c.Bourse.Estimer(x), valeur)
	}
	if !auJournal(n, "vous émettez 24000 actions") || !auJournal(n, "de 83,33 % à 69,44 %") {
		t.Errorf("%+v", n.Journal)
	}
}

// Une fois par période, et un cinquième de plus au maximum.
func TestUneEmissionALaFois(t *testing.T) {
	c := cotee()
	m := chezMoi(t, c)
	if n, limite := m.AuPlus(c, "joueur", true); n != 20_000 || limite != LimiteEmission {
		t.Errorf("%d, %s", n, limite)
	}
	if n, err := Echanger(c, m, "joueur", -20_001); !errors.Is(err, ErrEmission) || !strings.Contains(err.Error(), "20000 au plus") || !reflect.DeepEqual(n, m) {
		t.Errorf("trop : %v", err)
	}
	signe := m.Jour
	m = reussir(t)(Echanger(c, m, "joueur", -5_000))
	for m.Jour < signe+publierTous {
		if n, limite := m.AuPlus(c, "joueur", true); n != 0 || limite != LimiteTrimestre {
			t.Fatalf("jour %d : %d, %s", m.Jour, n, limite)
		}
		if _, err := Echanger(c, m, "joueur", -1); !errors.Is(err, ErrTrimestre) || !strings.Contains(err.Error(), "le jour 20") {
			t.Fatalf("jour %d : %v", m.Jour, err)
		}
		m = Journee(c, m)
	}
	if n, limite := m.AuPlus(c, "joueur", true); n != 21_000 || limite != LimiteEmission {
		t.Errorf("jour %d : %d, %s", m.Jour, n, limite)
	}
}

// Critère : quand une maison rachète ses actions, elles disparaissent, et la part de chacun des autres monte.
func TestUnRachatFaitDisparaitreLesActions(t *testing.T) {
	c := cotee()
	m := reussir(t)(Echanger(c, chezMoi(t, c), "joueur", -20_000))
	donner(&m, "brumeval", 6_000)
	m = jouer(c, m, 3)
	x, caisse := *m.cotation("joueur"), m.Maisons[0].Tresorerie
	o, _ := m.Passer(c, "joueur", 6_000)
	n := reussir(t)(Echanger(c, m, "joueur", 6_000))
	y := *n.cotation("joueur")
	if y.Actions != x.Actions-6_000 || y.Public() != x.Public()-6_000 || y.Fondateur != x.Fondateur || y.Porteur("brumeval").Actions != 6_000 {
		t.Errorf("%+v, puis %+v", x, y)
	}
	if part(y, y.Fondateur) <= part(x, x.Fondateur) || part(y, 6_000) <= part(x, 6_000) || y.ParAction(y.Valeur) <= x.ParAction(x.Valeur) {
		t.Errorf("%+v, puis %+v", x, y)
	}
	if n.Maisons[0].Tresorerie != caisse-o.Total || c.Bourse.Estimer(y) != c.Bourse.Estimer(x)-o.Total || !auJournal(n, "Elles disparaissent, et votre part passe de 83,33 % à 87,71 %") {
		t.Errorf("caisse %v après %v, pour %v ; %+v", n.Maisons[0].Tresorerie, caisse, o.Total, n.Journal)
	}
	// Comme un achat ordinaire : 5 % de la maison par jour, et seulement ce qu'a le public.
	if _, err := Echanger(c, n, "joueur", 1); !errors.Is(err, ErrVolume) {
		t.Errorf("trop en un jour : %v", err)
	}
	presque := m.Copie()
	presque.cotation("joueur").Porteurs[0].Actions = 14_500
	if k, limite := presque.AuPlus(c, "joueur", false); k != 5_500 || limite != LimitePublic {
		t.Errorf("%d, %s", k, limite)
	}
}

// Émettre puis racheter ne rapporte jamais rien, en une fois ou en plusieurs.
func TestEmettrePuisRacheterCoute(t *testing.T) {
	c := cotee()
	m := chezMoi(t, c)
	for _, n := range []int{1, 7, 333, 5_000} {
		x := reussir(t)(Echanger(c, m, "joueur", -n))
		x.cotation("joueur").Echangees = 0
		x = reussir(t)(Echanger(c, x, "joueur", n))
		if perdu := m.Maisons[0].Tresorerie - x.Maisons[0].Tresorerie; perdu <= 0 || x.cotation("joueur").Actions != 100_000 {
			t.Errorf("%d actions : %v de perdus", n, perdu)
		}
	}
}

// Moins il reste d'actions, plus celles d'un rival pèsent : un rachat ne lui donne jamais la maison.
func TestUnRachatNeDonnePasLaMaisonAUnRival(t *testing.T) {
	c := cotee()
	m := chezMoi(t, c)
	m.cotation("joueur").Fondateur = 49_000
	donner(&m, "brumeval", 49_900) // le public a les 1 100 autres
	if n, limite := m.AuPlus(c, "joueur", false); n != 200 || limite != LimiteRival {
		t.Errorf("%d, %s", n, limite)
	}
	n := reussir(t)(Echanger(c, m, "joueur", 200))
	if y := n.cotation("joueur"); 2*y.Porteur("brumeval").Actions != y.Actions || n.Finie() {
		t.Errorf("la moitié juste : %+v", y)
	}
	if _, err := Echanger(c, m, "joueur", 201); !errors.Is(err, ErrRival) || !strings.Contains(err.Error(), "Régie Brumeval : 200 au plus") {
		t.Errorf("une de plus : %v", err)
	}
}

// Ce que le public a mis dans la maison ne fait pas gagner : comme un emprunt, il ne compte pas dans une caisse à atteindre.
func TestLArgentLeveNeComptePasDansLObjectif(t *testing.T) {
	c := cotee()
	m := chezMoi(t, c)
	m.Carte.Objectif = &Objectif{But: ButCaisse, Montant: Euros(50_000_000), Echeance: 1000}
	avant, _ := m.Avancement()
	m = reussir(t)(Echanger(c, m, "joueur", -20_000))
	if fait, _ := m.Avancement(); fait != avant || m.Apport() <= 0 {
		t.Errorf("une émission change l'objectif de %v à %v", Centimes(avant), Centimes(fait))
	}
	m = Journee(c, m)
	avant, _ = m.Avancement()
	m = reussir(t)(Echanger(c, m, "joueur", 3_000))
	if fait, _ := m.Avancement(); fait != avant {
		t.Errorf("un rachat change l'objectif de %v à %v", Centimes(avant), Centimes(fait))
	}
	// Rendre plus que ce qui a été levé ne rapporte rien non plus.
	m.cotation("joueur").Apport = -Euros(10)
	if m.Apport() != 0 {
		t.Errorf("il reste %v", m.Apport())
	}
}

// Le joueur choisit son dividende. Il n'en verse pas tant qu'il n'a rien dit, et sa part reste dans la maison.
func TestLeJoueurChoisitSonDividende(t *testing.T) {
	c := cotee()
	m := reussir(t)(Echanger(c, chezMoi(t, c), "joueur", -20_000))
	donner(&m, "brumeval", 12_000)
	m = jouer(c, m, publierTous-1)
	avant := m.Copie()
	sans := Journee(c, m)
	if p := sans.cotation("joueur").Publications; len(p) != 2 || p[1].Dividende != 0 || p[1].Resultat <= 0 {
		t.Fatalf("%+v", p)
	}
	m = Journee(c, reussir(t)(FixerDividende(c, avant, "joueur", 30)))
	x := *m.cotation("joueur")
	p := x.Publications[1]
	verse := p.Resultat * 30 / 100
	if p.Dividende != verse || x.Porteur("brumeval").Dividendes != verse*12_000/120_000 {
		t.Errorf("%+v ; %+v", p, x.Porteurs)
	}
	sorti := sans.Maisons[0].Tresorerie - m.Maisons[0].Tresorerie
	if sorti != verse-verse*100_000/120_000 || m.Maisons[1].Tresorerie-sans.Maisons[1].Tresorerie != verse*12_000/120_000 || m.Maisons[0].Leve != -sorti || p.Caisse != m.Maisons[0].Tresorerie {
		t.Errorf("%v versés, %v sortis", verse, sorti)
	}
	if m.Apport() != sans.Apport()-sorti {
		t.Errorf("un dividende rend au public : %v, puis %v", sans.Apport(), m.Apport())
	}
	for _, y := range []struct {
		maison string
		part   int
		refus  error
	}{{"joueur", 101, ErrDividende}, {"joueur", -1, ErrDividende}, {"brumeval", 10, ErrPasAVous}, {"personne", 10, ErrCotation}} {
		if n, err := FixerDividende(c, avant, y.maison, y.part); !errors.Is(err, y.refus) || !reflect.DeepEqual(n, avant) {
			t.Errorf("%s à %d %% : %v", y.maison, y.part, err)
		}
	}
}

// Émissions, rachats et dividendes sont dans les comptes, hors du résultat.
func TestLaBourseDuJoueurEstDansSesComptes(t *testing.T) {
	c := cotee()
	m := chezMoi(t, c)
	m = reussir(t)(FixerDividende(c, m, "joueur", 40))
	caisse, leve := m.Maisons[0].Tresorerie, Centimes(0)
	for jour := range 4 * publierTous {
		switch jour {
		case 0, 2 * publierTous:
			m = reussir(t)(Echanger(c, m, "joueur", -10_000))
		case 3, 4:
			m = reussir(t)(Echanger(c, m, "joueur", 2_000))
		case 6:
			m = reussir(t)(Echanger(c, m, "brumeval", 1_000))
		}
		m = Journee(c, m)
		j := dernier(m)
		if j.Caisse != caisse+j.Ventes-j.Depenses-j.Investi+j.Emprunte-j.Place+j.Leve {
			t.Fatalf("jour %d : %v après %v ; %+v", m.Jour, j.Caisse, caisse, j)
		}
		caisse, leve = j.Caisse, leve+j.Leve
	}
	if leve+m.Maisons[0].Leve != m.cotation("joueur").Apport || leve <= 0 {
		t.Errorf("%v levés, %v au compte du public", leve, m.cotation("joueur").Apport)
	}
}

// Ce qu'une maison a des autres compte dans ce qu'elle possède.
func TestLesActionsDesAutresComptentDansLaValeur(t *testing.T) {
	c := cotee()
	m := reussir(t)(Echanger(c, enBourse(c), "brumeval", 4_000))
	n := reussir(t)(EntrerEnBourse(c, m))
	p := n.cotation("joueur").Publications[0]
	if attendu := m.Cotations[0].ValeurDe(4_000); p.Titres != attendu || attendu <= 0 || p.Possede() != p.Caisse+p.Batiments+p.Titres-p.Dette {
		t.Errorf("%+v ; attendu %v", p, attendu)
	}
}

// À qui est la maison, jour après jour : un partage par soir où cela change.
func TestLesPartagesSuiventLaMaison(t *testing.T) {
	c := cotee()
	m := chezMoi(t, c)
	entree := m.Jour
	m = Journee(c, m)
	m = reussir(t)(Echanger(c, m, "joueur", -20_000))
	emise := m.Jour
	m = jouer(c, m, 4)
	m = reussir(t)(Echanger(c, m, "joueur", 1_000))
	m = reussir(t)(Echanger(c, m, "joueur", 500))
	l := m.cotation("joueur").Partages
	attendus := []Partage{{entree, 100_000, 100_000, nil}, {emise, 120_000, 100_000, nil}, {emise + 4, 118_500, 100_000, nil}}
	if !reflect.DeepEqual(l, attendus) {
		t.Errorf("%+v", l)
	}
	if x := m.Cotations[0]; len(x.Partages) != 0 {
		t.Errorf("celle d'un concurrent ne se garde pas : %+v", x.Partages)
	}
	for range partagesGardes + 10 {
		m.Jour++
		m.cotation("joueur").partager(m.Jour)
	}
	if l := m.cotation("joueur").Partages; len(l) != partagesGardes || l[len(l)-1].Jour != m.Jour {
		t.Errorf("%d partages", len(l))
	}
}

// Une émission et un rachat du même jour : l'effet de chacun sur le cours d'une action reste juste quand leur nombre change.
func TestDeuxRachatsDuMemeJourSeCumulent(t *testing.T) {
	c := cotee()
	m := jouer(c, reussir(t)(Echanger(c, chezMoi(t, c), "joueur", -20_000)), 2)
	x := *m.cotation("joueur")
	m = reussir(t)(Echanger(c, m, "joueur", 2_000))
	m = reussir(t)(Echanger(c, m, "joueur", 3_000))
	y := *m.cotation("joueur")
	d := y.Mouvements[len(y.Mouvements)-1]
	avant, apres := float64(x.Valeur)/float64(x.Actions), float64(y.Valeur)/float64(y.Actions)
	if d.Actions != 5_000 || d.Maison != "joueur" || len(y.Mouvements) != 2 || float64(d.Apres)/float64(d.Avant)-apres/avant > 1e-6 || apres/avant-float64(d.Apres)/float64(d.Avant) > 1e-6 {
		t.Errorf("%+v ; le cours a fait ×%.6f", d, apres/avant)
	}
}

// Une map peut fermer la bourse : personne n'y entre, et rien ne se compte.
func TestUneMapSansBourse(t *testing.T) {
	c := cotee()
	k := carte
	k.SansBourse = true
	m := jouer(c, NouveauMonde(c, k, 5), 2*publierTous)
	if len(m.Cotations) != 0 || m.Bourse(c) != (Bourse{}) {
		t.Errorf("%+v", m.Cotations)
	}
	if _, err := EntrerEnBourse(c, m); !errors.Is(err, ErrSansBourse) {
		t.Errorf("le joueur : %v", err)
	}
	if _, err := Echanger(c, m, "brumeval", 1); !errors.Is(err, ErrCotation) {
		t.Errorf("un achat : %v", err)
	}
	// Le reste de la partie n'en sait rien.
	sans := c
	sans.Bourse = Bourse{}
	temoin := jouer(sans, NouveauMonde(sans, k, 5), 2*publierTous)
	if !slices.EqualFunc(m.Maisons, temoin.Maisons, func(a, b Maison) bool { return a.Tresorerie == b.Tresorerie }) {
		t.Error("les comptes ont changé")
	}
}
