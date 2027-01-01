package domaine

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

// Les refus, dits tels quels au joueur.
var (
	ErrFinie     = errors.New("la partie est finie")
	ErrBatiment  = errors.New("ce bâtiment n'est pas à vous")
	ErrPrix      = errors.New("ce prix n'est pas possible")
	ErrArgent    = errors.New("la caisse ne suffit pas")
	ErrTerrain   = errors.New("ce terrain n'est pas à vendre")
	ErrNiveauMax = errors.New("ce bâtiment est déjà à sa taille maximale")
)

// PrixMaximal est le plus haut prix permis, en nombre de fois le prix de référence.
const PrixMaximal = 3

// FixerPrix change le prix d'un produit dans une boutique du joueur.
func FixerPrix(c Catalogue, avant Monde, id, produit string, prix Centimes) (Monde, error) {
	return agir(avant, id, func(m *Monde, _ *Maison, b *Batiment) error {
		i := slices.IndexFunc(b.Rayons, func(r Rayon) bool { return r.Produit == produit })
		if i < 0 {
			return ErrPrix
		}
		p, _ := c.Produit(produit)
		if prix <= 0 || prix > PrixMaximal*p.PrixReference {
			return ErrPrix
		}
		if prix != b.Rayons[i].Prix {
			b.Rayons[i].Prix = prix
			m.noter("%s : vous vendez votre %s à %v.", m.situer(b.Id), minuscule(p.Nom), prix)
		}
		return nil
	})
}

// Agrandir monte d'un niveau un bâtiment du joueur.
func Agrandir(c Catalogue, avant Monde, id string) (Monde, error) {
	return agir(avant, id, func(m *Monde, a *Maison, b *Batiment) error {
		prix, possible := b.PrixAgrandir(c)
		if !possible {
			return ErrNiveauMax
		}
		if a.Tresorerie < prix {
			return ErrArgent
		}
		a.payer(prix)
		b.Niveau++
		m.noter("Travaux : %s passe au niveau %d.", m.situer(b.Id), b.Niveau)
		return nil
	})
}

// Acheter construit un bâtiment du joueur sur un terrain à vendre. Il ouvre aussitôt, sans stock.
func Acheter(c Catalogue, avant Monde, id string) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	for _, n := range avant.Terrains() {
		if n.Id != id {
			continue
		}
		m := avant.Copie()
		a := m.maison(m.Carte.joueur())
		if a.Tresorerie < n.AVendre {
			return avant, ErrArgent
		}
		a.payer(n.AVendre)
		m.poser(c, n, a.Id)
		m.ouvrirRoutes()
		m.noter("Vous ouvrez : %s.", m.situer(n.Id))
		return m, nil
	}
	return avant, ErrTerrain
}

// agir rend le monde d'avant, intact, quand l'ordre est refusé.
func agir(avant Monde, id string, action func(*Monde, *Maison, *Batiment) error) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	m := avant.Copie()
	for i := range m.Maisons {
		a := &m.Maisons[i]
		for j := range a.Batiments {
			if b := &a.Batiments[j]; a.Joueur && b.Id == id {
				if err := action(&m, a, b); err != nil {
					return avant, err
				}
				return m, nil
			}
		}
	}
	return avant, ErrBatiment
}

func minuscule(nom string) string {
	_, taille := utf8.DecodeRuneInString(nom)
	return strings.ToLower(nom[:taille]) + nom[taille:]
}
