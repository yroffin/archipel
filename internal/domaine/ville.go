package domaine

import (
	"math"
	"slices"
)

// peineDistance est ce que perd l'attrait d'une boutique à chaque étape de plus.
const peineDistance = 0.25

// Ville est un centre-ville présent dans la partie.
type Ville struct {
	Id        string
	Nom       string
	Habitants int
	Routes    []Route
}

// Route relie une ville à une boutique ouverte, et garde ce qui s'y est passé la veille.
type Route struct {
	Boutique string
	Distance int
	Clients  int     // ceux qui ont choisi cette boutique
	Ventes   int     // ceux qui ont été servis
	Part     float64 // des clients de la ville
}

// sert dit si une boutique a une route vers cette ville.
func (v Ville) sert(boutique string) bool {
	return slices.ContainsFunc(v.Routes, func(r Route) bool { return r.Boutique == boutique })
}

// Besoin est ce que la ville veut d'un produit chaque jour.
func (v Ville) Besoin(p Produit) int {
	return int(math.Round(float64(p.Besoin) * float64(v.Habitants) / 1000))
}
