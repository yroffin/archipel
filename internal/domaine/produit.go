package domaine

import (
	"errors"
	"fmt"
)

// Centimes compte l'argent, toujours en entiers. Un écu vaut 100 centimes.
type Centimes int64

// Ecus donne un montant rond.
func Ecus(n int) Centimes { return Centimes(n) * 100 }

func (c Centimes) String() string {
	signe := ""
	if c < 0 {
		signe, c = "-", -c
	}
	return fmt.Sprintf("%s%d,%02d écus", signe, c/100, c%100)
}

// Ingredient est ce qu'il faut pour fabriquer une unité.
type Ingredient struct {
	Produit  string
	Quantite int
}

// Produit est une matière ou un produit fini.
type Produit struct {
	Id      string
	Nom     string
	Travail Centimes
	Recette []Ingredient
	// PrixReference et Besoin, par jour pour 1 000 habitants, sont nuls pour ce que les clients n'achètent pas.
	PrixReference Centimes
	Besoin        int
}

// Catalogue est la liste de tous les produits.
type Catalogue []Produit

// Produit cherche un produit par son id.
func (c Catalogue) Produit(id string) (Produit, bool) {
	for _, p := range c {
		if p.Id == id {
			return p, true
		}
	}
	return Produit{}, false
}

// Cout donne ce que coûte une unité, ingrédients compris. Verifier garantit que la recherche se termine.
func (c Catalogue) Cout(id string) Centimes {
	p, _ := c.Produit(id)
	total := p.Travail
	for _, i := range p.Recette {
		total += Centimes(i.Quantite) * c.Cout(i.Produit)
	}
	return total
}

// Verifier refuse un catalogue avec lequel on ne peut pas jouer. Un ingrédient se déclare avant ce qui l'utilise,
// ce qui interdit les recettes en boucle.
func (c Catalogue) Verifier() error {
	if len(c) == 0 {
		return errors.New("aucun produit")
	}
	for rang, p := range c {
		avant := c[:rang]
		if p.Id == "" || p.Nom == "" {
			return fmt.Errorf("produit %d : il faut un id et un nom", rang+1)
		}
		if _, deja := avant.Produit(p.Id); deja {
			return fmt.Errorf("%s : déclaré deux fois", p.Id)
		}
		if p.Travail <= 0 || p.PrixReference < 0 || p.Besoin < 0 {
			return fmt.Errorf("%s : montant ou besoin impossible", p.Id)
		}
		if (p.PrixReference > 0) != (p.Besoin > 0) {
			return fmt.Errorf("%s : prix_reference et besoin vont ensemble", p.Id)
		}
		for _, i := range p.Recette {
			if _, connu := avant.Produit(i.Produit); !connu || i.Quantite <= 0 {
				return fmt.Errorf("%s : l'ingrédient %q doit être déclaré avant, avec une quantité", p.Id, i.Produit)
			}
		}
	}
	return nil
}
