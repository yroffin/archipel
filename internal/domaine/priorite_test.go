package domaine

import (
	"errors"
	"reflect"
	"testing"
)

// gourmand ajoute de quoi faire des confitures, qui ont trois ingrédients, et des biscuits : ils se disputent le sucre.
var gourmand = Catalogue{Produits: append(varie.Produits[:len(varie.Produits):len(varie.Produits)],
	Produit{Id: "fruit", Nom: "Fruit", Travail: 100},
	Produit{Id: "pot", Nom: "Pot", Travail: 100},
	Produit{Id: "sucre", Nom: "Sucre", Travail: 100},
	Produit{Id: "confiture", Nom: "Confiture", Travail: 100, Recette: []Ingredient{{"fruit", 2}, {"sucre", 1}, {"pot", 1}}, PrixReference: Euros(8), Besoin: 50, Regard: RegardPrix, Famille: Alimentation},
	Produit{Id: "biscuit", Nom: "Biscuit", Travail: 100, Recette: []Ingredient{{"ble", 1}, {"lait", 1}, {"sucre", 1}}, PrixReference: Euros(8), Besoin: 50, Regard: RegardPrix, Famille: Alimentation},
), Batiments: essai.Batiments, Caracteres: essai.Caracteres}

var gouter = Carte{Id: "gouter", Nom: "Goûter",
	Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(50_000), ""}},
	Noeuds: []Noeud{
		{Id: "ville", Genre: CentreVille, Nom: "Ville", Habitants: 4000},
		{Id: "sucre", Genre: Ferme, Maison: "joueur", Produit: "sucre"},
		{Id: "fruit", Genre: Ferme, Maison: "joueur", Produit: "fruit"},
		{Id: "pot", Genre: Ferme, Maison: "joueur", Produit: "pot"},
		{Id: "ble", Genre: Ferme, Maison: "joueur", Produit: "ble"},
		{Id: "lait", Genre: Ferme, Maison: "joueur", Produit: "lait"},
		{Id: "biscuits", Genre: Atelier, Maison: "joueur", Produit: "biscuit"},
		{Id: "confitures", Genre: Atelier, Maison: "joueur", Produit: "confiture"},
		{Id: "gateaux", Genre: Atelier, Maison: "joueur", Produit: "biscuit"},
		{Id: "boutique", Genre: Boutique, Maison: "joueur", Produits: []string{"confiture", "biscuit"}},
	},
	Liens: []Lien{{De: "sucre", A: "biscuits"}, {De: "sucre", A: "confitures"}, {De: "sucre", A: "gateaux"}, {De: "fruit", A: "confitures"}, {De: "pot", A: "confitures"},
		{De: "ble", A: "biscuits"}, {De: "lait", A: "biscuits"}, {De: "confitures", A: "boutique"}, {De: "biscuits", A: "boutique"}, {"boutique", "ville", 1}},
}.Disposer()

// sucrerie vide les ateliers, laisse ce qu'il faut de sucre à livrer, et rend ce que chacun reçoit le lendemain.
func sucrerie(m Monde, stock int) (biscuits, confitures, gateaux int) {
	m = m.Copie()
	for i := range m.Maisons[0].Batiments {
		b := &m.Maisons[0].Batiments[i]
		for j := range b.Entrees {
			b.Entrees[j].Quantite = 0
		}
	}
	batiment(&m, "sucre").Sortie.Quantite = stock
	m = Journee(gourmand, m)
	return flux(m, "sucre", "biscuits"), flux(m, "sucre", "confitures"), flux(m, "sucre", "gateaux")
}

func TestLAtelierPrioritaireSeSertDAbord(t *testing.T) {
	if err := gouter.Verifier(gourmand); err != nil {
		t.Fatal(err)
	}
	avant := NouveauMonde(gourmand, gouter, 1)
	m := reussir(t)(Prioriser(avant, "sucre", "confitures"))
	if len(avant.Priorites) != 0 {
		t.Error("l'ordre a touché au monde d'avant")
	}
	// Un atelier a la place de 1 500 sucres : trois jours de travail.
	if b, c, g := sucrerie(m, 900); c != 900 || b != 0 || g != 0 {
		t.Errorf("le sucre manque : confitures %d, biscuits %d et %d", c, b, g)
	}
	if b, c, g := sucrerie(m, 1700); c != 1500 || b != 100 || g != 100 {
		t.Errorf("les biscuits ont ce qui reste, à égalité : confitures %d, biscuits %d et %d", c, b, g)
	}
}

func TestSansPrioriteLePartageResteEgal(t *testing.T) {
	m := NouveauMonde(gourmand, gouter, 1)
	if b, c, g := sucrerie(m, 900); b != 300 || c != 300 || g != 300 {
		t.Errorf("%d, %d et %d", b, c, g)
	}
	ok := reussir(t)
	m = ok(Prioriser(ok(Prioriser(m, "sucre", "gateaux")), "sucre", ""))
	if b, c, g := sucrerie(m, 900); b != 300 || c != 300 || g != 300 || len(m.Priorites) != 0 {
		t.Errorf("la priorité retirée : %d, %d et %d, %v", b, c, g, m.Priorites)
	}
}

func TestUnePrioriteNeSeDonneQuAUnAtelierQuiPartage(t *testing.T) {
	m := NouveauMonde(gourmand, gouter, 1)
	for _, cas := range [][2]string{{"sucre", "boutique"}, {"sucre", "inconnu"}, {"fruit", "confitures"}, {"fruit", "biscuits"}, {"confitures", "boutique"}} {
		apres, err := Prioriser(m, cas[0], cas[1])
		if !errors.Is(err, ErrPriorite) || !reflect.DeepEqual(apres, m) {
			t.Errorf("%v : %v", cas, err)
		}
	}
	if _, err := Prioriser(m, "inconnu", "confitures"); !errors.Is(err, ErrBatiment) {
		t.Errorf("%v", err)
	}
}

func TestUnePrioriteSuitLeGraphe(t *testing.T) {
	ok := reussir(t)
	m := ok(Prioriser(ok(Prioriser(NouveauMonde(gourmand, gouter, 1), "sucre", "gateaux")), "sucre", "confitures"))
	if len(m.Priorites) != 1 || m.Priorites[0].A != "confitures" {
		t.Fatalf("une seule priorité par bâtiment : %v", m.Priorites)
	}
	for nom, apres := range map[string]Monde{
		"lien coupé":        ok(Relier(m, "sucre", "confitures", false)),
		"produit changé":    ok(ChangerProduit(gourmand, m, "confitures", "pain")),
		"atelier vendu":     ok(Revendre(gourmand, m, "confitures")),
		"fournisseur vendu": ok(Revendre(gourmand, m, "sucre")),
	} {
		if len(apres.Priorites) != 0 {
			t.Errorf("%s : %v", nom, apres.Priorites)
		}
	}
	if apres := ok(Relier(m, "sucre", "gateaux", false)); len(apres.Priorites) != 1 {
		t.Errorf("couper un autre lien l'a effacée : %v", apres.Priorites)
	}
}

func TestUnAtelierDeTroisIngredientsNommeCeluiQuiManque(t *testing.T) {
	for rang, nom := range []string{"Fruit", "Sucre", "Pot"} {
		b := Batiment{Genre: Atelier, Produit: "confiture", Niveau: 1, Entrees: []Stock{{Produit: "fruit", Quantite: 900, Qualite: 0.5}, {Produit: "sucre", Quantite: 900, Qualite: 0.5}, {Produit: "pot", Quantite: 900, Qualite: 0.5}}, Sortie: Stock{Produit: "confiture"}}
		b.Entrees[rang].Quantite = 0
		(&Maison{}).fabriquer(gourmand, &b)
		if manques := b.Manques(gourmand); b.Etat != Manque || b.Fait != 0 || len(manques) != 1 || manques[0] != nom {
			t.Errorf("sans %s : %s, %d faits, il manque %v", nom, b.Etat, b.Fait, manques)
		}
		for i, s := range b.Entrees {
			if i != rang && s.Quantite != 900 {
				t.Errorf("sans %s, il a consommé %s", nom, s.Produit)
			}
		}
	}
}
