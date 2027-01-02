package domaine

import (
	"errors"
	"math"
	"strings"
	"testing"
)

// viser donne la map d'essai avec un objectif.
func viser(o Objectif) Carte {
	k := carte
	k.Objectif = &o
	return k
}

// lignes compte celles du journal qui contiennent ce texte.
func lignes(m Monde, texte string) (n int) {
	for _, e := range m.Journal {
		if strings.Contains(e.Texte, texte) {
			n++
		}
	}
	return n
}

func TestUnObjectifSeGagneUneSeuleFois(t *testing.T) {
	m := vivre(NouveauMonde(essai, viser(Objectif{But: ButCaisse, Montant: Euros(500_000), Echeance: 30}), 1), 3)
	if m.Issue != (Issue{}) || m.BilanAttend() {
		t.Fatalf("fini trop tôt : %+v", m.Issue)
	}
	m.maison("joueur").Tresorerie = Euros(600_000)
	m = vivre(m, 1)
	gagne := m.Issue
	if gagne.Jour != 5 || !gagne.Gagnee || Centimes(gagne.Fait) != m.maison("joueur").Tresorerie || !m.BilanAttend() || lignes(m, "Objectif atteint : avoir 500\u202f000 € en caisse") != 1 {
		t.Errorf("le jour même : %+v, %+v", gagne, m.Journal)
	}
	m.maison("joueur").Tresorerie = Euros(10_000) // l'argent part, la victoire reste
	m = vivre(m, 30)
	if m.Issue != gagne || lignes(m, "Objectif atteint")+lignes(m, "est manqué") > 1 {
		t.Errorf("jugé deux fois : %+v", m.Issue)
	}
}

func TestLEcheancePasseSansReussite(t *testing.T) {
	m := vivre(NouveauMonde(essai, viser(Objectif{But: ButCaisse, Montant: Euros(500_000), Echeance: 10}), 1), 8)
	if m.Jour != 9 || m.Issue.Jour != 0 || m.Carte.Objectif.JoursRestants(m.Jour) != 0 || m.Carte.Objectif.JoursRestants(7) != 2 {
		t.Fatalf("la veille : jour %d, %+v", m.Jour, m.Issue)
	}
	m.maison("joueur").Tresorerie = Euros(600_000) // « avant le jour 10 » : le soir du 10, c'est trop tard
	m = vivre(m, 1)
	if m.Issue.Jour != 10 || m.Issue.Gagnee || !m.BilanAttend() || lignes(m, "l'objectif est manqué") != 1 {
		t.Fatalf("à l'échéance : %+v, %+v", m.Issue, m.Journal)
	}
	if m.Finie() {
		t.Error("la partie ne peut pas continuer")
	}
	suite, err := Continuer(m)
	if err != nil || suite.BilanAttend() || m.Issue.Lue {
		t.Fatalf("%v, %+v", err, suite.Issue)
	}
	if suite = vivre(suite, 20); suite.Jour != 30 || suite.BilanAttend() || suite.Issue.Jour != 10 {
		t.Errorf("le bilan revient : jour %d, %+v", suite.Jour, suite.Issue)
	}
	if _, err := Continuer(suite); !errors.Is(err, ErrBilan) {
		t.Errorf("fermé deux fois : %v", err)
	}
}

func TestSansObjectifRienNeChange(t *testing.T) {
	libre := vivre(NouveauMonde(essai, carte, 1), 40)
	vise := vivre(NouveauMonde(essai, viser(Objectif{But: ButDernier, Echeance: 1000}), 1), 40)
	if libre.Issue != (Issue{}) || libre.BilanAttend() {
		t.Errorf("%+v", libre.Issue)
	}
	if _, err := Continuer(libre); !errors.Is(err, ErrBilan) {
		t.Errorf("%v", err)
	}
	if libre.Hasard != vise.Hasard || libre.maison("joueur").Tresorerie != vise.maison("joueur").Tresorerie {
		t.Error("un objectif change la partie")
	}
}

// Ce que prête la banque n'est pas gagné.
func TestUnEmpruntNeFaitPasGagner(t *testing.T) {
	m := NouveauMonde(essai, viser(Objectif{But: ButCaisse, Montant: Euros(50_000), Echeance: 30}), 1)
	a := m.maison("joueur")
	a.Emprunts = []Emprunt{{Numero: 1, Signe: 1, Montant: Euros(60_000), Taux: 600, Mois: 12, Mensualite: Euros(5_200), Reste: Euros(60_000)}}
	a.Tresorerie += Euros(60_000)
	if fait, voulu := m.Avancement(); Centimes(fait) != Euros(20_000) || Centimes(voulu) != Euros(50_000) {
		t.Errorf("%d sur %d", fait, voulu)
	}
	if m = vivre(m, 1); m.Issue.Jour != 0 {
		t.Errorf("gagné avec l'argent de la banque : %+v", m.Issue)
	}
}

func TestUnePartDeMarcheSeCompteVilleParVille(t *testing.T) {
	o := Objectif{But: ButPart, Produit: "pain", Part: 30, Villes: 2, Echeance: 30}
	m := vivre(NouveauMonde(essai, viser(o), 1), 1)
	route := func(ville string) *Route {
		for i := range m.Villes {
			for j := range m.Villes[i].Routes {
				if r := &m.Villes[i].Routes[j]; m.Villes[i].Id == ville && r.Boutique == "joueur-boutique" {
					return r
				}
			}
		}
		t.Fatalf("pas de route vers %s", ville)
		return nil
	}
	for _, cas := range []struct {
		nom        string
		pres, loin Route
		attendu    int
	}{
		{"deux villes", Route{Part: 0.5, Clients: 10, Ventes: 10}, Route{Part: 0.3, Clients: 4, Ventes: 4}, 2},
		{"une trop petite", Route{Part: 0.5, Clients: 10, Ventes: 10}, Route{Part: 0.29, Clients: 4, Ventes: 4}, 1},
		{"des clients repartis sans rien", Route{Part: 0.5, Clients: 10, Ventes: 5}, Route{Part: 0.9, Clients: 4, Ventes: 0}, 0},
		{"personne n'est venu", Route{Part: 0.5}, Route{Part: 0.5}, 2},
	} {
		for ville, voulue := range map[string]Route{"pres": cas.pres, "loin": cas.loin} {
			r := route(ville)
			r.Part, r.Clients, r.Ventes = voulue.Part, voulue.Clients, voulue.Ventes
		}
		batiment(&m, "joueur-boutique").Rayons[0].Quantite = 10
		if fait, voulu := m.Avancement(); fait != cas.attendu || voulu != 2 {
			t.Errorf("%s : %d sur %d", cas.nom, fait, voulu)
		}
	}
	batiment(&m, "joueur-boutique").Rayons[0].Quantite = 0
	if fait, _ := m.Avancement(); fait != 0 {
		t.Error("une boutique vide sert des clients")
	}
	// Jouée pour de vrai, la part est celle du marché.
	m = vivre(NouveauMonde(essai, viser(o), 1), 1)
	if v := m.Villes[0]; math.Abs(v.partServie(m.maison("joueur"), "pain")+v.partServie(m.maison("brumeval"), "pain")-1) > 0.2 {
		t.Errorf("%+v", v.Routes)
	}
}

func TestLesCommandesHonoreesSeComptent(t *testing.T) {
	m := vivre(NouveauMonde(essai, viser(Objectif{But: ButCommandes, Nombre: 2, Echeance: 60}), 1), 3)
	reserver(&m, 400)
	m = engager(m, 300, m.Jour+2)
	m = vivre(m, 1)
	if fait, voulu := m.Avancement(); fait != 1 || voulu != 2 || m.Issue.Jour != 0 {
		t.Fatalf("après une commande : %d sur %d", fait, voulu)
	}
	m = vivre(engager(m, 1000, m.Jour+1), 1)
	if m.Honorees != 1 || m.Finie() {
		t.Errorf("une commande manquée compte : %d", m.Honorees)
	}
	m.Commandes = nil
	reserver(&m, 400)
	m = engager(m, 300, m.Jour+2)
	m.Commandes[0].Maison = "brumeval"
	batiment(&m, "brumeval-atelier").Sortie = batiment(&m, "joueur-atelier").Sortie
	if m = vivre(m, 1); m.Honorees != 1 || m.Commandes[0].Reglee == 0 {
		t.Errorf("celle d'un rival compte : %d, %+v", m.Honorees, m.Commandes)
	}
	reserver(&m, 400)
	if m = vivre(engager(m, 300, m.Jour+2), 1); !m.Issue.Gagnee || m.Issue.Fait != 2 {
		t.Errorf("après deux : %+v", m.Issue)
	}
}

func TestLeDernierDeboutGagne(t *testing.T) {
	m := vivre(NouveauMonde(essai, viser(Objectif{But: ButDernier, Echeance: 60}), 1), 3)
	if fait, voulu := m.Avancement(); fait != 0 || voulu != 1 {
		t.Fatalf("%d sur %d", fait, voulu)
	}
	m.maison("brumeval").Tresorerie = -Euros(1_000_000)
	if m = vivre(m, 1); !m.maison("brumeval").Faillite || !m.Issue.Gagnee || m.Issue.Jour != m.Jour {
		t.Errorf("le jour de la faillite : %+v", m.Issue)
	}
}

// Une faillite finit la partie : l'objectif n'a plus de bilan à montrer.
func TestUnJoueurRuineNEstPasJuge(t *testing.T) {
	m := vivre(NouveauMonde(essai, viser(Objectif{But: ButCaisse, Montant: Euros(500_000), Echeance: 4}), 1), 2)
	m.maison("joueur").Tresorerie = -Euros(1_000_000)
	if m = vivre(m, 3); !m.Finie() || m.BilanAttend() {
		t.Errorf("%v, %+v", m.Finie(), m.Issue)
	}
}

func TestObjectifsRefuses(t *testing.T) {
	part := Objectif{But: ButPart, Produit: "pain", Part: 30, Villes: 3, Echeance: 730}
	avec := func(changer func(*Objectif)) Objectif { o := part; changer(&o); return o }
	for _, cas := range []struct {
		objectif Objectif
		faute    string // vide s'il est bon
	}{
		{part, ""},
		{Objectif{But: ButCaisse, Montant: 1, Echeance: 3}, ""},
		{Objectif{But: ButCommandes, Nombre: 1, Echeance: 3}, ""},
		{Objectif{But: ButDernier, Echeance: 3}, ""},
		{avec(func(o *Objectif) { o.Produit = "lune" }), `objectif : le produit "lune" n'existe pas`},
		{avec(func(o *Objectif) { o.Produit = "ble" }), `objectif : personne n'achète "ble"`},
		{avec(func(o *Objectif) { o.Villes = 4 }), "objectif : 4 villes demandées, la map n'en a que 3 avant l'échéance"},
		{avec(func(o *Objectif) { o.Echeance = 10 }), "objectif : 3 villes demandées, la map n'en a que 2 avant l'échéance"}, // la troisième sort de terre ce jour-là
		{avec(func(o *Objectif) { o.Villes = 0 }), "objectif : il faut au moins une ville"},
		{avec(func(o *Objectif) { o.Part = 100 }), "objectif : la part va de 1 à 99 %"},
		{avec(func(o *Objectif) { o.Echeance = 0 }), "objectif : il faut une échéance"},
		{avec(func(o *Objectif) { o.Montant = 5 }), "objectif : pour le but part_de_marche, seulement produit, part, villes et echeance"},
		{Objectif{But: ButCaisse, Echeance: 30}, "objectif : il faut un montant positif"},
		{Objectif{But: ButCommandes, Echeance: 30}, "objectif : il faut un nombre de commandes"},
		{Objectif{But: ButDernier, Echeance: 30, Nombre: 2}, "objectif : pour le but dernier_debout, seulement echeance"},
		{Objectif{But: "gloire", Echeance: 30}, `objectif : le but "gloire" n'existe pas`},
	} {
		err := viser(cas.objectif).Verifier(essai)
		if (cas.faute == "") != (err == nil) || (err != nil && !strings.Contains(err.Error(), cas.faute)) {
			t.Errorf("%+v : « %s » attendu, reçu : %v", cas.objectif, cas.faute, err)
		}
	}
	seul := viser(Objectif{But: ButDernier, Echeance: 30})
	seul.Maisons = seul.Maisons[:1]
	if err := seul.Verifier(essai); err == nil || !strings.Contains(err.Error(), "objectif : il faut au moins un rival") {
		t.Errorf("sans rival : %v", err)
	}
}

func TestUnObjectifSeDitEnUnePhrase(t *testing.T) {
	for attendu, o := range map[string]Objectif{
		"avoir 1\u202f000\u202f000 € en caisse, dette et émissions déduites, avant le jour 365": {But: ButCaisse, Montant: Euros(1_000_000), Echeance: 365},
		"servir 30 % des clients dans 5 villes (pain), avant le jour 730":                       {But: ButPart, Produit: "pain", Part: 30, Villes: 5, Echeance: 730},
		"livrer 20 commandes à temps, avant le jour 365":                                        {But: ButCommandes, Nombre: 20, Echeance: 365},
		"être la dernière maison debout, avant le jour 900":                                     {But: ButDernier, Echeance: 900},
	} {
		if lu := o.Dire(essai); lu != attendu {
			t.Errorf("%q, attendu %q", lu, attendu)
		}
	}
}
