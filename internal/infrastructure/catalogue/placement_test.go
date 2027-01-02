package catalogue

import (
	"math"
	"strings"
	"testing"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
)

// unePlace cherche, du centre vers dehors, une place que le jeu accepte pour ce genre, passé une distance du centre.
func unePlace(c domaine.Catalogue, m domaine.Monde, ville string, genre domaine.Genre, depuis float64) (domaine.Place, bool) {
	for r := max(domaine.EcartMinimal, depuis); r < 60; r++ {
		for angle := 0.0; angle < 2*math.Pi; angle += 1.5 / r {
			ou := domaine.Place{X: r * math.Cos(angle), Z: r * math.Sin(angle)}
			if _, err := m.Juger(c, ville, genre, ou); err == nil {
				return ou, true
			}
		}
	}
	return domaine.Place{}, false
}

// poserQuelquePart construit dans cette ville à la première place permise, et donne l'id du bâtiment.
func poserQuelquePart(t *testing.T, c domaine.Catalogue, m domaine.Monde, ville string, genre domaine.Genre, produits ...string) (domaine.Monde, string) {
	t.Helper()
	ou, existe := unePlace(c, m, ville, genre, 0)
	if !existe {
		t.Fatalf("aucune place à %s pour %v", ville, produits)
	}
	m, err := domaine.Poser(c, m, ville, genre, produits, ou)
	if err != nil {
		t.Fatalf("%s, %v : %v", ville, produits, err)
	}
	return m, m.Poses[len(m.Poses)-1].Id
}

func TestUnPlacementImpossibleEstRefuse(t *testing.T) {
	bon := string(config.Placement)
	for _, x := range [][3]string{
		{"places: 20", "places: 0", "au moins une place"},
		{"habitants: 5000", "habitants: 0", "habitants par place"},
		{"zone: faubourgs", "zone: banlieue", "dans l'ordre"},
		{"rayon: 22", "rayon: 15", "son rayon dépasse 15.5"},
		{"rayon: 14", "rayon: 5", "son rayon dépasse 5"},
		{"rayon_max: 15.5", "rayon_max: 11", "plus grand que le sien"},
		{"terrain: 3600", "terrain: 0", "prix de terrain"},
		{"genres: [boutique]", "genres: [extraction]", "on n'y pose pas"},
		{"distance: 1", "distance: 0", "une distance"},
		{"genres: [atelier, ferme]", "genres: [atelier]", "aucune zone n'accepte une ferme"},
		{"marge: 3", "marge: -1", "marge"},
		{"marge: 3", "marges: 3", "placement.yaml"},
		{bon, "places: 20\n", "aucune zone"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, []byte(source), config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%.40s : %v", x[1], err)
		}
	}
}

func TestDesGisementsImpossiblesSontRefuses(t *testing.T) {
	if c := catalogueDuJeu(t); c.Gisements != (domaine.ReglesDesGisements{Richesse: 400, Filon: 25}) {
		t.Errorf("%+v", c.Gisements)
	}
	for source, attendu := range map[string]string{
		"richesse: 0\nfilon: 25":    "une richesse d'au moins 1 %",
		"richesse: 400\nfilon: -1":  "un filon de 0 à 100 %",
		"richesse: 400\nfilon: 101": "un filon de 0 à 100 %",
		"richesse: 400\nfilons: 25": "gisements.yaml",
		"filon: 0":                  "aucune richesse",
	} {
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, []byte(source)); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("%q : %v", source, err)
		}
	}
}

// Les chiffres de la fiche, sur la map réelle : Tours a 15 places prises sur 32, Paris 12 sur 67, chaque ville en garde au moins 8, et le centre de Tours a de quoi ouvrir d'autres boutiques. Tout ce que pose la map est dans sa zone.
func TestLaFranceTientDansSesZones(t *testing.T) {
	c := catalogueDuJeu(t)
	m := domaine.NouveauMonde(c, carteDeFrance(t, c), 1)
	attendues := map[string][2]int{"Tours": {15, 32}, "Paris": {12, 67}}
	for _, v := range m.Villes {
		prises, limite := m.Occupation(c, v.Id)
		if x, connue := attendues[v.Nom]; connue && x != [2]int{prises, limite} {
			t.Errorf("%s : %d places prises sur %d, attendu %v", v.Nom, prises, limite, x)
		}
		if limite-prises < 8 {
			t.Errorf("%s n'a que %d places libres", v.Nom, limite-prises)
		}
		zones := m.Zones(c, v.Id)
		if centre := zones[0].Rayon; centre < 14 || centre > 15.5 || (v.Nom == "Paris") && centre != 15.5 {
			t.Errorf("%s : un centre de %v", v.Nom, centre)
		}
		for _, a := range m.Maisons {
			for _, b := range a.Batiments {
				n := m.Noeud(b.Id)
				if n.Ville != v.Id {
					continue
				}
				loin := math.Hypot(n.Place.X, n.Place.Z)
				if b.Genre == domaine.Boutique && loin > zones[0].Rayon || b.Genre == domaine.Atelier && loin <= zones[0].Rayon || b.Genre == domaine.Ferme && loin <= zones[1].Rayon || loin > zones[2].Rayon {
					t.Errorf("%s, %s : à %.1f du centre", v.Nom, b.Nom, loin)
				}
			}
		}
	}
}
