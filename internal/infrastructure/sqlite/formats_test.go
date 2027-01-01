package sqlite

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
	"github.com/yroffin/archipel/internal/infrastructure/catalogue"
)

// mapTemoin est petite, et se sert de tout ce qu'une map peut contenir.
const mapTemoin = `
nom: Témoin
maisons:
  - { id: moi, nom: Ma maison, joueur: true, tresorerie: 20000 }
  - { id: rival, nom: Les Frères Corbin, tresorerie: 20000 }
noeuds:
  - { id: port, genre: ville, nom: Le Port, habitants: 15000, position: [-10, 0] }
  - { id: ma-ferme, ville: port, genre: ferme, maison: moi, produit: ble }
  - { id: mon-atelier, ville: port, genre: atelier, maison: moi, produit: pain }
  - { id: ma-boutique, ville: port, genre: boutique, maison: moi, produit: pain, position: [0, 9] }
  - { id: sa-ferme, ville: port, genre: ferme, maison: rival, produit: ble, niveau: 2 }
  - { id: son-atelier, ville: port, genre: atelier, maison: rival, produit: pain, niveau: 2 }
  - { id: sa-boutique, ville: port, genre: boutique, maison: rival, produit: pain }
  - { id: phare, genre: ville, nom: Le Phare, habitants: 8000, apparait: 10, position: [10, 0] }
  - { id: terrain, ville: phare, genre: boutique, produit: pain, apparait: 60, a_vendre: 12000 }
liens:
  - { de: ma-ferme, a: mon-atelier }
  - { de: mon-atelier, a: ma-boutique }
  - { de: ma-boutique, a: port, distance: 1 }
  - { de: sa-ferme, a: son-atelier }
  - { de: son-atelier, a: sa-boutique }
  - { de: sa-boutique, a: port, distance: 2 }
  - { de: terrain, a: phare, distance: 1 }
fond:
  - [[-20, -10], [20, -10], [0, 20]]
relief: { altitudes: temoin-relief.png, image: temoin.jpg, cadre: [-20, -10, 20, 20], hauteur: 3 }
`

// Une partie de chaque format est gardée dans testdata/. Elles ne changent plus : ce sont celles des joueurs.
func TestLesPartiesDeChaqueFormatSontReprises(t *testing.T) {
	c, err := catalogue.Lire(config.Produits)
	if err != nil {
		t.Fatal(err)
	}
	actuelle := fmt.Sprintf("testdata/monde-format-%d.json", format)
	if _, err := os.Stat(actuelle); os.IsNotExist(err) {
		if os.Getenv("ECRIRE_FORMAT") == "" {
			t.Fatalf("il manque %s : lancer « make temoin »", actuelle)
		}
		ecrireTemoin(t, c, actuelle)
	}
	fichiers, err := filepath.Glob("testdata/monde-format-*.json")
	if err != nil || len(fichiers) < 2 {
		t.Fatalf("%v, %v", fichiers, err)
	}
	for _, fichier := range fichiers {
		t.Run(filepath.Base(fichier), func(t *testing.T) {
			var forme int
			if _, err := fmt.Sscanf(filepath.Base(fichier), "monde-format-%d.json", &forme); err != nil {
				t.Fatal(err)
			}
			texte, err := os.ReadFile(fichier)
			if err != nil {
				t.Fatal(err)
			}
			// Ce que toute partie doit retrouver, quel que soit son format.
			var avant struct {
				Jour    int
				Maisons []struct {
					Tresorerie domaine.Centimes
					Batiments  []struct {
						Id   string
						Prix domaine.Centimes
					}
				}
				Journal []domaine.Evenement
			}
			if err := json.Unmarshal(texte, &avant); err != nil || avant.Jour < 2 || len(avant.Maisons) == 0 {
				t.Fatalf("témoin illisible : %+v, %v", avant, err)
			}
			d := ouvrir(t, filepath.Join(t.TempDir(), "partie.db"))
			defer d.Fermer()
			if _, err := d.base.Exec("INSERT INTO partie (id, format, monde) VALUES (1, ?, ?)", forme, string(texte)); err != nil {
				t.Fatal(err)
			}
			v, err := application.Reveiller(t.Context(), d, c, catalogue.Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}, func() uint64 { return 1 })
			if err != nil {
				t.Fatal(err)
			}
			etats, arreter := v.Suivre("port")
			defer arreter()
			e := <-etats
			if moi := e.Maisons[0]; e.Jour != avant.Jour || moi.Comptes.Tresorerie != avant.Maisons[0].Tresorerie || len(moi.Batiments) != len(avant.Maisons[0].Batiments) {
				t.Errorf("jour %d, %+v ; attendu : %+v", e.Jour, moi, avant)
			}
			for i, maison := range avant.Maisons {
				for j, b := range maison.Batiments {
					if etal := e.Maisons[i].Batiments[j].Etal; etal != nil && etal.Prix != b.Prix {
						t.Errorf("%s vend à %s ; attendu : %s", b.Id, etal.Prix, b.Prix)
					}
				}
			}
			slices.Reverse(avant.Journal) // la page lit le plus récent d'abord
			if !slices.Equal(e.Journal, avant.Journal) {
				t.Errorf("le journal a changé : %+v ; attendu : %+v", e.Journal, avant.Journal)
			}
			historique := len(e.Maisons[0].Comptes.Bilan.Caisses)
			if avant := forme < 6; avant != (historique == 0) {
				t.Errorf("format %d : %d jours d'historique", forme, historique)
			}
			// Et elle continue.
			if err := v.ChangerVitesse(1); err != nil {
				t.Fatal(err)
			}
			debut := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
			v.Avancer(debut)
			v.Avancer(debut.Add(application.JourDure))
			if e = <-etats; e.Jour != avant.Jour+1 || e.Maisons[0].Comptes.Ventes == 0 || len(e.Maisons[0].Comptes.Bilan.Caisses) != historique+1 {
				t.Errorf("le lendemain : jour %d, %+v", e.Jour, e.Maisons[0].Comptes)
			}
		})
	}
}

func ecrireTemoin(t *testing.T, c domaine.Catalogue, fichier string) {
	t.Helper()
	k, err := catalogue.LireCarte([]byte(mapTemoin), "temoin", c)
	if err != nil {
		t.Fatal(err)
	}
	m := domaine.NouveauMonde(c, k, 7)
	for range 40 {
		m = domaine.Journee(c, m)
	}
	texte, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fichier, append(texte, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
