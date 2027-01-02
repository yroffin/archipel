package application

import (
	"errors"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// commander ajoute une offre de la ville « v », parue le jour même. Le pain est à 8 €, et la prime de 20 %.
func commander(v *MondeVivant, produit string, quantite int) {
	jour, montant := v.monde.Jour, domaine.Centimes(quantite)*960
	v.monde.Commandes = append(v.monde.Commandes, domaine.Commande{Parue: jour + len(v.monde.Commandes), Ville: "v", Produit: produit, Quantite: quantite, Prix: 800,
		Montant: montant, Penalite: montant / 5, Expire: jour + 7, Echeance: jour + 19})
}

func TestUneOffreDitToutAvantDEtreAcceptee(t *testing.T) {
	v := quartierDEssai(t)
	if c := v.voir("").Commandes; c == nil || len(c) != 0 {
		t.Fatalf("aucune offre : %+v", c)
	}
	commander(v, "pain", 1800)
	regler(v, "fournil", func(b *domaine.Batiment) { b.Fait, b.Sortie.Quantite = 90, 90 })
	for _, ville := range []string{"", "v", "w"} { // les mêmes, vues de partout
		c := v.voir(ville).Commandes
		if len(c) != 1 {
			t.Fatalf("%+v", c)
		}
		// Son atelier est trop lent : elle demanderait demain ce qu'il n'aura pas le temps de faire en 17 jours.
		attendue := VueCommande{Numero: 1, Ville: "v", NomVille: "V", Produit: "Pain", Quantite: 1800, Montant: 1_728_000, Prime: 288_000, Penalite: 345_600, Echeance: 20,
			Expire: 7, Ateliers: 1, ParJour: 90, Pleins: 500, Jours: 18, Voulu: 100, Part: 270, Ou: "fournil"}
		if c[0] != attendue {
			t.Errorf("reçu  : %+v\nvoulu : %+v", c[0], attendue)
		}
	}
	if a := v.voir("v").Alertes; len(a) != 0 {
		t.Errorf("une offre n'engage à rien : %+v", a)
	}
	if err := v.Accepter(1); err != nil {
		t.Fatal(err)
	}
	if c := v.voir("").Commandes; !c[0].Acceptee || c[0].Expire != 0 || c[0].Montant != 1_728_000 || c[0].Penalite != 345_600 {
		t.Errorf("une fois acceptée : %+v", c[0])
	}
	if err := v.Accepter(1); !errors.Is(err, domaine.ErrCommande) {
		t.Errorf("acceptée deux fois : %v", err)
	}
}

// Avec deux jours d'avance, 1 600 pains en 18 jours en demandent 100 par jour. Au plus vite, la commande demande tout ce qui reste.
func TestUneCommandeDitCeQuElleDemande(t *testing.T) {
	v := quartierDEssai(t)
	v.catalogue.Commandes.Avance = 2
	commander(v, "pain", 1600)
	regler(v, "fournil", func(b *domaine.Batiment) { b.Fait, b.Sortie.Quantite = 500, 500 })
	if err := v.Accepter(1); err != nil {
		t.Fatal(err)
	}
	if c := v.voir("").Commandes[0]; c.Part != 100 || c.Voulu != 89 || c.Vite {
		t.Errorf("à son rythme : %+v", c)
	}
	if err := v.Presser(1, true); err != nil {
		t.Fatal(err)
	}
	if c := v.voir("").Commandes[0]; c.Part != 1600 || !c.Vite {
		t.Errorf("au plus vite : %+v", c)
	}
}

func TestUneCommandeEnRetardMeneALAtelier(t *testing.T) {
	v := quartierDEssai(t)
	commander(v, "pain", 1800)
	regler(v, "fournil", func(b *domaine.Batiment) { b.Fait, b.Sortie.Quantite = 90, 90 })
	if err := v.Accepter(1); err != nil {
		t.Fatal(err)
	}
	for _, ville := range []string{"", "v"} {
		a := v.voir(ville).Alertes
		if len(a) != 1 || a[0].Souci != Retard || a[0].Batiment != "fournil" || a[0].Nom != "Fournil du Marché" || a[0].Ville != "v" || a[0].Produit != "Pain" || a[0].Fait != 90 || a[0].Voulu != 100 {
			t.Errorf("depuis « %s » : %+v", ville, a)
		}
	}
	if a := v.voir("w").Alertes; len(a) != 0 {
		t.Errorf("rien dans l'autre ville : %+v", a)
	}
	regler(v, "fournil", func(b *domaine.Batiment) { b.Fait, b.Sortie.Quantite = 100, 100 })
	if a := v.voir("v").Alertes; len(a) != 0 {
		t.Errorf("le rythme suffit de nouveau : %+v", a)
	}
}

// Sans atelier, l'alerte mène à un terrain où l'ouvrir ; sans terrain, au centre de la ville.
func TestUneCommandeSansAtelierMeneAUnTerrain(t *testing.T) {
	v := quartierDEssai(t)
	if err := v.Revendre("fournil"); err != nil {
		t.Fatal(err)
	}
	commander(v, "pain", 1800)
	if err := v.Accepter(1); err != nil {
		t.Fatal(err)
	}
	if a := v.voir("v").Alertes; len(a) != 1 || a[0].Batiment != "fournil" || a[0].Nom != "V" || a[0].Fournisseurs != 0 {
		t.Errorf("le terrain du fournil est à vendre : %+v", a)
	}
	v.monde.Revendus = nil
	if a := v.voir("v").Alertes; len(a) != 1 || a[0].Batiment != "v" {
		t.Errorf("plus aucun terrain : %+v", a)
	}
}

func TestUneOffrePriseParUnRivalDisparait(t *testing.T) {
	v := quartierDEssai(t)
	commander(v, "pain", 1800)
	v.monde.Commandes[0].Maison = "brumeval"
	if e := v.voir("v"); len(e.Commandes) != 0 || len(e.Alertes) != 0 {
		t.Errorf("%+v, %+v", e.Commandes, e.Alertes)
	}
}

// Quand une commande vide les rayons, l'alerte le dit : l'atelier en fait assez, mais pas pour tout le monde.
func TestUneRuptureNommeLaCommande(t *testing.T) {
	v := quartierDEssai(t)
	commander(v, "pain", 1800)
	if err := v.Accepter(1); err != nil {
		t.Fatal(err)
	}
	v.monde.Commandes[0].Hier = 450
	regler(v, "fournil", func(b *domaine.Batiment) { b.Fait, b.Sortie.Quantite = 500, 500 })
	regler(v, "gare", vider(300, 50))
	if a := v.voir("v").Alertes; len(a) != 1 || a[0].Souci != Rupture || a[0].Fait != 500 || a[0].Voulu != 300 || a[0].Commande != 450 || a[0].Suffit {
		t.Errorf("%+v", a)
	}
}
