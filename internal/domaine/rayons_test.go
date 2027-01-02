package domaine

import (
	"reflect"
	"strings"
	"testing"
)

// varie ajoute à l'essai le lait, le fromage, la brioche et le vin.
var varie = Catalogue{Produits: append(essai.Produits[:len(essai.Produits):len(essai.Produits)],
	Produit{Id: "lait", Nom: "Lait", Travail: Euros(2)},
	Produit{Id: "raisin", Nom: "Raisin", Travail: Euros(2)},
	Produit{Id: "fromage", Nom: "Fromage", Travail: Euros(1), Recette: []Ingredient{{"lait", 2}}, PrixReference: Euros(8), Besoin: 250, Regard: RegardPrix, Famille: Alimentation},
	Produit{Id: "brioche", Nom: "Brioche", Travail: Euros(1), Recette: []Ingredient{{"ble", 1}, {"lait", 1}}, PrixReference: Euros(8), Besoin: 250, Regard: RegardPrix, Famille: Alimentation},
	Produit{Id: "vin", Nom: "Vin", Travail: Euros(1), Recette: []Ingredient{{"raisin", 2}}, PrixReference: Euros(8), Besoin: 250, Regard: RegardQualite, Famille: Alimentation},
), Batiments: essai.Batiments, Caracteres: essai.Caracteres}

// halles a une boutique de trois rayons. La ferme de lait livre deux ateliers.
var halles = Carte{Id: "halles", Nom: "Halles",
	Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(50_000), ""}},
	Noeuds: []Noeud{
		{Id: "ville", Genre: CentreVille, Nom: "Ville", Habitants: 4000},
		{Id: "ble", Genre: Ferme, Maison: "joueur", Produit: "ble"},
		{Id: "lait", Genre: Ferme, Maison: "joueur", Produit: "lait"},
		{Id: "four", Genre: Atelier, Maison: "joueur", Produit: "pain"},
		{Id: "fromagerie", Genre: Atelier, Maison: "joueur", Produit: "fromage"},
		{Id: "brioches", Genre: Atelier, Maison: "joueur", Produit: "brioche"},
		{Id: "boutique", Genre: Boutique, Maison: "joueur", Produits: []string{"pain", "fromage", "brioche"}},
	},
	Liens: []Lien{{De: "ble", A: "four"}, {De: "ble", A: "brioches"}, {De: "lait", A: "fromagerie"}, {De: "lait", A: "brioches"},
		{De: "four", A: "boutique"}, {De: "fromagerie", A: "boutique"}, {De: "brioches", A: "boutique"}, {"boutique", "ville", 1}},
}.Disposer()

func TestLesRayonsSePartagentLaCapacite(t *testing.T) {
	if err := halles.Verifier(varie); err != nil {
		t.Fatal(err)
	}
	m, satures := NouveauMonde(varie, halles, 1), 0
	for range 60 {
		m = Journee(varie, m)
		b := batiment(&m, "boutique")
		total := 0
		var recette Centimes
		for _, r := range b.Rayons {
			if r.Fait > r.Demande || r.Quantite < 0 || r.Quantite > b.PlaceRayon(varie, r.Produit) {
				t.Fatalf("jour %d : %+v", m.Jour, r)
			}
			total += r.Fait
			recette += Centimes(r.Fait) * r.Prix
		}
		if total != b.Fait || total > b.Capacite(varie) || recette != b.Ventes {
			t.Fatalf("jour %d : %d ventes pour %d places, %+v", m.Jour, total, b.Capacite(varie), b)
		}
		if b.Etat == Sature {
			satures++
		}
		vendus := 0
		for _, r := range m.Villes[0].Routes {
			vendus += r.Ventes
		}
		if vendus != total {
			t.Fatalf("jour %d : %d ventes en ville, %d en boutique", m.Jour, vendus, total)
		}
	}
	if satures == 0 {
		t.Error("la boutique n'a jamais été trop petite : l'essai ne prouve rien")
	}
}

func TestUneBoutiqueTropPetiteSertChaqueRayonAutant(t *testing.T) {
	a := Maison{}
	b := Batiment{Genre: Boutique, Niveau: 1, Rayons: []Rayon{
		{Stock: Stock{Produit: "pain", Quantite: 900, Qualite: 0.5}, Prix: 100, Demande: 801}, {Stock: Stock{Produit: "fromage", Quantite: 100, Qualite: 0.5}, Prix: 200, Demande: 400}, {Stock: Stock{Produit: "brioche", Quantite: 0, Qualite: 0.5}, Prix: 300, Demande: 50}}}
	a.servir(varie, &b)
	if p, f, v := b.Rayons[0].Fait, b.Rayons[1].Fait, b.Rayons[2].Fait; p != 533 || f != 67 || v != 0 || b.Fait != 600 || b.Etat != Sature {
		t.Errorf("%d, %d et %d : %+v", p, f, v, b)
	}
}

func TestUnRayonVideNeGenePasLesAutres(t *testing.T) {
	plein := NouveauMonde(varie, halles, 1)
	batiment(&plein, "boutique").Niveau = 5 // de la place pour tous
	for i := range batiment(&plein, "boutique").Rayons {
		batiment(&plein, "boutique").Rayons[i].Quantite = 1000
	}
	vide := plein.Copie()
	batiment(&vide, "boutique").Rayons[1].Quantite = 0
	batiment(&vide, "fromagerie").Sortie.Quantite = 0
	plein, vide = Journee(varie, plein), Journee(varie, vide)
	a, b := batiment(&plein, "boutique"), batiment(&vide, "boutique")
	if b.Rayons[1].Fait != 0 || !b.Rayons[1].EnRupture() || b.Etat != Manque {
		t.Fatalf("%+v", b)
	}
	if a.Rayons[0].Fait == 0 || a.Rayons[0].Fait != b.Rayons[0].Fait || a.Rayons[2].Fait != b.Rayons[2].Fait || b.Rayons[0].EnRupture() {
		t.Errorf("avec du fromage : %+v\nsans : %+v", a.Rayons, b.Rayons)
	}
	if texte := vide.Journal[len(vide.Journal)-1].Texte; !strings.Contains(texte, "rupture (fromage)") {
		t.Errorf("journal : %s", texte)
	}
}

func TestUneFermeDeLaitSePartageEntreDeuxAteliers(t *testing.T) {
	m := NouveauMonde(varie, halles, 1)
	batiment(&m, "lait").Sortie = Stock{Produit: "lait", Quantite: 1001, Qualite: 0.5}
	batiment(&m, "fromagerie").Entrees[0].Quantite = 2900 // il reste 100 places
	batiment(&m, "brioches").Entrees[1].Quantite = 0
	batiment(&m, "ble").Sortie.Quantite = 0
	m.Maisons[0].livrer(varie, halles.Liens, nil)
	if f, b := batiment(&m, "fromagerie").Entrees[0].Quantite, batiment(&m, "brioches").Entrees[1].Quantite; f != 3000 || b != 901 {
		t.Errorf("%d et %d", f, b)
	}
}

func TestLaQualiteCompteDavantagePourLeVin(t *testing.T) {
	pain, _ := varie.Produit("pain")
	vin, _ := varie.Produit("vin")
	part := func(p Produit, qualite float64) float64 {
		return Parts([]float64{p.attrait(qualite, 0.3, Euros(8)), p.attrait(0.5, 0.3, Euros(8))})[0]
	}
	if part(pain, 0.5) != part(vin, 0.5) {
		t.Errorf("à qualité moyenne, les deux plaisent autant : %v et %v", part(pain, 0.5), part(vin, 0.5))
	}
	if p, v := part(pain, 0.8)-part(pain, 0.5), part(vin, 0.8)-part(vin, 0.5); p <= 0 || v <= p {
		t.Errorf("le pain gagne %v, le vin %v", p, v)
	}
	cher := func(p Produit) float64 {
		return Parts([]float64{p.attrait(0.5, 0.3, Euros(10)), p.attrait(0.5, 0.3, Euros(8))})[0]
	}
	if cher(vin) <= cher(pain) {
		t.Errorf("plus cher, le pain garde %v et le vin %v", cher(pain), cher(vin))
	}
}

func TestChaqueRayonASonPrix(t *testing.T) {
	m, err := FixerPrix(varie, NouveauMonde(varie, halles, 1), "boutique", "fromage", 950)
	if err != nil {
		t.Fatal(err)
	}
	if r := batiment(&m, "boutique").Rayons; r[0].Prix != Euros(8) || r[1].Prix != 950 || r[2].Prix != Euros(8) {
		t.Errorf("%+v", r)
	}
	if _, err := FixerPrix(varie, m, "boutique", "vin", 950); err != ErrPrix {
		t.Errorf("un produit absent du rayon : %v", err)
	}
}

func TestProduitOuProduitsPourUneBoutique(t *testing.T) {
	un, liste := halles, halles
	un.Noeuds = append([]Noeud{}, halles.Noeuds...)
	liste.Noeuds = append([]Noeud{}, halles.Noeuds...)
	un.Liens, liste.Liens = halles.Liens[:5:5], halles.Liens[:5:5]
	un.Noeuds[6].Produits, un.Noeuds[6].Produit = nil, "pain"
	liste.Noeuds[6].Produits = []string{"pain"}
	for _, k := range []Carte{un, liste} {
		if err := k.Verifier(varie); err != nil {
			t.Fatal(err)
		}
	}
	a, b := vivre2(NouveauMonde(varie, un, 1)), vivre2(NouveauMonde(varie, liste, 1))
	if !reflect.DeepEqual(a.Maisons, b.Maisons) {
		t.Error("« produit » et « produits » donnent deux parties")
	}
	for attendu, changer := range map[string]func(*Noeud){
		"pas les deux":            func(n *Noeud) { n.Produit = "pain" },
		"le maximum est 4":        func(n *Noeud) { n.Produits = []string{"pain", "fromage", "brioche", "vin", "pain"} },
		"deux fois en rayon":      func(n *Noeud) { n.Produits = []string{"pain", "pain"} },
		"personne n'achète \"ble": func(n *Noeud) { n.Produits = []string{"ble"} },
		"\"or\" n'existe pas":     func(n *Noeud) { n.Produits = []string{"pain", "or"} },
		"au pluriel":              func(n *Noeud) { n.Genre, n.Produit = Atelier, "pain" },
	} {
		k := halles
		k.Noeuds = append([]Noeud{}, halles.Noeuds...)
		changer(&k.Noeuds[6])
		if err := k.Verifier(varie); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

func vivre2(m Monde) Monde { return Journee(varie, Journee(varie, m)) }

func TestUnGrosProduitPrendPlusDePlaceEtDeTravail(t *testing.T) {
	c := varie
	c.Produits = append([]Produit{}, varie.Produits...)
	c.Produits[1].Taille = 10 // le pain
	for _, cas := range []struct {
		b                 Batiment
		capacite, reserve int
	}{
		{Batiment{Genre: Atelier, Niveau: 2, Produit: "pain"}, 100, 300},
		{Batiment{Genre: Atelier, Niveau: 2, Produit: "fromage"}, 1000, 3000},
	} {
		if cas.b.Capacite(c) != cas.capacite || cas.b.PlaceSortie(c) != cas.reserve {
			t.Errorf("%s : %d par jour, %d en réserve", cas.b.Produit, cas.b.Capacite(c), cas.b.PlaceSortie(c))
		}
	}
	b := Batiment{Genre: Boutique, Niveau: 1, Rayons: []Rayon{{Stock: Stock{Produit: "pain"}}, {Stock: Stock{Produit: "fromage"}}}}
	if b.Capacite(c) != 600 || b.PlaceRayon(c, "pain") != 90 || b.PlaceRayon(c, "fromage") != 900 {
		t.Errorf("%d ventes, %d pains et %d fromages en rayon", b.Capacite(c), b.PlaceRayon(c, "pain"), b.PlaceRayon(c, "fromage"))
	}
}
