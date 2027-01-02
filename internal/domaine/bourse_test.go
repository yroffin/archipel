package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

const publierTous = 10

// cotee est le catalogue d'essai, avec une banque et une bourse. Les publications y sont proches.
func cotee() Catalogue {
	c := prete()
	c.Bourse = Bourse{Actions: 100_000, Fondateur: 40, Publication: publierTous, Annees: 3, Approche: 5, ParJour: 5, Dividende: 50, Emission: 20, Absorption: 75, Prime: 30,
		Alertes: [2]int{20, 35}, Hasard: 100, Frais: 100, Poussee: 150}
	return c
}

// enBourse joue jusqu'à l'entrée du concurrent, avec de quoi acheter.
func enBourse(c Catalogue) Monde {
	m := NouveauMonde(c, carte, 5)
	m.Maisons[0].Tresorerie, m.Maisons[1].Tresorerie = Euros(5_000_000), Euros(200_000)
	return jouer(c, m, publierTous-1)
}

func jouer(c Catalogue, m Monde, jours int) Monde {
	for range jours {
		m = Journee(c, m)
	}
	return m
}

func lirePublications(m Monde) []Publication { return m.Cotations[0].Publications }

func auJournal(m Monde, mots string) bool {
	for _, e := range m.Journal {
		if e.Jour == m.Jour && strings.Contains(e.Texte, mots) {
			return true
		}
	}
	return false
}

func TestUnConcurrentEntreEnBourseASaPremierePublication(t *testing.T) {
	c := cotee()
	if m := jouer(c, NouveauMonde(c, carte, 5), publierTous-2); len(m.Cotations) != 1 || m.Cotations[0].Cotee() || len(m.Cotations[0].Cours) != 0 {
		t.Errorf("la veille : %+v", m.Cotations)
	} else if _, err := Echanger(c, m, "brumeval", 1); !errors.Is(err, ErrCotation) {
		t.Errorf("la veille, un achat : %v", err)
	}
	m := enBourse(c)
	x, p := m.Cotations[0], lirePublications(m)
	if m.Jour != publierTous || x.Maison != "brumeval" || x.Actions != 100_000 || x.Fondateur != 40_000 || x.Public() != 60_000 || len(p) != 1 || p[0].Dividende != 0 {
		t.Fatalf("jour %d : %+v", m.Jour, x)
	}
	// Trois ans du résultat publié, et ce que la maison possède.
	a := m.Maisons[1]
	batiments := Centimes(0)
	for _, b := range a.Batiments {
		batiments += m.PrixDeRevente(c, b)
	}
	attendue := a.Tresorerie + batiments - a.Dette() + p[0].Resultat*Centimes(3*360/p[0].Jours)
	if p[0].Resultat <= 0 || batiments <= 0 || p[0].Jours != publierTous || x.Valeur != attendue || len(x.Cours) != 1 || x.Cours[0] != (Cours{m.Jour, attendue, 100_000}) {
		t.Errorf("%+v ; valeur attendue %v", x, attendue)
	}
	if _, err := Echanger(c, m, "joueur", 1); !errors.Is(err, ErrCotation) {
		t.Errorf("le joueur n'est pas coté : %v", err)
	}
}

// Les jours où un concurrent remplit ses réserves ne comptent pas dans son premier résultat, qui vient d'autant plus tard. Le joueur, lui, n'attend pas.
func TestLeDemarrageDUnConcurrentNeComptePas(t *testing.T) {
	const demarrage = 5
	for arrivee, k := range map[int]Carte{0: carte, 4: arriverPlusTard(carte, "brumeval", 4)} {
		c := cotee()
		c.Bourse.Demarrage = demarrage
		m := NouveauMonde(c, k, 5)
		if _, err := EntrerEnBourse(c, m); err != nil {
			t.Errorf("arrivé au jour %d, le joueur attend : %v", arrivee, err)
		}
		entree, attendu := arrivee+demarrage+publierTous, Centimes(0)
		for m.Jour < entree {
			if len(m.Cotations) > 0 && (m.Cotations[0].Cotee() || c.Bourse.Prochaine(m.Cotations[0]) != entree) {
				t.Fatalf("arrivé au jour %d, jour %d : %+v", arrivee, m.Jour, m.Cotations[0])
			}
			if m = Journee(c, m); m.Jour > arrivee+demarrage {
				attendu += m.Maisons[1].Ventes - m.Maisons[1].Depenses
			}
		}
		if p := lirePublications(m); len(p) != 1 || p[0].Jour != entree || p[0].Jours != publierTous || p[0].Resultat != attendu || attendu == 0 {
			t.Errorf("arrivé au jour %d : %+v ; attendu %v au jour %d", arrivee, p, attendu, entree)
		}
		// Ensuite, il publie à chaque période.
		if m = jouer(c, m, publierTous); len(lirePublications(m)) != 2 || lirePublications(m)[1].Jours != publierTous {
			t.Errorf("arrivé au jour %d, la suite : %+v", arrivee, lirePublications(m))
		}
	}
}

// arriverPlusTard donne la même map, où tous les bâtiments d'une maison ouvrent ce jour-là.
func arriverPlusTard(k Carte, maison string, jour int) Carte {
	k.Noeuds = slices.Clone(k.Noeuds)
	for i := range k.Noeuds {
		if k.Noeuds[i].Maison == maison {
			k.Noeuds[i].Apparait = jour
		}
	}
	return k
}

// Une partie enregistrée avant le démarrage : il ne change rien pour un concurrent déjà coté, et compte en entier pour un autre.
func TestLeDemarrageDansUnePartieReprise(t *testing.T) {
	c, avec := cotee(), cotee()
	avec.Bourse.Demarrage = 5
	m := reussir(t)(Echanger(c, enBourse(c), "brumeval", 800))
	if x, y := jouer(c, m, 3*publierTous), jouer(avec, m, 3*publierTous); !reflect.DeepEqual(x, y) {
		t.Errorf("déjà coté : %+v ; attendu : %+v", y.Cotations, x.Cotations)
	}
	m = jouer(c, NouveauMonde(c, carte, 5), 2) // ses comptes ont déjà commencé
	if m.Cotations[0].Resultat == 0 {
		t.Fatal("l'essai ne prouve rien")
	}
	x, y := jouer(avec, m, publierTous+5-2), jouer(avec, NouveauMonde(avec, carte, 5), publierTous+5)
	if !x.Cotations[0].Cotee() || !reflect.DeepEqual(x.Cotations, y.Cotations) {
		t.Errorf("pas encore coté : %+v ; attendu : %+v", x.Cotations, y.Cotations)
	}
}

func TestLesActionsNeSePerdentPas(t *testing.T) {
	c := cotee()
	m := enBourse(c)
	for jour, n := range []int{5000, 300, -4000, 2500, -3800, 1, -1} {
		m = reussir(t)(Echanger(c, m, "brumeval", n))
		x := m.Cotations[0]
		if total := x.Fondateur + x.Public() + x.Porteur("joueur").Actions; total != x.Actions || x.Public() < 0 || x.Fondateur != 40_000 {
			t.Errorf("jour %d : %+v", jour, x)
		}
		m = Journee(c, m)
	}
	if x := m.Cotations[0]; len(x.Porteurs) != 0 || x.Public() != 60_000 {
		t.Errorf("tout est revendu : %+v", x)
	}
}

func TestUnGrosAchatFaitMonterLeCours(t *testing.T) {
	c, m := cotee(), enBourse(cotee())
	x := m.Cotations[0]
	matin := x.ValeurDe(5000)
	o, err := m.Passer(c, "brumeval", 5000)
	if err != nil || o.Montant <= matin || o.Frais != (o.Montant+99)/100 || o.Total != o.Montant+o.Frais {
		t.Fatalf("%+v, %v ; au cours du matin : %v", o, err, matin)
	}
	n := reussir(t)(Echanger(c, m, "brumeval", 5000))
	if y := n.Cotations[0]; y.Valeur != o.Apres || float64(y.Valeur)/float64(x.Valeur) < 1.077 || float64(y.Valeur)/float64(x.Valeur) > 1.078 || y.Cours[0].Valeur != y.Valeur {
		t.Errorf("cinq fois 1,5 %% : de %v à %v", x.Valeur, n.Cotations[0].Valeur)
	}
	if n.Maisons[0].Tresorerie != m.Maisons[0].Tresorerie-o.Total || !auJournal(n, "vous achetez 5000 actions") {
		t.Errorf("caisse %v après %v, pour %v", n.Maisons[0].Tresorerie, m.Maisons[0].Tresorerie, o.Total)
	}
	// Une vente fait le chemin inverse.
	o, _ = m.Passer(c, "brumeval", -1000)
	if o.Montant >= x.ValeurDe(1000) || o.Apres >= o.Avant {
		t.Errorf("vendre mille actions : %+v", o)
	}
}

func TestAcheterPuisRevendreCouteAuMoinsLesFrais(t *testing.T) {
	c, m := cotee(), enBourse(cotee())
	for _, n := range []int{1, 7, 333, 2500} {
		achat, _ := m.Passer(c, "brumeval", n)
		x := reussir(t)(Echanger(c, m, "brumeval", n))
		vente, err := x.Passer(c, "brumeval", -n)
		x = reussir(t)(Echanger(c, x, "brumeval", -n))
		if perdu := m.Maisons[0].Tresorerie - x.Maisons[0].Tresorerie; err != nil || achat.Frais <= 0 || vente.Frais <= 0 || perdu < achat.Frais+vente.Frais {
			t.Errorf("%d actions : %v de perdus, %v et %v de frais, %v", n, perdu, achat.Frais, vente.Frais, err)
		}
	}
	// En plusieurs fois non plus, rien ne se gagne.
	x := reussir(t)(Echanger(c, m, "brumeval", 1000))
	for range 10 {
		x = reussir(t)(Echanger(c, x, "brumeval", -100))
	}
	if perdu := m.Maisons[0].Tresorerie - x.Maisons[0].Tresorerie; perdu < m.Cotations[0].ValeurDe(1000)*2/100 {
		t.Errorf("revendu en dix fois : %v de perdus", perdu)
	}
}

// Entre deux publications, ce qui arrive à une maison ne change ni son cours, ni ce qui est publié.
func TestLeCoursNeDependPasDesComptesSecrets(t *testing.T) {
	c := cotee()
	m := enBourse(c)
	autre := m.Copie()
	autre.Maisons[1].Tresorerie += Euros(300_000)
	autre.Cotations[0].Resultat += Euros(90_000)
	for range publierTous - 1 {
		m, autre = Journee(c, m), Journee(c, autre)
		x, y := m.Cotations[0], autre.Cotations[0]
		if x.Resultat == y.Resultat {
			t.Fatal("les comptes secrets devaient différer")
		}
		if x.Valeur != y.Valeur || !reflect.DeepEqual(x.Cours, y.Cours) || !reflect.DeepEqual(x.Publications, y.Publications) {
			t.Fatalf("jour %d : %+v ; %+v", m.Jour, x, y)
		}
	}
	m, autre = Journee(c, m), Journee(c, autre)
	if m.Cotations[0].Valeur >= autre.Cotations[0].Valeur || lirePublications(m)[1].Resultat >= lirePublications(autre)[1].Resultat {
		t.Error("la publication devait montrer la différence")
	}
}

func TestUnResultatPublieParaitLeMemeJour(t *testing.T) {
	c := cotee()
	m := enBourse(c)
	attendu := Centimes(0)
	for range publierTous {
		m = Journee(c, m)
		attendu += m.Maisons[1].Ventes - m.Maisons[1].Depenses
	}
	x := m.Cotations[0]
	p := x.Publications[len(x.Publications)-1]
	if len(x.Publications) != 2 || p.Jour != m.Jour || p.Resultat != attendu || p.Caisse != m.Maisons[1].Tresorerie || x.Cours[len(x.Cours)-1].Jour != m.Jour || !auJournal(m, "publie un résultat") {
		t.Errorf("jour %d : %+v ; attendu %v", m.Jour, x, attendu)
	}
	if x.Resultat != 0 || c.Bourse.Prochaine(x) != m.Jour+publierTous {
		t.Errorf("la suite : %v, jour %d", x.Resultat, c.Bourse.Prochaine(x))
	}
}

func TestUnDividendeNePerdNiNeCreeUnCentime(t *testing.T) {
	c := cotee()
	m := enBourse(c)
	m = reussir(t)(Echanger(c, m, "brumeval", 3333))
	m = jouer(c, m, publierTous-1)
	avant := m.Copie()
	m = Journee(c, m)
	sans := c
	sans.Bourse.Dividende = 0
	temoin := Journee(sans, avant) // la même journée, sans rien verser
	x := m.Cotations[0]
	p := lirePublications(m)[1]
	if p.Dividende != p.Resultat/2 || p.Dividende <= 0 {
		t.Fatalf("%+v", p)
	}
	part := func(n int) Centimes { return p.Dividende * Centimes(n) / 100_000 }
	recu := m.Maisons[0].Tresorerie - temoin.Maisons[0].Tresorerie
	sorti := temoin.Maisons[1].Tresorerie - m.Maisons[1].Tresorerie
	if recu != part(3333) || x.Porteurs[0].Dividendes != recu {
		t.Errorf("le joueur reçoit %v, attendu %v", recu, part(3333))
	}
	// Ce qui est sorti va au joueur et au public, et le fondateur a laissé sa part.
	public := sorti - recu
	if sorti+part(40_000) != p.Dividende || public < part(x.Public()) || public > part(x.Public())+2 {
		t.Errorf("%v versés, %v sortis, %v au public", p.Dividende, sorti, public)
	}
	// Une perte ne verse rien.
	avant.Cotations[0].Resultat = -Euros(1_000_000)
	if y := Journee(c, avant); lirePublications(y)[1].Dividende != 0 || lirePublications(y)[1].Resultat >= 0 || y.Cotations[0].Porteurs[0].Dividendes != 0 {
		t.Errorf("après une perte : %+v", y.Cotations[0])
	}
}

func TestLesActionsSontDansLesComptes(t *testing.T) {
	c := cotee()
	m := enBourse(c)
	caisse, place := m.Maisons[0].Tresorerie, Centimes(0)
	for jour := range 3 * publierTous {
		switch jour {
		case 1, 2, 5:
			m = reussir(t)(Echanger(c, m, "brumeval", 4000))
		case 12:
			m = reussir(t)(Echanger(c, m, "brumeval", -3000))
		}
		m = Journee(c, m)
		// Un dividende arrive une fois les comptes du soir faits : il est à ceux du lendemain.
		j := dernier(m)
		if j.Caisse != caisse+j.Ventes-j.Depenses-j.Investi+j.Emprunte-j.Place {
			t.Fatalf("jour %d : %v après %v ; %+v", m.Jour, j.Caisse, caisse, j)
		}
		caisse = j.Caisse
		place += j.Place
	}
	x := m.Cotations[0].Porteur("joueur")
	if x.Actions != 9000 || x.Paye <= 0 || x.Dividendes <= 0 || place <= 0 {
		t.Errorf("%+v, %v placés", x, place)
	}
}

func TestUneFailliteRuineLesActionnaires(t *testing.T) {
	c := cotee()
	m := reussir(t)(Echanger(c, enBourse(c), "brumeval", 2000))
	m.Maisons[1].Tresorerie = -Euros(1_000_000)
	m = Journee(c, m)
	x := m.Cotations[0]
	if !m.Maisons[1].Faillite || x.Valeur != 0 || x.ValeurDe(2000) != 0 || x.Cours[len(x.Cours)-1] != (Cours{m.Jour, 0, 100_000}) || !auJournal(m, "ne valent plus rien") {
		t.Fatalf("%+v", x)
	}
	for _, n := range []int{1, -1} {
		if _, err := Echanger(c, m, "brumeval", n); err == nil {
			t.Errorf("un ordre de %d est passé", n)
		}
	}
	if y := jouer(c, m, 2*publierTous).Cotations[0]; len(y.Cours) != len(x.Cours) || len(y.Publications) != len(x.Publications) {
		t.Errorf("la bourse continue : %+v", y)
	}
}

func TestMemeGraineMemesCours(t *testing.T) {
	c := cotee()
	partie := func(graine uint64) Monde {
		m := NouveauMonde(c, carte, graine)
		m.Maisons[0].Tresorerie = Euros(5_000_000)
		m = jouer(c, m, publierTous+3)
		return jouer(c, reussir(t)(Echanger(c, m, "brumeval", 800)), 40)
	}
	a, b, autre := partie(5), partie(5), partie(6)
	if !reflect.DeepEqual(a, b) {
		t.Error("deux parties différentes avec la même graine")
	}
	if reflect.DeepEqual(a.Cotations[0].Cours, autre.Cotations[0].Cours) {
		t.Error("le hasard des cours ne dépend pas de la graine")
	}
	// Son hasard est à part : la bourse ne change pas celui du reste.
	sans := c
	sans.Bourse = Bourse{}
	x, y := jouer(c, NouveauMonde(c, carte, 5), publierTous+5), jouer(sans, NouveauMonde(sans, carte, 5), publierTous+5)
	if x.Hasard != y.Hasard || x.Sort != y.Sort || x.SortCommandes != y.SortCommandes || len(y.Cotations[0].Publications) != 0 {
		t.Error("la bourse touche au hasard du reste")
	}
}

func TestLeCoursRejointLaValeur(t *testing.T) {
	c := cotee()
	c.Bourse.Hasard, c.Bourse.Publication = 0, 200
	m := NouveauMonde(c, carte, 5)
	m.Maisons[0].Tresorerie = Euros(5_000_000)
	m = jouer(c, m, 199)
	estimee := c.Bourse.Estimer(m.Cotations[0])
	m = reussir(t)(Echanger(c, m, "brumeval", 5000))
	ecart := m.Cotations[0].Valeur - estimee
	m = Journee(c, m)
	if reste := m.Cotations[0].Valeur - estimee; ecart <= 0 || reste < ecart*94/100 || reste > ecart*96/100 {
		t.Errorf("l'écart passe de %v à %v", ecart, reste)
	}
	if m = jouer(c, m, 100); m.Cotations[0].Valeur-estimee > estimee/1000 {
		t.Errorf("cent jours après : %v, attendu %v", m.Cotations[0].Valeur, estimee)
	}
}

func TestLaBourseRefuseEtDitPourquoi(t *testing.T) {
	c := cotee()
	m := reussir(t)(Echanger(c, enBourse(c), "brumeval", 1000))
	pauvre := m.Copie()
	pauvre.Maisons[0].Tresorerie = Euros(1)
	presque := m.Copie()
	presque.Cotations[0].Porteurs[0].Actions = 59_990 // le fondateur a les 40 000 autres, et le public 10
	for _, x := range []struct {
		nom   string
		monde Monde
		n     int
		refus error
		dit   string
	}{
		{"rien", m, 0, ErrActions, ""},
		{"trop en un jour", m, 4001, ErrVolume, "encore 4000 aujourd'hui"},
		{"plus que n'en a le public", presque, 11, ErrPublic, "il en a 10"},
		{"ce qu'il n'a pas", m, -1001, ErrSansElle, "vous en avez 1000"},
		{"trop cher", pauvre, 10, ErrArgent, ""},
		{"un nombre absurde", m, 1 << 40, ErrActions, ""},
	} {
		n, err := Echanger(c, x.monde, "brumeval", x.n)
		if !errors.Is(err, x.refus) || !strings.Contains(err.Error(), x.dit) || !reflect.DeepEqual(n, x.monde) {
			t.Errorf("%s : %v", x.nom, err)
		}
	}
	// Tout ce qu'a le public peut s'acheter, et la limite du jour repart le lendemain.
	if n := reussir(t)(Echanger(c, presque, "brumeval", 10)); n.Cotations[0].Porteur("joueur").Actions != 60_000 || n.Cotations[0].Public() != 0 {
		t.Errorf("%+v", n.Cotations[0])
	}
	reussir(t)(Echanger(c, Journee(c, reussir(t)(Echanger(c, m, "brumeval", 4000))), "brumeval", 5000))
	for _, x := range []struct {
		nom    string
		monde  Monde
		vente  bool
		n      int
		limite Limite
	}{
		{"le jour", m, false, 4000, LimiteJour},
		{"le public", presque, false, 10, LimitePublic},
		{"la caisse", pauvre, false, 0, LimiteCaisse},
		{"ce qu'il a", m, true, 1000, LimitePortefeuille},
		{"ce qu'il a, trop pour un jour", presque, true, 4000, LimiteJour},
	} {
		n, limite := x.monde.AuPlus(c, "brumeval", x.vente)
		if n != x.n || limite != x.limite {
			t.Errorf("%s : %d, %s", x.nom, n, limite)
		}
	}
	// Ce qu'il peut payer, à une action près.
	moyen := m.Copie()
	moyen.Maisons[0].Tresorerie = Euros(10_000)
	n, limite := moyen.AuPlus(c, "brumeval", false)
	if _, err := Echanger(c, moyen, "brumeval", n); err != nil || limite != LimiteCaisse || n == 0 {
		t.Errorf("%d actions, %s : %v", n, limite, err)
	}
	if _, err := Echanger(c, moyen, "brumeval", n+1); !errors.Is(err, ErrArgent) {
		t.Errorf("une de plus : %v", err)
	}
}

func TestLesVieuxCoursSontUnParSemaine(t *testing.T) {
	c := cotee()
	m := jouer(c, enBourse(c), 800)
	l := m.Cotations[0].Cours
	for i, x := range l[1:] {
		pas := x.Jour - l[i].Jour
		if recent := l[i].Jour > m.Jour-joursDeCours; (recent && pas != 1) || (!recent && i > 0 && pas > 7) {
			t.Fatalf("jour %d : du %d au %d", m.Jour, l[i].Jour, x.Jour)
		}
	}
	if len(l) < joursDeCours || len(l) > joursDeCours+800/7+800/publierTous {
		t.Errorf("%d cours", len(l))
	}
	// Un résultat reste sur la courbe à son jour, et son effet ne change pas quand les cours d'à côté s'en vont.
	for i, p := range m.Cotations[0].Publications {
		if !slices.ContainsFunc(l, func(x Cours) bool { return x == Cours{p.Jour, p.Apres, 100_000} }) || (p.Avant == 0) != (i == 0) {
			t.Errorf("le résultat du jour %d : %+v", p.Jour, p)
		}
	}
}

// Une partie commencée avant la bourse : le joueur a toute sa maison, et les concurrents publient une période plus tard.
func TestUneAnciennePartieOuvreLaBourse(t *testing.T) {
	c := cotee()
	m := jouer(c, NouveauMonde(c, carte, 5), 2*publierTous+2)
	m.Cotations, m.SortBourse = nil, 0
	m.OuvrirLaBourse()
	if len(m.Cotations) != 1 || m.Cotations[0].Cotee() || m.SortBourse == 0 || m.SortBourse == m.Graine {
		t.Fatalf("%+v", m.Cotations)
	}
	debut := m.Jour
	if m = jouer(c, m, publierTous-1); m.Cotations[0].Cotee() {
		t.Error("coté trop tôt")
	}
	if m = Journee(c, m); m.Jour != debut+publierTous || !m.Cotations[0].Cotee() || lirePublications(m)[0].Jours != publierTous || m.Cotations[0].Maison == "joueur" {
		t.Errorf("jour %d : %+v", m.Jour, m.Cotations)
	}
}

func TestUneBourseImpossibleEstRefusee(t *testing.T) {
	bon := cotee().Bourse
	if bon.verifier() != nil || (Bourse{}).verifier() != nil {
		t.Fatal("une bonne bourse est refusée")
	}
	for i, changer := range []func(*Bourse){
		func(b *Bourse) { b.Actions = 0 }, func(b *Bourse) { b.Actions = 150 }, func(b *Bourse) { b.Publication = 0 }, func(b *Bourse) { b.Annees = -1 },
		func(b *Bourse) { b.Demarrage = -1 },
		func(b *Bourse) { b.Fondateur = 101 }, func(b *Bourse) { b.Approche = -1 }, func(b *Bourse) { b.Dividende = 200 }, func(b *Bourse) { b.ParJour = 0 },
		func(b *Bourse) { b.Emission = 0 }, func(b *Bourse) { b.Emission = 101 }, func(b *Bourse) { b.Absorption = 50 }, func(b *Bourse) { b.Prime = -1 },
		func(b *Bourse) { b.Alertes = [2]int{35, 20} }, func(b *Bourse) { b.Alertes = [2]int{0, 20} }, func(b *Bourse) { b.Alertes = [2]int{20, 51} },
		func(b *Bourse) { b.Hasard = tauxEntier }, func(b *Bourse) { b.Frais = -1 }, func(b *Bourse) { b.Poussee = 0 },
	} {
		b := bon
		changer(&b)
		if b.verifier() == nil {
			t.Errorf("%d : %+v est acceptée", i, b)
		}
	}
}
