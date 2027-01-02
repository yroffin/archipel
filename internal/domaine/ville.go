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
	// Notorietes est ce qu'elle sait de chaque maison (décision 0029). Il manque celles dont elle n'a jamais entendu parler.
	Notorietes []Notoriete
}

// Route relie une ville à un rayon d'une boutique ouverte, et garde ce qui s'y est passé la veille.
type Route struct {
	Boutique string
	Produit  string
	Distance int
	Clients  int     // ceux qui ont choisi cette boutique
	Ventes   int     // ceux qui ont été servis
	Part     float64 // des clients de la ville
	// Attente est la part d'un client qui n'est pas encore venu, de -0,5 à 0,5. Elle s'ajoute à ceux du lendemain (décision 0026).
	Attente float64
}

// Besoin est ce que la ville veut d'habitude d'un produit chaque jour, parfois moins d'une unité. Demande, sur le monde, y ajoute les événements.
func (v Ville) Besoin(p Produit) float64 {
	return p.Besoin * float64(v.Habitants) / 1000
}

// attirer fait venir la part des clients de la ville qui revient à cette boutique. Ils viennent entiers : le reste attend.
func (r *Route) attirer(part, besoin float64) {
	voulu := part*besoin + r.Attente
	r.Part, r.Clients = part, max(0, int(math.Floor(voulu+0.5)))
	r.Attente = voulu - float64(r.Clients)
}
