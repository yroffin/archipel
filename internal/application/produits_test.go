package application

import (
	"slices"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

func TestUneFicheDeProduitDonneSesCouts(t *testing.T) {
	fiches := enFouille(t).VoirProduits()
	if len(fiches) != 5 {
		t.Fatalf("%d produits", len(fiches))
	}
	ble, pain, gaz := fiches[0], fiches[1], fiches[3]
	if ble.Batiment != "Ferme" || ble.Recette == nil || len(ble.Recette) != 0 || ble.Vente != nil || ble.Cout != 200 || gaz.Batiment != "Puits" {
		t.Errorf("les matières : %+v, %+v", ble, gaz)
	}
	if pain.Batiment != "Atelier" || pain.Cout != 500 || pain.Travail != 100 || *pain.Vente != (VueVente{Prix: 800, Marge: 300, Besoin: 250, Regard: domaine.RegardPrix, Famille: domaine.Alimentation}) {
		t.Errorf("%+v, %+v", pain, pain.Vente)
	}
	if !slices.Equal(pain.Recette, []VueIngredient{{Produit: "ble", Nom: "Blé", Quantite: 2, Cout: 400}}) {
		t.Errorf("%+v", pain.Recette)
	}
}

// Sur la carte d'une map à deux niveaux, la page ne reçoit aucun bâtiment : ces listes sont tout ce qu'elle en sait.
func TestLEtatDitCeQueLeJoueurProduitDansToutesSesVilles(t *testing.T) {
	v := enFouille(t)
	lire := func(attenduFabriques, attenduEnRayon []string) {
		t.Helper()
		for _, ville := range []string{"", "v"} {
			if e := v.voir(ville); !slices.Equal(e.Fabriques, attenduFabriques) || !slices.Equal(e.EnRayon, attenduEnRayon) {
				t.Errorf("vu de « %s » : %v, en rayon %v ; attendu %v, %v", ville, e.Fabriques, e.EnRayon, attenduFabriques, attenduEnRayon)
			}
		}
	}
	if n := len(v.voir("").Maisons[0].Batiments); n != 0 {
		t.Fatalf("%d bâtiments sur la carte : l'essai ne prouve rien", n)
	}
	lire([]string{"ble", "pain", "argile", "pot"}, []string{"pain"}) // pas le gaz du concurrent
	if err := v.Revendre("joueur-atelier"); err != nil {
		t.Fatal(err)
	}
	lire([]string{"ble", "argile", "pot"}, []string{"pain"})
	if err := v.Revendre("joueur-boutique"); err != nil {
		t.Fatal(err)
	}
	lire([]string{"ble", "argile", "pot"}, []string{})
	// Un site compte toujours, même sur un gisement épuisé.
	if err := v.Acheter("puits"); err != nil {
		t.Fatal(err)
	}
	lire([]string{"ble", "argile", "gaz", "pot"}, []string{})
	for i := range v.monde.Maisons[0].Batiments {
		if b := &v.monde.Maisons[0].Batiments[i]; b.Id == "puits" {
			b.Etat = domaine.Epuise
		}
	}
	lire([]string{"ble", "argile", "gaz", "pot"}, []string{})
}
