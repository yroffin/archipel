package sqlite

import (
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
	"github.com/yroffin/archipel/internal/infrastructure/catalogue"
)

func ouvrir(t *testing.T, fichier string) *Depot {
	t.Helper()
	d, err := Ouvrir(t.Context(), fichier)
	if err != nil {
		t.Fatal(err)
	}
	return d
}

func TestLaPartieRevientIdentique(t *testing.T) {
	c, err := catalogue.Lire(config.Produits)
	if err != nil {
		t.Fatal(err)
	}
	fichier := filepath.Join(t.TempDir(), "ma partie é.db")
	d := ouvrir(t, fichier)
	if _, trouve, err := d.Charger(t.Context()); trouve || err != nil {
		t.Fatalf("base neuve : %v, %v", trouve, err)
	}
	m := domaine.NouveauMonde(c, 1<<63+5) // plus grand qu'un nombre de JavaScript
	for range 40 {
		m = domaine.Journee(c, m)
		if err := d.Sauver(t.Context(), m); err != nil {
			t.Fatal(err)
		}
	}
	if err := d.Fermer(); err != nil {
		t.Fatal(err)
	}
	d = ouvrir(t, fichier)
	defer d.Fermer()
	lu, trouve, err := d.Charger(t.Context())
	if err != nil || !trouve || !reflect.DeepEqual(lu, m) {
		t.Errorf("trouvée : %v, erreur : %v\n%+v\n%+v", trouve, err, lu, m)
	}
}

func TestUnSeulServeurParPartie(t *testing.T) {
	fichier := filepath.Join(t.TempDir(), "partie.db")
	defer ouvrir(t, fichier).Fermer()
	if d, err := Ouvrir(t.Context(), fichier); err == nil {
		d.Fermer()
		t.Error("un second serveur a ouvert la partie")
	}
}
