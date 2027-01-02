package application

import (
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// VueFicheProduit est un produit du catalogue, tous ses montants déjà calculés.
type VueFicheProduit struct {
	Id       string           `json:"id"`
	Nom      string           `json:"nom"`
	Batiment string           `json:"batiment"` // le nom de celui qui le produit : Ferme, Carrière, Atelier…
	Recette  []VueIngredient  `json:"recette"`  // vide pour une matière
	Travail  domaine.Centimes `json:"travail"`
	Cout     domaine.Centimes `json:"cout"`  // le travail et tous les ingrédients
	Vente    *VueVente        `json:"vente"` // nul pour ce que les clients n'achètent pas
}

// VueIngredient est ce qu'il faut d'un produit pour en faire une unité d'un autre.
type VueIngredient struct {
	Produit  string           `json:"produit"` // son id
	Nom      string           `json:"nom"`
	Quantite int              `json:"quantite"`
	Cout     domaine.Centimes `json:"cout"` // de toute la quantité
}

// VueVente est ce que l'on sait d'un produit en rayon, partout le même.
type VueVente struct {
	Prix    domaine.Centimes `json:"prix"`  // le prix habituel
	Marge   domaine.Centimes `json:"marge"` // à ce prix
	Besoin  float64          `json:"besoin"`
	Regard  domaine.Regard   `json:"regard"`
	Famille domaine.Famille  `json:"famille"`
}

// VoirProduits donne tout le catalogue, dans son ordre : un ingrédient vient avant ce qui l'utilise.
func (v *MondeVivant) VoirProduits() []VueFicheProduit {
	c, fiches := v.catalogue, []VueFicheProduit{}
	for _, p := range c.Produits {
		f := VueFicheProduit{Id: p.Id, Nom: p.Nom, Recette: []VueIngredient{}, Travail: p.Travail, Cout: c.Cout(p.Id)}
		for _, g := range domaine.Genres {
			if g != domaine.Boutique && c.PeutFaire(g, p.Id) {
				f.Batiment = domaine.Noeud{Genre: g, Produit: p.Id}.Titre(c)
			}
		}
		for _, i := range p.Recette {
			f.Recette = append(f.Recette, VueIngredient{Produit: i.Produit, Nom: v.nommer(i.Produit), Quantite: i.Quantite, Cout: domaine.Centimes(i.Quantite) * c.Cout(i.Produit)})
		}
		if p.Besoin > 0 {
			f.Vente = &VueVente{Prix: p.PrixReference, Marge: p.PrixReference - f.Cout, Besoin: p.Besoin, Regard: p.Regard, Famille: p.Famille}
		}
		fiches = append(fiches, f)
	}
	return fiches
}

// voirFabriques donne ce que le joueur produit et vend, dans l'ordre du catalogue. Un site dont le gisement est vide ne produit plus.
func (v *MondeVivant) voirFabriques() (fabriques, enRayon []string) {
	batiments := v.joueur().Batiments
	fabriques, enRayon = []string{}, []string{}
	for _, p := range v.catalogue.Produits {
		if slices.ContainsFunc(batiments, func(b domaine.Batiment) bool { return b.Produit == p.Id && b.Etat != domaine.Vide }) {
			fabriques = append(fabriques, p.Id)
		}
		if slices.ContainsFunc(batiments, func(b domaine.Batiment) bool {
			return slices.ContainsFunc(b.Rayons, func(r domaine.Rayon) bool { return r.Produit == p.Id })
		}) {
			enRayon = append(enRayon, p.Id)
		}
	}
	return fabriques, enRayon
}
