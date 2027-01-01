// Package catalogue lit les produits et les maps.
package catalogue

import (
	"bytes"
	"math"

	"gopkg.in/yaml.v3"

	"github.com/yroffin/archipel/internal/domaine"
)

type fichier struct {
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
	} `yaml:"produits"`
}

// Lire donne les produits du fichier, ou dit ce qui ne va pas.
func Lire(source []byte) (domaine.Catalogue, error) {
	var f fichier
	if err := decoder(source, &f); err != nil {
		return nil, err
	}
	var c domaine.Catalogue
	for _, p := range f.Produits {
		produit := domaine.Produit{Id: p.Id, Nom: p.Nom, Travail: centimes(p.Travail), PrixReference: centimes(p.PrixReference), Besoin: p.Besoin}
		for _, i := range p.Recette {
			produit.Recette = append(produit.Recette, domaine.Ingredient{Produit: i.Produit, Quantite: i.Quantite})
		}
		c = append(c, produit)
	}
	return c, c.Verifier()
}

func centimes(euros float64) domaine.Centimes { return domaine.Centimes(math.Round(euros * 100)) }

func decoder(source []byte, vers any) error {
	lecteur := yaml.NewDecoder(bytes.NewReader(source))
	lecteur.KnownFields(true) // une faute de frappe est une erreur
	return lecteur.Decode(vers)
}
