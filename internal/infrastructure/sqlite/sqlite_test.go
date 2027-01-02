package sqlite

import (
	"encoding/json"
	"errors"
	"io/fs"
	"os"
	"path/filepath"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/application"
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
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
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
	m.Maisons[0].Tresorerie = domaine.Euros(100_000)               // de quoi payer l'étranger et fabriquer pour les commandes
	m = fournir(t, c, m)
	c.Commandes.Intervalle = 2
	for range 40 {
		m = accepter(t, c, domaine.Journee(c, m))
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
	// Rien de ce qui est en route n'est perdu ni doublé : les deux parties continuent pareil.
	if len(lu.Achats) != 2 || lu.Achats[1].Attendu() == 0 {
		t.Fatalf("rien en route : %+v", lu.Achats)
	}
	// Une commande en cours garde son avancement, et finit le même jour.
	if !slices.ContainsFunc(lu.Commandes, enCours) {
		t.Fatalf("aucune commande entamée : %+v", lu.Commandes)
	}
	for range 25 {
		m, lu = domaine.Journee(c, m), domaine.Journee(c, lu)
	}
	if !reflect.DeepEqual(lu, m) {
		t.Errorf("après 25 jours : %+v, attendu %+v", lu.Achats, m.Achats)
	}
}

// Une partie rechargée pendant que tout roule continue comme si elle ne s'était jamais arrêtée, à l'unité près.
func TestCeQuiEstSurLaRouteRevientAvecLaPartie(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	c.Transport.Vitesse = 20 // plusieurs jours entre les villes du départ
	lues := catalogue.Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}.Lister()
	m := domaine.NouveauMonde(c, lues[slices.IndexFunc(lues, func(l application.CarteLue) bool { return l.Carte.Id == "france" })].Carte, 3)
	for _, b := range m.Destinations(c, "tours-fromage-2") {
		// Sa ville ne lui en livre plus : il faut de la place pour ce qui arrive.
		m, err = domaine.Relier(m, m.Carte.Noeud(b.Id).Ville+"-fromage-2", b.Id, false)
		if err == nil {
			m, err = domaine.Expedier(c, m, "tours-fromage-2", b.Id, 20)
		}
		if err != nil {
			t.Fatal(err)
		}
	}
	for range 30 {
		m = domaine.Journee(c, m)
	}
	if len(m.Trajets) != 4 || len(m.Trajets[0].EnRoute) < 2 {
		t.Fatalf("rien en route : %+v", m.Trajets)
	}
	fichier := filepath.Join(t.TempDir(), "partie.db")
	d := ouvrir(t, fichier)
	if err := errors.Join(d.Sauver(t.Context(), m), d.Fermer()); err != nil {
		t.Fatal(err)
	}
	d = ouvrir(t, fichier)
	defer d.Fermer()
	lu, _, err := d.Charger(t.Context())
	if err != nil || !reflect.DeepEqual(lu.Trajets, m.Trajets) {
		t.Fatalf("%v : %+v\nattendu %+v", err, lu.Trajets, m.Trajets)
	}
	for range 15 {
		m, lu = domaine.Journee(c, m), domaine.Journee(c, lu)
	}
	if !reflect.DeepEqual(lu, m) {
		t.Errorf("après 15 jours : %+v\nattendu %+v", lu.Trajets, m.Trajets)
	}
}

// accepter prend toutes les offres d'un produit que le joueur fait déjà.
func accepter(t *testing.T, c domaine.Catalogue, m domaine.Monde) domaine.Monde {
	t.Helper()
	for _, x := range m.Commandes {
		if x.Libre() && len(m.Livreurs(x, m.Maisons[0].Id)) > 0 {
			var err error
			if m, err = domaine.Accepter(c, m, x.Parue); err != nil {
				t.Fatal(err)
			}
		}
	}
	return m
}

func enCours(x domaine.Commande) bool { return !x.Libre() && x.Livre > 0 && x.Reste() > 0 }

// fournir signe un contrat et commande une importation pour le premier atelier du joueur qui le peut, dont les fournisseurs s'arrêtent.
func fournir(t *testing.T, c domaine.Catalogue, m domaine.Monde) domaine.Monde {
	t.Helper()
	for _, a := range m.Maisons {
		for _, b := range a.Batiments {
			if !a.Joueur || len(b.Entrees) == 0 || !b.Achetable(c, b.Entrees[0].Produit) {
				continue
			}
			produit := b.Entrees[0].Produit
			for _, l := range m.LiensOuverts() {
				if l.A == b.Id {
					var err error
					if m, err = domaine.Relier(m, l.De, l.A, false); err != nil {
						t.Fatal(err)
					}
				}
			}
			for _, voie := range domaine.Voies {
				var err error
				if m, err = domaine.Fournir(c, m, b.Id, produit, voie, 20); err != nil {
					t.Fatal(err)
				}
			}
			return m
		}
	}
	t.Fatal("aucun atelier n'achète de matière")
	return m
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
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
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

// Critère : une partie où un site avait fermé le rouvre avec ce que la richesse lui rend, et un terrain vidé revient en vente.
func TestUnSiteFermeRouvre(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	texte, err := os.ReadFile("testdata/monde-format-25.json")
	if err != nil {
		t.Fatal(err)
	}
	var m domaine.Monde
	if err := json.Unmarshal(texte, &m); err != nil {
		t.Fatal(err)
	}
	carriere := func(m domaine.Monde) *domaine.Batiment {
		i := slices.IndexFunc(m.Maisons[0].Batiments, func(b domaine.Batiment) bool { return b.Id == "ma-carriere" })
		return &m.Maisons[0].Batiments[i]
	}
	carriere(m).Etat, carriere(m).Fait, carriere(m).Sortie.Quantite = "vide", 0, 0
	for i := range m.Gisements {
		g := &m.Gisements[i]
		g.Extrait, g.Annonce = m.Carte.Noeud(g.Noeud).Gisement, true
	}
	if texte, err = json.Marshal(m); err != nil {
		t.Fatal(err)
	}
	d := ouvrir(t, filepath.Join(t.TempDir(), "partie.db"))
	defer d.Fermer()
	if _, err := d.base.Exec("INSERT INTO partie (id, format, monde) VALUES (1, 25, ?)", string(texte)); err != nil {
		t.Fatal(err)
	}
	lu, _, err := d.Charger(t.Context())
	if err != nil {
		t.Fatal(err)
	}
	for _, id := range []string{"ma-carriere", "puits"} {
		n := lu.Carte.Noeud(id)
		if reste, fini := lu.Reste(c, n); !fini || n.Gisement == 0 || reste != 3*n.Gisement {
			t.Errorf("%s : il reste %d, la map dit %d", id, reste, n.Gisement)
		}
	}
	if !slices.ContainsFunc(lu.Terrains(c), func(n domaine.Noeud) bool { return n.Id == "puits" }) {
		t.Errorf("le puits vidé n'est pas à vendre : %+v", lu.Terrains(c))
	}
	lu.Aleas = nil
	if b := carriere(lu); b.Etat != domaine.Marche || b.Frais(c) == 0 {
		t.Errorf("%+v", b)
	}
	if lu = domaine.Journee(c, lu); carriere(lu).Fait == 0 || carriere(lu).Fait != carriere(lu).Capacite(c) {
		t.Errorf("il ne travaille pas : %+v", carriere(lu))
	}
}
