package domaine

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"testing"
)

// affiche est l'essai avec de la publicité. Les villes ont de 1 000 à 3 000 habitants.
func affiche() Catalogue {
	c := essai
	c.Publicite = Publicite{Gain: 400, Oubli: 150, DemiEffet: Euros(10), Maximum: Euros(100), Effet: 3}
	return c
}

// seulEnScene retire son budget au concurrent, et donne au joueur de quoi payer.
func seulEnScene() Monde {
	m := NouveauMonde(affiche(), carte, 1)
	m.Maisons[0].Tresorerie = Euros(500_000)
	m.Maisons[1].Reputation = 0
	return m
}

func connu(m Monde, maison, ou string) float64 { return ville(m, ou).Notoriete(maison).Part }

func promouvoir(t *testing.T, m Monde, ou string, budget Centimes) Monde {
	t.Helper()
	m, err := Promouvoir(affiche(), m, ou, budget)
	if err != nil {
		t.Fatal(err)
	}
	return m
}

// Critère : quand un budget est tenu 30 jours, alors la notoriété monte dans cette ville et nulle part ailleurs.
func TestUnBudgetTenuFaitConnaitreDansSaVilleSeulement(t *testing.T) {
	c, avant := affiche(), seulEnScene()
	m := jouer(c, promouvoir(t, avant, "pres", Euros(30)), 30)
	if a, b := connu(avant, "joueur", "pres"), connu(m, "joueur", "pres"); b <= a+0.1 {
		t.Errorf("à Près : de %.3f à %.3f", a, b)
	}
	if a, b := connu(avant, "joueur", "loin"), connu(m, "joueur", "loin"); b >= a {
		t.Errorf("à Loin, sans budget : de %.3f à %.3f", a, b)
	}
	if n := ville(m, "neuve").Notoriete("joueur"); n.Part != 0 {
		t.Errorf("une ville apparue depuis connaît déjà le joueur : %+v", n)
	}
	if sans := jouer(c, avant, 30); connu(sans, "brumeval", "pres") != connu(m, "brumeval", "pres") {
		t.Error("la publicité du joueur a changé la notoriété du concurrent")
	}
}

// Critère : quand le budget est coupé, alors elle baisse chaque jour, sans passer sous zéro.
func TestSansBudgetLaNotorieteBaisseSansPasserSousZero(t *testing.T) {
	c := affiche()
	m := jouer(c, promouvoir(t, seulEnScene(), "pres", Euros(30)), 30)
	m = promouvoir(t, m, "pres", 0)
	for range 400 {
		avant := connu(m, "joueur", "pres")
		m = Journee(c, m)
		if apres := connu(m, "joueur", "pres"); apres >= avant || apres < 0 {
			t.Fatalf("jour %d : de %v à %v", m.Jour, avant, apres)
		}
	}
	if connu(m, "joueur", "pres") > 0.01 {
		t.Errorf("après 400 jours, on s'en souvient encore : %v", connu(m, "joueur", "pres"))
	}
}

// Critère : quand le budget double, alors le gain de notoriété fait moins que doubler.
func TestDoublerLeBudgetNeDoublePasLEffet(t *testing.T) {
	p, v := affiche().Publicite, Ville{Habitants: 3000}
	for _, depart := range []float64{0, 0.2, 0.7} {
		for budget := Centimes(1); budget <= p.BudgetMaximal(v)/2; budget *= 2 {
			for _, jours := range []int{1, 30} {
				sans, _ := p.Prevoir(v, depart, 0, jours)
				simple, _ := p.Prevoir(v, depart, budget, jours)
				double, _ := p.Prevoir(v, depart, 2*budget, jours)
				if double <= simple || double-sans >= 2*(simple-sans) {
					t.Errorf("de %.1f, %v pendant %d jours : +%v, le double : +%v", depart, budget, jours, simple-sans, double-sans)
				}
			}
		}
	}
}

// Critère : quand la réputation est sous la moyenne, alors plus de notoriété réduit la part de marché.
func TestEtreConnuAmplifieLaReputation(t *testing.T) {
	c := affiche()
	part := func(reputation, notoriete float64) float64 {
		m := NouveauMonde(c, carte, 1)
		m.Maisons[0].Reputation = reputation
		m.Villes[0].connaitre("joueur").Part = notoriete
		m = Journee(c, m)
		i := slices.IndexFunc(m.Villes[0].Routes, func(r Route) bool { return r.Boutique == "joueur-boutique" })
		return m.Villes[0].Routes[i].Part
	}
	if peu, tres := part(0.3, 0.1), part(0.3, 0.8); tres >= peu {
		t.Errorf("mauvaise réputation : %.3f peu connu, %.3f très connu", peu, tres)
	}
	if peu, tres := part(0.7, 0.1), part(0.7, 0.8); tres <= peu {
		t.Errorf("bonne réputation : %.3f peu connu, %.3f très connu", peu, tres)
	}
	if peu, tres := part(ReputationMoyenne, 0.1), part(ReputationMoyenne, 0.8); math.Abs(peu-tres) > 1e-12 {
		t.Errorf("réputation moyenne : %.3f peu connu, %.3f très connu", peu, tres)
	}
	if inconnu, autrefois := part(0.3, 0), c.Publicite.Renommee(0, 0.3); autrefois != 0 || inconnu <= 0 {
		t.Errorf("un inconnu : %v, %v", inconnu, autrefois)
	}
}

// Critère : quand une partie d'avant cette fiche est reprise, alors chaque maison est connue dans les villes où elle vend déjà.
func TestUnePartieDAvantRendConnuesLesMaisonsQuiVendent(t *testing.T) {
	m := NouveauMonde(affiche(), carte, 1)
	attendues := copierVilles(m.Villes)
	for i := range m.Villes {
		m.Villes[i].Notorietes = nil
	}
	m.Villes[1].Routes = slices.DeleteFunc(m.Villes[1].Routes, func(r Route) bool { return r.Boutique == "joueur-boutique" })
	attendues[1].Notorietes = attendues[1].Notorietes[1:]
	m.FaireConnaitre()
	for i, v := range m.Villes {
		if !reflect.DeepEqual(v.Notorietes, attendues[i].Notorietes) {
			t.Errorf("%s : %+v ; attendu : %+v", v.Nom, v.Notorietes, attendues[i].Notorietes)
		}
	}
	if n := m.Villes[0].Notoriete("joueur"); n.Part <= 0 || n.Budget != 0 || m.Villes[1].Notoriete("joueur").Part != 0 {
		t.Errorf("%+v", m.Villes)
	}
}

// Ce que la publicité coûte sort de la caisse chaque jour, et se compte dans sa ville, sans produit.
func TestLaPubliciteEstUneDepenseDeSaVille(t *testing.T) {
	c := affiche()
	k := enVilles()
	m := NouveauMonde(c, k, 1)
	m.Maisons[0].Tresorerie = Euros(500_000)
	sans, avec := Journee(c, m), Journee(c, promouvoir(t, m, "pres", Euros(40)))
	if ecart := sans.Maisons[0].Tresorerie - avec.Maisons[0].Tresorerie; ecart != Euros(40) {
		t.Errorf("la caisse a payé %v", ecart)
	}
	j := dernier(avec)
	if v := j.Villes[0]; v.Ville != "pres" || v.Publicite != Euros(40) || v.Depenses != dernier(sans).Villes[0].Depenses+Euros(40) {
		t.Errorf("%+v", v)
	}
	if a, b := duProduit(dernier(sans), ""), duProduit(j, ""); b.Frais-a.Frais != Euros(40) {
		t.Errorf("non attribué : %v puis %v", a.Frais, b.Frais)
	}
	var produits Centimes
	for _, v := range j.Villes {
		for _, p := range v.Produits {
			produits += p.Resultat()
		}
	}
	if produits != j.Resultat() {
		t.Errorf("par produit : %v, en tout : %v", produits, j.Resultat())
	}
}

func TestUneCaisseVideArreteLaPublicite(t *testing.T) {
	c := affiche()
	m := promouvoir(t, seulEnScene(), "pres", Euros(300))
	m.Maisons[0].Tresorerie = -Euros(500)
	for _, id := range []string{"joueur-ferme", "joueur-atelier"} {
		b := batiment(&m, id)
		b.Etat, b.Reprise, b.Sortie.Quantite = Arret, 100, 0
	}
	batiment(&m, "joueur-boutique").Rayons[0].Quantite = 0
	avant := connu(m, "joueur", "pres")
	m = Journee(c, m)
	if n := ville(m, "pres").Notoriete("joueur"); !n.Bloquee || n.Paye != 0 || n.Budget != Euros(300) || n.Part >= avant || !auJournal(m, "la caisse ne suffit pas, votre publicité") {
		t.Errorf("%+v\n%+v", n, m.Journal)
	}
	m.Maisons[0].Tresorerie = Euros(10_000)
	if n := ville(Journee(c, m), "pres").Notoriete("joueur"); n.Bloquee || n.Paye != Euros(300) {
		t.Errorf("la caisse remplie : %+v", n)
	}
}

func TestPublicitesRefusees(t *testing.T) {
	c, m := affiche(), NouveauMonde(affiche(), carte, 1)
	for _, cas := range []struct {
		ville  string
		budget Centimes
		refus  error
	}{
		{"pres", -1, ErrBudget}, {"pres", Euros(300) + 1, ErrBudget}, {"ailleurs", 100, ErrInconnu}, {"neuve", 100, ErrInconnu}, {"pres", Euros(300), nil},
	} {
		n, err := Promouvoir(c, m, cas.ville, cas.budget)
		if !errors.Is(err, cas.refus) || (err != nil && !reflect.DeepEqual(n, m)) {
			t.Errorf("%s, %v : %v", cas.ville, cas.budget, err)
		}
	}
	if ville(m, "pres").Notoriete("joueur").Budget != 0 {
		t.Error("l'ordre a changé le monde reçu")
	}
	m.Maisons[0].Faillite = true
	if _, err := Promouvoir(c, m, "pres", 100); !errors.Is(err, ErrFinie) {
		t.Error(err)
	}
}

// Une ville où l'on ne vend plus rien n'a plus de publicité à payer.
func TestVendreSaBoutiqueArreteSaPublicite(t *testing.T) {
	c := affiche()
	m, err := Revendre(c, promouvoir(t, seulEnScene(), "pres", Euros(30)), "joueur-boutique")
	if err != nil {
		t.Fatal(err)
	}
	if n := ville(Journee(c, m), "pres").Notoriete("joueur"); n.Budget != 0 || n.Paye != 0 || n.Part == 0 {
		t.Errorf("%+v", n)
	}
}

// Les concurrents suivent tous la même conduite : une part de leurs ventes, seulement avec une bonne réputation, et jamais plus que leur caisse.
func TestUnConcurrentFaitDeLaPubliciteSelonSesVentes(t *testing.T) {
	c := affiche()
	econome := sage
	econome.Reserve = 100_000 // rien ne dort dans sa caisse
	c.Caracteres = sages(econome)
	semaine := func(reputation float64, caisse Centimes) Monde {
		m := NouveauMonde(c, carte, 1)
		m.Jour = joursEntrePrix - 1
		m.Maisons[1].Reputation, m.Maisons[1].Tresorerie = reputation, caisse
		return Journee(c, m)
	}
	m := semaine(0.9, Euros(500_000))
	for _, id := range []string{"pres", "loin"} {
		v, ventes := ville(m, id), Centimes(0)
		for _, r := range v.Routes {
			if r.Boutique == "brumeval-boutique" {
				ventes += Centimes(r.Ventes)
			}
		}
		n := v.Notoriete("brumeval")
		if n.Budget <= 0 || n.Budget > c.Publicite.BudgetMaximal(v) || n.Budget > ventes*Euros(8)*Centimes(sage.Publicite)/100 {
			t.Errorf("%s : %v pour %d ventes", id, n.Budget, ventes)
		}
	}
	if auJournal(m, "publicité") {
		t.Error("le journal dit la publicité d'un concurrent")
	}
	if suite := Journee(c, m); ville(suite, "pres").Notoriete("brumeval").Paye != ville(m, "pres").Notoriete("brumeval").Budget {
		t.Error("il ne paie pas ce qu'il a décidé")
	}
	if n := ville(semaine(0.2, Euros(500_000)), "pres").Notoriete("brumeval"); n.Budget != 0 {
		t.Errorf("mal réputé, il se montre : %+v", n)
	}
	pauvre := semaine(0.9, 0)
	total := Centimes(0)
	for _, v := range pauvre.Villes {
		total += v.Notoriete("brumeval").Budget
	}
	if total > max(0, pauvre.Maisons[1].Tresorerie)/joursDePublicite {
		t.Errorf("%v par jour avec %v en caisse", total, pauvre.Maisons[1].Tresorerie)
	}
}

// Ce qui dort dans sa caisse, au-delà de sa réserve, part aussi en publicité, sans dépasser ce qu'une ville peut en voir.
func TestUnConcurrentMetEnPubliciteCeQuiDort(t *testing.T) {
	semaine := func(reserve int) (total Centimes) {
		c, x := affiche(), sage
		x.Reserve = reserve
		c.Caracteres = sages(x)
		m := NouveauMonde(c, carte, 1)
		m.Jour = joursEntrePrix - 1
		m.Maisons[1].Reputation, m.Maisons[1].Tresorerie = 0.9, Euros(500_000)
		for _, v := range Journee(c, m).Villes {
			budget := v.Notoriete("brumeval").Budget
			if budget > c.Publicite.BudgetMaximal(v) {
				t.Errorf("%s : %v, plus que le maximum", v.Id, budget)
			}
			total += budget
		}
		return total
	}
	if garde, dort := semaine(100_000), semaine(2); dort <= garde {
		t.Errorf("%v quand il garde tout, %v quand sa caisse dort", garde, dort)
	}
}

// Il ne connaît que ce qui est public : la caisse et le budget du joueur ne changent pas le sien.
func TestUnConcurrentNeVoitPasLeBudgetDuJoueur(t *testing.T) {
	c := affiche()
	m := NouveauMonde(c, carte, 1)
	m.Jour = joursEntrePrix - 1
	m.Maisons[0].Tresorerie, m.Maisons[1].Reputation = Euros(1_000), 0.9
	riche := promouvoir(t, m, "pres", Euros(200))
	riche.Maisons[0].Tresorerie = Euros(900_000)
	a, b := Journee(c, m), Journee(c, riche)
	for _, id := range []string{"pres", "loin"} {
		if x, y := ville(a, id).Notoriete("brumeval"), ville(b, id).Notoriete("brumeval"); x != y || x.Budget == 0 {
			t.Errorf("%s : %+v puis %+v", id, x, y)
		}
	}
}

func TestPublicitesImpossibles(t *testing.T) {
	bonne := affiche().Publicite
	for nom, changer := range map[string]func(*Publicite){
		"gain nul": func(p *Publicite) { p.Gain = 0 }, "gain énorme": func(p *Publicite) { p.Gain = 10_001 }, "oubli nul": func(p *Publicite) { p.Oubli = 0 },
		"demi-effet nul": func(p *Publicite) { p.DemiEffet = 0 }, "maximum trop petit": func(p *Publicite) { p.Maximum = p.DemiEffet - 1 }, "effet nul": func(p *Publicite) { p.Effet = 0 },
	} {
		p := bonne
		if changer(&p); p.verifier() == nil {
			t.Errorf("%s : accepté", nom)
		}
	}
	if err := errors.Join(bonne.verifier(), Publicite{}.verifier()); err != nil {
		t.Error(err)
	}
}
