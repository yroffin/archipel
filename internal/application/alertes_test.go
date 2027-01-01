package application

import (
	"slices"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// patisserie vend du pain et du gâteau, faits du même blé.
var patisserie = domaine.Catalogue{Batiments: essai.Batiments, Produits: append(slices.Clone(essai.Produits),
	domaine.Produit{Id: "gateau", Nom: "Gâteau", Travail: 900, Recette: []domaine.Ingredient{{Produit: "ble", Quantite: 1}}, PrixReference: 2000, Besoin: 10, Regard: domaine.RegardPrix, Famille: domaine.Alimentation})}

// quartierDEssai a une ferme, un fournil, une pâtisserie et deux boutiques du joueur dans la ville « v », et rien dans « w ».
func quartierDEssai(t *testing.T) *MondeVivant {
	t.Helper()
	k := essais[0].Carte
	k.Id = "quartier"
	k.Noeuds = []domaine.Noeud{
		{Id: "v", Genre: domaine.CentreVille, Nom: "V", Habitants: 4000},
		{Id: "w", Genre: domaine.CentreVille, Nom: "W", Habitants: 1000},
		{Id: "ferme", Genre: domaine.Ferme, Maison: "joueur", Produit: "ble", Ville: "v"},
		{Id: "fournil", Genre: domaine.Atelier, Nom: "Fournil du Marché", Maison: "joueur", Produit: "pain", Ville: "v"},
		{Id: "patisserie", Genre: domaine.Atelier, Maison: "joueur", Produit: "gateau", Ville: "v"},
		{Id: "marche", Genre: domaine.Boutique, Maison: "joueur", Produits: []string{"pain", "gateau"}, Ville: "v"},
		{Id: "gare", Genre: domaine.Boutique, Maison: "joueur", Produits: []string{"pain"}, Ville: "v"},
		{Id: "halles", Genre: domaine.Boutique, Maison: "brumeval", Produits: []string{"pain"}, Ville: "v"},
	}
	k.Liens = []domaine.Lien{{De: "ferme", A: "fournil"}, {De: "ferme", A: "patisserie"}, {De: "fournil", A: "marche"}, {De: "fournil", A: "gare"}, {De: "patisserie", A: "marche"},
		{De: "marche", A: "v", Distance: 1}, {De: "gare", A: "v", Distance: 1}, {De: "halles", A: "v", Distance: 1}}
	k = k.Disposer()
	if err := k.Verifier(patisserie); err != nil {
		t.Fatal(err)
	}
	v, err := Reveiller(t.Context(), &memoire{monde: domaine.NouveauMonde(patisserie, k, 1), plein: true}, patisserie, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// regler change un bâtiment du joueur, comme l'aurait fait la journée de la veille.
func regler(v *MondeVivant, id string, faire func(*domaine.Batiment)) {
	for i := range v.monde.Maisons[0].Batiments {
		if b := &v.monde.Maisons[0].Batiments[i]; b.Id == id {
			faire(b)
		}
	}
}

func vider(demande, fait int) func(*domaine.Batiment) {
	return func(b *domaine.Batiment) {
		b.Etat, b.Fait = domaine.Manque, fait
		b.Rayons[0].Quantite, b.Rayons[0].Demande, b.Rayons[0].Fait = 0, demande, fait
	}
}

func TestUneRuptureNommeLAtelierQuiNeSuitPas(t *testing.T) {
	v := quartierDEssai(t)
	if a := v.voir("v").Alertes; a == nil || len(a) != 0 {
		t.Fatalf("rien ne va mal le premier jour : %+v", a)
	}
	regler(v, "fournil", func(b *domaine.Batiment) { b.Fait = 500 })
	regler(v, "marche", vider(400, 260))
	regler(v, "gare", vider(358, 240))
	a := v.voir("v").Alertes
	if len(a) != 1 {
		t.Fatalf("deux boutiques, une seule ligne : %+v", a)
	}
	if x := a[0]; x.Souci != Rupture || x.Produit != "Pain" || x.Batiment != "fournil" || x.Nom != "Fournil du Marché" || x.Fait != 500 || x.Voulu != 758 || x.Suffit || x.Fournisseurs != 1 || !slices.Equal(x.Touches, []string{"marche", "gare"}) {
		t.Errorf("%+v", x)
	}
	if c := v.voir("").Alertes; len(c) != 1 || c[0].Ville != "v" || c[0].NomVille != "V" {
		t.Errorf("la carte réunit toutes les villes : %+v", c)
	}
	if a := v.voir("w").Alertes; len(a) != 0 {
		t.Errorf("rien dans l'autre ville : %+v", a)
	}
	if d := v.voir("v").Maisons[0].Batiments[3].Details; d.Clients != 400 || d.Perdus != 140 {
		t.Errorf("les clients de la boutique : %+v", d)
	}
	// Le fournil suit de nouveau : les livraisons arrivent, puis la ligne disparaît.
	regler(v, "fournil", func(b *domaine.Batiment) { b.Fait = 758 })
	if a := v.voir("v").Alertes; len(a) != 1 || !a[0].Suffit {
		t.Errorf("%+v", a)
	}
	for _, id := range []string{"marche", "gare"} {
		regler(v, id, func(b *domaine.Batiment) { b.Etat, b.Rayons[0].Fait = domaine.Marche, b.Rayons[0].Demande })
	}
	if a := v.voir("v").Alertes; len(a) != 0 {
		t.Errorf("le problème a cessé : %+v", a)
	}
}

func TestUneRuptureSansFournisseurDesigneLaBoutique(t *testing.T) {
	v := quartierDEssai(t)
	regler(v, "gare", vider(300, 0))
	if err := v.Relier("fournil", "gare", false); err != nil {
		t.Fatal(err)
	}
	if a := v.voir("v").Alertes; len(a) != 1 || a[0].Fournisseurs != 0 || a[0].Batiment != "gare" || a[0].Voulu != 300 || a[0].Suffit || len(a[0].Touches) != 0 {
		t.Errorf("%+v", a)
	}
}

func TestLesAlertesVontDuPlusGraveAuMoinsGrave(t *testing.T) {
	v := quartierDEssai(t)
	regler(v, "marche", func(b *domaine.Batiment) { // trop de clients, et plus de gâteau
		b.Etat, b.Fait = domaine.Sature, 600
		b.Rayons[0].Demande, b.Rayons[0].Fait = 700, 600
	})
	regler(v, "patisserie", func(b *domaine.Batiment) { b.Etat, b.Entrees[0].Quantite = domaine.Manque, 0 })
	regler(v, "ferme", func(b *domaine.Batiment) { b.Fait = 400 })
	regler(v, "fournil", func(b *domaine.Batiment) { b.Etat, b.Sortie.Quantite = domaine.Plein, 1500 })
	regler(v, "gare", func(b *domaine.Batiment) { b.Rayons[0].Demande, b.Rayons[0].Fait = 40, 40 })
	a := v.voir("v").Alertes
	var soucis []Souci
	for _, x := range a {
		soucis = append(soucis, x.Souci)
	}
	if !slices.Equal(soucis, []Souci{Matiere, Taille, Trop}) {
		t.Fatalf("%+v", a)
	}
	// La ferme nourrit 500 pains à 2 blés et 500 gâteaux à 1 blé.
	if m := a[0]; m.Produit != "Blé" || m.Batiment != "ferme" || m.Fait != 400 || m.Voulu != 1500 || !slices.Equal(m.Touches, []string{"patisserie"}) {
		t.Errorf("la matière : %+v", m)
	}
	if x := a[1]; x.Batiment != "marche" || x.Fait != 600 || x.Voulu != 700 {
		t.Errorf("la taille : %+v", x)
	}
	if x := a[2]; x.Batiment != "fournil" || x.Produit != "Pain" || x.Fait != 1500 || x.Voulu != 640 {
		t.Errorf("le trop-plein : %+v", x)
	}
	if c := v.voir("").Alertes; len(c) != 1 || c[0].Souci != Matiere {
		t.Errorf("la carte ne garde que les ruptures et les matières : %+v", c)
	}
}

func TestDeuxChainesPartagentLeurFerme(t *testing.T) {
	v := quartierDEssai(t)
	regler(v, "ferme", func(b *domaine.Batiment) { b.Etat, b.Fait = domaine.Plein, 300 })
	regler(v, "marche", vider(400, 260)) // du pain seulement
	c := v.voir("v").Chaines
	if len(c) != 2 || c[0].Nom != "Pain" || c[1].Nom != "Gâteau" || len(c[0].Maillons) != 3 || len(c[1].Maillons) != 3 {
		t.Fatalf("%+v", c)
	}
	for _, x := range c {
		if f := x.Maillons[0]; f.Nom != "Blé" || f.Genre != domaine.Ferme || !slices.Equal(f.Batiments, []string{"ferme"}) || f.Etat != domaine.Plein || f.Fait != 300 {
			t.Errorf("%s : la même ferme, dans le même état : %+v", x.Nom, f)
		}
	}
	if b := c[0].Maillons[2]; b.Etat != domaine.Manque || b.Vides != 1 || b.Fait != 260 || !slices.Equal(b.Batiments, []string{"marche", "gare"}) {
		t.Errorf("les boutiques de pain : %+v", b)
	}
	if b := c[1].Maillons[2]; b.Etat != domaine.Marche || b.Vides != 0 || !slices.Equal(b.Batiments, []string{"marche"}) {
		t.Errorf("le rayon de gâteaux va bien : %+v", b)
	}
	if c := v.voir("").Chaines; c == nil || len(c) != 0 {
		t.Errorf("pas de chaîne sur la carte : %+v", c)
	}
}

func TestChaqueBatimentEstDansUneChaine(t *testing.T) {
	v := quartierDEssai(t)
	// Sans fournil, le pain reste à ouvrir ; sans boutique ni atelier, le blé ne sert plus à rien.
	if err := v.Revendre("fournil"); err != nil {
		t.Fatal(err)
	}
	if m := v.voir("v").Chaines[0].Maillons[1]; m.Nom != "Pain" || m.Genre != domaine.Atelier || m.Batiments == nil || len(m.Batiments) != 0 {
		t.Errorf("%+v", m)
	}
	for _, id := range []string{"patisserie", "marche", "gare"} {
		if err := v.Revendre(id); err != nil {
			t.Fatal(err)
		}
	}
	if c := v.voir("v").Chaines; len(c) != 1 || c[0].Nom != "" || !slices.Equal(c[0].Maillons[0].Batiments, []string{"ferme"}) {
		t.Errorf("%+v", c)
	}
}

func TestLeMarcheDUneVilleCompareLesPrix(t *testing.T) {
	v := quartierDEssai(t)
	regler(v, "gare", func(b *domaine.Batiment) { b.Rayons[0].Prix = 700 })
	v.monde.Maisons[1].Batiments[0].Rayons[0].Prix = 850
	v.monde = domaine.Journee(patisserie, v.monde)
	e := v.voir("v")
	pain, gateau := e.Villes[0].Besoins[0], e.Villes[0].Besoins[1]
	if pain.Prix == nil || *pain.Prix != 700 || pain.Rival == nil || *pain.Rival != 850 || len(pain.Parts) != 2 || pain.Parts[0].Teinte != "joueur" {
		t.Errorf("le pain : %+v", pain)
	}
	if gateau.Prix == nil || gateau.Rival != nil || len(gateau.Parts) != 1 {
		t.Errorf("aucun concurrent ne vend de gâteau : %+v", gateau)
	}
	rayons := e.Maisons[0].Batiments[3].Rayons
	if r := rayons[0].Rival; r == nil || r.Prix != 850 || r.Maison != "Régie" || rayons[1].Rival != nil {
		t.Errorf("les repères du prix : %+v", rayons)
	}
	if b := v.voir("").Villes[0].Besoins[0]; b.Parts == nil || len(b.Parts) != 0 || b.Prix != nil || b.Rival != nil {
		t.Errorf("la carte n'a pas ce détail : %+v", b)
	}
	v.monde.Maisons[1].Faillite = true
	if r := v.voir("v").Maisons[0].Batiments[3].Rayons[0].Rival; r != nil {
		t.Errorf("un concurrent en faillite ne vend plus : %+v", r)
	}
}
