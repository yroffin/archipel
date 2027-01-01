package catalogue

import (
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
)

func TestLeFichierDuJeu(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments)
	if err != nil {
		t.Fatal(err)
	}
	if cout := c.Cout("pain"); cout != domaine.Euros(1) {
		t.Errorf("le pain coûte %v", cout)
	}
}

func TestFichiersRefuses(t *testing.T) {
	for _, source := range []string{"", "produits: []", "produits:\n  - { id: ble, nom: Blé, travial: 2 }"} {
		if _, err := Lire([]byte(source), config.Batiments); err == nil {
			t.Errorf("accepté : %q", source)
		}
	}
}

func TestBatimentsRefuses(t *testing.T) {
	const bon = "batiments:\n  - { genre: ferme, capacite: 1000, frais: 20, travaux: 2400, niveau_max: 5 }\n  - { genre: atelier, capacite: 500, frais: 40, travaux: 3600, niveau_max: 5 }\n"
	const boutique = "  - { genre: boutique, capacite: 600, frais: 30, travaux: 3000, niveau_max: 5 }\n"
	if _, err := Lire(config.Produits, []byte(bon+boutique)); err != nil {
		t.Fatal(err)
	}
	for attendu, source := range map[string]string{
		"il manque le genre \"boutique\"": bon,
		"ne peut pas être négatif":        bon + strings.Replace(boutique, "30,", "-30,", 1),
		"boutique : il faut une capacit":  bon + strings.Replace(boutique, "600", "0", 1),
		"déclaré deux fois":               bon + boutique + boutique,
		"\"moulin\" n'existe pas":         bon + boutique + strings.Replace(boutique, "boutique", "moulin", 1),
		"batiments.yaml : yaml":           bon + "  - { gnere: boutique }",
	} {
		if _, err := Lire(config.Produits, []byte(source)); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

// Dès le premier jour, chacun des cinq produits est vendu par au moins un rival, et une chaîne complète le fabrique.
func TestChaqueProduitADeLaConcurrenceSurLaFrance(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}).Lister() {
		if l.Carte.Id != "france" {
			continue
		}
		vendus := map[string]int{}
		m := domaine.Journee(c, domaine.Journee(c, domaine.NouveauMonde(c, l.Carte, 1)))
		for _, a := range m.Maisons {
			for _, b := range a.Batiments {
				for _, r := range b.Rayons {
					if !a.Joueur && r.Fait > 0 {
						vendus[r.Produit]++
					}
				}
			}
		}
		for _, p := range []string{"pain", "fromage", "brioche", "vin", "manteau"} {
			if vendus[p] == 0 {
				t.Errorf("aucun rival ne vend de %s : %v", p, vendus)
			}
		}
		return
	}
	t.Fatal("la France manque")
}

func TestLesMapsDuJeuSontJouables(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments)
	if err != nil {
		t.Fatal(err)
	}
	lues := Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}.Lister()
	if len(lues) < 2 {
		t.Fatalf("%d maps", len(lues))
	}
	for _, l := range lues {
		if l.Erreur != nil {
			t.Errorf("%s : %v", l.Carte.Id, l.Erreur)
			continue
		}
		t.Run(l.Carte.Id, func(t *testing.T) {
			t.Parallel()
			m := domaine.NouveauMonde(c, l.Carte, 1)
			for range 365 {
				m = domaine.Journee(c, m)
			}
			if m.Finie() {
				t.Errorf("un joueur qui ne fait rien est ruiné au jour %d", m.Jour)
			}
		})
	}
}

func TestUneMapDuDossierRemplaceCelleDuJeu(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments)
	abimee := fstest.MapFS{"trois-villes.yaml": {Data: []byte("nom: Cassée\nnoeuds:\n  - { id: a, genre: moulin }\n  - { id: b, gnere: ville }")}}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers, abimee}}).Lister() {
		if l.Carte.Id == "trois-villes" && (l.Erreur == nil || !strings.Contains(l.Erreur.Error(), "line 4")) {
			t.Errorf("erreur : %v", l.Erreur)
		}
	}
}

func TestLExempleDuGuideEstJouable(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments)
	guide, err := os.ReadFile("../../../docs/creer-une-map.md")
	if err != nil {
		t.Fatal(err)
	}
	_, exemple, _ := strings.Cut(strings.ReplaceAll(string(guide), "\r\n", "\n"), "```yaml\n")
	exemple, _, _ = strings.Cut(exemple, "```")
	if _, err := LireCarte([]byte(exemple), "exemple", c); err != nil {
		t.Error(err)
	}
}

// Un jour de la plus grande map, avec les produits du jeu, puis avec 22 produits vendus. La limite est dans la décision 0007 :
// « make mesurer ».
func BenchmarkJourneeFrance(b *testing.B) {
	c, err := Lire(config.Produits, config.Batiments)
	if err != nil {
		b.Fatal(err)
	}
	beaucoup := c
	beaucoup.Produits = slices.Clone(c.Produits)
	vendus := 0
	for _, p := range c.Produits {
		if p.Besoin > 0 {
			vendus++
		}
	}
	for ; vendus < 22; vendus++ {
		beaucoup.Produits = append(beaucoup.Produits, domaine.Produit{Id: fmt.Sprintf("essai-%d", vendus), Nom: "Essai", Travail: 100, PrixReference: 300, Besoin: 5, Regard: domaine.RegardPrix})
	}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}).Lister() {
		if l.Carte.Id != "france" {
			continue
		}
		for _, cas := range []struct {
			nom string
			c   domaine.Catalogue
		}{{"jeu", c}, {"22 produits", beaucoup}} {
			b.Run(cas.nom, func(b *testing.B) {
				m := domaine.NouveauMonde(cas.c, l.Carte, 1)
				for b.Loop() {
					m = domaine.Journee(cas.c, m)
				}
			})
		}
		return
	}
	b.Fatal("la France manque")
}

func TestUnReliefSansSesImagesEstRefuse(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments)
	france, err := fs.ReadFile(cartes.Fichiers, "france.yaml")
	if err != nil {
		t.Fatal(err)
	}
	seule := Cartes{Produits: c, Dossiers: []fs.FS{fstest.MapFS{"france.yaml": {Data: france}, "france-altitudes.png": {}}}}
	if err := seule.Lister()[0].Erreur; err == nil || !strings.Contains(err.Error(), "france-satellite.jpg manque") || strings.Contains(err.Error(), "altitudes") {
		t.Errorf("erreur : %v", err)
	}
}

func TestSeulesLesImagesDesMapsSontDonnees(t *testing.T) {
	d := Cartes{Dossiers: []fs.FS{fstest.MapFS{"a.png": {Data: []byte("jeu")}, "a.yaml": {}}, fstest.MapFS{"a.png": {Data: []byte("joueur")}, "b/c.png": {}}}}
	if image, err := d.Image("a.png"); err != nil || string(image) != "joueur" {
		t.Errorf("%q, %v : le dernier dossier passe devant", image, err)
	}
	for _, nom := range []string{"a.yaml", "b/c.png", "../a.png", "z.png", ""} {
		if _, err := d.Image(nom); err == nil {
			t.Errorf("donnée : %q", nom)
		}
	}
}
