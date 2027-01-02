package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// prete est le catalogue d'essai, avec une banque.
func prete() Catalogue {
	c := essai
	c.Banque = Banque{Durees: []int{1, 2, 4}, Minimum: Euros(1_000), Revente: 100, Resultat: 100, TauxMin: 600, TauxMax: 1800, TauxDecouvert: 3600}
	return c
}

// riche commence une partie où le joueur a de quoi tenir, sans rien changer au plafond de la banque.
func riche() Monde {
	m := NouveauMonde(essai, carte, 5)
	m.Maisons[0].Tresorerie = Euros(200_000)
	return m
}

func TestEmprunterMonteLaCaisseEtDonneToutLEcheancier(t *testing.T) {
	c, m := prete(), riche()
	avant := m.Copie()
	for rang, ans := range []int{1, 2, 4} {
		n := reussir(t)(Emprunter(c, m, Euros(1_000), ans))
		if n.Maisons[0].Tresorerie != m.Maisons[0].Tresorerie+Euros(1_000) || n.Maisons[0].Dette() != m.Maisons[0].Dette()+Euros(1_000) {
			t.Errorf("%d ans : caisse %v, dette %v", ans, n.Maisons[0].Tresorerie, n.Maisons[0].Dette())
		}
		e := n.Maisons[0].Emprunts[rang]
		lignes := e.Echeancier()
		if e.Numero != rang+1 || len(lignes) != 12*ans {
			t.Fatalf("%d ans : %+v, %d échéances", ans, e, len(lignes))
		}
		reste := e.Montant
		for i, x := range lignes {
			reste -= x.Capital
			derniere := i == len(lignes)-1
			if x.Jour != m.Jour+30*(i+1) || x.Reste != reste || x.Interets <= 0 || x.Montant() > e.Mensualite || (!derniere && x.Montant() != e.Mensualite) {
				t.Errorf("%d ans, échéance %d : %+v", ans, i, x)
			}
		}
		if reste != 0 {
			t.Errorf("%d ans : il reste %v", ans, reste)
		}
		m = n
	}
	if n := riche(); !reflect.DeepEqual(avant, n) {
		t.Error("l'ordre a changé le monde reçu")
	}
}

// Chaque jour, la caisse s'explique au centime, et le dernier paiement éteint la dette.
func TestToutesLesEcheancesPayeesLaDetteEstNulle(t *testing.T) {
	c := prete()
	for _, montant := range []Centimes{Euros(1_000), 123_457, 333_333} {
		m := reussir(t)(Emprunter(c, riche(), montant, 1))
		signe, caisse := m.Jour, Euros(200_000)
		attendus, interets, emprunte := m.Maisons[0].Emprunts[0].Echeancier(), Centimes(0), Centimes(0)
		for range 365 {
			m = Journee(c, m)
			j, a := dernier(m), m.Maisons[0]
			if a.Tresorerie != caisse+j.Ventes-j.Depenses-j.Investi+j.Emprunte {
				t.Fatalf("jour %d : %v après %v ; %+v", m.Jour, a.Tresorerie, caisse, j)
			}
			if rang := (m.Jour-signe)/30 - 1; (m.Jour-signe)%30 == 0 && rang < 12 {
				x := attendus[rang]
				if j.Emprunte != -x.Capital || j.Interets != x.Interets || a.Dette() != x.Reste {
					t.Errorf("jour %d : %+v, dette %v ; attendu %+v", m.Jour, j, a.Dette(), x)
				}
			} else if j.Interets != 0 || (m.Jour > signe+1 && j.Emprunte != 0) {
				t.Errorf("jour %d, sans échéance : %+v", m.Jour, j)
			}
			caisse = a.Tresorerie
			interets += j.Interets
			emprunte += j.Emprunte
		}
		if a := m.Maisons[0]; a.Dette() != 0 || len(a.Emprunts) != 0 || emprunte != 0 || interets <= 0 {
			t.Errorf("%v : dette %v, %v non rendus, %v d'intérêts", montant, a.Dette(), emprunte, interets)
		}
		if citer(m, "est remboursé") != 1 {
			t.Errorf("le journal ne le dit pas une fois : %v", m.Journal)
		}
	}
}

func TestRembourserEnAvanceNePaiePasLesInteretsRestants(t *testing.T) {
	c := prete()
	m := reussir(t)(Emprunter(c, riche(), Euros(5_000), 4))
	e := m.Maisons[0].Emprunts[0]
	// Le jour même : rien de plus que le montant.
	if n := reussir(t)(Rembourser(m, e.Numero)); n.Maisons[0].Tresorerie != Euros(200_000) || n.Maisons[0].Dette() != 0 {
		t.Errorf("le jour même : %+v", n.Maisons[0])
	}
	for range 70 { // deux échéances et dix jours
		m = Journee(c, m)
	}
	e = m.Maisons[0].Emprunts[0]
	courus := (e.Reste*Centimes(e.Taux)*10 + 1_800_000) / 3_600_000
	caisse := m.Maisons[0].Tresorerie
	n := reussir(t)(Rembourser(m, e.Numero))
	if paye := caisse - n.Maisons[0].Tresorerie; e.Payees != 2 || paye != e.Reste+courus || n.Maisons[0].Dette() != 0 {
		t.Errorf("payé %v pour %v et %v d'intérêts ; %+v", paye, e.Reste, courus, e)
	}
	if m.Maisons[0].Dette() == 0 {
		t.Error("l'ordre a changé le monde reçu")
	}
	// Ces intérêts sont dans les dépenses du lendemain, le reste est hors du résultat, et plus rien n'est pris ensuite.
	sans := m.Copie()
	sans.Maisons[0].Emprunts = nil
	n, sans = Journee(c, n), Journee(c, sans)
	if j, temoin := dernier(n), dernier(sans); j.Interets != courus || j.Depenses != temoin.Depenses+courus || j.Emprunte != -e.Reste || j.Ventes != temoin.Ventes {
		t.Errorf("le lendemain : %+v ; sans emprunt : %+v", j, temoin)
	}
	for range 60 {
		n = Journee(c, n)
		if j := dernier(n); j.Interets != 0 || j.Emprunte != 0 {
			t.Fatalf("jour %d : %+v", n.Jour, j)
		}
	}

	m.Maisons[0].Tresorerie = e.Reste + courus - 1
	if _, err := Rembourser(m, e.Numero); !errors.Is(err, ErrArgent) {
		t.Errorf("sans argent : %v", err)
	}
	if _, err := Rembourser(m, 9); !errors.Is(err, ErrSansEmprunt) {
		t.Errorf("un emprunt inconnu : %v", err)
	}
}

func TestLaBanqueRefuseEtDitPourquoi(t *testing.T) {
	c, m := prete(), riche()
	x := m.Credit(c, m.Maisons[0])
	if x.Libre < Euros(2_000) || x.Plafond != x.Revente || x.Libre > x.Plafond {
		t.Fatalf("le premier jour : %+v", x)
	}
	for _, cas := range []struct {
		montant Centimes
		ans     int
		err     error
		dit     string
	}{
		{x.Libre + 1, 1, ErrPlafond, "encore " + x.Libre.String()},
		{Euros(1_000) - 1, 1, ErrPetit, "1 000"},
		{-Euros(1_000), 1, ErrPetit, "au moins"},
		{Euros(1_000), 3, ErrDuree, "durée"},
		{Euros(1_000), 0, ErrDuree, "durée"},
	} {
		n, err := Emprunter(c, m, cas.montant, cas.ans)
		if !errors.Is(err, cas.err) || !strings.Contains(strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(err.Error()), strings.NewReplacer("\u00a0", " ", "\u202f", " ").Replace(cas.dit)) || n.Maisons[0].Dette() != 0 {
			t.Errorf("%v sur %d ans : %v", cas.montant, cas.ans, err)
		}
	}
	// Tout emprunter est permis, puis plus rien.
	m = reussir(t)(Emprunter(c, m, x.Libre, 4))
	if _, err := Emprunter(c, m, Euros(1_000), 1); !errors.Is(err, ErrPlafond) {
		t.Errorf("au plafond : %v", err)
	}
	m.Maisons[0].Faillite = true
	if _, err := Emprunter(c, m, Euros(1_000), 1); !errors.Is(err, ErrFinie) {
		t.Errorf("après la faillite : %v", err)
	}
	if _, err := Rembourser(m, 1); !errors.Is(err, ErrFinie) {
		t.Errorf("après la faillite : %v", err)
	}
	// Sans banque au catalogue, personne ne prête.
	if _, err := Emprunter(essai, riche(), Euros(1_000), 1); err == nil {
		t.Error("prêté sans banque")
	}
}

// Le plafond suit les 90 derniers jours, pas avant, et une perte n'y retire rien.
func TestLePlafondSuitLeResultatEtLesBatiments(t *testing.T) {
	c, m := prete(), riche()
	depart := m.Credit(c, m.Maisons[0])
	a := &m.Maisons[0]
	for jour := range 100 {
		a.Historique = append(a.Historique, JourDeCompte{Jour: jour, Ventes: Euros(30), Depenses: Euros(20)})
	}
	if x := m.Credit(c, *a); x.Resultat != Euros(900) || x.Plafond != depart.Revente+Euros(900) {
		t.Errorf("après un gain : %+v", x)
	}
	for i := range a.Historique {
		a.Historique[i].Depenses = Euros(50)
	}
	if x := m.Credit(c, *a); x.Resultat != -Euros(1_800) || x.Plafond != depart.Revente {
		t.Errorf("après une perte : %+v", x)
	}
	a.Batiments = a.Batiments[:1]
	if x := m.Credit(c, *a); x.Revente >= depart.Revente || x.Revente <= 0 {
		t.Errorf("avec un seul bâtiment : %+v", x)
	}
}

func TestLeTauxMonteAvecLaDetteEtNeChangePlusEnsuite(t *testing.T) {
	c, m := prete(), riche()
	libre := m.Credit(c, m.Maisons[0]).Libre
	petit, err := m.Proposer(c, Euros(1_000), 1)
	if err != nil {
		t.Fatal(err)
	}
	gros, err := m.Proposer(c, libre, 1)
	if err != nil || petit.Taux < 600 || gros.Taux <= petit.Taux || gros.Taux > 1800 {
		t.Errorf("%d puis %d, %v", petit.Taux, gros.Taux, err)
	}
	m = reussir(t)(Emprunter(c, m, Euros(1_000), 1))
	if signe := m.Maisons[0].Emprunts[0]; signe != petit {
		t.Errorf("signé %+v, proposé %+v", signe, petit)
	}
	second, err := m.Proposer(c, Euros(1_000), 1)
	if err != nil || second.Taux <= petit.Taux {
		t.Errorf("le second est à %d, le premier à %d, %v", second.Taux, petit.Taux, err)
	}
	m = reussir(t)(Emprunter(c, m, Euros(1_000), 1))
	c.Banque.TauxMin, c.Banque.TauxMax = 5000, 9000 // même un autre réglage ne touche pas ce qui est signé
	for range 45 {
		m = Journee(c, m)
	}
	if e := m.Maisons[0].Emprunts[0]; e.Taux != petit.Taux || e.Mensualite != petit.Mensualite || e.Payees != 1 {
		t.Errorf("45 jours après : %+v ; signé : %+v", e, petit)
	}
}

func TestUnDecouvertCouteChaqueJour(t *testing.T) {
	c := prete()
	for _, maison := range []int{0, 1} {
		m := NouveauMonde(essai, carte, 5)
		for range 3 {
			m.Maisons[maison].Tresorerie = -Euros(1_500)
			avec, sans := Journee(c, m), Journee(essai, m) // sans banque, le découvert est gratuit
			a, b := avec.Maisons[maison], sans.Maisons[maison]
			pris := b.Tresorerie - a.Tresorerie
			if b.Tresorerie >= 0 {
				t.Fatalf("la caisse n'est plus négative : %v", b.Tresorerie)
			}
			// 36 % par an font un millième par jour, au centime le plus proche.
			if attendu := max(1, (-b.Tresorerie+500)/1000); pris != attendu || a.Depenses != b.Depenses+attendu {
				t.Errorf("%s, jour %d : %v pris sur %v, dépenses %v et %v", a.Nom, avec.Jour, pris, b.Tresorerie, a.Depenses, b.Depenses)
			}
			if j := dernier(avec); maison == 0 && (j.Interets != pris || j.Depenses != a.Depenses || j.Caisse != a.Tresorerie) {
				t.Errorf("les comptes : %+v", j)
			}
			m = avec
		}
	}
	m := riche()
	if avec, sans := Journee(c, m), Journee(essai, m); !reflect.DeepEqual(avec, sans) {
		t.Error("une caisse positive paie quelque chose")
	}
}

// Une échéance est toujours prise : elle peut mettre à découvert, et le journal le dit.
func TestUneEcheancePeutMettreADecouvert(t *testing.T) {
	c := prete()
	m := reussir(t)(Emprunter(c, riche(), Euros(5_000), 1))
	for range 29 {
		m = Journee(c, m)
	}
	m.Maisons[0].Tresorerie = 0
	temoin := m.Copie()
	temoin.Maisons[0].Emprunts = nil
	temoin.Maisons[0].Tresorerie = Euros(100_000)
	gagne := Journee(c, temoin).Maisons[0].Tresorerie - Euros(100_000)
	e := m.Maisons[0].Emprunts[0]
	m.Maisons[0].Tresorerie = e.Mensualite - gagne - Euros(10)
	m = Journee(c, m)
	if a := m.Maisons[0]; a.Tresorerie != -Euros(10)-1 || a.Emprunts[0].Payees != 1 || citer(m, "à découvert") != 1 {
		t.Errorf("caisse %v, %+v, %v", a.Tresorerie, a.Emprunts, m.Journal)
	}
}

func TestPourcentageSEcritCommeUnTaux(t *testing.T) {
	for taux, ecrit := range map[int]string{600: "6", 650: "6,5", 1234: "12,34", 605: "6,05"} {
		if lu := Pourcentage(taux); !strings.HasPrefix(lu, ecrit) || !strings.HasSuffix(lu, "%") || slices.Contains([]string{"6,50", "12,340"}, lu) {
			t.Errorf("%d : %q", taux, lu)
		}
	}
}
