// La commande france écrit la map de France depuis des données ouvertes. Elle se lance à la main, avec « make carte-france » :
// le jeu, lui, ne lit que le fichier écrit et n'appelle jamais Internet.
package main

import (
	"bytes"
	"cmp"
	"encoding/json"
	"errors"
	"flag"
	"fmt"
	"log"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/infrastructure/catalogue"
)

const (
	// Communes : INSEE, par l'API Découpage administratif. Licence Ouverte, qui demande de citer la source et la date.
	adresseCommunes = "https://geo.api.gouv.fr/communes?fields=nom,code,population,centre,codeDepartement&format=json"
	// Contour : Natural Earth, domaine public.
	adresseContour = "https://raw.githubusercontent.com/nvkelso/natural-earth-vector/v5.1.2/geojson/ne_50m_admin_0_countries.geojson"

	// kmParUnite est l'échelle de la carte : elle laisse la place d'un nom entre deux villes.
	kmParUnite = 8
	// Le milieu de la carte.
	longitude, latitude = 2.5, 46.5
	// detail est la taille, en unités, des découpes de la côte que l'on efface.
	detail = 0.12

	// Une ville réelle de populationMediane habitants en a populationJeu dans le jeu. Les écarts sont réduits par une racine
	// carrée : dix boutiques ne suffiraient jamais à Paris, et ne vivraient pas dans une petite ville.
	populationMediane, populationJeu = 136_000, 170_000
	// painsParHabitant et fournee viennent de config/produits.yaml et des règles : de quoi régler la taille des concurrents.
	painsParHabitant, fournee = 0.035, 500
)

// quartiers nomme les chaînes d'une ville : une ferme, un atelier et une boutique chacune.
var quartiers = []string{"du Marché", "de la Gare", "des Halles", "du Pont", "du Parc", "du Théâtre", "des Remparts", "du Lavoir", "de la Fontaine", "du Beffroi", "du Canal", "des Tanneurs"}

type ville struct {
	Nom         string `json:"nom"`
	Code        string `json:"code"`
	Departement string `json:"codeDepartement"`
	Population  int    `json:"population"`
	Centre      struct {
		Coordinates [2]float64 `json:"coordinates"`
	} `json:"centre"`
	x, z float64
}

func main() {
	nombre := flag.Int("villes", 40, "nombre de villes")
	ecart := flag.Float64("ecart", 60, "distance minimale entre deux villes, en km")
	boutiques := flag.Int("boutiques", 10, "boutiques par ville, terrains à vendre compris")
	depart := flag.String("depart", "Tours,Angers,Le Mans", "villes où commence le joueur")
	sortie := flag.String("sortie", "cartes/france.yaml", "fichier à écrire")
	flag.Parse()
	if err := ecrire(*nombre, *ecart, *boutiques, strings.Split(*depart, ","), *sortie); err != nil {
		log.Fatal(err)
	}
}

func ecrire(nombre int, ecart float64, boutiques int, depart []string, sortie string) error {
	if boutiques < 6 || boutiques > len(quartiers) {
		return fmt.Errorf("-boutiques va de 6 à %d", len(quartiers))
	}
	var communes []ville
	if err := lire(adresseCommunes, &communes); err != nil {
		return err
	}
	villes := choisir(communes, nombre, ecart)
	if len(villes) < nombre {
		return fmt.Errorf("seulement %d villes à %g km l'une de l'autre", len(villes), ecart)
	}
	for _, nom := range depart {
		if !slices.ContainsFunc(villes, func(v ville) bool { return v.Nom == nom }) {
			return fmt.Errorf("-depart : %s n'est pas dans les villes choisies", nom)
		}
	}
	contours, err := lireContours()
	if err != nil {
		return err
	}
	decor, err := lireRelief(contours, villes)
	if err != nil {
		return err
	}
	nom := strings.TrimSuffix(sortie, ".yaml")
	texte := rediger(villes, contours, boutiques, depart, filepath.Base(nom), decor)
	produits, err := catalogue.Lire(config.Produits)
	if err != nil {
		return err
	}
	if _, err := catalogue.LireCarte(texte, "france", produits); err != nil {
		return fmt.Errorf("la map écrite n'est pas jouable : %w", err)
	}
	return errors.Join(os.WriteFile(nom+altitudes, decor.altitudes, 0o644), os.WriteFile(nom+satellite, decor.image, 0o644),
		os.WriteFile(sortie, texte, 0o644))
}

func lire(adresse string, vers any) error {
	client := http.Client{Timeout: 2 * time.Minute}
	reponse, err := client.Get(adresse)
	if err != nil {
		return err
	}
	defer reponse.Body.Close()
	if reponse.StatusCode != http.StatusOK {
		return fmt.Errorf("%s : %s", adresse, reponse.Status)
	}
	return json.NewDecoder(reponse.Body).Decode(vers)
}

func projeter(lon, lat float64) (x, z float64) {
	const kmParDegre = 111.3
	return (lon - longitude) * math.Cos(latitude*math.Pi/180) * kmParDegre / kmParUnite, (latitude - lat) * kmParDegre / kmParUnite
}

func deprojeter(x, z float64) (lon, lat float64) {
	parLon, parLat := projeter(longitude+1, latitude-1)
	return longitude + x/parLon, latitude - z/parLat
}

// choisir prend les communes de métropole les plus peuplées, en sautant celles qui sont trop près d'une ville déjà prise.
func choisir(communes []ville, nombre int, ecart float64) []ville {
	slices.SortFunc(communes, func(a, b ville) int {
		return cmp.Or(cmp.Compare(b.Population, a.Population), cmp.Compare(a.Code, b.Code))
	})
	var villes []ville
	for _, v := range communes {
		if len(villes) == nombre {
			break
		}
		if v.Population == 0 || v.Departement == "" || strings.HasPrefix(v.Departement, "97") || strings.HasPrefix(v.Departement, "98") {
			continue
		}
		v.x, v.z = projeter(v.Centre.Coordinates[0], v.Centre.Coordinates[1])
		if !slices.ContainsFunc(villes, func(w ville) bool { return math.Hypot(v.x-w.x, v.z-w.z)*kmParUnite < ecart }) {
			villes = append(villes, v)
		}
	}
	return villes
}

type point [2]float64

// lireContours donne le tour de chaque terre de la France métropolitaine.
func lireContours() ([][]point, error) {
	var monde struct {
		Features []struct {
			Properties struct {
				Code string `json:"ADM0_A3"`
			} `json:"properties"`
			Geometry struct {
				Coordinates json.RawMessage `json:"coordinates"`
			} `json:"geometry"`
		} `json:"features"`
	}
	if err := lire(adresseContour, &monde); err != nil {
		return nil, err
	}
	var tours [][]point
	for _, pays := range monde.Features {
		if pays.Properties.Code != "FRA" {
			continue
		}
		var terres [][][]point
		if err := json.Unmarshal(pays.Geometry.Coordinates, &terres); err != nil {
			return nil, err
		}
		for _, terre := range terres {
			if p := terre[0][0]; p[0] < -6 || p[0] > 10 || p[1] < 41 {
				continue // outre-mer
			}
			var tour []point
			for _, p := range terre[0][:len(terre[0])-1] { // le dernier point répète le premier
				x, z := projeter(p[0], p[1])
				tour = append(tour, point{x, z})
			}
			if tour = simplifier(tour); len(tour) >= 3 {
				tours = append(tours, tour)
			}
		}
	}
	if len(tours) == 0 {
		return nil, fmt.Errorf("%s : pas de contour de la France", adresseContour)
	}
	return tours, nil
}

// simplifier enlève les points qui s'écartent de moins de detail du trait entre leurs voisins gardés (Douglas et Peucker).
func simplifier(ligne []point) []point {
	if len(ligne) < 3 {
		return ligne
	}
	a, b := ligne[0], ligne[len(ligne)-1]
	loin, ou := 0.0, 0
	for i, p := range ligne[1 : len(ligne)-1] {
		dx, dz := b[0]-a[0], b[1]-a[1]
		t := max(0, min(1, ((p[0]-a[0])*dx+(p[1]-a[1])*dz)/max(1e-9, dx*dx+dz*dz)))
		if d := math.Hypot(p[0]-a[0]-t*dx, p[1]-a[1]-t*dz); d > loin {
			loin, ou = d, i+1
		}
	}
	if loin < detail {
		return []point{a, b}
	}
	return append(simplifier(ligne[:ou+1]), simplifier(ligne[ou:])[1:]...)
}

// altitudes et satellite finissent le nom des images du relief, à côté de la map.
const altitudes, satellite = "-altitudes.png", "-satellite.jpg"

func rediger(villes []ville, contours [][]point, boutiques int, depart []string, nom string, decor relief) []byte {
	var noeuds, liens bytes.Buffer
	chezSoi, rivales := 0, [2]int{}
	for _, v := range villes {
		id := identifiant(v.Nom)
		habitants := int(math.Round(populationJeu*math.Sqrt(float64(v.Population)/populationMediane)/1000)) * 1000
		fmt.Fprintf(&noeuds, "\n  # %s, %d habitants en réalité\n", v.Nom, v.Population)
		fmt.Fprintf(&noeuds, "  - { id: %s, genre: ville, nom: %q, habitants: %d, position: [%.1f, %.1f] }\n", id, v.Nom, habitants, v.x, v.z)

		// Le joueur a deux chaînes dans ses villes de départ. Ailleurs, quatre sont à vendre ; les concurrents ont le reste.
		joueur, terrains := 0, 4
		if slices.Contains(depart, v.Nom) {
			joueur, terrains = 2, 3
		}
		concurrents := boutiques - joueur - terrains
		// À eux tous, ils sont juste assez grands pour la ville.
		niveaux := int(math.Ceil(float64(habitants)*painsParHabitant/fournee)) - joueur
		for i := range boutiques {
			quoi, niveau := "", 1
			switch {
			case i < joueur:
				quoi = "maison: joueur"
				chezSoi++
			case i < joueur+concurrents:
				rang := i - joueur
				maison := rang % 2
				quoi = "maison: " + [2]string{"brumeval", "vantour"}[maison]
				niveau = max(1, min(5, (niveaux+concurrents-1-rang)/concurrents))
				rivales[maison]++
			}
			for _, b := range []struct {
				genre, nom, produit string
				prix                int
			}{{"ferme", "Ferme", "ble", 9000}, {"atelier", "Atelier", "pain", 14_000}, {"boutique", "Boutique", "pain", 12_000}} {
				ce := quoi
				if ce == "" {
					ce = fmt.Sprintf("a_vendre: %d", b.prix)
				}
				if niveau > 1 {
					ce += fmt.Sprintf(", niveau: %d", niveau)
				}
				fmt.Fprintf(&noeuds, "  - { id: %s-%s-%d, ville: %s, genre: %s, nom: %s %s, produit: %s, %s }\n", id, b.genre, i+1, id, b.genre, b.nom, quartiers[i], b.produit, ce)
			}
			fmt.Fprintf(&liens, "  - { de: %s-ferme-%d, a: %s-atelier-%d }\n", id, i+1, id, i+1)
			fmt.Fprintf(&liens, "  - { de: %s-atelier-%d, a: %s-boutique-%d }\n", id, i+1, id, i+1)
			fmt.Fprintf(&liens, "  - { de: %s-boutique-%d, a: %s, distance: 1 }\n", id, i+1, id)
		}
	}

	var f bytes.Buffer
	fmt.Fprintf(&f, `# Écrit par « make carte-france ». Ne pas modifier à la main : copier ce fichier sous un autre nom.
# Villes, places et populations : INSEE, par l'API Découpage administratif (geo.api.gouv.fr), Licence Ouverte, lues le %s.
# Contour : Natural Earth, domaine public. Altitudes : IGN, Licence Ouverte. Image : Sentinel-2 2016 par EOX, CC-BY 4.0.
# Les habitants du jeu ne sont pas les vrais : les écarts entre villes sont réduits pour que chacune fasse vivre %d boutiques.
nom: France
description: %d villes, %d boutiques dans chacune. Vous commencez à %s ; ailleurs, des terrains sont à vendre.

maisons:
  - { id: joueur, nom: Votre maison, joueur: true, tresorerie: %d }
  - { id: brumeval, nom: Régie Brumeval, tresorerie: %d }
  - { id: vantour, nom: Comptoir Vantour, tresorerie: %d }

noeuds:`, time.Now().Format("2006-01-02"), boutiques, len(villes), boutiques, enumerer(depart), 10_000*chezSoi, 10_000*rivales[0], 10_000*rivales[1])
	f.Write(noeuds.Bytes())
	f.WriteString("\nliens:\n")
	f.Write(liens.Bytes())
	f.WriteString("\nfond:\n")
	for _, tour := range contours {
		var points []string
		for _, p := range tour {
			points = append(points, fmt.Sprintf("[%.1f, %.1f]", p[0], p[1]))
		}
		fmt.Fprintf(&f, "  - [%s]\n", strings.Join(points, ", "))
	}
	fmt.Fprintf(&f, "\nrelief: { altitudes: %s, image: %s, cadre: [%g, %g, %g, %g], hauteur: %.2f }\n", nom+altitudes, nom+satellite,
		decor.ouest, decor.nord, decor.est, decor.sud, decor.hauteur)
	return f.Bytes()
}

func enumerer(noms []string) string {
	if len(noms) < 2 {
		return strings.Join(noms, "")
	}
	return strings.Join(noms[:len(noms)-1], ", ") + " et " + noms[len(noms)-1]
}

var sansAccent = strings.NewReplacer("à", "a", "â", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i", "ô", "o", "ù", "u", "û", "u", "ü", "u", "ÿ", "y", "œ", "oe", "æ", "ae", "'", "-", "’", "-", " ", "-")

func identifiant(nom string) string { return sansAccent.Replace(strings.ToLower(nom)) }
