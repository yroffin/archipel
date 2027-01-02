package application

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// enFouilleAvecVendeurs est la même partie, avec un producteur et l'étranger. La poterie n'a pas de puits, et plus de gaz.
func enFouilleAvecVendeurs(t *testing.T) *MondeVivant {
	t.Helper()
	v := enFouille(t)
	v.catalogue.Fournisseurs = domaine.Fournisseurs{PrixContrat: 150, Part: 50, Duree: 60, Avis: 7, PrixImport: 200, Ecart: 15, Delai: 10}
	regler(v, "poterie", func(b *domaine.Batiment) { b.Entrees[1].Quantite, b.Entrees[1].Valeur = 0, 0 })
	return v
}

func vivre(v *MondeVivant, jours int) {
	for range jours {
		v.monde = domaine.Journee(v.catalogue, v.monde)
	}
}

func detailsDe(t *testing.T, v *MondeVivant, id string) *VueDetails {
	t.Helper()
	for _, b := range v.voir("v").Maisons[0].Batiments {
		if b.Id == id {
			return b.Details
		}
	}
	t.Fatalf("%s manque", id)
	return nil
}

func TestUneMatiereQuiManqueSAcheteAilleurs(t *testing.T) {
	v := enFouilleAvecVendeurs(t)
	vivre(v, 1)
	manque := func() *VueAlerte {
		for _, a := range v.voir("v").Alertes {
			if a.Souci == Matiere && a.Produit == "Gaz" {
				return &a
			}
		}
		return nil
	}
	if a := manque(); a == nil || a.Ailleurs != "poterie" || a.Fournisseurs != 0 || a.Fait != 0 {
		t.Fatalf("%+v", a)
	}
	if err := v.Fournir("poterie", "gaz", domaine.Contrat, 250); err != nil {
		t.Fatal(err)
	}
	vivre(v, 1)
	if a := manque(); a == nil || a.Fait != 250 || a.Voulu != 500 || a.Suffit {
		t.Errorf("le contrat ne suffit pas, mais il compte : %+v", a)
	}
	// Une ferme ou une boutique n'achète rien ; l'atelier voit ses deux matières.
	if d := detailsDe(t, v, "carriere"); d.Matieres == nil || len(d.Matieres) != 0 {
		t.Errorf("%+v", d.Matieres)
	}
	d := detailsDe(t, v, "poterie")
	if len(d.Matieres) != 2 || d.Matieres[1].Id != "gaz" || d.Matieres[1].Consommation != 500 || d.Matieres[1].Offre != 250 || d.Matieres[1].PrixContrat != 150 {
		t.Fatalf("%+v", d.Matieres)
	}
	if a := d.Matieres[1].Achats; len(a) != 1 || a[0].Recu != 250 || a[0].Jours != 59 || a[0].Renouvelable || d.Du != 59*250*150 {
		t.Errorf("%+v, %v dus", a, d.Du)
	}
	// Sans vendeur, rien ne se propose.
	v.catalogue.Fournisseurs = domaine.Fournisseurs{}
	if a := manque(); a.Ailleurs != "" || len(detailsDe(t, v, "poterie").Matieres) != 0 {
		t.Errorf("%+v", a)
	}
}

func TestLaFicheDitCeQuiArriveEtCeQuiSePerd(t *testing.T) {
	v := enFouilleAvecVendeurs(t)
	for _, a := range []struct {
		voie     domaine.Voie
		quantite int
	}{{domaine.Contrat, 100}, {domaine.Importation, 80}} {
		if err := v.Fournir("poterie", "gaz", a.voie, a.quantite); err != nil {
			t.Fatal(err)
		}
	}
	vivre(v, 2)
	a := detailsDe(t, v, "poterie").Matieres[1].Achats
	if i := a[1]; i.Voie != domaine.Importation || i.Arrivee != 11 || i.EnRoute != 160 || i.Recu != 0 {
		t.Errorf("%+v", i)
	}
	regler(v, "poterie", func(b *domaine.Batiment) { b.Entrees[1].Quantite = 1500 })
	vivre(v, 1)
	if c := detailsDe(t, v, "poterie").Matieres[1].Achats[0]; c.Perdu != 100 || c.Recu != 0 {
		t.Errorf("la réserve est pleine : %+v", c)
	}
}

func TestUnGisementQuiSEpuiseSeDitAvant(t *testing.T) {
	v := enFouilleAvecVendeurs(t)
	for i := range v.monde.Carte.Noeuds {
		if n := &v.monde.Carte.Noeuds[i]; n.Id == "carriere" {
			n.Gisement = 20_000
		}
	}
	vivre(v, 1)
	epuise := func() []VueAlerte {
		return slices.DeleteFunc(v.voir("v").Alertes, func(a VueAlerte) bool { return a.Souci != Epuise })
	}
	a := epuise()
	if len(a) != 1 || a[0].Batiment != "carriere" || a[0].Ailleurs != "poterie" || a[0].Fait != 1000 || a[0].Voulu != 19 || !slices.Equal(a[0].Touches, []string{"poterie"}) {
		t.Fatalf("%+v", a)
	}
	// Le filon laissera 250 des 500 qu'il faut à la poterie : c'est le reste qui se propose ailleurs.
	if a[0].Filon != 250 || a[0].Atelier != "Atelier" || a[0].Manquera != 250 {
		t.Errorf("%+v", a[0])
	}
	if m := detailsDe(t, v, "poterie").Matieres[0]; m.Id != "argile" || m.Manque != 250 {
		t.Errorf("%+v", m)
	}
	if err := v.Fournir("poterie", "argile", domaine.Importation, 500); err != nil {
		t.Fatal(err)
	}
	if a := epuise(); len(a) != 0 {
		t.Errorf("l'atelier a de quoi la remplacer : %+v", a)
	}
	// À 90 jours et plus, rien ne se dit.
	v.monde.Achats = nil
	for i := range v.monde.Carte.Noeuds {
		if n := &v.monde.Carte.Noeuds[i]; n.Id == "carriere" {
			n.Gisement = 1000 + 90*1000
		}
	}
	if a := epuise(); len(a) != 0 {
		t.Errorf("%+v", a)
	}
}

func TestUnAchatSeChiffreSansRienChanger(t *testing.T) {
	v := enFouilleAvecVendeurs(t)
	avant := v.monde.Copie()
	c, err := v.Chiffrer("poterie", "gaz", domaine.Contrat, 250)
	// Sans gaz à lui, tout le gaz est au prix du contrat : 50 centimes de plus par pot, qui en coûtait 300 et se vend 800.
	if err != nil || c.Prix != 150 || c.ParJour != 250*150 || c.Engagement != 60*250*150 || c.Produit != "Pot" || c.CoutActuel != 300 || c.Cout != 350 || c.Surplus != 0 || *c.Marge != 450 || *c.MargeActuelle != 500 {
		t.Errorf("%+v, %v", c, err)
	}
	i, err := v.Chiffrer("poterie", "gaz", domaine.Importation, 9000)
	if err != nil || i.Engagement != 0 || i.Surplus != 8500 || i.ParJour != 500*i.Prix || i.Prix < 170 || i.Prix > 230 || i.Cout != 200+i.Prix {
		t.Errorf("jamais plus que ce qu'il consomme : %+v, %v", i, err)
	}
	if _, err := v.Chiffrer("poterie", "gaz", domaine.Contrat, 251); !errors.Is(err, domaine.ErrOffre) {
		t.Errorf("%v", err)
	}
	// La carrière a rempli la réserve d'argile : un contrat ne servirait à rien.
	vivre(v, 2)
	avant = v.monde.Copie()
	if m := detailsDe(t, v, "poterie").Matieres; m[0].Manque != 0 || m[1].Livre != 0 || m[1].Manque != 500 {
		t.Errorf("%+v", m)
	}
	if a, err := v.Chiffrer("poterie", "argile", domaine.Contrat, 100); err != nil || a.Surplus != 100 {
		t.Errorf("%+v, %v", a, err)
	}
	if !reflect.DeepEqual(avant, v.monde) {
		t.Error("chiffrer a changé la partie")
	}
}

func TestLesCoutsSuiventLesStocksDeToutesLesVilles(t *testing.T) {
	v := enFouilleAvecVendeurs(t)
	if c := v.voir("").Couts; c == nil || len(c) != 0 {
		t.Fatalf("rien n'a encore été acheté : %+v", c)
	}
	if err := v.Fournir("poterie", "gaz", domaine.Contrat, 250); err != nil {
		t.Fatal(err)
	}
	vivre(v, 1)
	// 250 pots à 350, et rien d'autre en stock : la réserve de gaz est vide.
	c := v.voir("").Couts
	if len(c) != 1 || c[0].Produit != "pot" || c[0].Cout != 350 || *c[0].Marge != 450 {
		t.Errorf("%+v", c)
	}
	// En rayon, le prix montre ce qu'ont coûté ces pains-là.
	regler(v, "joueur-boutique", func(b *domaine.Batiment) {
		b.Rayons[0].Valeur, b.Rayons[0].Cout = 620*domaine.Centimes(b.Rayons[0].Quantite), 620
	})
	trouve := false
	for _, b := range v.voir("v").Maisons[0].Batiments {
		for _, r := range b.Rayons {
			trouve = trouve || (r.Id == "pain" && r.Cout == 620)
		}
	}
	if !trouve {
		t.Error("le coût en rayon est resté celui du catalogue")
	}
}

func TestLeBilanMontreLesAchatsAPart(t *testing.T) {
	v := enFouilleAvecVendeurs(t)
	if err := v.Fournir("poterie", "gaz", domaine.Contrat, 250); err != nil {
		t.Fatal(err)
	}
	vivre(v, 2)
	b := v.voir("v").Maisons[0].Comptes.Bilan
	if b.Total.Achats != 2*250*150 || b.Total.Resultat != b.Total.Ventes-b.Total.Depenses || b.Villes[0].Achats+b.Villes[len(b.Villes)-1].Achats < b.Total.Achats {
		t.Errorf("%+v", b)
	}
}
