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
	"maps"
	"math"
	"net/http"
	"os"
	"path/filepath"
	"slices"
	"strings"
	"time"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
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
	populationMediane, populationJeu = 136_000, 60_000
	// Ce qu'une maison a en caisse au départ, en euros : de quoi remplir ses réserves avant les premières ventes. Le joueur est plus
	// serré, et un concurrent compte par niveau de ses chaînes.
	parChaine, parNiveau = 2000, 4000
	// Le but de la partie, en euros, et le jour où il est trop tard. Qui ne fait rien en a 395 000 ce jour-là, et le meilleur joueur robot 885 000.
	butEnCaisse, echeance = 1_000_000, 365
)

// quartiers nomme les chaînes d'une ville.
var quartiers = []string{"du Marché", "de la Gare", "des Halles", "du Pont", "du Parc", "du Théâtre", "des Remparts", "du Lavoir", "de la Fontaine", "du Beffroi", "du Canal", "des Tanneurs"}

// lieuxDits nomme les terrains libres d'une ville. Une longue chaîne laisse plus de places : les plus éloignées restent vides.
var lieuxDits = []string{"du Moulin", "de l'Écluse", "du Verger", "de la Colline", "du Vallon"}

// gisements donne ce que contient chaque terrain à extraire, en unités : de huit mois à un an et demi de travail au niveau 1. Les villes
// se les partagent à tour de rôle. Ceux des concurrents sont sans fin : ils ne savent pas encore en racheter un autre.
var gisements = []int{60_000, 100_000, 80_000, 140_000, 120_000}

// carreaux nomme les gisements à vendre hors des chaînes.
var carreaux = []string{"des Genêts", "du Coteau", "de la Lande", "du Ravin", "de la Crête", "de la Combe", "du Vallon"}

// terres donne ce qui se récolte mieux autour d'une ville, en pourcentage : les vignes, les plaines à blé et les élevages connus de chacune.
var terres = map[string]map[string]int{
	"Reims":                 {"raisin": 30, "betterave": 20},
	"Troyes":                {"raisin": 20, "ble": 20},
	"Dijon":                 {"raisin": 30},
	"Bordeaux":              {"raisin": 40},
	"Montpellier":           {"raisin": 30},
	"Perpignan":             {"raisin": 20, "fruit": 30},
	"Strasbourg":            {"raisin": 20},
	"Angers":                {"raisin": 20, "fruit": 20},
	"Tours":                 {"raisin": 20},
	"Orléans":               {"ble": 30, "betterave": 20},
	"Bourges":               {"ble": 30},
	"Poitiers":              {"ble": 20},
	"Toulouse":              {"ble": 20},
	"Amiens":                {"betterave": 30, "ble": 20},
	"Lille":                 {"betterave": 30, "legume": 20},
	"Dunkerque":             {"legume": 20},
	"Brest":                 {"legume": 30, "lait": 20},
	"Lorient":               {"legume": 20, "lait": 20},
	"Rennes":                {"lait": 30},
	"Cherbourg-en-Cotentin": {"lait": 30},
	"Rouen":                 {"lait": 20, "fruit": 20},
	"Le Mans":               {"legume": 20},
	"Besançon":              {"lait": 30, "bois": 20},
	"Annecy":                {"lait": 30},
	"Clermont-Ferrand":      {"lait": 20, "peau": 20},
	"Limoges":               {"peau": 40, "laine": 20},
	"Pau":                   {"laine": 30, "bois": 20},
	"La Rochelle":           {"lait": 20},
	"Avignon":               {"fruit": 30, "legume": 30},
	"Valence":               {"fruit": 40},
	"Nantes":                {"legume": 30},
	"Ajaccio":               {"laine": 20, "fruit": 20},
	"Metz":                  {"fruit": 20, "bois": 20},
	"Mulhouse":              {"bois": 30},
	"Grenoble":              {"bois": 20},
}

// bassin est le sol d'une ville qui a des matières rares, et ce que les concurrents en font, chacun son tour.
type bassin struct {
	rares   []string
	chaines []chaine
}

// bassins donne les villes qui en ont un. Les concurrents ne se livrent pas d'une ville à l'autre : chacune a tout ce qu'il faut à ses chaînes. Un seul
// des deux y fait de l'électrique (décision 0026) : à deux, ils se battraient sur les prix jusqu'à ne plus payer d'aussi longues chaînes.
var bassins = map[string]bassin{
	"Clermont-Ferrand":      {[]string{"lithium", "fer"}, []chaine{lampe, lampe}},
	"Metz":                  {[]string{"fer"}, []chaine{outils, outils}},
	"Cherbourg-en-Cotentin": {[]string{"fer"}, []chaine{outils, outils}},
	"Perpignan":             {[]string{"fer"}, []chaine{outils, outils}},
	"Bordeaux":              {[]string{"petrole"}, []chaine{jouet, jouet}},
	"Troyes":                {[]string{"petrole"}, []chaine{jouet, jouet}},
	"Le Havre":              {[]string{"petrole", "cuivre"}, []chaine{radio, jouet}},
	"Avignon":               {[]string{"petrole", "cuivre"}, []chaine{radio, jouet}},
	"Brest":                 {[]string{"lithium", "fer", "petrole", "cuivre"}, []chaine{frigo, lampe, telephone}},
	"Strasbourg":            {[]string{"lithium", "fer", "petrole", "cuivre"}, []chaine{velo, lampe, voiture}},
}

// concurrent est une maison de la map, qui n'est pas celle du joueur.
type concurrent struct{ id, nom, caractere string }

// concurrents les donne dans l'ordre de la map : les deux grands, qui se partagent le pays, puis les petits.
var concurrents = []concurrent{
	{"brumeval", "Régie Brumeval", "batisseur"},
	{"vantour", "Comptoir Vantour", "casseur_de_prix"},
	{"aubrelle", "Maison Aubrelle", "prudent"},
	{"corvaine", "Ateliers Corvaine", "prudent"},
}

var grands = [2]string{"brumeval", "vantour"}

// petits donne les villes où une petite maison tient la place d'un des deux grands, et n'est nulle part ailleurs : le joueur peut la racheter en bourse, quand un
// grand lui coûterait des millions (décision 0032). Peu de villes conviennent : une petite maison se ruine dans la plupart, et devient un géant à Paris.
var petits = map[string][2]string{
	"Nantes":  {"aubrelle", "vantour"},
	"Avignon": {"brumeval", "corvaine"},
}

// chez donne les deux concurrents d'une ville.
func chez(ville string) [2]string {
	if ici, petite := petits[ville]; petite {
		return ici
	}
	return grands
}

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
	boutiques := flag.Int("boutiques", 10, "chaînes par ville, chacune avec sa boutique ; la dernière laisse la place à des terrains libres")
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
	produits, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		return err
	}
	texte := rediger(villes, contours, boutiques, depart, filepath.Base(nom), decor, produits)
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

// maillon est une ferme, une extraction ou un atelier d'une chaîne : ce qu'il produit, et comment on l'appelle.
type maillon struct{ genre, produit, nom string }

var (
	champ      = maillon{"ferme", "ble", "Ferme"}
	etable     = maillon{"ferme", "lait", "Étable"}
	vigne      = maillon{"ferme", "raisin", "Vigne"}
	bergerie   = maillon{"ferme", "laine", "Bergerie"}
	argiliere  = maillon{"extraction", "argile", "Carrière"}
	sabliere   = maillon{"extraction", "sable", "Carrière"}
	puits      = maillon{"extraction", "gaz", "Puits"}
	filature   = maillon{"atelier", "drap", "Filature"}
	fournil    = maillon{"atelier", "pain", "Fournil"}
	fromagerie = maillon{"atelier", "fromage", "Fromagerie"}
	patisserie = maillon{"atelier", "brioche", "Pâtisserie"}
	chai       = maillon{"atelier", "vin", "Chai"}
	confection = maillon{"atelier", "manteau", "Confection"}
	verrerie   = maillon{"atelier", "verre", "Verrerie"}
	poterie    = maillon{"atelier", "vaisselle", "Poterie"}
	taillerie  = maillon{"atelier", "carafe", "Taillerie"}

	verger       = maillon{"ferme", "fruit", "Verger"}
	betteraves   = maillon{"ferme", "betterave", "Champ"}
	potager      = maillon{"ferme", "legume", "Potager"}
	foret        = maillon{"ferme", "bois", "Forêt"}
	elevage      = maillon{"ferme", "peau", "Élevage"}
	sucrerie     = maillon{"atelier", "sucre", "Sucrerie"}
	scierie      = maillon{"atelier", "planche", "Scierie"}
	papeterie    = maillon{"atelier", "papier", "Papeterie"}
	tannerie     = maillon{"atelier", "cuir", "Tannerie"}
	confiturerie = maillon{"atelier", "confiture", "Confiturerie"}
	biscuiterie  = maillon{"atelier", "biscuit", "Biscuiterie"}
	cuisine      = maillon{"atelier", "soupe", "Cuisine"}
	ebenisterie  = maillon{"atelier", "meuble", "Ébénisterie"}
	sellerie     = maillon{"atelier", "fauteuil", "Sellerie"}
	cordonnerie  = maillon{"atelier", "chaussures", "Cordonnerie"}
	imprimerie   = maillon{"atelier", "livre", "Imprimerie"}

	forage       = maillon{"extraction", "petrole", "Forage"}
	mineDeFer    = maillon{"extraction", "fer", "Mine de fer"}
	lithiniere   = maillon{"extraction", "lithium", "Mine de lithium"}
	acierie      = maillon{"atelier", "acier", "Aciérie"}
	plasturgie   = maillon{"atelier", "plastique", "Plasturgie"}
	accumulateur = maillon{"atelier", "batterie", "Usine de batteries"}
	jouets       = maillon{"atelier", "jouet", "Fabrique de jouets"}
	taillanderie = maillon{"atelier", "outils", "Taillanderie"}
	luminaires   = maillon{"atelier", "lampe", "Fabrique de lampes"}

	cuivriere   = maillon{"extraction", "cuivre", "Mine de cuivre"}
	cablerie    = maillon{"atelier", "cable", "Câblerie"}
	motoriste   = maillon{"atelier", "moteur", "Usine de moteurs"}
	circuiterie = maillon{"atelier", "circuit", "Usine de circuits"}
	radios      = maillon{"atelier", "radio", "Fabrique de radios"}
	telephones  = maillon{"atelier", "telephone", "Fabrique de téléphones"}
	froid       = maillon{"atelier", "frigo", "Fabrique de réfrigérateurs"}
	cycles      = maillon{"atelier", "velo", "Fabrique de vélos"}
	automobiles = maillon{"atelier", "voiture", "Usine de voitures"}
)

// chaine fabrique un produit : son dernier atelier, et ce qui est derrière lui, rang après rang. Un rang a deux maillons au plus : un
// troisième toucherait la chaîne voisine.
type chaine struct {
	dernier maillon
	rangs   [][]maillon
}

// Le pain, le produit le plus demandé, se vend partout. Les autres changent d'une ville à l'autre.
var (
	pain       = chaine{fournil, [][]maillon{{champ}}}
	fromage    = chaine{fromagerie, [][]maillon{{etable}}}
	brioche    = chaine{patisserie, [][]maillon{{champ, etable}}}
	vin        = chaine{chai, [][]maillon{{vigne}}}
	manteau    = chaine{confection, [][]maillon{{bergerie, filature}}}
	vaisselle  = chaine{poterie, [][]maillon{{argiliere, puits}}}
	carafe     = chaine{taillerie, [][]maillon{{verrerie}, {sabliere, puits}}}
	confiture  = chaine{confiturerie, [][]maillon{{sucrerie, verrerie}, {betteraves, sabliere}, {verger, puits}}}
	biscuit    = chaine{biscuiterie, [][]maillon{{sucrerie, champ}, {betteraves, etable}}}
	soupe      = chaine{cuisine, [][]maillon{{potager, etable}}}
	meuble     = chaine{ebenisterie, [][]maillon{{scierie}, {foret}}}
	fauteuil   = chaine{sellerie, [][]maillon{{scierie, tannerie}, {foret, elevage}}}
	chaussures = chaine{cordonnerie, [][]maillon{{filature, tannerie}, {bergerie, elevage}}}
	livre      = chaine{imprimerie, [][]maillon{{papeterie}, {foret}}}
	jouet      = chaine{jouets, [][]maillon{{plasturgie}, {forage}}}
	outils     = chaine{taillanderie, [][]maillon{{acierie, scierie}, {mineDeFer, foret}, {puits}}}
	lampe      = chaine{luminaires, [][]maillon{{accumulateur, verrerie}, {acierie, sabliere}, {mineDeFer, puits}, {lithiniere}}}
	radio      = chaine{radios, [][]maillon{{circuiterie, plasturgie}, {cablerie, verrerie}, {cuivriere, forage}, {sabliere, puits}}}
	frigo      = chaine{froid, [][]maillon{{motoriste, acierie}, {cablerie, mineDeFer}, {plasturgie, cuivriere}, {forage, puits}}}
	velo       = chaine{cycles, [][]maillon{{motoriste, accumulateur}, {cablerie, acierie}, {plasturgie, mineDeFer}, {cuivriere, forage}, {puits, lithiniere}}}

	// Celles-ci ne sont pas entières : le câble, l'acier, le gaz, le moteur et la batterie viennent de la chaîne d'à côté, dans la même maison.
	telephone = chaine{telephones, [][]maillon{{circuiterie, accumulateur}, {verrerie, sabliere}, {lithiniere}}}
	voiture   = chaine{automobiles, [][]maillon{{circuiterie}, {verrerie}, {sabliere}}}
)

// sites donne l'extraction à vendre de chaque matière rare.
var sites = map[string]maillon{"petrole": forage, "fer": mineDeFer, "lithium": lithiniere, "cuivre": cuivriere}

// quartierDeVille est une chaîne posée dans une ville, avec sa boutique.
type quartierDeVille struct {
	chaine
	maison  string // vide pour des terrains à vendre
	niveau  int
	rayons  []string
	magasin int  // le niveau de la boutique
	libre   bool // ses terrains n'ont pas d'usage : le joueur choisit
}

func (q quartierDeVille) maillons() []maillon {
	return append([]maillon{q.dernier}, slices.Concat(q.rangs...)...)
}

// proprietaire est la maison à qui la chaîne est, ou sera une fois achetée.
func (q quartierDeVille) proprietaire() string {
	if q.maison == "" {
		return "joueur"
	}
	return q.maison
}

// prix de départ des terrains, en euros.
var prix = map[string]int{"ferme": 1800, "atelier": 2800, "boutique": 2400, "libre": 2400, "extraction": 3200}

// partager donne les chaînes d'une ville : celles du joueur, puis celles de ses deux concurrents, puis les terrains. Les deux concurrents
// vendent les mêmes produits et se disputent les clients, sauf autour d'un bassin. Dans ses villes de départ, le joueur a du pain et du fromage face à un
// concurrent pour chacun, et peut acheter le reste. Ailleurs, les terrains offrent d'abord ce que personne ne vend, et les concurrents exploitent les
// matières rares de la ville, s'il y en a. La dernière chaîne à vendre de chaque ville devient des terrains libres, aux mêmes places.
func partager(rang, habitants, boutiques int, chezSoi bool, industries []chaine, rivaux [2]string, c domaine.Catalogue) []quartierDeVille {
	tourner := func(l ...chaine) []chaine { return append(l[rang%len(l):], l[:rang%len(l)]...) }
	joueur, terrains := 0, 4
	o := tourner(fromage, vaisselle, brioche, confiture, vin, meuble, biscuit, manteau, soupe, carafe, livre, chaussures, fauteuil)
	rivales := slices.Concat([]chaine{pain, pain}, industries, []chaine{o[0], o[0], o[1], o[1], o[2], o[2]})
	aVendre := []chaine{o[2], o[3], pain, o[0]}
	if len(industries) > 0 {
		aVendre = []chaine{o[1], o[2], pain, industries[0]}
	}
	if chezSoi {
		joueur, terrains = 2, 3
		o = tourner(brioche, vin, manteau)
		rivales = []chaine{pain, fromage, o[0], o[0], o[1], o[1], o[2], o[2]}
		aVendre = []chaine{brioche, vin, manteau}
	}
	var q []quartierDeVille
	parProduit := map[string]int{}
	for i := range joueur {
		ch := []chaine{pain, fromage}[i]
		q = append(q, quartierDeVille{chaine: ch, maison: "joueur", niveau: 1, magasin: 1, rayons: []string{"pain", "fromage"}})
		parProduit[ch.dernier.produit]++
	}
	for i, ch := range rivales[:boutiques-joueur-terrains] {
		q = append(q, quartierDeVille{chaine: ch, maison: rivaux[(i+rang)%2]})
		parProduit[ch.dernier.produit]++
	}
	// À eux tous, ils sont juste assez grands pour la ville. Leurs boutiques vendent tout ce que leur maison y fabrique.
	atelier := func(p domaine.Produit) float64 {
		return float64(domaine.Batiment{Genre: domaine.Atelier, Produit: p.Id, Niveau: 1}.Capacite(c))
	}
	for i := joueur; i < len(q); i++ {
		p, _ := c.Produit(q[i].dernier.produit)
		voulu := float64(habitants) * p.Besoin / 1000 / float64(parProduit[p.Id])
		q[i].niveau = max(1, min(5, int(math.Ceil(voulu/atelier(p)))))
	}
	if len(industries) > 0 {
		agrandir(q[joueur:], industries, func(p domaine.Produit) float64 {
			return float64(habitants) * p.Besoin / 1000 / float64(parProduit[p.Id])
		}, c)
	}
	for i := joueur; i < len(q); i++ {
		magasins, ventes := 0, 0.0
		for _, autre := range q[joueur:] {
			if autre.maison != q[i].maison {
				continue
			}
			magasins++
			p, _ := c.Produit(autre.dernier.produit)
			ventes += min(float64(habitants)*p.Besoin/1000/float64(parProduit[p.Id]), float64(autre.niveau)*atelier(p))
			if !slices.Contains(q[i].rayons, p.Id) && len(q[i].rayons) < domaine.RayonsMax {
				q[i].rayons = append(q[i].rayons, p.Id)
			}
		}
		q[i].magasin = max(1, min(5, int(math.Ceil(ventes/float64(magasins*c.Fiche(domaine.Boutique).Capacite)))))
	}
	for _, ch := range aVendre {
		q = append(q, quartierDeVille{chaine: ch, niveau: 1, magasin: 1, rayons: []string{ch.dernier.produit}})
	}
	q[len(q)-1].libre = true
	return q
}

// agrandir donne aux chaînes d'un bassin la taille de leur maillon le plus chargé : l'acier d'une seule va parfois au moteur, à la batterie et à la voiture.
// Il leur faut un cinquième de plus que ce qui se vend, pour remplir un jour leurs réserves.
func agrandir(q []quartierDeVille, industries []chaine, vendu func(domaine.Produit) float64, c domaine.Catalogue) {
	duBassin := func(q quartierDeVille) bool {
		return slices.ContainsFunc(industries, func(x chaine) bool { return x.dernier == q.dernier })
	}
	for i := range q {
		if !duBassin(q[i]) {
			continue
		}
		besoins := map[string]float64{} // ce que font ensemble les chaînes de cette maison
		for _, autre := range q {
			if autre.maison == q[i].maison && duBassin(autre) {
				p, _ := c.Produit(autre.dernier.produit)
				besoins[p.Id] += vendu(p)
			}
		}
		for _, p := range slices.Backward(c.Produits) { // un ingrédient vient avant ce qui l'utilise
			for _, x := range p.Recette {
				besoins[x.Produit] += float64(x.Quantite) * besoins[p.Id]
			}
		}
		for _, m := range q[i].maillons() {
			capacite := domaine.Batiment{Genre: domaine.Genre(m.genre), Produit: m.produit, Niveau: 1}.Capacite(c)
			q[i].niveau = max(q[i].niveau, min(5, int(math.Ceil(1.2*besoins[m.produit]/float64(capacite)))))
		}
	}
}

// aExtraire donne les gisements à vendre d'une ville, hors de ses chaînes : ils alimentent ce que le joueur construit, ou remplacent
// celui qu'il a vidé. Il y a du gaz partout, et du sable ou de l'argile. Les villes de départ ont les trois. S'y ajoutent les matières rares de la ville.
func aExtraire(rang int, chezSoi bool, rares []string) []maillon {
	aVendre := []maillon{puits, []maillon{argiliere, sabliere}[rang%2]}
	if chezSoi {
		aVendre = []maillon{puits, argiliere, sabliere}
	}
	for _, matiere := range rares {
		aVendre = append(aVendre, sites[matiere])
	}
	return aVendre
}

// placer met une chaîne sur un rayon de la ville : la boutique près du centre, son atelier, puis ce qui est derrière, côte à côte.
func placer(quartier float64, quartiers int, couronne float64, rang, cote int) (x, z float64) {
	// Deux boutiques voisines restent à un peu plus que l'écart minimal.
	loin := max(7, 1.1*domaine.EcartMinimal/(2*math.Sin(math.Pi/float64(quartiers)))) + 7*couronne
	angle := math.Pi/2 + 2*math.Pi*quartier/float64(quartiers)
	ecart := (float64(rang) - float64(cote-1)/2) * 5.8
	arrondir := func(v float64) float64 { return math.Round(v*10)/10 + 0 } // + 0 : jamais « -0.0 »
	return arrondir(loin*math.Cos(angle) - ecart*math.Sin(angle)), arrondir(loin*math.Sin(angle) + ecart*math.Cos(angle))
}

func rediger(villes []ville, contours [][]point, boutiques int, depart []string, nom string, decor relief, c domaine.Catalogue) []byte {
	var noeuds, liens bytes.Buffer
	parMaison := map[string]int{} // la somme des niveaux de ses chaînes
	for rang, v := range villes {
		id := identifiant(v.Nom)
		habitants := int(math.Round(populationJeu*math.Sqrt(float64(v.Population)/populationMediane)/1000)) * 1000
		fmt.Fprintf(&noeuds, "\n  # %s, %d habitants en réalité\n", v.Nom, v.Population)
		fmt.Fprintf(&noeuds, "  - { id: %s, genre: ville, nom: %q, habitants: %d, position: [%.1f, %.1f]%s }\n", id, v.Nom, habitants, v.x, v.z, recoltes(v.Nom))
		tous := partager(rang, habitants, boutiques, slices.Contains(depart, v.Nom), bassins[v.Nom].chaines, chez(v.Nom), c)
		de := func(quoi string, i int) string { return fmt.Sprintf("%s-%s-%d", id, quoi, i+1) }
		vendus := rang // les villes ne commencent pas toutes par la même quantité
		contenance := func() string {
			vendus++
			return fmt.Sprintf(", gisement: %d", gisements[vendus%len(gisements)])
		}
		for i, q := range tous {
			parMaison[q.maison] += q.niveau
			if q.libre {
				lieu := 0
				poser := func(couronne float64, rang, cote int) {
					if lieu == len(lieuxDits) {
						return
					}
					x, z := placer(float64(i), len(tous), couronne, rang, cote)
					ident := fmt.Sprintf("%s-libre-%d", id, lieu+1)
					fmt.Fprintf(&noeuds, "  - { id: %s, ville: %s, genre: libre, nom: %q, a_vendre: %d, position: [%.1f, %.1f] }\n", ident, id, "Terrain "+lieuxDits[lieu], prix["libre"], x, z)
					fmt.Fprintf(&liens, "  - { de: %s, a: %s, distance: 1 }\n", ident, id)
					lieu++
				}
				poser(0, 0, 1)
				poser(1, 0, 1)
				for r, maillons := range q.rangs {
					for j := range maillons {
						poser(float64(r+2), j, len(maillons))
					}
				}
				continue
			}
			poser := func(ident, genre, nom, produit string, niveau int, couronne float64, rang, cote int) {
				fin := "maison: " + q.maison
				if q.maison == "" {
					fin = fmt.Sprintf("a_vendre: %d", prix[genre])
					if genre == "extraction" {
						fin += contenance()
					}
				}
				if niveau > 1 {
					fin += fmt.Sprintf(", niveau: %d", niveau)
				}
				x, z := placer(float64(i), len(tous), couronne, rang, cote)
				fmt.Fprintf(&noeuds, "  - { id: %s, ville: %s, genre: %s, nom: %s %s, %s, %s, position: [%.1f, %.1f] }\n", ident, id, genre, nom, quartiers[i], produit, fin, x, z)
			}
			for r, maillons := range q.rangs {
				for j, m := range maillons {
					poser(de(m.produit, i), m.genre, m.nom, "produit: "+m.produit, q.niveau, float64(r+2), j, len(maillons))
				}
			}
			poser(de(q.dernier.produit, i), q.dernier.genre, q.dernier.nom, "produit: "+q.dernier.produit, q.niveau, 1, 0, 1)
			vend := "produit: " + q.rayons[0]
			if len(q.rayons) > 1 {
				vend = "produits: [" + strings.Join(q.rayons, ", ") + "]"
			}
			poser(de("boutique", i), "boutique", "Boutique", vend, q.magasin, 0, 0, 1)
			fmt.Fprintf(&liens, "  - { de: %s, a: %s, distance: 1 }\n", de("boutique", i), id)
		}
		// Entre les derniers quartiers, près des terrains libres et de la première chaîne.
		for i, m := range aExtraire(rang, slices.Contains(depart, v.Nom), bassins[v.Nom].rares) {
			x, z := placer(float64(len(tous)-i)-0.5, len(tous), 2.5, 0, 1)
			fmt.Fprintf(&noeuds, "  - { id: %s-gisement-%d, ville: %s, genre: %s, nom: %s %s, produit: %s, a_vendre: %d%s, position: [%.1f, %.1f] }\n",
				id, i+1, id, m.genre, m.nom, carreaux[i], m.produit, prix[m.genre], contenance(), x, z)
		}
		// Chaque chaîne est reliée à elle-même, et son dernier atelier à toutes les boutiques de la maison qui vendent son produit. Ce qu'un concurrent
		// ne fait pas dans une chaîne lui vient de son autre. Les fermes du joueur mènent aussi aux terrains : le blé et le lait du départ servent à la
		// brioche.
		for i, q := range tous {
			for j, vers := range tous {
				if q.libre || vers.libre || q.proprietaire() != vers.proprietaire() {
					continue
				}
				for _, m := range q.maillons() {
					partage := q.maison != "" && q.maison == vers.maison && !slices.ContainsFunc(vers.maillons(), func(x maillon) bool { return x.produit == m.produit })
					for _, k := range vers.maillons() {
						p, _ := c.Produit(k.produit)
						if slices.ContainsFunc(p.Recette, func(x domaine.Ingredient) bool { return x.Produit == m.produit }) && (i == j || partage || q.maison == "joueur" && vers.maison == "") {
							fmt.Fprintf(&liens, "  - { de: %s, a: %s }\n", de(m.produit, i), de(k.produit, j))
						}
					}
				}
				if slices.Contains(vers.rayons, q.dernier.produit) {
					fmt.Fprintf(&liens, "  - { de: %s, a: %s }\n", de(q.dernier.produit, i), de("boutique", j))
				}
			}
		}
	}

	var maisons strings.Builder
	for _, x := range concurrents {
		if parMaison[x.id] > 0 {
			fmt.Fprintf(&maisons, "  - { id: %s, nom: %s, tresorerie: %d, caractere: %s }\n", x.id, x.nom, parNiveau*parMaison[x.id], x.caractere)
		}
	}
	var f bytes.Buffer
	fmt.Fprintf(&f, `# Écrit par « make carte-france ». Ne pas modifier à la main : copier ce fichier sous un autre nom.
# Villes, places et populations : INSEE, par l'API Découpage administratif (geo.api.gouv.fr), Licence Ouverte, lues le %s.
# Contour : Natural Earth, domaine public. Altitudes : IGN, Licence Ouverte. Image : Sentinel-2 2016 par EOX, CC-BY 4.0.
# Les habitants du jeu ne sont pas les vrais : les écarts entre villes sont réduits pour que chacune fasse vivre %d boutiques.
nom: France
description: %d villes, %d boutiques dans chacune. Vous commencez à %s. Partout, des terrains sont à vendre, et certains attendent votre idée.
echelle: %d
objectif: { but: caisse, montant: %d, echeance: %d }

maisons:
  - { id: joueur, nom: Votre maison, joueur: true, tresorerie: %d }
%s
noeuds:`, time.Now().Format("2006-01-02"), boutiques, len(villes), boutiques-1, enumerer(depart), kmParUnite, butEnCaisse, echeance, parChaine*parMaison["joueur"], maisons.String())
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

func recoltes(ville string) string {
	var bonus []string
	for _, produit := range slices.Sorted(maps.Keys(terres[ville])) {
		bonus = append(bonus, fmt.Sprintf("%s: %d", produit, terres[ville][produit]))
	}
	if len(bonus) == 0 {
		return ""
	}
	return ", recoltes: { " + strings.Join(bonus, ", ") + " }"
}

func enumerer(noms []string) string {
	if len(noms) < 2 {
		return strings.Join(noms, "")
	}
	return strings.Join(noms[:len(noms)-1], ", ") + " et " + noms[len(noms)-1]
}

var sansAccent = strings.NewReplacer("à", "a", "â", "a", "ç", "c", "é", "e", "è", "e", "ê", "e", "ë", "e", "î", "i", "ï", "i", "ô", "o", "ù", "u", "û", "u", "ü", "u", "ÿ", "y", "œ", "oe", "æ", "ae", "'", "-", "’", "-", " ", "-")

func identifiant(nom string) string { return sansAccent.Replace(strings.ToLower(nom)) }
