package domaine

import "math"

// peineDistance est ce que perd l'attrait d'une boutique à chaque étape de plus.
const peineDistance = 0.25

// Ville est un centre-ville présent dans la partie.
type Ville struct {
	Id        string
	Nom       string
	Habitants int
	Routes    []Route
}

// Route relie une ville à un rayon d'une boutique ouverte, et garde ce qui s'y est passé la veille.
type Route struct {
	Boutique string
	Produit  string
	Distance int
	Clients  int     // ceux qui ont choisi cette boutique
	Ventes   int     // ceux qui ont été servis
	Part     float64 // des clients de la ville
}

// Besoin est ce que la ville veut d'habitude d'un produit chaque jour. Demande, sur le monde, y ajoute les événements.
func (v Ville) Besoin(p Produit) int {
	return int(math.Round(float64(p.Besoin) * float64(v.Habitants) / 1000))
}
