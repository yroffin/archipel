package sqlite

import (
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"testing"

	"github.com/yroffin/archipel/cartes"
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
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements)
	if err != nil {
		t.Fatal(err)
	}
	lues := catalogue.Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}.Lister()
	fichier := filepath.Join(t.TempDir(), "ma partie é.db")
	d := ouvrir(t, fichier)
	if _, trouve, err := d.Charger(t.Context()); trouve || err != nil {
		t.Fatalf("base neuve : %v, %v", trouve, err)
	}
	m := domaine.NouveauMonde(c, lues[len(lues)-1].Carte, 1<<63+5) // plus grand qu'un nombre de JavaScript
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

// Une partie au format 3 : des bâtiments sans ville, et pas de fond.
func TestUnePartieDAvantLesDeuxNiveauxEstReprise(t *testing.T) {
	d := ouvrir(t, filepath.Join(t.TempDir(), "partie.db"))
	defer d.Fermer()
	const ancienne = `{"Carte":{"Id":"m","Nom":"M","Noeuds":[{"Id":"v","Nom":"V","Genre":"ville","Habitants":9000,"Place":{"X":1,"Z":2}},
		{"Id":"b","Genre":"boutique","Maison":"joueur","Produit":"pain","Place":{"X":8,"Z":2}}]},"Jour":12,
		"Villes":[{"Id":"v","Nom":"V","Habitants":9000}]}`
	if _, err := d.base.Exec("INSERT INTO partie (id, format, monde) VALUES (1, 3, ?)", ancienne); err != nil {
		t.Fatal(err)
	}
	m, trouve, err := d.Charger(t.Context())
	if err != nil || !trouve || m.Jour != 12 || m.Carte.DeuxNiveaux() || m.Carte.Fond != nil || m.Carte.Noeud("b").Place.X != 8 {
		t.Fatalf("trouvée : %v, erreur : %v\n%+v", trouve, err, m)
	}
	if err := d.Sauver(t.Context(), m); err != nil {
		t.Fatal(err)
	}
	var forme int
	if err := d.base.QueryRow("SELECT format FROM partie").Scan(&forme); err != nil || forme != format {
		t.Errorf("réenregistrée au format %d, %v", forme, err)
	}
}

func TestLArgentChangeDEchelleAuCentimeLePlusProche(t *testing.T) {
	for avant, apres := range map[domaine.Centimes]domaine.Centimes{800: 160, 776: 155, 778: 156, 0: 0, -1200: -240, -778: -156, -1_000_003: -200_001} {
		if c := avant; true {
			if reduire(&c); c != apres {
				t.Errorf("%d devient %d, attendu %d", avant, c, apres)
			}
		}
	}
}

// Une partie commencée avant les événements reçoit leur hasard, sans que sa météo change.
func TestUnePartieDAvantLesEvenementsEnRecoit(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements)
	if err != nil {
		t.Fatal(err)
	}
	texte, err := os.ReadFile("testdata/monde-format-10.json")
	if err != nil {
		t.Fatal(err)
	}
	d := ouvrir(t, filepath.Join(t.TempDir(), "partie.db"))
	defer d.Fermer()
	if _, err := d.base.ExecContext(t.Context(), "INSERT INTO partie (id, format, monde) VALUES (1, 10, ?)", string(texte)); err != nil {
		t.Fatal(err)
	}
	m, _, err := d.Charger(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	if neuve := domaine.NouveauMonde(c, m.Carte, m.Graine); m.Sort != neuve.Sort || m.Sort == 0 || len(m.Aleas) != 0 {
		t.Errorf("sort %d au lieu de %d, événements %+v", m.Sort, neuve.Sort, m.Aleas)
	}
}
