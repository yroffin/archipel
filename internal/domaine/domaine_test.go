package domaine

import (
	"errors"
	"math"
	"reflect"
	"testing"
)

var essai = Catalogue{
	{Id: "ble", Nom: "Blé", Travail: Ecus(2)},
	{Id: "pain", Nom: "Pain", Travail: Ecus(1), Recette: []Ingredient{{"ble", 2}}, PrixReference: Ecus(8), Besoin: 1000},
}

func vivre(m Monde, jours int) Monde {
	for range jours {
		m = Journee(essai, m)
	}
	return m
}

func batiment(m *Monde, id string) *Batiment {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			if b := &m.Maisons[i].Batiments[j]; b.Id == id {
				return b
			}
		}
	}
	return nil
}

// Les chiffres du document de conception.
func TestPartsDeMarche(t *testing.T) {
	normal, cher := attrait(0.5, 0.3, Ecus(8), Ecus(8)), attrait(0.5, 0.3, 960, Ecus(8))
	for _, cas := range []struct {
		nom      string
		attraits []float64
		attendu  float64
	}{
		{"seul", []float64{normal}, 0.79},
		{"seul et plus cher", []float64{cher}, 0.67},
		{"face à un rival identique", []float64{normal, normal}, 0.44},
		{"plus cher que le rival", []float64{cher, normal}, 0.30},
	} {
		if part := Parts(cas.attraits)[0]; math.Abs(part-cas.attendu) > 0.005 {
			t.Errorf("%s : %.3f au lieu de %.2f", cas.nom, part, cas.attendu)
		}
	}
}

func TestCoutDuPain(t *testing.T) {
	if c := essai.Cout("pain"); c != Ecus(5) {
		t.Errorf("le pain coûte %v", c)
	}
}

func TestUneHausseDePrixFaitPerdreDesClients(t *testing.T) {
	m := NouveauMonde(essai, 1)
	cher, err := FixerPrix(essai, m, "joueur-boutique", 960)
	if err != nil {
		t.Fatal(err)
	}
	m, cher = vivre(m, 1), vivre(cher, 1)
	if a, b := batiment(&m, "joueur-boutique").Demande, batiment(&cher, "joueur-boutique").Demande; b >= a {
		t.Errorf("%d clients au prix normal, %d plus cher", a, b)
	}
}

func TestSansBleLAtelierSArrete(t *testing.T) {
	m := NouveauMonde(essai, 1)
	batiment(&m, "joueur-atelier").Entrees[0].Quantite = 0
	m = vivre(m, 1)
	if b := batiment(&m, "joueur-atelier"); b.Etat != Manque || b.Fait != 0 {
		t.Errorf("l'atelier est %q et a fait %d pains", b.Etat, b.Fait)
	}
}

func TestUnStockPleinBloqueLaFerme(t *testing.T) {
	m := NouveauMonde(essai, 1)
	batiment(&m, "joueur-atelier").Entrees[0].Quantite = 3000
	batiment(&m, "joueur-ferme").Sortie.Quantite = 3000
	m = vivre(m, 1)
	if b := batiment(&m, "joueur-ferme"); b.Etat != Plein || b.Fait != 0 {
		t.Errorf("la ferme est %q et a récolté %d", b.Etat, b.Fait)
	}
}

func TestLaMemeGraineDonneLaMemePartie(t *testing.T) {
	a, b := vivre(NouveauMonde(essai, 7), 200), vivre(NouveauMonde(essai, 7), 200)
	if !reflect.DeepEqual(a, b) {
		t.Error("deux parties différentes")
	}
	if reflect.DeepEqual(a.Maisons, vivre(NouveauMonde(essai, 8), 200).Maisons) {
		t.Error("la graine ne change rien")
	}
}

func TestJourneeNeTouchePasLeMondeRecu(t *testing.T) {
	m := vivre(NouveauMonde(essai, 3), 40)
	copie := m.Copie()
	vivre(m, 10)
	if !reflect.DeepEqual(m, copie) {
		t.Error("le monde reçu a changé")
	}
}

func TestLeRivalRepondAuxPrix(t *testing.T) {
	m, err := FixerPrix(essai, NouveauMonde(essai, 1), "joueur-boutique", 750)
	if err != nil {
		t.Fatal(err)
	}
	m = vivre(m, 60)
	if p := batiment(&m, "brumeval-boutique").Prix; p >= Ecus(8) || p < 575 {
		t.Errorf("la régie vend à %v", p)
	}
}

// L'argent ne sort que des comptes affichés, et les stocks restent dans leurs murs, pendant deux ans.
func TestLesComptesTombentJuste(t *testing.T) {
	m := NouveauMonde(essai, 5)
	for range 730 {
		n := Journee(essai, m)
		for i, a := range n.Maisons {
			ecart := a.Tresorerie - m.Maisons[i].Tresorerie - a.Ventes + a.Depenses
			if ecart != 0 && (a.Joueur || ecart > 0) { // le rival paie aussi ses travaux
				t.Fatalf("jour %d, %s : écart de %v", n.Jour, a.Nom, ecart)
			}
			for _, b := range a.Batiments {
				if b.Sortie.Quantite < 0 || b.Sortie.Quantite > b.PlaceSortie() || b.Fait < 0 {
					t.Fatalf("jour %d, %s : %+v", n.Jour, b.Id, b)
				}
				for _, s := range b.Entrees {
					if s.Quantite < 0 || s.Quantite > b.PlaceEntree(essai, s.Produit) {
						t.Fatalf("jour %d, %s : %+v", n.Jour, b.Id, s)
					}
				}
			}
		}
		m = n
	}
	if m.Finie() {
		t.Error("un joueur qui ne fait rien ne doit pas être ruiné par les réglages de départ")
	}
}

func TestFaillite(t *testing.T) {
	m := NouveauMonde(essai, 1)
	m.Maisons[0].Tresorerie = -Ecus(20_000)
	m = vivre(m, 1)
	if !m.Finie() {
		t.Fatal("la partie continue")
	}
	if jour := m.Jour; vivre(m, 3).Jour != jour {
		t.Error("le temps avance après la fin")
	}
	if _, err := Agrandir(m, "joueur-ferme"); !errors.Is(err, ErrFinie) {
		t.Errorf("ordre accepté : %v", err)
	}
}

func TestOrdresRefuses(t *testing.T) {
	m := NouveauMonde(essai, 1)
	pauvre := m.Copie()
	pauvre.Maisons[0].Tresorerie = 0
	grand := m.Copie()
	batiment(&grand, "joueur-ferme").Niveau = NiveauMax
	for nom, cas := range map[string]struct {
		ordre   func() (Monde, error)
		attendu error
	}{
		"chez le rival":     {func() (Monde, error) { return Agrandir(m, "brumeval-ferme") }, ErrBatiment},
		"sans argent":       {func() (Monde, error) { return Agrandir(pauvre, "joueur-ferme") }, ErrArgent},
		"trop grand":        {func() (Monde, error) { return Agrandir(grand, "joueur-ferme") }, ErrNiveauMax},
		"prix nul":          {func() (Monde, error) { return FixerPrix(essai, m, "joueur-boutique", 0) }, ErrPrix},
		"prix fou":          {func() (Monde, error) { return FixerPrix(essai, m, "joueur-boutique", Ecus(25)) }, ErrPrix},
		"prix d'une ferme":  {func() (Monde, error) { return FixerPrix(essai, m, "joueur-ferme", Ecus(8)) }, ErrPrix},
		"bâtiment inconnu ": {func() (Monde, error) { return Agrandir(m, "lune") }, ErrBatiment},
	} {
		if _, err := cas.ordre(); !errors.Is(err, cas.attendu) {
			t.Errorf("%s : %v", nom, err)
		}
	}
}

func TestAgrandirCouteEtAgrandit(t *testing.T) {
	m, err := Agrandir(NouveauMonde(essai, 1), "joueur-ferme")
	if err != nil {
		t.Fatal(err)
	}
	if b := batiment(&m, "joueur-ferme"); b.Capacite() != 2000 || m.Maisons[0].Tresorerie != Ecus(8_000) {
		t.Errorf("capacité %d, caisse %v", b.Capacite(), m.Maisons[0].Tresorerie)
	}
}

func TestCatalogueRefuse(t *testing.T) {
	if err := essai.Verifier(); err != nil {
		t.Fatal(err)
	}
	for nom, c := range map[string]Catalogue{
		"vide":               {},
		"en double":          {essai[0], essai[0]},
		"ingrédient inconnu": {essai[1]},
		"sans besoin":        {{Id: "a", Nom: "A", Travail: 1, PrixReference: 5}},
	} {
		if c.Verifier() == nil {
			t.Errorf("%s : accepté", nom)
		}
	}
}
