package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// avide est un concurrent de ces tests : il décide tous les trois jours, et veut toute la maison du joueur à n'importe quel prix.
var avide = Caractere{Temperament: Prudent, Rythme: 3, Marge: 115, Reserve: 2, Retour: 360, Laisse: 100, Publicite: 3, Convoite: 100, Offre: 10_000}

func conduits(x Caractere) Catalogue {
	c := cotee()
	c.Caracteres = sages(x)
	return c
}

// convoitee met la maison du joueur en bourse face à un concurrent très riche, et lui fait vendre tant d'actions.
func convoitee(t *testing.T, c Catalogue, vendues int) Monde {
	t.Helper()
	m := chezMoi(t, c)
	m.Maisons[1].Tresorerie = Euros(500_000_000)
	x := m.cotation("joueur")
	x.Fondateur -= vendues
	x.partager(m.Jour)
	return m
}

// Critère : tant que le joueur garde la moitié de sa maison, aucun rival ne dépasse la moitié.
func TestTantQueLeJoueurGardeLaMoitiePersonneNeLeRachete(t *testing.T) {
	c := conduits(avide)
	m := convoitee(t, c, 50_000)
	for range 20 * publierTous {
		m = Journee(c, m)
		if m.Finie() || m.Acquereur() != nil {
			t.Fatalf("jour %d : %+v", m.Jour, m.cotation("joueur").Porteurs)
		}
	}
	// Il a tout pris, et s'arrête là.
	if x := m.cotation("joueur"); x.Porteur("brumeval").Actions != 50_000 || x.Public() != 0 {
		t.Errorf("il a %+v", x.Porteurs)
	}
}

// Critère : quand un rival dépasse la moitié, la partie est perdue, et un message dit par qui.
func TestUnRivalQuiALaMoitieGagne(t *testing.T) {
	c := conduits(avide)
	m := convoitee(t, c, 60_000)
	depart := m.Jour
	for !m.Finie() {
		if m = Journee(c, m); m.Jour > depart+20*publierTous {
			t.Fatalf("il n'y arrive pas : %+v", m.cotation("joueur").Porteurs)
		}
		x := m.cotation("joueur")
		if fini := 2*x.Porteur("brumeval").Actions > x.Actions; fini != m.Finie() {
			t.Fatalf("jour %d : %+v", m.Jour, x.Porteurs)
		}
	}
	if a := m.Acquereur(); a == nil || a.Id != "brumeval" || !auJournal(m, "Régie Brumeval a plus de la moitié de votre maison") || m.Maisons[0].Faillite {
		t.Fatalf("%+v ; %+v", a, m.Journal)
	}
	// Cinq pour cent par décision : il lui en a fallu onze.
	if m.Jour < depart+10*3 {
		t.Errorf("perdu en %d jours", m.Jour-depart)
	}
	// Rien ne bouge plus.
	if n := Journee(c, m); !reflect.DeepEqual(n, m) {
		t.Error("la partie continue")
	}
	for _, ordre := range []func() (Monde, error){
		func() (Monde, error) { return Echanger(c, m, "joueur", 1_000) },
		func() (Monde, error) { return FixerPrix(c, m, "joueur-boutique", "pain", 700) },
		func() (Monde, error) { return FixerDividende(c, m, "joueur", 10) },
		func() (Monde, error) { return EntrerEnBourse(c, m) },
		func() (Monde, error) { return AcheterAuFondateur(c, m, "brumeval", 1) },
		func() (Monde, error) { return Absorber(c, m, "brumeval") },
	} {
		if _, err := ordre(); !errors.Is(err, ErrFinie) {
			t.Errorf("un ordre est passé : %v", err)
		}
	}
}

// Un avertissement à 20 %, un autre à 35 %, une fois chacun.
func TestLeJoueurEstAverti(t *testing.T) {
	c := conduits(avide)
	m := convoitee(t, c, 60_000)
	vus := map[string]int{}
	for !m.Finie() {
		m = Journee(c, m)
		for _, e := range m.Journal {
			if e.Jour == m.Jour && strings.HasPrefix(e.Texte, "Attention : Régie Brumeval a maintenant") {
				a := m.cotation("joueur").Porteur("brumeval").Actions
				vus[map[bool]string{true: "35", false: "20"}[a >= 35_000]]++
				if a != 20_000 && a != 35_000 {
					t.Errorf("averti à %d actions : %s", a, e.Texte)
				}
			}
		}
	}
	if !reflect.DeepEqual(vus, map[string]int{"20": 1, "35": 1}) {
		t.Errorf("%v", vus)
	}
	// Un rachat du joueur fait aussi monter la part d'un rival.
	m = convoitee(t, cotee(), 60_000)
	donner(&m, "brumeval", 19_500)
	if m = reussir(t)(Echanger(cotee(), m, "joueur", 3_000)); !auJournal(m, "Attention : Régie Brumeval a maintenant 20,1 % de votre maison") {
		t.Errorf("%+v", m.Journal)
	}
}

// Ce que vise un concurrent, le cours qu'il accepte, son rythme et sa réserve viennent de son caractère.
func TestLeCaractereDitCeQuUnRivalAchete(t *testing.T) {
	prises := func(changer func(*Caractere), monde func(*Monde), jours int) int {
		y := avide
		changer(&y)
		c := conduits(y)
		m := convoitee(t, c, 60_000)
		m.Jour = 3 * publierTous // une décision ce soir, et pas de publication
		monde(&m)
		m.cotation("joueur").Debut, m.cotation("brumeval").Debut = m.Jour, m.Jour
		m.convoiter(c)
		for range jours {
			m = Journee(c, m)
		}
		return m.cotation("joueur").Porteur("brumeval").Actions
	}
	rien := func(*Monde) {}
	if n := prises(func(*Caractere) {}, rien, 0); n != 5_000 {
		t.Errorf("sans rien pour le retenir, il achète %d actions, attendu toutes celles du jour", n)
	}
	if n := prises(func(y *Caractere) { y.Convoite = 7 }, rien, 30); n != 7_000 {
		t.Errorf("il visait 7 %%, et a %d actions", n)
	}
	if n := prises(func(y *Caractere) { y.Convoite = 0 }, rien, 30); n != 0 {
		t.Errorf("il ne voulait rien, et a %d actions", n)
	}
	if n := prises(func(y *Caractere) { y.Rythme = 4 }, rien, 0); n != 0 {
		t.Errorf("il achète %d actions hors de son jour", n)
	}
	// Le cours est à sa valeur : avec 103 %, deux achats d'un centième à 1,5 % chacun, moins ce qui arrondit.
	if n := prises(func(y *Caractere) { y.Offre = 103 }, rien, 0); n < 1_900 || n > 2_100 {
		t.Errorf("à 103 %% de la valeur, il achète %d actions", n)
	}
	if n := prises(func(y *Caractere) { y.Offre = 100 }, rien, 0); n != 0 {
		t.Errorf("sans rien payer au-dessus de la valeur, il achète %d actions", n)
	}
	// Une émission fait baisser le cours : celui qui ne paie pas plus que la valeur en profite.
	if n := prises(func(y *Caractere) { y.Offre = 100 }, func(m *Monde) { m.cotation("joueur").Valeur = m.cotation("joueur").Valeur * 8 / 10 }, 0); n != 5_000 {
		t.Errorf("sous la valeur, il achète %d actions", n)
	}
	// Il garde sa réserve, et ne ramasse pas de miettes.
	for _, x := range []struct {
		caisse Centimes
		achete bool
	}{{Euros(30_000), false}, {Euros(400_000), true}} {
		n := prises(func(y *Caractere) { y.Reserve = 20 }, func(m *Monde) {
			m.Maisons[1].Tresorerie, m.Maisons[1].Depenses = x.caisse, Euros(1_500)
		}, 0)
		if (n > 0) != x.achete || (n > 0 && n < 1_000) {
			t.Errorf("avec %v et 30 000 € de réserve, il achète %d actions", x.caisse, n)
		}
	}
}

// Il ne connaît du joueur que ce que tout le monde voit : une caisse secrète ne change rien à ce qu'il achète.
func TestUnRivalNeLitPasLesComptesDuJoueur(t *testing.T) {
	c := conduits(avide)
	m := convoitee(t, c, 60_000)
	autre := m.Copie()
	autre.Maisons[0].Tresorerie = Euros(3)
	autre.cotation("joueur").Resultat = -Euros(1_000_000)
	for range publierTous - 1 {
		m, autre = Journee(c, m), Journee(c, autre)
		if x, y := m.cotation("joueur"), autre.cotation("joueur"); !reflect.DeepEqual(x.Porteurs, y.Porteurs) || x.Valeur != y.Valeur {
			t.Fatalf("jour %d : %+v ; %+v", m.Jour, x.Porteurs, y.Porteurs)
		}
	}
	if len(m.cotation("joueur").Porteurs) == 0 {
		t.Error("il n'a rien acheté")
	}
}

// Un actionnaire en faillite rend ses actions au public : le joueur peut les racheter.
func TestUnActionnaireEnFailliteRendSesActions(t *testing.T) {
	c := cotee()
	m := convoitee(t, c, 60_000)
	donner(&m, "brumeval", 45_000)
	m.Maisons[1].Tresorerie = -Euros(1_000_000)
	m = Journee(c, m)
	x := m.cotation("joueur")
	if !m.Maisons[1].Faillite || len(x.Porteurs) != 0 || x.Public() != 60_000 || !auJournal(m, "les 45000 actions de votre maison qu'avait Régie Brumeval reviennent au public") {
		t.Errorf("%+v ; %+v", x.Porteurs, m.Journal)
	}
	if l := x.Partages; len(l[len(l)-1].Parts) != 0 || l[len(l)-1].Jour != m.Jour {
		t.Errorf("%+v", l)
	}
}

// controlee donne au joueur tant d'actions du concurrent, prises au public.
func controlee(t *testing.T, c Catalogue, actions int) Monde {
	t.Helper()
	m := enBourse(c)
	for actions > 0 {
		n := min(actions, 5_000)
		m = reussir(t)(Echanger(c, m, "brumeval", n))
		m.Cotations[0].Echangees = 0 // comme si un jour avait passé
		actions -= n
	}
	return m
}

func TestAuDessusDeLaMoitieUneMaisonEstUneFiliale(t *testing.T) {
	c := cotee()
	m := controlee(t, c, 50_000)
	if m.Filiale("brumeval") {
		t.Error("la moitié juste ne suffit pas")
	}
	if _, err := FixerDividende(c, m, "brumeval", 0); !errors.Is(err, ErrPasAVous) {
		t.Errorf("son dividende : %v", err)
	}
	m = reussir(t)(Echanger(c, m, "brumeval", 1))
	if !m.Filiale("brumeval") || m.Filiale("joueur") || m.Filiale("personne") {
		t.Error("une action de plus suffit")
	}
	// Son dividende continue, jusqu'à ce que le joueur le change. Il reprend le sien si le joueur perd la main.
	if n := m.Dividende(c, m.Cotations[0]); n != 50 {
		t.Errorf("elle verse %d %%", n)
	}
	m = reussir(t)(FixerDividende(c, m, "brumeval", 100))
	avant := jouer(c, m, publierTous-1)
	n := Journee(c, avant)
	if p := lirePublications(n)[1]; p.Dividende != p.Resultat || p.Dividende <= 0 {
		t.Errorf("%+v", p)
	}
	perdue := reussir(t)(Echanger(c, avant, "brumeval", -1_000))
	if perdue.Filiale("brumeval") || perdue.Dividende(c, perdue.Cotations[0]) != 50 {
		t.Errorf("revendue, elle verse %d %%", perdue.Dividende(c, perdue.Cotations[0]))
	}
}

// Critère : sans l'absorber, le joueur ne mêle pas la caisse d'une filiale à la sienne.
func TestUneFilialeGardeSaCaisse(t *testing.T) {
	c := cotee()
	m := controlee(t, c, 55_000)
	caisses := [2]Centimes{m.Maisons[0].Tresorerie, m.Maisons[1].Tresorerie}
	place := m.Maisons[0].Place
	if m.Maisons[1].Tresorerie != enBourse(c).Maisons[1].Tresorerie || len(m.Maisons[0].Batiments) != 3 || len(m.Maisons[1].Batiments) != 3 {
		t.Errorf("prendre le contrôle a changé : %+v", m.Maisons)
	}
	for range 2 * publierTous {
		dividendes := m.Cotations[0].Porteur("joueur").Dividendes
		m = Journee(c, m)
		dividendes = m.Cotations[0].Porteur("joueur").Dividendes - dividendes
		for i, a := range m.Maisons {
			verse := Centimes(0)
			if p := lirePublications(m); i == 1 && p[len(p)-1].Jour == m.Jour {
				verse = p[len(p)-1].Dividende * 60 / 100 // tout, sauf ce qui reste au fondateur
			}
			recu := map[int]Centimes{0: dividendes}[i]
			if ecart := a.Tresorerie - (caisses[i] + a.Ventes - a.Depenses + recu - verse); ecart > 2 || ecart < -2 {
				t.Fatalf("jour %d, %s : %v après %v, avec %v de ventes et %v de dépenses", m.Jour, a.Nom, a.Tresorerie, caisses[i], a.Ventes, a.Depenses)
			}
			caisses[i] = a.Tresorerie
		}
	}
	if place == 0 || m.Maisons[1].Faillite {
		t.Error("le scénario ne dit rien")
	}
	// Et sa faillite n'est pas la sienne.
	m.Maisons[1].Tresorerie = -Euros(1_000_000)
	if m = Journee(c, m); !m.Maisons[1].Faillite || m.Finie() {
		t.Error("la faillite d'une filiale")
	}
}

// Une filiale ne casse plus ses prix face au joueur, et revient au prix habituel.
func TestUneFilialeNeCassePlusSesPrix(t *testing.T) {
	c := cotee()
	prix := func(m Monde) Centimes { return batiment(&m, "brumeval-boutique").Rayons[0].Prix }
	m := controlee(t, c, 50_000)
	m = reussir(t)(FixerPrix(c, m, "joueur-boutique", "pain", 660))
	libre, filiale := jouer(c, m, 2*joursEntrePrix), jouer(c, reussir(t)(Echanger(c, m, "brumeval", 1_000)), 2*joursEntrePrix)
	if prix(libre) >= Euros(8) {
		t.Fatalf("un rival devait casser ses prix : %v", prix(libre))
	}
	if prix(filiale) != Euros(8) || auJournal(filiale, "face à vous") {
		t.Errorf("la filiale vend à %v", prix(filiale))
	}
	// Face à un autre concurrent, elle se bat toujours.
	m = negocier(auxEntrepots(t), 1)
	m.Cotations = []Cotation{{Maison: "regie", Actions: 100, Porteurs: []Porteur{{Maison: "joueur", Actions: 60}}}}
	batiment(&m, "j-boutique").Rayons[0].Prix, batiment(&m, "v-boutique").Rayons[0].Prix, batiment(&m, "r-boutique").Rayons[0].Prix = 900, 1100, 1300
	h := m.ouvrirMarche(grossiste)
	if autre, existe, joueur := h.prixLePlusBas(h.etals[cle{"r-boutique", "vaisselle"}], m.Filiale("regie")); autre != 1100 || !existe || joueur {
		t.Errorf("elle suit %v, le joueur : %v", autre, joueur)
	}
	if autre, _, joueur := h.prixLePlusBas(h.etals[cle{"v-boutique", "vaisselle"}], m.Filiale("vantour")); autre != 900 || !joueur {
		t.Errorf("l'autre suit %v, le joueur : %v", autre, joueur)
	}
}

// Une filiale n'achète plus d'actions du joueur, et celles qu'elle a ne l'inquiètent plus.
func TestUneFilialeNeMenacePasLeJoueur(t *testing.T) {
	c := conduits(avide)
	m := convoitee(t, c, 60_000)
	donner(&m, "brumeval", 19_500)
	m.Cotations[0].Porteurs = []Porteur{{Maison: "joueur", Actions: 55_000}}
	n := jouer(c, m, 9)
	if a := n.cotation("joueur").Porteur("brumeval").Actions; a != 19_500 {
		t.Errorf("elle a %d actions", a)
	}
	if n = reussir(t)(Echanger(c, n, "joueur", 3_000)); auJournal(n, "Attention") {
		t.Errorf("%+v", n.Journal)
	}
}

// Le fondateur ne vend qu'à celui qui a plus de la moitié, 30 % au-dessus du cours, et hors de la bourse.
func TestLeFondateurVendAQuiControle(t *testing.T) {
	c := cotee()
	m := controlee(t, c, 50_000)
	if _, err := AcheterAuFondateur(c, m, "brumeval", 1_000); !errors.Is(err, ErrFondateur) {
		t.Errorf("à la moitié juste : %v", err)
	}
	if n, limite := m.AuPlusDuFondateur(c, "brumeval"); n != 0 || limite != LimiteFondateur {
		t.Errorf("%d, %s", n, limite)
	}
	m = controlee(t, c, 55_000)
	x, caisse := m.Cotations[0], m.Maisons[0].Tresorerie
	if n, limite := m.AuPlusDuFondateur(c, "brumeval"); n != 40_000 || limite != LimiteFondateur {
		t.Errorf("%d, %s", n, limite)
	}
	n := reussir(t)(AcheterAuFondateur(c, m, "brumeval", 25_000))
	y := n.Cotations[0]
	prix := Centimes(float64(x.Valeur) * 0.25 * 1.3)
	if paye := caisse - n.Maisons[0].Tresorerie; paye < prix || paye > prix+1 || n.Maisons[0].Place != m.Maisons[0].Place+paye || y.Porteur("joueur").Paye != x.Porteur("joueur").Paye+paye {
		t.Errorf("il paie %v, attendu %v", paye, prix)
	}
	if y.Fondateur != 15_000 || y.Porteur("joueur").Actions != 80_000 || y.Public() != x.Public() || y.Valeur != x.Valeur || y.Echangees != x.Echangees || !auJournal(n, "le fondateur de Régie Brumeval vous vend 25000 actions") {
		t.Errorf("%+v", y)
	}
	pauvre := m.Copie()
	pauvre.Maisons[0].Tresorerie = Euros(10_000)
	k, limite := pauvre.AuPlusDuFondateur(c, "brumeval")
	if _, err := AcheterAuFondateur(c, pauvre, "brumeval", k); err != nil || limite != LimiteCaisse || k == 0 {
		t.Errorf("%d, %s : %v", k, limite, err)
	}
	for _, x := range []struct {
		monde   Monde
		maison  string
		actions int
		refus   error
	}{{pauvre, "brumeval", k + 1, ErrArgent}, {m, "brumeval", 40_001, ErrReste}, {m, "brumeval", 0, ErrActions}, {m, "brumeval", -5, ErrActions}, {m, "joueur", 5, ErrCotation}} {
		if n, err := AcheterAuFondateur(c, x.monde, x.maison, x.actions); !errors.Is(err, x.refus) || !reflect.DeepEqual(n, x.monde) {
			t.Errorf("%d de %s : %v", x.actions, x.maison, err)
		}
	}
}

// aAbsorber est une partie aux entrepôts : la Régie a une dette, une route, une commande et des actions du joueur, lui livre du gaz en gros, et Vantour a aussi
// des actions d'elle. Le joueur en a tant.
func aAbsorber(t *testing.T, tenues int) (Catalogue, Monde) {
	t.Helper()
	c := grossiste
	c.Bourse, c.Banque = cotee().Bourse, prete().Banque
	m := auxEntrepots(t)
	m = reussir(t)(SeFournir(c, m, "r-gaz", "j-poterie", 200))
	m = reussir(t)(SeFournir(c, m, "r-poterie", "j-boutique", 50))
	m = jouer(c, m, publierTous)
	m = reussir(t)(EntrerEnBourse(c, m))
	m.Maisons[0].Tresorerie = Euros(50_000_000)
	m.Maisons[0].Emprunts = []Emprunt{{Numero: 1, Signe: m.Jour, Montant: Euros(1_200), Mois: 12, Mensualite: Euros(100), Reste: Euros(1_200)}}
	m.Maisons[1].Emprunts = []Emprunt{{Numero: 1, Signe: m.Jour, Montant: Euros(2_400), Mois: 12, Mensualite: Euros(200), Reste: Euros(2_400)}}
	x := m.cotation("regie")
	x.Porteurs = []Porteur{{Maison: "joueur", Actions: tenues}, {Maison: "vantour", Actions: 10_000}}
	x.Fondateur = 10_000
	m.cotation("joueur").Fondateur = 80_000
	donner(&m, "regie", 15_000)
	m.Commandes = []Commande{{Parue: m.Jour, Ville: "nord", Produit: "vaisselle", Quantite: 5_000, Prix: 800, Montant: Euros(50_000), Echeance: m.Jour + 60, Maison: "regie"}}
	return c, m
}

// Critère : quand le joueur absorbe un rival, tous les actionnaires restants sont payés, et tous les bâtiments et les liens sont à lui dès le lendemain.
func TestAbsorberUnRival(t *testing.T) {
	c, m := aAbsorber(t, 75_000)
	x, batiments := *m.cotation("regie"), slices.Clone(m.Maisons[1].Batiments)
	prix, err := m.ChiffrerAbsorption(c, "regie")
	if attendu := Centimes(float64(x.Valeur) * 0.25 * 1.3); err != nil || prix < attendu || prix > attendu+1 {
		t.Fatalf("%v, attendu %v, %v", prix, attendu, err)
	}
	n := reussir(t)(Absorber(c, m, "regie"))
	moi, lui := n.maison("joueur"), n.maison("regie")
	// L'argent : Vantour reçoit sa part, et la caisse de la Régie est au joueur.
	if recu := n.maison("vantour").Tresorerie - m.maison("vantour").Tresorerie; recu != prix*10_000/25_000 || recu <= 0 {
		t.Errorf("Vantour reçoit %v sur %v", recu, prix)
	}
	if moi.Tresorerie != m.Maisons[0].Tresorerie-prix+m.Maisons[1].Tresorerie || moi.Dette() != Euros(3_600) || moi.Emprunts[1].Numero != 2 || moi.Emprunts[1].Reste != Euros(2_400) {
		t.Errorf("caisse %v, dettes %+v", moi.Tresorerie, moi.Emprunts)
	}
	if len(moi.Batiments) != len(m.Maisons[0].Batiments)+len(batiments) || !reflect.DeepEqual(*lui, Maison{Id: "regie", Nom: "Régie Brumeval", Absorbee: true}) {
		t.Errorf("%+v ; il reste à la Régie %+v", moi.Batiments, lui)
	}
	// Ses actions du joueur lui reviennent, et elle n'est plus en bourse.
	if y := n.cotation("joueur"); y.Fondateur != 95_000 || len(y.Porteurs) != 0 || y.Partages[len(y.Partages)-1].Fondateur != 95_000 || n.cotation("regie") != nil {
		t.Errorf("%+v", y)
	}
	if n.Commandes[0].Maison != "joueur" || !auJournal(n, "vous absorbez Régie Brumeval") || slices.ContainsFunc(n.Villes[0].Notorietes, func(x Notoriete) bool { return x.Maison == "regie" }) {
		t.Errorf("%+v ; %+v", n.Commandes, n.Villes[0].Notorietes)
	}
	// Ce qu'elle lui vendait en gros passe par un lien. Ce que Vantour lui achetait, il l'achète maintenant au joueur.
	if len(n.Negoces) != 1 || n.Negoces[0].De != "r-gaz" || n.Negoces[0].A != "v-poterie" || !slices.Contains(n.LiensOuverts(), Lien{De: "r-gaz", A: "j-poterie"}) || !slices.Contains(n.LiensOuverts(), Lien{De: "r-poterie", A: "j-boutique"}) {
		t.Errorf("%+v ; %+v", n.Negoces, n.LiensOuverts())
	}
	// Le lendemain, tout travaille pour lui, par les liens d'avant et par les nouveaux.
	soir := Journee(c, n)
	for _, b := range batiments {
		if a, b := soir.chez(b.Id); a.Id != "joueur" || b.Depenses == 0 {
			t.Errorf("%s est à %s", b.Id, a.Id)
		}
	}
	for _, l := range []Lien{{De: "r-argile", A: "r-poterie"}, {De: "r-gaz", A: "r-poterie"}, {De: "r-poterie", A: "r-boutique"}, {De: "r-gaz", A: "j-poterie"}, {De: "r-poterie", A: "j-boutique"}} {
		if !slices.ContainsFunc(soir.Maisons[0].Flux, func(f Flux) bool { return f.De == l.De && f.A == l.A }) {
			t.Errorf("rien ne suit le lien %v : %+v", l, soir.Maisons[0].Flux)
		}
	}
	if soir.Commandes[0].Livre == 0 {
		t.Errorf("sa commande n'est plus livrée : %+v", soir.Commandes)
	}
	j := dernier(soir)
	if j.Caisse != dernier(m).Caisse+(m.Maisons[0].Tresorerie-dernier(m).Caisse)+j.Ventes-j.Depenses-j.Investi+j.Emprunte-j.Place+j.Leve {
		t.Errorf("les comptes : %+v", j)
	}
	// Elle ne revient pas.
	soir = jouer(c, soir, 3*publierTous)
	if a := soir.maison("regie"); len(a.Batiments) != 0 || a.Tresorerie != 0 || len(a.Historique) != 0 || soir.cotation("regie") != nil || soir.maison("joueur").Faillite {
		t.Errorf("%+v", a)
	}
}

// Une route d'une maison absorbée continue, pour le joueur.
func TestAbsorberGardeLesRoutes(t *testing.T) {
	c, m := aAbsorber(t, 80_000)
	m.Maisons[1].Batiments = append(m.Maisons[1].Batiments, NouveauBatiment(c, Noeud{Id: "r-sud", Nom: "Boutique du Sud", Ville: "sud", Genre: Boutique, Produit: "vaisselle"}, false))
	m.Carte.Noeuds = append(slices.Clone(m.Carte.Noeuds), Noeud{Id: "r-sud", Ville: "sud", Genre: Boutique, Maison: "regie", Produit: "vaisselle", Place: &Place{X: 20, Z: 20}})
	m.tracer(&m.Maisons[1], "r-poterie", "r-sud", "vaisselle", 30)
	batiment(&m, "r-poterie").Sortie.ajouter(5_000, 0.5, 5_000*c.Cout("vaisselle")) // de quoi servir les siens, et la route
	n := jouer(c, reussir(t)(Absorber(c, m, "regie")), 4)
	if l := n.TrajetsDe("joueur"); len(l) != 1 || l[0].De != "r-poterie" || l[0].Parti+l[0].Recu == 0 {
		t.Errorf("%+v", n.Trajets)
	}
}

func TestAbsorberDemandeTroisQuarts(t *testing.T) {
	c, m := aAbsorber(t, 74_999)
	if n, err := Absorber(c, m, "regie"); !errors.Is(err, ErrAbsorption) || !strings.Contains(err.Error(), "75 %") || !reflect.DeepEqual(n, m) {
		t.Errorf("%v", err)
	}
	c, m = aAbsorber(t, 75_000)
	prix, _ := m.ChiffrerAbsorption(c, "regie")
	m.Maisons[0].Tresorerie = prix - 1
	if lu, err := m.ChiffrerAbsorption(c, "regie"); !errors.Is(err, ErrArgent) || lu != prix {
		t.Errorf("trop cher : %v, %v", lu, err)
	}
	m.Maisons[0].Tresorerie = prix
	reussir(t)(Absorber(c, m, "regie"))
	for _, maison := range []string{"joueur", "personne"} {
		if _, err := Absorber(c, m, maison); !errors.Is(err, ErrCotation) {
			t.Errorf("%s : %v", maison, err)
		}
	}
}

// Une maison absorbée compte comme un rival de moins, même si la map lui prévoyait un bâtiment.
func TestUneMaisonAbsorbeeEstHorsJeu(t *testing.T) {
	c, m := aAbsorber(t, 80_000)
	m.Carte.Objectif = &Objectif{But: ButDernier, Echeance: 1000}
	m.Carte.Noeuds = append(slices.Clone(m.Carte.Noeuds), Noeud{Id: "r-tard", Ville: "nord", Genre: Ferme, Maison: "regie", Produit: "argile", Apparait: m.Jour + 2, Place: &Place{X: 30, Z: 30}})
	n := reussir(t)(Absorber(c, m, "regie"))
	if fait, voulu := n.Avancement(); fait != 1 || voulu != 2 {
		t.Errorf("%d rivaux sur %d", fait, voulu)
	}
	if n = jouer(c, n, 5); n.batiment("r-tard") != nil {
		t.Error("elle construit encore")
	}
}

// Les centaines de bâtiments d'une maison absorbée ne remplissent pas le journal le lendemain.
func TestAbsorberNeNoiePasLeJournal(t *testing.T) {
	c, m := aAbsorber(t, 80_000)
	modele := *batiment(&m, "r-boutique")
	for i := range 200 {
		b := modele
		b.Id, b.Rayons = "b"+string(rune(0x4e00+i)), slices.Clone(modele.Rayons)
		b.Etat, b.Rayons[0].Quantite = Manque, 0
		m.Maisons[1].Batiments = append(m.Maisons[1].Batiments, b)
	}
	n := reussir(t)(Absorber(c, m, "regie"))
	n.alerter(c, &n.Maisons[0])
	n.Jour++
	n.alerter(c, &n.Maisons[0])
	if k := lignes(n, "rupture"); k > 10 {
		t.Errorf("%d lignes en deux jours", k)
	}
	if !slices.ContainsFunc(n.Journal, func(e Evenement) bool { return strings.Contains(e.Texte, "vous absorbez") }) {
		t.Error("le journal a perdu la nouvelle")
	}
}
