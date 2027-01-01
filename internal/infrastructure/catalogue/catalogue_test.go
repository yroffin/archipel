package catalogue

import (
	"io/fs"
	"os"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
)

func TestLeFichierDuJeu(t *testing.T) {
	c, err := Lire(config.Produits)
	if err != nil {
		t.Fatal(err)
	}
	if cout := c.Cout("pain"); cout != domaine.Euros(5) {
		t.Errorf("le pain coûte %v", cout)
	}
}

func TestFichiersRefuses(t *testing.T) {
	for _, source := range []string{"", "produits: []", "produits:\n  - { id: ble, nom: Blé, travial: 2 }"} {
		if _, err := Lire([]byte(source)); err == nil {
			t.Errorf("accepté : %q", source)
		}
	}
}

func TestLesMapsDuJeuSontJouables(t *testing.T) {
	c, err := Lire(config.Produits)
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
	c, _ := Lire(config.Produits)
	abimee := fstest.MapFS{"trois-villes.yaml": {Data: []byte("nom: Cassée\nnoeuds:\n  - { id: a, genre: moulin }\n  - { id: b, gnere: ville }")}}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers, abimee}}).Lister() {
		if l.Carte.Id == "trois-villes" && (l.Erreur == nil || !strings.Contains(l.Erreur.Error(), "line 4")) {
			t.Errorf("erreur : %v", l.Erreur)
		}
	}
}

func TestLExempleDuGuideEstJouable(t *testing.T) {
	c, _ := Lire(config.Produits)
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

// Un jour de la plus grande map. La limite est dans la décision 0007 : « make mesurer ».
func BenchmarkJourneeFrance(b *testing.B) {
	c, err := Lire(config.Produits)
	if err != nil {
		b.Fatal(err)
	}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}).Lister() {
		if l.Carte.Id == "france" {
			m := domaine.NouveauMonde(c, l.Carte, 1)
			for b.Loop() {
				m = domaine.Journee(c, m)
			}
			return
		}
	}
	b.Fatal("la France manque")
}

func TestUnReliefSansSesImagesEstRefuse(t *testing.T) {
	c, _ := Lire(config.Produits)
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
