// Package catalogue lit les produits, les bâtiments et les maps.
package catalogue

import (
	"bytes"
	"errors"
	"fmt"
	"math"

	"gopkg.in/yaml.v3"

	"github.com/yroffin/archipel/internal/domaine"
)

type fichierProduits struct {
	Produits []struct {
		Id      string  `yaml:"id"`
		Nom     string  `yaml:"nom"`
		Travail float64 `yaml:"travail"`
		Recette []struct {
			Produit  string `yaml:"produit"`
			Quantite int    `yaml:"quantite"`
		} `yaml:"recette"`
		PrixReference float64 `yaml:"prix_reference"`
		Besoin        int     `yaml:"besoin"`
		Clients       string  `yaml:"clients"`
		Famille       string  `yaml:"famille"`
		Taille        int     `yaml:"taille"`
		Site          string  `yaml:"site"`
	} `yaml:"produits"`
}

type fichierBatiments struct {
	Batiments []struct {
		Genre     string  `yaml:"genre"`
		Capacite  int     `yaml:"capacite"`
		Frais     float64 `yaml:"frais"`
		Travaux   float64 `yaml:"travaux"`
		NiveauMax int     `yaml:"niveau_max"`
		Terrain   float64 `yaml:"terrain"`
	} `yaml:"batiments"`
}

// Lire donne le contenu de produits.yaml et de batiments.yaml, ou dit ce qui ne va pas.
func Lire(produits, batiments []byte) (domaine.Catalogue, error) {
	var p fichierProduits
	var b fichierBatiments
	var c domaine.Catalogue
	errP, errB := decoder(produits, &p), decoder(batiments, &b)
	if errP != nil {
		errP = fmt.Errorf("produits.yaml : %w", errP)
	}
	if errB != nil {
		errB = fmt.Errorf("batiments.yaml : %w", errB)
	}
	if err := errors.Join(errP, errB); err != nil {
		return c, err
	}
	for _, p := range p.Produits {
		produit := domaine.Produit{Id: p.Id, Nom: p.Nom, Travail: centimes(p.Travail), PrixReference: centimes(p.PrixReference), Besoin: p.Besoin, Regard: domaine.Regard(p.Clients), Famille: domaine.Famille(p.Famille), Taille: p.Taille, Site: p.Site}
		for _, i := range p.Recette {
			produit.Recette = append(produit.Recette, domaine.Ingredient{Produit: i.Produit, Quantite: i.Quantite})
		}
		c.Produits = append(c.Produits, produit)
	}
	for _, f := range b.Batiments {
		c.Batiments = append(c.Batiments, domaine.Fiche{Genre: domaine.Genre(f.Genre), Capacite: f.Capacite, Frais: centimes(f.Frais), Travaux: centimes(f.Travaux), NiveauMax: f.NiveauMax, Terrain: centimes(f.Terrain)})
	}
	return c, c.Verifier()
}

func centimes(euros float64) domaine.Centimes { return domaine.Centimes(math.Round(euros * 100)) }

func decoder(source []byte, vers any) error {
	lecteur := yaml.NewDecoder(bytes.NewReader(source))
	lecteur.KnownFields(true) // une faute de frappe est une erreur
	return lecteur.Decode(vers)
}
