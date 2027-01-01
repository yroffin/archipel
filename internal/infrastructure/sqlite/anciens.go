package sqlite

import (
	"encoding/json"

	"github.com/yroffin/archipel/internal/domaine"
)

// echelle divise tous les montants d'avant le format 7 : le pain y valait 8 €, il vaut 1,60 € (décision 0012).
const echelle = 5

// avantLesRayons est ce qu'une partie d'avant le format 7 rangeait ailleurs : une boutique n'avait qu'un produit.
type avantLesRayons struct {
	Maisons []struct {
		Batiments []struct {
			Prix    domaine.Centimes
			Demande int
			Part    float64
		}
	}
}

// donnerDesRayons convertit une partie d'avant le format 7 : chaque boutique garde son produit et son stock, dans un seul rayon,
// et l'argent change d'échelle.
func donnerDesRayons(texte []byte, m *domaine.Monde) error {
	var avant avantLesRayons
	if err := json.Unmarshal(texte, &avant); err != nil {
		return err
	}
	vendu := map[string]string{}
	for i := range m.Maisons {
		a := &m.Maisons[i]
		reduire(&a.Tresorerie, &a.Ventes, &a.Depenses, &a.Investi)
		for j := range a.Historique {
			h := &a.Historique[j]
			reduire(&h.Caisse, &h.Ventes, &h.Depenses, &h.Investi)
			for k := range h.Villes {
				reduire(&h.Villes[k].Ventes, &h.Villes[k].Depenses)
			}
		}
		for j := range a.Batiments {
			b := &a.Batiments[j]
			reduire(&b.Ventes, &b.Depenses)
			if b.Genre != domaine.Boutique {
				continue
			}
			ancien := avant.Maisons[i].Batiments[j]
			reduire(&ancien.Prix)
			r := domaine.Rayon{Stock: domaine.Stock{Produit: b.Produit}, Prix: ancien.Prix, Demande: ancien.Demande, Fait: b.Fait, Part: ancien.Part}
			if len(b.Entrees) > 0 {
				r.Stock = b.Entrees[0]
			}
			vendu[b.Id] = r.Produit
			b.Rayons, b.Entrees, b.Produit = []domaine.Rayon{r}, nil, ""
		}
	}
	for i := range m.Villes {
		for j := range m.Villes[i].Routes {
			r := &m.Villes[i].Routes[j]
			r.Produit = vendu[r.Boutique]
		}
	}
	for i := range m.Carte.Maisons {
		reduire(&m.Carte.Maisons[i].Tresorerie)
	}
	for i := range m.Carte.Noeuds {
		reduire(&m.Carte.Noeuds[i].AVendre)
	}
	return nil
}

// reduire passe des montants à la nouvelle échelle, au centime le plus proche.
func reduire(montants ...*domaine.Centimes) {
	for _, c := range montants {
		demi := domaine.Centimes(echelle / 2)
		if *c < 0 {
			demi = -demi
		}
		*c = (*c + demi) / echelle
	}
}
