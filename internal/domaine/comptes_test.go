package domaine

import (
	"slices"
	"testing"
)

// enVilles est la map d'essai à deux niveaux : la chaîne du joueur est à Près, son terrain à Loin.
func enVilles() Carte {
	k := carte
	k.Noeuds = slices.Clone(k.Noeuds)
	for i := range k.Noeuds {
		if n := &k.Noeuds[i]; n.Genre != CentreVille {
			n.Ville = "pres"
			if n.Id == "terrain" {
				n.Ville = "loin"
			}
		}
	}
	return k
}

// Chaque jour, la caisse ne bouge que du résultat des villes et de ce qui est investi.
func TestLesResultatsDesVillesExpliquentLaCaisse(t *testing.T) {
	m := NouveauMonde(essai, enVilles(), 5)
	caisse := m.Maisons[0].Tresorerie
	for range 400 {
		investi := Centimes(0)
		switch m.Jour {
		case 5:
			n, err := Acheter(essai, m, "terrain")
			if err != nil {
				t.Fatal(err)
			}
			m, investi = n, Euros(5_000)
		case 60:
			m.Maisons[0].Tresorerie += Euros(50_000) // de quoi payer, quels que soient les réglages
			caisse += Euros(50_000)
			n, err := Agrandir(essai, m, "joueur-ferme")
			if err != nil {
				t.Fatal(err)
			}
			m, investi = n, Euros(12_000)
		}
		m = Journee(essai, m)
		a := m.Maisons[0]
		j := a.Historique[len(a.Historique)-1]
		var resultat Centimes
		for _, v := range j.Villes {
			resultat += v.Ventes - v.Depenses
		}
		if j.Jour != m.Jour || j.Caisse != a.Tresorerie || j.Investi != investi || resultat != j.Resultat() || a.Tresorerie-caisse != resultat-investi {
			t.Fatalf("jour %d : caisse %v après %v, résultat %v, investi %v\n%+v", m.Jour, a.Tresorerie, caisse, resultat, investi, j)
		}
		if villes := len(j.Villes); (m.Jour <= 5 && villes != 1) || (m.Jour > 5 && villes != 2) {
			t.Fatalf("jour %d : %+v", m.Jour, j.Villes)
		}
		caisse = a.Tresorerie
	}
}

func TestUnInvestissementNEstPasUneDepense(t *testing.T) {
	depart := vivre(NouveauMonde(essai, carte, 1), 3)
	agrandi, err := Agrandir(essai, depart, "joueur-ferme")
	if err != nil {
		t.Fatal(err)
	}
	achete, err := Acheter(essai, depart, "terrain")
	if err != nil {
		t.Fatal(err)
	}
	for _, cas := range []struct {
		m       Monde
		montant Centimes
	}{{agrandi, Euros(12_000)}, {achete, Euros(5_000)}} {
		if a := cas.m.Maisons[0]; a.Investi != cas.montant || a.Depenses != depart.Maisons[0].Depenses {
			t.Errorf("investi %v, dépensé %v", a.Investi, a.Depenses)
		}
		a := vivre(cas.m, 1).Maisons[0]
		if j := a.Historique[len(a.Historique)-1]; j.Investi != cas.montant || j.Depenses >= cas.montant || a.Investi != 0 {
			t.Errorf("le lendemain : %+v, encore %v à compter", j, a.Investi)
		}
	}
}

func TestLHistoriqueGardeUnAn(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 400)
	h := m.Maisons[0].Historique
	if len(h) != 365 || h[0].Jour != m.Jour-364 || h[364].Jour != m.Jour {
		t.Fatalf("%d jours, du %d au %d", len(h), h[0].Jour, h[len(h)-1].Jour)
	}
	if h[334].Villes != nil || h[335].Villes == nil {
		t.Error("le détail par ville doit durer 30 jours")
	}
	// Celui d'un concurrent s'arrête à ce que lit la banque, et ne détaille rien.
	h = m.Maisons[1].Historique
	if len(h) != JoursDuCredit || h[len(h)-1].Jour != m.Jour || slices.ContainsFunc(h, func(j JourDeCompte) bool { return j.Villes != nil }) {
		t.Errorf("le concurrent garde %d jours", len(h))
	}
}

func TestUnBatimentConnaitSesComptesDeLaVeille(t *testing.T) {
	a := vivre(NouveauMonde(essai, carte, 1), 5).Maisons[0]
	var ventes, depenses Centimes
	for _, b := range a.Batiments {
		if (b.Ventes > 0) != (b.Genre == Boutique) || b.Depenses < b.Frais(essai) {
			t.Errorf("%s : ventes %v, dépenses %v", b.Id, b.Ventes, b.Depenses)
		}
		ventes, depenses = ventes+b.Ventes, depenses+b.Depenses
	}
	if ventes != a.Ventes || depenses != a.Depenses {
		t.Errorf("les bâtiments : %v et %v ; la maison : %v et %v", ventes, depenses, a.Ventes, a.Depenses)
	}
}
