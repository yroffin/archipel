package domaine

import "slices"

// Frein est ce qui empêche un bâtiment d'en faire plus. Agrandir ne règle que le manque de place.
type Frein string

const (
	FreinPlace    Frein = "place"    // il est trop petit
	FreinClients  Frein = "clients"  // on lui prend moins qu'il ne peut faire ou vendre
	FreinMatieres Frein = "matieres" // il n'a pas de quoi travailler, ou pas de marchandise à vendre
	FreinArret    Frein = "arret"    // il est fermé, ou en panne
	FreinInconnu  Frein = "inconnu"  // il n'a pas encore travaillé à cette taille
)

// Freins les donne tous.
var Freins = []Frein{FreinPlace, FreinClients, FreinMatieres, FreinArret, FreinInconnu}

// Frein lit dans la dernière journée d'un bâtiment ce qui le bride.
func (m Monde) Frein(c Catalogue, b Batiment) Frein {
	switch {
	case b.Etat == Arret || b.Etat == Vide || b.Etat == Panne:
		return FreinArret
	case max(1, b.Reprise) >= m.Jour: // la partie commence, ou il vient d'être construit ou agrandi : la veille ne dit rien de sa taille
		return FreinInconnu
	case b.Etat == Sature || b.Genre == Boutique && (b.Fait >= b.Capacite(c) || b.rayonTropPetit(c)):
		return FreinPlace
	case b.Etat == Manque:
		return FreinMatieres
	case b.Genre == Boutique || b.Etat == Plein || b.Sortie.Quantite > b.Fait: // ce qui reste de la veille : ses clients sont servis
		return FreinClients
	}
	return FreinPlace
}

// rayonTropPetit dit si un rayon s'est vidé alors qu'il était plein : sa part de la réserve ne suffit pas à une journée.
func (b Batiment) rayonTropPetit(c Catalogue) bool {
	return slices.ContainsFunc(b.Rayons, func(r Rayon) bool { return r.EnRupture() && r.Fait >= b.PlaceRayon(c, r.Produit) })
}
