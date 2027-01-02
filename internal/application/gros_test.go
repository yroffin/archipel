package application

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// quartierEnGros ajoute au quartier d'essai un moulin de la Régie, dont la réserve déborde, et un bâtiment de Vantour. Le fournil du joueur n'a rien à vendre.
func quartierEnGros(t *testing.T) *MondeVivant {
	t.Helper()
	k := essais[0].Carte
	k.Id = "gros"
	k.Maisons = append(slices.Clone(k.Maisons), domaine.MaisonDeCarte{Id: "vantour", Nom: "Maison Vantour", Tresorerie: 2_000_000})
	k.Noeuds = []domaine.Noeud{
		{Id: "v", Genre: domaine.CentreVille, Nom: "V", Habitants: 4000},
		{Id: "w", Genre: domaine.CentreVille, Nom: "W", Habitants: 1000},
		{Id: "ferme", Genre: domaine.Ferme, Maison: "joueur", Produit: "ble", Ville: "v"},
		{Id: "fournil", Genre: domaine.Atelier, Nom: "Fournil du Marché", Maison: "joueur", Produit: "pain", Ville: "v"},
		{Id: "marche", Genre: domaine.Boutique, Maison: "joueur", Produits: []string{"pain"}, Ville: "v"},
		{Id: "r-ferme", Genre: domaine.Ferme, Nom: "Ferme des Saules", Maison: "brumeval", Produit: "ble", Ville: "v"},
		{Id: "r-fournil", Genre: domaine.Atelier, Nom: "Fournil du Quai", Maison: "brumeval", Produit: "pain", Ville: "v"},
		{Id: "halles", Genre: domaine.Boutique, Nom: "Les Halles", Maison: "vantour", Produits: []string{"pain"}, Ville: "v"},
	}
	k.Liens = []domaine.Lien{{De: "ferme", A: "fournil"}, {De: "marche", A: "v", Distance: 1}, {De: "halles", A: "v", Distance: 1}}
	k = k.Disposer()
	c := patisserie
	c.Gros = domaine.ReglesDuGros{Avis: 7, Prix: 130, Plafond: 150}
	if err := k.Verifier(c); err != nil {
		t.Fatal(err)
	}
	v, err := Reveiller(t.Context(), &memoire{monde: domaine.NouveauMonde(c, k, 1), plein: true}, c, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	offrir(v, "r-fournil", 650)
	regler(v, "marche", func(b *domaine.Batiment) { b.Rayons[0].Quantite, b.Rayons[0].Valeur, b.Rayons[0].Demande = 0, 0, 120 })
	return v
}

// offrir remplit la réserve d'un concurrent, et la met en vente.
func offrir(v *MondeVivant, id string, prix domaine.Centimes) {
	for i := range v.monde.Maisons {
		for j := range v.monde.Maisons[i].Batiments {
			if b := &v.monde.Maisons[i].Batiments[j]; b.Id == id {
				b.Gros.Prix = prix
				b.Sortie.Quantite, b.Sortie.Qualite, b.Sortie.Valeur = 900, 0.7, 900*500
			}
		}
	}
}

func TestLaVilleMontreLesOffresDeGros(t *testing.T) {
	v := quartierEnGros(t)
	gros := v.voir("v").Villes[0].Gros
	if len(gros) != 1 {
		t.Fatalf("%+v", gros)
	}
	attendue := VueOffreEnGros{Batiment: "r-fournil", Nom: "Fournil du Quai", Maison: "Régie", Teinte: v.teinte("brumeval"), Produit: "Pain", Prix: 650, Qualite: 0.7, Quantite: 900}
	if gros[0].Revente == nil {
		t.Error("les clients achètent du pain")
	}
	if gros[0].Revente = nil; gros[0] != attendue {
		t.Errorf("%+v\nattendue : %+v", gros[0], attendue)
	}
	for _, ville := range v.voir("").Villes {
		if ville.Gros == nil || len(ville.Gros) != 0 {
			t.Errorf("sur la carte, %s : %+v", ville.Id, ville.Gros)
		}
	}
	if gros := v.voir("w").Villes[0].Gros; len(gros) != 0 {
		t.Errorf("dans l'autre ville : %+v", gros)
	}
	// Réservée à sa maison, elle disparaît de partout.
	offrir(v, "r-fournil", 0)
	if gros, chez := v.voir("v").Villes[0].Gros, detailsDe(t, v, "marche").Fournisseurs; len(gros) != 0 || len(chez) != 0 {
		t.Errorf("réservée : %+v, %+v", gros, chez)
	}
}

func TestUneBoutiqueAcheteEnGrosEtSonCoutEstCeQuElleAPaye(t *testing.T) {
	v := quartierEnGros(t)
	f := detailsDe(t, v, "marche").Fournisseurs
	if len(f) != 1 || f[0].Offre.Batiment != "r-fournil" || f[0].ParJour != 0 || f[0].Besoin != 120 || f[0].Marge == nil {
		t.Fatalf("avant : %+v", f)
	}
	if prix := v.monde.Maisons[0].Batiments[2].Rayons[0].Prix; *f[0].Marge != prix-650 {
		t.Errorf("marge de %v pour un prix de %v", *f[0].Marge, prix)
	}
	if len(detailsDe(t, v, "ferme").Fournisseurs) != 0 {
		t.Error("une ferme n'achète rien")
	}
	if err := v.SeFournir("r-fournil", "marche", 100); err != nil {
		t.Fatal(err)
	}
	vivre(v, 1)
	d := detailsDe(t, v, "marche")
	if f := d.Fournisseurs[0]; f.ParJour != 100 || f.Recu != 100 || f.Paye != 65_000 || f.Bloque || f.Fin != 0 {
		t.Errorf("après un jour : %+v", f)
	}
	if r := v.voir("v").Maisons[0].Batiments[2].Rayons[0]; r.Cout != 650 {
		t.Errorf("une unité du rayon a coûté 6,50 € : %+v", r)
	}
	if i := slices.IndexFunc(v.voir("v").Liens, func(l VueLien) bool { return l.De == "r-fournil" && l.A == "marche" }); i < 0 ||
		*v.voir("v").Liens[i].Quantite != 100 || v.voir("v").Liens[i].Teinte != v.teinte("brumeval") {
		t.Errorf("le lien ne se voit pas : %+v", v.voir("v").Liens)
	}
	if err := v.SeFournir("r-fournil", "marche", 0); err != nil {
		t.Fatal(err)
	}
	if f := detailsDe(t, v, "marche").Fournisseurs; len(f) != 1 || f[0].ParJour != 0 {
		t.Errorf("arrêté : %+v", f)
	}
}

func TestUnBatimentMontreCeQuIlVendEnGros(t *testing.T) {
	v := quartierEnGros(t)
	if detailsDe(t, v, "marche").EnGros != nil {
		t.Error("une boutique ne vend pas en gros")
	}
	regler(v, "fournil", func(b *domaine.Batiment) { b.Sortie.Quantite, b.Sortie.Valeur = 1000, 1000*500 })
	g := detailsDe(t, v, "fournil").EnGros
	if g == nil || g.Prix != 0 || g.Cout != 500 || g.Conseille != 650 || g.PrixMaximal != 1500 || g.Excedent != 1000 || g.Avis != 7 || g.Clients == nil {
		t.Fatalf("avant : %+v", g)
	}
	if err := v.VendreEnGros("fournil", 600); err != nil {
		t.Fatal(err)
	}
	if gros := v.voir("v").Villes[0].Gros; len(gros) != 2 || gros[0].Batiment != "fournil" { // la moins chère d'abord
		t.Errorf("les offres de la ville : %+v", gros)
	}
	if len(detailsDe(t, v, "marche").Fournisseurs) != 1 {
		t.Error("sa propre maison se relie, elle ne s'achète rien")
	}
	v.monde.Negoces = append(v.monde.Negoces, domaine.Negoce{De: "fournil", A: "halles", Produit: "pain", ParJour: 50})
	for i := range v.monde.Maisons[2].Batiments[0].Rayons {
		r := &v.monde.Maisons[2].Batiments[0].Rayons[i]
		r.Quantite, r.Valeur = 0, 0
	}
	vivre(v, 1)
	g = detailsDe(t, v, "fournil").EnGros
	if g.Vendu != 50 || g.Recette != 30_000 || len(g.Clients) != 1 || g.Clients[0] != (VueClientEnGros{Batiment: "halles", Nom: "Les Halles", Maison: "Maison Vantour", Vendu: 50}) {
		t.Errorf("après un jour : %+v", g)
	}
	// Retirée, l'offre tient encore sept jours pour ses clients, et le bâtiment ne se vend pas.
	if err := v.VendreEnGros("fournil", 0); err != nil {
		t.Fatal(err)
	}
	if g := detailsDe(t, v, "fournil").EnGros; g.Fin != v.monde.Jour+7 {
		t.Errorf("fin le jour %d, aujourd'hui %d", g.Fin, v.monde.Jour)
	}
	if err := v.Revendre("fournil"); !errors.Is(err, domaine.ErrPreavis) {
		t.Errorf("vendu pendant le préavis : %v", err)
	}
}

func TestCeQueDeuxConcurrentsSEchangentResteSecret(t *testing.T) {
	v := quartierEnGros(t)
	v.monde.Negoces = []domaine.Negoce{{De: "r-fournil", A: "halles", Produit: "pain", ParJour: 50, Recu: 50}}
	i := slices.IndexFunc(v.voir("v").Liens, func(l VueLien) bool { return l.De == "r-fournil" && l.A == "halles" })
	if i < 0 || v.voir("v").Liens[i].Quantite != nil {
		t.Errorf("%+v", v.voir("v").Liens)
	}
}

func TestUneChaineEtUneRuptureDisentCeQuiVientEnGros(t *testing.T) {
	v := quartierEnGros(t)
	regler(v, "marche", vider(120, 30))
	if err := v.SeFournir("r-fournil", "marche", 30); err != nil {
		t.Fatal(err)
	}
	i := slices.IndexFunc(v.voir("v").Alertes, func(a VueAlerte) bool { return a.Produit == "Pain" && a.Souci == Rupture })
	if i < 0 || !v.voir("v").Alertes[i].EnGros {
		t.Errorf("la rupture : %+v", v.voir("v").Alertes)
	}
	// Le fournil du joueur fait déjà du pain : sa chaîne est à lui. Sans fournil, elle commence chez un autre.
	maillon := func() *VueMaillon {
		for _, c := range v.voir("v").Chaines {
			for i := range c.Maillons {
				if c.Maillons[i].Nom == "Pain" {
					return &c.Maillons[i]
				}
			}
		}
		return nil
	}
	if m := maillon(); m == nil || m.EnGros {
		t.Errorf("avec un fournil : %+v", m)
	}
	if err := v.Revendre("fournil"); err != nil {
		t.Fatal(err)
	}
	if m := maillon(); m == nil || !m.EnGros {
		t.Errorf("sans fournil : %+v", m)
	}
}

func TestLaLigneDuMarcheDonneLePrixDeGrosDeCeQueLeJoueurNeVendPas(t *testing.T) {
	v := quartierEnGros(t)
	pain := func() VueBesoin {
		besoins := v.voir("v").Villes[0].Besoins
		return besoins[slices.IndexFunc(besoins, func(b VueBesoin) bool { return b.Produit == "Pain" })]
	}
	if b := pain(); b.Prix == nil || b.Gros != nil {
		t.Errorf("il en vend déjà : %+v", b)
	}
	v.monde.Maisons[0].Batiments = slices.DeleteFunc(v.monde.Maisons[0].Batiments, func(b domaine.Batiment) bool { return b.Id == "marche" })
	if b := pain(); b.Prix != nil || b.Gros == nil || *b.Gros != 650 {
		t.Errorf("il n'en vend pas : %+v", b)
	}
	if v.voir("").Villes[0].Besoins[0].Gros != nil {
		t.Error("la carte ne donne pas de prix")
	}
	// Une offre vide n'est pas une occasion.
	if v.monde.Fournisseur("r-fournil").Batiment.Sortie.Quantite = 0; pain().Gros != nil {
		t.Errorf("plus rien en réserve : %+v", pain())
	}
}

func TestUneOffreDitCeQueLeJoueurGagneraitALaRevendre(t *testing.T) {
	v := quartierEnGros(t)
	offre := func() *VueRevente { return v.voir("v").Villes[0].Gros[0].Revente }
	pain, _ := v.catalogue.Produit("pain")
	r := offre()
	if r.Produit != "pain" || r.Habituel != pain.PrixReference || r.Marge != pain.PrixReference-650 || r.Demande != int(pain.Besoin*4+0.5) {
		t.Errorf("%+v", r)
	}
	if len(r.Boutiques) != 1 || r.Boutiques[0].Id != "marche" || r.Boutiques[0].Refus != domaine.ErrDeja.Error() {
		t.Errorf("elle en vend déjà : %+v", r.Boutiques)
	}
	regler(v, "marche", func(b *domaine.Batiment) { b.Rayons[0].Produit = "brioche" })
	if r := offre(); r.Boutiques[0].Refus != "" {
		t.Errorf("elle a trois places : %+v", r.Boutiques)
	}
	regler(v, "marche", func(b *domaine.Batiment) {
		for len(b.Rayons) < domaine.RayonsMax {
			b.Rayons = append(b.Rayons, b.Rayons[0])
		}
	})
	if r := offre(); r.Boutiques[0].Refus != domaine.ErrRayonsMax.Error() {
		t.Errorf("elle est pleine : %+v", r.Boutiques)
	}
	if err := v.OuvrirRayonEnGros("r-fournil", "marche", 10); !errors.Is(err, domaine.ErrRayonsMax) {
		t.Errorf("l'ordre dit autre chose : %v", err)
	}
	v.monde.Maisons[0].Batiments = slices.DeleteFunc(v.monde.Maisons[0].Batiments, func(b domaine.Batiment) bool { return b.Id == "marche" })
	if r := offre(); r == nil || r.Boutiques == nil || len(r.Boutiques) != 0 {
		t.Errorf("sans boutique : %+v", r)
	}
	// Ce que les clients n'achètent pas, et ce que le joueur vend lui-même, ne se revendent pas.
	offrir(v, "r-ferme", 30)
	offrir(v, "fournil", 600)
	for _, o := range v.voir("v").Villes[0].Gros {
		if (o.Revente != nil) != (o.Batiment == "r-fournil") {
			t.Errorf("%s : %+v", o.Nom, o.Revente)
		}
	}
}

func TestLaMoinsChereDesOffresVientDAbord(t *testing.T) {
	v := quartierEnGros(t)
	v.monde.Maisons[2].Batiments = append(v.monde.Maisons[2].Batiments, *v.monde.Fournisseur("r-fournil").Batiment)
	autre := &v.monde.Maisons[2].Batiments[len(v.monde.Maisons[2].Batiments)-1]
	autre.Id, autre.Gros.Prix = "r-fournil-2", 600
	v.monde.Carte.Noeuds = append(slices.Clone(v.monde.Carte.Noeuds), domaine.Noeud{Id: "r-fournil-2", Genre: domaine.Atelier, Ville: "v"})
	if gros := v.monde.OffresEnGros("v"); len(gros) != 2 {
		t.Fatalf("%+v", gros)
	}
	if gros := v.voirOffresEnGros("v"); gros[0].Prix != 600 || gros[1].Prix != 650 || *prixDeGros(gros, "Pain") != 600 {
		t.Errorf("%+v", gros)
	}
}

func TestLePrixConseilleResteAcceptable(t *testing.T) {
	v := quartierEnGros(t)
	v.catalogue.Gros.Prix = 160 // plus que le plafond des acheteurs
	conseil := func(cout domaine.Centimes) domaine.Centimes {
		regler(v, "fournil", func(b *domaine.Batiment) { b.Sortie.Cout = cout })
		return detailsDe(t, v, "fournil").EnGros.Conseille
	}
	if prix := conseil(500); prix != 750 {
		t.Errorf("au coût du catalogue : %v", prix)
	}
	if prix := conseil(900); prix != 900 {
		t.Errorf("il ne conseille pas de vendre à perte : %v", prix)
	}
}

// quartierDExport met le pain du joueur en vente dans sa ville, et donne à la Régie une boutique de gâteaux dans chacune des deux villes.
func quartierDExport(t *testing.T) *MondeVivant {
	t.Helper()
	v := quartierAuLoin(t)
	v.catalogue.Gros = domaine.ReglesDuGros{Avis: 7, Prix: 130, Plafond: 150, Distance: 300, Seuil: 50}
	v.catalogue.Caracteres = []domaine.Caractere{{Temperament: domaine.Prudent, Rythme: 365, Marge: 100, Retour: 365}}
	r := &v.monde.Maisons[1]
	r.Batiments[0].Rayons[0].Produit = "gateau"
	loin := r.Batiments[0]
	loin.Id, loin.Nom, loin.Rayons = "halles-w", "Les Halles de W", slices.Clone(loin.Rayons)
	r.Batiments = append(r.Batiments, loin)
	v.monde.Carte.Noeuds = append(slices.Clone(v.monde.Carte.Noeuds), domaine.Noeud{Id: "halles-w", Nom: loin.Nom, Genre: domaine.Boutique, Ville: "w", Maison: "brumeval"})
	v.monde.Carte.Liens = append(slices.Clone(v.monde.Carte.Liens), domaine.Lien{De: "halles-w", A: "w", Distance: 1})
	return v
}

func TestUnPrixDeGrosDitQuiLAcheterait(t *testing.T) {
	v := quartierDExport(t)
	avant := v.monde.Copie()
	a, err := v.ChiffrerGros("fournil", 600)
	if err != nil || !a.Vendable || len(a.Villes) != 2 || a.Villes[0] != (VueVilleAcheteuse{Nom: "V", Boutiques: 1}) || a.Villes[1] != (VueVilleAcheteuse{Nom: "W", Km: 300, Boutiques: 1}) {
		t.Fatalf("%+v, %v", a, err)
	}
	if a.PrixMax != 750 || a.Gisements == nil || len(a.Gisements) != 0 {
		t.Errorf("le plafond est 150 %% du coût : %+v", a)
	}
	// Trop cher, il reste le prix à ne pas dépasser.
	if a, err := v.ChiffrerGros("fournil", 751); err != nil || a.Villes == nil || len(a.Villes) != 0 || a.PrixMax != 750 {
		t.Errorf("%+v, %v", a, err)
	}
	if a, err := v.ChiffrerGros("ferme", 40); err != nil || a.Vendable || len(a.Villes) != 0 || a.PrixMax != 0 {
		t.Errorf("les clients n'achètent pas de blé : %+v, %v", a, err)
	}
	if _, err := v.ChiffrerGros("halles", 600); err == nil {
		t.Error("il n'est pas au joueur")
	}
	if !reflect.DeepEqual(v.monde, avant) {
		t.Error("chiffrer a changé la partie")
	}
	// Une ville exclue ne compte plus.
	if err := v.ExclureDuGros("w", true); err != nil {
		t.Fatal(err)
	}
	if a, err := v.ChiffrerGros("fournil", 600); err != nil || len(a.Villes) != 1 || a.Villes[0].Nom != "V" {
		t.Errorf("%+v, %v", a, err)
	}
}

func TestUnBatimentMontreSesClientsLointainsEtSesVillesExclues(t *testing.T) {
	v := quartierDExport(t)
	if err := v.VendreEnGros("fournil", 600); err != nil {
		t.Fatal(err)
	}
	if g := detailsDe(t, v, "fournil").EnGros; !slices.Equal(g.Villes, []VueVilleDeGros{{Id: "v", Nom: "V"}, {Id: "w", Nom: "W"}}) {
		t.Errorf("%+v", g.Villes)
	}
	r := &v.monde.Maisons[1].Batiments[1].Rayons[0]
	r.Produit, r.Quantite, r.Valeur, r.Achete = "pain", 0, 0, true
	v.monde.Negoces = []domaine.Negoce{{De: "fournil", A: "halles-w", Produit: "pain", ParJour: 20, Km: 300}}
	vivre(v, 1)
	attendu := VueClientEnGros{Batiment: "halles-w", Nom: "Les Halles de W", Maison: "Régie", Ville: "W", Vendu: 20, EnRoute: 20}
	g := detailsDe(t, v, "fournil").EnGros
	if len(g.Clients) != 1 || g.Clients[0] != attendu || g.Recette != 20*600 {
		t.Fatalf("%+v\nattendu : %+v", g, attendu)
	}
	if err := v.ExclureDuGros("w", true); err != nil {
		t.Fatal(err)
	}
	g = detailsDe(t, v, "fournil").EnGros
	if !g.Villes[1].Exclue || g.Villes[0].Exclue || g.Clients[0].Fin != v.monde.Jour+7 {
		t.Errorf("exclue : %+v", g)
	}
}
