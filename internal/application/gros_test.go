package application

import (
	"errors"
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
	if gros[0] != attendue {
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
	if g.Vendu != 50 || g.Recette != 30_000 || len(g.Clients) != 1 || g.Clients[0] != (VueClientEnGros{Batiment: "halles", Nom: "Les Halles", Maison: "Maison Vantour", Recu: 50}) {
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
