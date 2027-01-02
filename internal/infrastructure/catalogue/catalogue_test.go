package catalogue

import (
	"context"
	"errors"
	"fmt"
	"io/fs"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
)

func TestLeFichierDuJeu(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	if cout := c.Cout("pain"); cout != domaine.Euros(1) {
		t.Errorf("le pain coûte %v", cout)
	}
}

func TestFichiersRefuses(t *testing.T) {
	for _, source := range []string{"", "produits: []", "produits:\n  - { id: ble, nom: Blé, travial: 2 }"} {
		if _, err := Lire([]byte(source), config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); err == nil {
			t.Errorf("accepté : %q", source)
		}
	}
}

// Un produit vendu sans famille est refusé, avec son nom et ce que l'on peut écrire.
func TestUnProduitVenduAUneFamille(t *testing.T) {
	bon := string(config.Produits)
	for cas, source := range map[string]string{
		"sans famille":     strings.Replace(bon, "    famille: loisirs\n", "", 1),
		"famille inconnue": strings.Replace(bon, "famille: loisirs", "famille: jeux", 1),
	} {
		_, err := Lire([]byte(source), config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
		if source == bon || err == nil || !strings.Contains(err.Error(), "livre : ce qui se vend a une famille : alimentation, maison, habillement, loisirs ou equipement") {
			t.Errorf("%s : %v", cas, err)
		}
	}
	if _, err := Lire([]byte(strings.Replace(bon, "travail: 0.25", "travail: 0.25, famille: maison", 1)), config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); err == nil || !strings.Contains(err.Error(), "betterave : famille ne sert que") {
		t.Errorf("une matière avec une famille : %v", err)
	}
}

func TestBatimentsRefuses(t *testing.T) {
	const bon = "batiments:\n  - { genre: ferme, capacite: 1000, frais: 20, frais_par_niveau: 60, travaux: 2400, niveau_max: 5, terrain: 2000 }\n  - { genre: extraction, capacite: 1000, frais: 60, frais_par_niveau: 60, travaux: 4200, niveau_max: 5, terrain: 2000 }\n  - { genre: atelier, capacite: 500, frais: 40, frais_par_niveau: 60, travaux: 3600, niveau_max: 5, terrain: 2000 }\n"
	const boutique = "  - { genre: boutique, capacite: 600, frais: 30, frais_par_niveau: 60, travaux: 3000, niveau_max: 5, terrain: 2000 }\n"
	if _, err := Lire(config.Produits, []byte(bon+boutique), config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); err != nil {
		t.Fatal(err)
	}
	for attendu, source := range map[string]string{
		"il manque le genre \"boutique\"": bon,
		"ne peut pas être négatif":        bon + strings.Replace(boutique, "30,", "-30,", 1),
		"boutique : il faut une capacit":  bon + strings.Replace(boutique, "600", "0", 1),
		"boutique : frais_par_niveau va":  bon + strings.Replace(boutique, "frais_par_niveau: 60, ", "", 1),
		"boutique : il faut un prix de t": bon + strings.Replace(boutique, ", terrain: 2000", "", 1),
		"déclaré deux fois":               bon + boutique + boutique,
		"\"moulin\" n'existe pas":         bon + boutique + strings.Replace(boutique, "boutique", "moulin", 1),
		"batiments.yaml : yaml":           bon + "  - { gnere: boutique }",
	} {
		if _, err := Lire(config.Produits, []byte(source), config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

func TestEvenementsRefuses(t *testing.T) {
	bon := string(config.Evenements)
	for attendu, source := range map[string]string{
		"foire : la famille \"jeux\" n'existe pas": strings.Replace(bon, "[alimentation,", "[jeux,", 1),
		"canicule : le genre \"moulin\" est":       strings.Replace(bon, "genre: ferme", "genre: moulin", 1),
		"la sorte \"fete\" n'existe pas":           strings.Replace(bon, "sorte: foire", "sorte: fete", 1),
		"evenements.yaml : yaml":                   strings.Replace(bon, "duree:", "durre:", 1),
		"panne : il faut familles et demande, ou":  strings.Replace(bon, "production: 0", "demande: 50", 1),
	} {
		if _, err := Lire(config.Produits, config.Batiments, []byte(source), config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

func TestDesFournisseursImpossiblesSontRefuses(t *testing.T) {
	bon := string(config.Fournisseurs)
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil || c.Fournisseurs != (domaine.Fournisseurs{PrixContrat: 150, Part: 50, Duree: 60, Avis: 7, PrixImport: 200, Ecart: 15, Delai: 10}) || c.Gros != (domaine.ReglesDuGros{Avis: 7, Prix: 160, Plafond: 150, Distance: 300, Seuil: 10}) {
		t.Fatalf("%+v, %+v, %v", c.Fournisseurs, c.Gros, err)
	}
	for _, x := range [][3]string{
		{"prix: 150", "prix: 0", "un prix pour chaque voie"},
		{"part: 50", "part: 0", "une part"},
		{"avis: 7", "avis: 60", "un avis plus court"},
		{"ecart: 15", "ecart: 100", "un écart de 0 à 99"},
		{"delai: 10", "delai: 0", "un délai"},
		{"delai: 10", "delais: 10", "fournisseurs.yaml"},
		{"prix: 160", "prix: 100", "au-dessus de son coût de revient"},
		{"plafond: 150", "plafond: 90", "le plafond"},
		{"distance: 300", "distance: -1", "une distance"},
		{"seuil: 10", "seuil: 101", "le seuil"},
		{"gros: ", "grossiste: ", "fournisseurs.yaml"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, []byte(source), config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%s : %v", x[1], err)
		}
	}
}

func TestDesCommandesImpossiblesSontRefusees(t *testing.T) {
	bon := string(config.Commandes)
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil || c.Commandes != (domaine.ReglesDesCommandes{Intervalle: 6, Offres: 3, Attente: 7, Duree: 12, Ouverture: 10, Avance: 2, Nouveaute: 33, Prime: 20, Penalite: 20,
		TailleMin: 30, TailleMax: 60, JourRival: 4, ChanceRival: 10}) {
		t.Fatalf("%+v, %v", c.Commandes, err)
	}
	for _, x := range [][3]string{
		{"intervalle: 6", "intervalle: 0", "il faut un intervalle"},
		{"max: 60", "max: 95", "n'aurait pas le temps"},
		{"ouverture: 10", "ouverture: 5", "au moins 10 jours"},
		{"avance: 2", "avance: 12", "l'avance est positive"},
		{"prime: 20", "primes: 20", "commandes.yaml"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, []byte(source), config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%s : %v", x[1], err)
		}
	}
}

func TestUneBanqueImpossibleEstRefusee(t *testing.T) {
	bon := string(config.Banque)
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil || !slices.Equal(c.Banque.Durees, []int{1, 2, 4}) || c.Banque.Minimum != domaine.Euros(1_000) || c.Banque.Revente != 100 || c.Banque.Resultat != 100 ||
		c.Banque.TauxMin != 600 || c.Banque.TauxMax != 1800 || c.Banque.TauxDecouvert != 3600 {
		t.Fatalf("%+v, %v", c.Banque, err)
	}
	for _, x := range [][3]string{
		{"[1, 2, 4]", "[]", "des durées"},
		{"[1, 2, 4]", "[0, 2]", "des durées"},
		{"minimum: 1000", "minimum: 0", "le plus petit emprunt"},
		{"revente: 100", "revente: -1", "le plafond"},
		{"min: 6", "min: 0", "les taux"},
		{"max: 18", "max: 5", "les taux"},
		{"decouvert: 36", "decouvert: -1", "découvert"},
		{"durees:", "duree:", "banque.yaml"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, []byte(source), config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%s : %v", x[1], err)
		}
	}
}

func TestUneBourseImpossibleEstRefusee(t *testing.T) {
	bon := string(config.Bourse)
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil || c.Bourse != (domaine.Bourse{Actions: 100_000, Fondateur: 40, Publication: 90, Demarrage: 90, Annees: 3, Approche: 5, ParJour: 5, Dividende: 50, Emission: 20, Absorption: 75, Prime: 30,
		Alertes: [2]int{20, 35}, Hasard: 100, Frais: 100, Poussee: 150}) {
		t.Fatalf("%+v, %v", c.Bourse, err)
	}
	for _, x := range [][3]string{
		{"actions: 100000", "actions: 0", "nombre d'actions"},
		{"publication: 90", "publication: 0", "au moins un jour"},
		{"demarrage: 90", "demarrage: -1", "un démarrage positifs ou nuls"},
		{"fondateur: 40", "fondateur: 101", "fondateur, approche et dividende"},
		{"emission: 20", "emission: 0", "par_jour et emission"},
		{"absorption: 75", "absorption: 50", "absorption va de 51 à 100"},
		{"prime: 30", "prime: -1", "prime n'est pas négative"},
		{"[20, 35]", "[35, 20]", "deux alertes"},
		{"[20, 35]", "[20]", "bourse.yaml"},
		{"frais: 1 ", "frais: -1 ", "hasard et frais"},
		{"poussee: 1.5", "poussee: 0", "la poussée"},
		{"annees:", "annee:", "bourse.yaml"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, []byte(source), config.Publicite, config.Caracteres, config.Placement, config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%s : %v", x[1], err)
		}
	}
}

func TestUnePubliciteImpossibleEstRefusee(t *testing.T) {
	bon := string(config.Publicite)
	if c := catalogueDuJeu(t); c.Publicite != (domaine.Publicite{Gain: 400, Oubli: 150, DemiEffet: 100, Maximum: 1_000, Effet: 3}) {
		t.Fatalf("%+v", c.Publicite)
	}
	for _, x := range [][3]string{
		{"gain: 4 ", "gain: 0 ", "gain et oubli"},
		{"oubli: 1.5", "oubli: 150", "gain et oubli"},
		{"demi_effet: 1 ", "demi_effet: 0 ", "un demi_effet"},
		{"maximum: 10 ", "maximum: 0.5 ", "un maximum"},
		{"effet: 3", "effet: 0", "un effet"},
		{"oubli:", "oublis:", "publicite.yaml"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, []byte(source), config.Caracteres, config.Placement, config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%s : %v", x[1], err)
		}
	}
}

// ouvrirCarafe achète à Tours deux gisements, ouvre la verrerie et l'atelier des carafes, et les met en rayon.
func ouvrirCarafe(t *testing.T, c domaine.Catalogue, m domaine.Monde) domaine.Monde {
	t.Helper()
	for _, ordre := range []func() (domaine.Monde, error){
		func() (domaine.Monde, error) { return domaine.Acheter(c, m, "tours-gisement-1") },
		func() (domaine.Monde, error) { return domaine.Acheter(c, m, "tours-gisement-3") },
		func() (domaine.Monde, error) { return domaine.AjouterRayon(c, m, "tours-boutique-1", "carafe") },
	} {
		n, err := ordre()
		if err != nil {
			t.Fatal(err)
		}
		m = n
	}
	m, _ = poserQuelquePart(t, c, m, "tours", domaine.Atelier, "verre")
	m, _ = poserQuelquePart(t, c, m, "tours", domaine.Atelier, "carafe")
	return m
}

// Dès le premier jour, chaque map permet un petit emprunt.
func TestUnTransportImpossibleEstRefuse(t *testing.T) {
	bon := string(config.Transport)
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil || c.Transport != (domaine.Transport{Prix: 10, Vitesse: 200}) {
		t.Fatalf("%+v, %v", c.Transport, err)
	}
	for _, x := range [][3]string{
		{"prix: 0.10", "prix: 0", "un prix"},
		{"prix: 0.10", "prix: -1", "un prix"},
		{"vitesse: 200", "vitesse: 0", "une vitesse"},
		{"vitesse:", "vitesses:", "transport.yaml"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, []byte(source), config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%s : %v", x[1], err)
		}
	}
}

func TestLEchelleEtLesRecoltesSeLisentDansLaMap(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	source, err := fs.ReadFile(cartes.Fichiers, "france.yaml")
	if err != nil {
		t.Fatal(err)
	}
	k, err := LireCarte(source, "france", c)
	if err != nil {
		t.Fatal(err)
	}
	bordeaux := k.Noeud("bordeaux")
	if k.KmParUnite != 8 || k.Distance("tours", "bordeaux") != 298 || !slices.Equal(bordeaux.Recoltes, []domaine.Recolte{{Produit: "raisin", Bonus: 40}}) {
		t.Errorf("échelle %v, %d km, %+v", k.KmParUnite, k.Distance("tours", "bordeaux"), bordeaux.Recoltes)
	}
	for _, x := range [][3]string{
		{"echelle: 8", "echelle: 0", "échelle"},
		{"echelle: 8", "echelle: -2", "échelle"},
		{"raisin: 40", "pain: 40", "ne se récolte pas"},
		{"raisin: 40", "raisin: 400", "de 1 à 100"},
	} {
		if _, err := LireCarte([]byte(strings.Replace(string(source), x[0], x[1], 1)), "france", c); err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%s : %v", x[1], err)
		}
	}
}

func TestUnPetitEmpruntEstPossibleDesLePremierJour(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}).Lister() {
		if _, err := domaine.Emprunter(c, domaine.NouveauMonde(c, l.Carte, 1), c.Banque.Minimum, 1); err != nil {
			t.Errorf("%s : %v", l.Carte.Id, err)
		}
	}
}

// La carafe et ses gisements, ouverts à Tours le premier jour : la faillite sans la banque, une belle affaire avec elle.
func TestUnEmpruntPermetDOuvrirLaCarafeLePremierJour(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	k := carteDeFrance(t, c)
	for _, emprunt := range []domaine.Centimes{0, domaine.Euros(5_000)} {
		m := domaine.NouveauMonde(c, k, 1)
		if emprunt > 0 {
			if m, err = domaine.Emprunter(c, m, emprunt, 1); err != nil {
				t.Fatal(err)
			}
		}
		m = ouvrirCarafe(t, c, m)
		for range 365 {
			m = domaine.Journee(c, m)
		}
		if a := m.Maisons[0]; m.Finie() != (emprunt == 0) || (emprunt > 0 && (a.Dette() != 0 || a.Tresorerie < domaine.Euros(300_000))) {
			t.Errorf("avec %v empruntés : finie %v au jour %d, caisse %v, dette %v", emprunt, m.Finie(), m.Jour, a.Tresorerie, a.Dette())
		}
	}
}

// Chaque offre d'une année sur la France, acceptée le dernier jour, se livre à temps avec des ateliers de niveau 1. Quand le joueur ne fait pas encore
// le produit, il ouvre ce jour-là les ateliers qui manquent, et fait venir les matières de l'étranger. La caisse ne compte pas ici.
func TestChaqueOffreSeLivreATempsSurLaFrance(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	sansRival := c
	sansRival.Commandes.ChanceRival = 0
	m := domaine.NouveauMonde(c, carteDeFrance(t, c), 2)
	m.Maisons[0].Tresorerie = domaine.Euros(50_000_000)
	connues, neuves := 0, map[string]bool{}
	for range 365 {
		m = domaine.Journee(sansRival, m)
		for _, x := range m.Commandes {
			if m.Jour != x.Expire-1 {
				continue
			}
			essai, err := domaine.Accepter(c, m, x.Parue)
			if err != nil {
				t.Fatal(err)
			}
			if len(essai.Livreurs(x, "joueur")) == 0 {
				neuves[x.Produit] = true
				essai = ouvrirChaine(t, c, essai, x)
			} else {
				connues++
			}
			for _, b := range essai.Livreurs(x, "joueur") {
				b.Niveau = 1
			}
			livree := false
			for essai.Jour < x.Echeance {
				essai = domaine.Journee(c, essai)
				livree = livree || slices.ContainsFunc(essai.Commandes, func(y domaine.Commande) bool { return y.Parue == x.Parue && y.Reste() == 0 })
			}
			if !livree {
				t.Errorf("offre manquée : %+v", x)
			}
		}
	}
	if connues < 20 || len(neuves) < 5 {
		t.Errorf("%d offres connues, et pour de nouveaux produits %v : l'essai ne prouve rien", connues, neuves)
	}
}

// ouvrirChaine construit dans la ville d'une commande chaque atelier qui manque, et importe toutes ses matières premières.
func ouvrirChaine(t *testing.T, c domaine.Catalogue, m domaine.Monde, x domaine.Commande) domaine.Monde {
	t.Helper()
	var ouvrir func(produit string)
	ouvrir = func(produit string) {
		besoin := domaine.Commande{Ville: x.Ville, Produit: produit}
		p, _ := c.Produit(produit)
		if len(m.Livreurs(besoin, "joueur")) > 0 {
			return
		}
		var id string
		m, id = poserQuelquePart(t, c, m, x.Ville, domaine.Atelier, produit)
		var err error
		for _, i := range p.Recette {
			if matiere, _ := c.Produit(i.Produit); len(matiere.Recette) > 0 {
				ouvrir(i.Produit)
			} else if m, err = domaine.Fournir(c, m, id, i.Produit, domaine.Importation, 100_000); err != nil {
				t.Fatal(err)
			}
		}
	}
	ouvrir(x.Produit)
	return m
}

func carteDeFrance(t *testing.T, c domaine.Catalogue) domaine.Carte {
	t.Helper()
	lues := Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}.Lister()
	return lues[slices.IndexFunc(lues, func(l application.CarteLue) bool { return l.Carte.Id == "france" })].Carte
}

// Un an sans rien faire, événements et commandes compris : personne ne fait faillite.
func TestPersonneNeFaitFailliteEnUnAnSurLaFrance(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}).Lister() {
		if l.Carte.Id != "france" {
			continue
		}
		for graine := range uint64(3) {
			t.Run(strconv.FormatUint(graine, 10), func(t *testing.T) {
				t.Parallel()
				m, arrives := domaine.NouveauMonde(c, l.Carte, graine), map[domaine.Sorte]int{}
				for range 365 {
					m = domaine.Journee(c, m)
					for _, a := range m.Aleas {
						if a.Debut == m.Jour {
							arrives[a.Sorte]++
						}
					}
				}
				for _, a := range m.Maisons {
					if a.Faillite {
						t.Errorf("%s a fait faillite", a.Nom)
					}
				}
				if len(arrives) < 3 {
					t.Errorf("en un an, seulement %v", arrives)
				}
				t.Log(arrives)
			})
		}
	}
}

// Dès la première semaine, chacun des vingt-deux produits est vendu par au moins un rival, et une chaîne complète le fabrique. Une voiture ne se vend pas
// tous les jours.
func TestChaqueProduitADeLaConcurrenceSurLaFrance(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}).Lister() {
		if l.Carte.Id != "france" {
			continue
		}
		vendus := map[string]int{}
		m := domaine.NouveauMonde(c, l.Carte, 1)
		for range 7 {
			m = domaine.Journee(c, m)
			for _, a := range m.Maisons {
				for _, b := range a.Batiments {
					for _, r := range b.Rayons {
						if !a.Joueur && r.Fait > 0 {
							vendus[r.Produit]++
						}
					}
				}
			}
		}
		if len(vendus) != 22 {
			t.Errorf("%d produits vendus", len(vendus))
		}
		for _, p := range c.Produits {
			if p.Besoin > 0 && vendus[p.Id] == 0 {
				t.Errorf("aucun rival ne vend de %s : %v", p.Id, vendus)
			}
		}
		return
	}
	t.Fatal("la France manque")
}

// Acheter toute la chaîne du vin le premier jour ruine le joueur en une semaine : il doit en être prévenu avant de finir. Chaque ville
// a aussi des places libres, sous sa limite et sur son sol.
func TestLaChaineDuVinPrevientSurLaFrance(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	lues := Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}.Lister()
	k := lues[slices.IndexFunc(lues, func(l application.CarteLue) bool { return l.Carte.Id == "france" })].Carte
	m := domaine.NouveauMonde(c, k, 1)
	for _, v := range m.Villes {
		essai := m.Copie()
		essai.Maisons[0].Tresorerie = domaine.Euros(1_000_000)
		for range 3 {
			essai, _ = poserQuelquePart(t, c, essai, v.Id, domaine.Atelier, "vin")
		}
	}
	achats, prevenu := 0, false
	for _, genre := range []domaine.Genre{domaine.Ferme, domaine.Atelier, domaine.Boutique} {
		produit := "vin"
		if genre == domaine.Ferme {
			produit = "raisin"
		}
		a := m.Maisons[0]
		m, _ = poserQuelquePart(t, c, m, "tours", genre, produit)
		neuf := m.Maisons[0].Batiments[len(m.Maisons[0].Batiments)-1]
		prevenu = a.Risque(m.Poses[len(m.Poses)-1].Prix + neuf.Remplissage(c) + m.ResteARemplir(c, a))
		achats++
	}
	for range 10 {
		m = domaine.Journee(c, m)
	}
	if achats != 3 || !prevenu || !m.Finie() {
		t.Errorf("%d achats, prévenu : %v, ruiné : %v", achats, prevenu, m.Finie())
	}
}

func TestLesMapsDuJeuSontJouables(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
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

func TestUnGisementSeLitDansLaMap(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	const source = `
nom: Essai
maisons: [{ id: moi, nom: Moi, joueur: true, tresorerie: 100 }]
noeuds:
  - { id: port, genre: ville, nom: Port, habitants: 1000 }
  - { id: trou, genre: extraction, produit: sable, maison: moi, gisement: 5000 }
  - { id: puits, genre: extraction, produit: gaz, a_vendre: 3200 }`
	k, err := LireCarte([]byte(source), "essai", c)
	if err != nil {
		t.Fatal(err)
	}
	if n := k.Noeud("trou"); n.Gisement != 5000 || n.Titre(c) != "Carrière" || k.Noeud("puits").Gisement != 0 || k.Noeud("puits").Titre(c) != "Puits" {
		t.Errorf("%+v", k.Noeuds)
	}
	for attendu, autre := range map[string]string{
		"au moins 1 ; sans quantité, il est sans fin":   strings.Replace(source, "5000", "0", 1),
		"ne peut pas produire \"sable\", qui s'extrait": strings.Replace(source, "extraction, produit: sable", "ferme, produit: sable", 1),
		"ne peut pas produire \"ble\", qui ne vient":    strings.Replace(source, "produit: sable", "produit: ble", 1),
	} {
		if _, err := LireCarte([]byte(autre), "essai", c); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

// Une map ferme la bourse si son auteur le demande. Sans rien dire, elle l'a.
func TestUneMapPeutFermerLaBourse(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	const source = `
nom: Essai
%s
maisons: [{ id: moi, nom: Moi, joueur: true, tresorerie: 100 }, { id: rival, nom: Rival, tresorerie: 100 }]
noeuds: [{ id: port, genre: ville, nom: Port, habitants: 1000 }]`
	for ligne, fermee := range map[string]bool{"": false, "bourse: true": false, "bourse: false": true} {
		k, err := LireCarte([]byte(fmt.Sprintf(source, ligne)), "essai", c)
		if err != nil || k.SansBourse != fermee {
			t.Errorf("« %s » : %v, %v", ligne, k.SansBourse, err)
		}
		if _, err := domaine.EntrerEnBourse(c, domaine.NouveauMonde(c, k, 1)); errors.Is(err, domaine.ErrSansBourse) != fermee {
			t.Errorf("« %s » : entrer en bourse donne %v", ligne, err)
		}
	}
	if _, err := LireCarte([]byte(fmt.Sprintf(source, "bourse: peut-être")), "essai", c); err == nil {
		t.Error("une réponse qui n'est ni oui ni non est acceptée")
	}
}

func TestUnObjectifSeLitDansLaMap(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	const source = `
nom: Essai
%s
maisons: [{ id: moi, nom: Moi, joueur: true, tresorerie: 100 }, { id: rival, nom: Rival, tresorerie: 100 }]
noeuds: [{ id: port, genre: ville, nom: Port, habitants: 1000 }]`
	for ligne, attendu := range map[string]*domaine.Objectif{
		"": nil,
		"objectif: { but: caisse, montant: 1000000, echeance: 365 }":                           {But: domaine.ButCaisse, Montant: domaine.Euros(1_000_000), Echeance: 365},
		"objectif: { but: part_de_marche, produit: pain, part: 30, villes: 1, echeance: 730 }": {But: domaine.ButPart, Produit: "pain", Part: 30, Villes: 1, Echeance: 730},
		"objectif: { but: commandes, nombre: 20, echeance: 365 }":                              {But: domaine.ButCommandes, Nombre: 20, Echeance: 365},
		"objectif: { but: dernier_debout, echeance: 900 }":                                     {But: domaine.ButDernier, Echeance: 900},
	} {
		k, err := LireCarte([]byte(fmt.Sprintf(source, ligne)), "essai", c)
		if err != nil || (k.Objectif == nil) != (attendu == nil) || (attendu != nil && *k.Objectif != *attendu) {
			t.Errorf("%s : %+v, %v", ligne, k.Objectif, err)
		}
	}
	for ligne, attendu := range map[string]string{
		"objectif: { but: part_de_marche, produit: lune, part: 30, villes: 1, echeance: 730 }": `le produit "lune" n'existe pas`,
		"objectif: { but: part_de_marche, produit: pain, part: 30, villes: 5, echeance: 730 }": "5 villes demandées, la map n'en a que 1",
		"objectif: { but: caisse, montnat: 5, echeance: 365 }":                                 "montnat",
	} {
		if _, err := LireCarte([]byte(fmt.Sprintf(source, ligne)), "essai", c); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

// Sur la France, attendre sans rien faire ne gagne pas, même avec tout ce que prête la banque.
func TestAttendreNeGagnePasLaFrance(t *testing.T) {
	t.Parallel()
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	m := domaine.NouveauMonde(c, carteDeFrance(t, c), 1)
	if o := m.Carte.Objectif; o == nil || *o != (domaine.Objectif{But: domaine.ButCaisse, Montant: domaine.Euros(1_000_000), Echeance: 365}) {
		t.Fatalf("l'objectif de la France : %+v", o)
	}
	for m.Issue.Jour == 0 {
		if m.Jour == 360 {
			if m, err = domaine.Emprunter(c, m, m.Credit(c, m.Maisons[0]).Libre, 4); err != nil {
				t.Fatal(err)
			}
		}
		m = domaine.Journee(c, m)
	}
	if m.Issue.Jour != 365 || m.Issue.Gagnee || domaine.Centimes(m.Issue.Fait) > domaine.Euros(500_000) {
		t.Errorf("%+v", m.Issue)
	}
}

// La carafe coûte 6,10 € et en rapporte 6,40. Pour chaque produit du jeu, les lignes de la fiche font la somme exacte.
func TestLesFichesDesProduitsTombentJuste(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	v, err := application.Reveiller(t.Context(), sansPartie{}, c, Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	fiches := v.VoirProduits()
	if len(fiches) != len(c.Produits) {
		t.Fatalf("%d fiches pour %d produits", len(fiches), len(c.Produits))
	}
	for _, f := range fiches {
		total := f.Travail
		for _, i := range f.Recette {
			total += i.Cout
		}
		if total != f.Cout || (f.Vente != nil && f.Vente.Prix-f.Cout != f.Vente.Marge) || f.Batiment == "" {
			t.Errorf("%s : %+v, %+v", f.Id, f, f.Vente)
		}
		if f.Id == "carafe" && (f.Cout != 610 || f.Vente.Marge != 640) {
			t.Errorf("la carafe : %v de coût, %v de marge", f.Cout, f.Vente.Marge)
		}
	}
}

// sansPartie est un dépôt toujours vide.
type sansPartie struct{}

func (sansPartie) Charger(context.Context) (m domaine.Monde, trouve bool, err error) { return }
func (sansPartie) Sauver(context.Context, domaine.Monde) error                       { return nil }

// Les matières du sol coûtent plus cher à exploiter que les cultures.
func TestUneExtractionCoutePlusQuUneFerme(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if f, e := c.Fiche(domaine.Ferme), c.Fiche(domaine.Extraction); e.Frais <= f.Frais || e.Terrain <= f.Terrain || e.Travaux <= f.Travaux {
		t.Errorf("ferme %+v, extraction %+v", f, e)
	}
}

// Sur la France, qui fabrique du verre ou de la vaisselle a de quoi le faire chez lui : un gisement relié pour chaque matière du sol.
func TestLesVerreriesOntLeursGisementsSurLaFrance(t *testing.T) {
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	lues := Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}.Lister()
	k := lues[slices.IndexFunc(lues, func(l application.CarteLue) bool { return l.Carte.Id == "france" })].Carte
	arrive := map[string][]string{} // ce que les liens de la map amènent à chaque atelier
	for _, l := range k.Liens {
		if n := k.Noeud(l.De); n.Genre == domaine.Extraction && n.Ville == k.Noeud(l.A).Ville {
			arrive[l.A] = append(arrive[l.A], n.Produit)
		}
	}
	tenus, aVendre := 0, 0
	for _, n := range k.Noeuds {
		p, _ := c.Produit(n.Produit)
		if n.Genre != domaine.Atelier {
			continue
		}
		for _, i := range p.Recette {
			if matiere, _ := c.Produit(i.Produit); matiere.Site != "" && !slices.Contains(arrive[n.Id], i.Produit) {
				t.Errorf("%s n'a pas de gisement de %s", n.Id, i.Produit)
			}
		}
		if n.Produit == "verre" || n.Produit == "vaisselle" {
			if n.AVendre > 0 {
				aVendre++
			} else {
				tenus++
			}
		}
	}
	if tenus < 10 || aVendre < 10 {
		t.Errorf("%d ateliers tenus et %d à vendre : l'essai ne prouve rien", tenus, aVendre)
	}
}

func TestUneMapDuDossierRemplaceCelleDuJeu(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	abimee := fstest.MapFS{"trois-villes.yaml": {Data: []byte("nom: Cassée\nnoeuds:\n  - { id: a, genre: moulin }\n  - { id: b, gnere: ville }")}}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers, abimee}}).Lister() {
		if l.Carte.Id == "trois-villes" && (l.Erreur == nil || !strings.Contains(l.Erreur.Error(), "line 4")) {
			t.Errorf("erreur : %v", l.Erreur)
		}
	}
}

func TestLExempleDuGuideEstJouable(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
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
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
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
		beaucoup.Produits = append(beaucoup.Produits, domaine.Produit{Id: fmt.Sprintf("essai-%d", vendus), Nom: "Essai", Travail: 100, PrixReference: 300, Besoin: 5, Regard: domaine.RegardPrix, Famille: domaine.Alimentation})
	}
	for _, l := range (Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}).Lister() {
		if l.Carte.Id != "france" {
			continue
		}
		for _, cas := range []struct {
			nom    string
			c      domaine.Catalogue
			ouvrir bool // toutes les routes possibles entre les villes du départ
		}{{"jeu", c, false}, {"22 produits", beaucoup, false}, {"routes", c, true}} {
			b.Run(cas.nom, func(b *testing.B) {
				m := domaine.NouveauMonde(cas.c, l.Carte, 1)
				if cas.ouvrir {
					for _, x := range m.Maisons[0].Batiments {
						for _, vers := range m.Destinations(cas.c, x.Id) {
							if m, err = domaine.Expedier(cas.c, m, x.Id, vers.Id, 100); err != nil {
								b.Fatal(err)
							}
						}
					}
					if len(m.Trajets) < 20 {
						b.Fatalf("seulement %d routes", len(m.Trajets))
					}
				}
				for b.Loop() {
					m = domaine.Journee(cas.c, m)
				}
			})
		}
		// Le jour où un des deux grands décide seul : moins de 25 ms (décision 0035). Le jour 420, tous décident à la fois.
		for _, x := range []struct {
			nom  string
			jour int
		}{{"un décide", 364}, {"tous décident", 420}} {
			b.Run(x.nom, func(b *testing.B) {
				m := domaine.NouveauMonde(c, l.Carte, 1)
				for m.Jour < x.jour-1 {
					m = domaine.Journee(c, m)
				}
				for b.Loop() {
					domaine.Journee(c, m)
				}
			})
		}
		return
	}
	b.Fatal("la France manque")
}

func TestUnReliefSansSesImagesEstRefuse(t *testing.T) {
	c, _ := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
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
