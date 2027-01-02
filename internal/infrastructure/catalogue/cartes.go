package catalogue

import (
	"cmp"
	"errors"
	"fmt"
	"io/fs"
	"maps"
	"path"
	"slices"
	"strings"

	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
)

// Cartes lit les maps, à chaque demande : un fichier modifié sert dès la partie suivante.
type Cartes struct {
	Produits domaine.Catalogue
	// Dossiers sont lus dans l'ordre. Un fichier remplace celui de même nom d'un dossier précédent.
	Dossiers []fs.FS
}

// Lister donne toutes les maps, avec ce qui ne va pas dans celles qui ont une erreur, par ordre de nom.
func (d Cartes) Lister() []application.CarteLue {
	var lues []application.CarteLue
	for _, dossier := range d.Dossiers {
		fichiers, _ := fs.Glob(dossier, "*.yaml") // un dossier absent ne donne rien
		for _, fichier := range fichiers {
			lue := d.lire(dossier, fichier)
			lues = slices.DeleteFunc(lues, func(l application.CarteLue) bool { return l.Carte.Id == lue.Carte.Id })
			lues = append(lues, lue)
		}
	}
	slices.SortFunc(lues, func(a, b application.CarteLue) int { return cmp.Compare(a.Carte.Id, b.Carte.Id) })
	return lues
}

func (d Cartes) lire(dossier fs.FS, fichier string) application.CarteLue {
	id := strings.TrimSuffix(path.Base(fichier), ".yaml")
	source, err := fs.ReadFile(dossier, fichier)
	if err == nil {
		var k domaine.Carte
		if k, err = LireCarte(source, id, d.Produits); err == nil {
			err = d.verifierImages(k)
		}
		if err == nil {
			return application.CarteLue{Carte: k}
		}
	}
	return application.CarteLue{Carte: domaine.Carte{Id: id, Nom: fichier}, Erreur: err}
}

func (d Cartes) verifierImages(k domaine.Carte) error {
	if k.Relief == nil {
		return nil
	}
	var fautes []error
	for _, nom := range []string{k.Relief.Altitudes, k.Relief.Image} {
		if _, err := d.Image(nom); err != nil {
			fautes = append(fautes, fmt.Errorf("relief : l'image %s manque à côté de la map", nom))
		}
	}
	return errors.Join(fautes...)
}

// Image donne une image rangée à côté des maps, celle du dernier dossier qui l'a. Rien d'autre ne peut être lu.
func (d Cartes) Image(nom string) ([]byte, error) {
	if !domaine.EstUneImage(nom) {
		return nil, fs.ErrNotExist
	}
	for _, dossier := range slices.Backward(d.Dossiers) {
		if image, err := fs.ReadFile(dossier, nom); err == nil {
			return image, nil
		}
	}
	return nil, fs.ErrNotExist
}

// LireCarte donne une map prête à jouer, ou dit ce qui ne va pas.
func LireCarte(source []byte, id string, produits domaine.Catalogue) (domaine.Carte, error) {
	var f struct {
		Nom         string   `yaml:"nom"`
		Description string   `yaml:"description"`
		Echelle     *float64 `yaml:"echelle"`
		Bourse      *bool    `yaml:"bourse"`
		Objectif    *struct {
			But      string  `yaml:"but"`
			Echeance int     `yaml:"echeance"`
			Montant  float64 `yaml:"montant"`
			Produit  string  `yaml:"produit"`
			Part     int     `yaml:"part"`
			Villes   int     `yaml:"villes"`
			Nombre   int     `yaml:"nombre"`
		} `yaml:"objectif"`
		Maisons []struct {
			Id         string  `yaml:"id"`
			Nom        string  `yaml:"nom"`
			Joueur     bool    `yaml:"joueur"`
			Tresorerie float64 `yaml:"tresorerie"`
			Caractere  string  `yaml:"caractere"`
		} `yaml:"maisons"`
		Noeuds []struct {
			Id        string         `yaml:"id"`
			Nom       string         `yaml:"nom"`
			Genre     string         `yaml:"genre"`
			Maison    string         `yaml:"maison"`
			Produit   string         `yaml:"produit"`
			Produits  []string       `yaml:"produits"`
			Ville     string         `yaml:"ville"`
			Habitants int            `yaml:"habitants"`
			Niveau    int            `yaml:"niveau"`
			Apparait  int            `yaml:"apparait"`
			AVendre   float64        `yaml:"a_vendre"`
			Gisement  *int           `yaml:"gisement"`
			Position  []float64      `yaml:"position"`
			Recoltes  map[string]int `yaml:"recoltes"`
		} `yaml:"noeuds"`
		Liens []struct {
			De       string `yaml:"de"`
			A        string `yaml:"a"`
			Distance int    `yaml:"distance"`
		} `yaml:"liens"`
		Fond   [][][2]float64 `yaml:"fond"`
		Relief *struct {
			Altitudes string     `yaml:"altitudes"`
			Image     string     `yaml:"image"`
			Cadre     [4]float64 `yaml:"cadre"`
			Hauteur   float64    `yaml:"hauteur"`
		} `yaml:"relief"`
	}
	if err := decoder(source, &f); err != nil {
		return domaine.Carte{}, err
	}
	k := domaine.Carte{Id: id, Nom: f.Nom, Description: f.Description, SansBourse: f.Bourse != nil && !*f.Bourse}
	for _, a := range f.Maisons {
		k.Maisons = append(k.Maisons, domaine.MaisonDeCarte{Id: a.Id, Nom: a.Nom, Joueur: a.Joueur, Tresorerie: centimes(a.Tresorerie), Caractere: domaine.Temperament(a.Caractere)})
	}
	if o := f.Objectif; o != nil {
		k.Objectif = &domaine.Objectif{But: domaine.But(o.But), Echeance: o.Echeance, Montant: centimes(o.Montant), Produit: o.Produit, Part: o.Part, Villes: o.Villes, Nombre: o.Nombre}
	}
	var fautes []error
	if f.Echelle != nil {
		if k.KmParUnite = *f.Echelle; k.KmParUnite == 0 {
			fautes = append(fautes, errors.New("échelle : il faut un nombre de kilomètres positif"))
		}
	}
	for _, n := range f.Noeuds {
		noeud := domaine.Noeud{Id: n.Id, Nom: n.Nom, Genre: domaine.Genre(n.Genre), Maison: n.Maison, Produit: n.Produit, Produits: n.Produits, Ville: n.Ville,
			Habitants: n.Habitants, Niveau: n.Niveau, Apparait: n.Apparait, AVendre: centimes(n.AVendre)}
		if n.Gisement != nil {
			if noeud.Gisement = *n.Gisement; noeud.Gisement == 0 {
				fautes = append(fautes, fmt.Errorf("nœud %s : un gisement contient au moins 1 ; sans quantité, il est sans fin", n.Id))
			}
		}
		switch len(n.Position) {
		case 0:
		case 2:
			noeud.Place = &domaine.Place{X: n.Position[0], Z: n.Position[1]}
		default:
			fautes = append(fautes, fmt.Errorf("nœud %s : la position s'écrit [x, z]", n.Id))
		}
		for _, p := range slices.Sorted(maps.Keys(n.Recoltes)) {
			noeud.Recoltes = append(noeud.Recoltes, domaine.Recolte{Produit: p, Bonus: n.Recoltes[p]})
		}
		k.Noeuds = append(k.Noeuds, noeud)
	}
	for _, l := range f.Liens {
		k.Liens = append(k.Liens, domaine.Lien{De: l.De, A: l.A, Distance: l.Distance})
	}
	for _, points := range f.Fond {
		var tour domaine.Contour
		for _, p := range points {
			tour = append(tour, domaine.Place{X: p[0], Z: p[1]})
		}
		k.Fond = append(k.Fond, tour)
	}
	if r := f.Relief; r != nil {
		k.Relief = &domaine.Relief{Altitudes: r.Altitudes, Image: r.Image, Ouest: r.Cadre[0], Nord: r.Cadre[1], Est: r.Cadre[2], Sud: r.Cadre[3], Hauteur: r.Hauteur}
	}
	if err := errors.Join(append(fautes, k.Verifier(produits))...); err != nil {
		return domaine.Carte{}, err
	}
	return k.Disposer(), nil
}
