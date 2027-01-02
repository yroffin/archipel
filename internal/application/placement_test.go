package application

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// urbain est l'essai à deux niveaux, dans une ville où l'on choisit sa place.
func urbain(t *testing.T) *MondeVivant {
	t.Helper()
	c := essai
	c.Placement = domaine.Placement{Places: 5, Habitants: 1_000_000, CentreMax: 15, CentreDes: 60_000, CentrePar: 25_000, Marge: 3, Noms: []string{"des Tilleuls"}, Zones: []domaine.Zone{
		{Nom: domaine.Centre, Rayon: 12, Terrain: 360_000, Genres: []domaine.Genre{domaine.Boutique}, Distance: 1},
		{Nom: domaine.Faubourgs, Rayon: 20, Terrain: 240_000, Genres: []domaine.Genre{domaine.Boutique, domaine.Atelier}, Distance: 2},
		{Nom: domaine.Campagne, Rayon: 30, Terrain: 150_000, Genres: []domaine.Genre{domaine.Atelier, domaine.Ferme}},
	}}
	v, err := Reveiller(t.Context(), &memoire{monde: domaine.NouveauMonde(c, enVille(), 1), plein: true}, c, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	return v
}

// La page reçoit les zones, ce qui s'y construit et les places prises. Elle demande le verdict d'une place, qui est celui de l'ordre.
func TestLaPageDemandeLeVerdictDUnePlace(t *testing.T) {
	v := urbain(t)
	e := v.voir("v")
	p := e.Placement
	if p == nil || len(e.Terrains) != 0 || len(p.Zones) != 3 || p.Zones[0].Rayon != 12 || p.Zones[1].Distance != 2 || p.Zones[2].Prix != 150_000 || p.RayonsMax != domaine.RayonsMax {
		t.Fatalf("%+v, à vendre %+v", p, e.Terrains)
	}
	if len(p.Choix) != 3 || p.Choix[0].Genre != domaine.Ferme || p.Choix[0].Produit != "ble" || p.Choix[1].Genre != domaine.Atelier || p.Choix[2].Nom != "Pain" || p.Choix[2].Capacite == 0 || p.Choix[2].Frais == 0 {
		t.Errorf("%+v", p.Choix)
	}
	if ville := e.Villes[0]; ville.Prises != 4 || ville.Limite != 5 || e.Cadre.X != 0 || e.Cadre.Rayon != p.Zones[2].Rayon+3 {
		t.Errorf("%d places prises sur %d, cadre %+v", ville.Prises, ville.Limite, e.Cadre)
	}
	if carte := v.voir(""); carte.Placement != nil || carte.Villes[0].Limite != 0 {
		t.Errorf("la carte n'a pas de zones : %+v", carte.Placement)
	}
	v.monde.Maisons[0].Tresorerie = 2_000_000
	juger := func(genre domaine.Genre, produit string, ou domaine.Place) VuePlace {
		t.Helper()
		place, err := v.JugerPlace("v", genre, []string{produit}, ou)
		if err != nil {
			t.Fatal(err)
		}
		return place
	}
	bonne := juger(domaine.Boutique, "pain", domaine.Place{X: 16})
	if bonne.Refus != "" || bonne.Zone != domaine.Faubourgs || bonne.Prix != 240_000 || bonne.Distance != 2 || bonne.Devis.Remplissage == 0 || bonne.Devis.Risque {
		t.Errorf("%+v", bonne)
	}
	for raison, place := range map[string]VuePlace{
		"Au centre":                  juger(domaine.Atelier, "pain", domaine.Place{X: 9}),
		"trop près : Boutique":       juger(domaine.Boutique, "pain", *v.monde.Carte.Noeud("joueur-boutique").Place),
		domaine.ErrHorsVille.Error(): juger(domaine.Ferme, "ble", domaine.Place{X: 60}),
	} {
		if !strings.Contains(place.Refus, raison) {
			t.Errorf("« %s » : %+v", raison, place)
		}
	}
	if _, err := v.JugerPlace("v", domaine.Ferme, []string{"pain"}, domaine.Place{X: 25}); !errors.Is(err, domaine.ErrUsage) {
		t.Errorf("une ferme de pain : %v", err)
	}
	if len(v.monde.Poses) != 0 {
		t.Error("un verdict a construit quelque chose")
	}
	if err := v.Poser("v", domaine.Boutique, []string{"pain"}, domaine.Place{X: 16}); err != nil {
		t.Fatal(err)
	}
	e = v.voir("v")
	b := e.Maisons[0].Batiments[3]
	if b.Nom != "Boutique des Tilleuls" || b.X != 16 || b.Z != 0 || e.Villes[0].Prises != 5 || b.Details.Revente != 120_000 || !slices.ContainsFunc(b.Details.Liens, func(l VueLiaison) bool { return l.Arrive && l.Ouverte }) {
		t.Errorf("%+v, %d places prises", b, e.Villes[0].Prises)
	}
	if !slices.ContainsFunc(e.Villes[0].Offres, func(o VueOffre) bool { return o.Boutique == b.Id && o.Distance == 2 }) {
		t.Errorf("le marché ne la montre pas à distance 2 : %+v", e.Villes[0].Offres)
	}
	if pleine := juger(domaine.Atelier, "pain", domaine.Place{X: -16, Z: 2}); !strings.Contains(pleine.Refus, "5 places prises sur 5") {
		t.Errorf("%+v", pleine)
	}
	v.monde.Maisons[0].Tresorerie = 149_999
	if pauvre := juger(domaine.Ferme, "ble", domaine.Place{X: 27, Z: -3}); pauvre.Refus != domaine.ErrArgent.Error() || pauvre.Prix != 150_000 {
		t.Errorf("sans la caisse : %+v", pauvre)
	}
}

// Une commande d'un produit que le joueur ne fait pas mène au placement de son atelier, pas à un terrain.
func TestUneCommandeMeneAuPlacement(t *testing.T) {
	v := urbain(t)
	v.monde.Commandes = []domaine.Commande{{Parue: 1, Ville: "v", Produit: "pain", Quantite: 10, Expire: 9, Echeance: 20}}
	if c := v.voirCommandes()[0]; c.APoser != "" || c.Ou != "joueur-atelier" {
		t.Errorf("il le fait déjà : %+v", c)
	}
	v.monde.Maisons[0].Batiments = v.monde.Maisons[0].Batiments[:1]
	if c := v.voirCommandes()[0]; c.APoser != "pain" || c.Ou != "v" {
		t.Errorf("%+v", c)
	}
}
