package domaine

import (
	"errors"
	"strings"
	"unicode/utf8"
)

// Les refus, dits tels quels au joueur.
var (
	ErrFinie     = errors.New("la partie est finie")
	ErrBatiment  = errors.New("ce bâtiment n'est pas à vous")
	ErrPrix      = errors.New("ce prix n'est pas possible")
	ErrArgent    = errors.New("la caisse ne suffit pas")
	ErrNiveauMax = errors.New("ce bâtiment est déjà à sa taille maximale")
)

// PrixMaximal est le plus haut prix permis, en nombre de fois le prix de référence.
const PrixMaximal = 3

// FixerPrix change le prix d'une boutique du joueur.
func FixerPrix(c Catalogue, avant Monde, id string, prix Centimes) (Monde, error) {
	return agir(avant, id, func(m *Monde, _ *Maison, b *Batiment) error {
		if b.Genre != Boutique {
			return ErrPrix
		}
		p, _ := c.Produit(b.Produit)
		if prix <= 0 || prix > PrixMaximal*p.PrixReference {
			return ErrPrix
		}
		if prix != b.Prix {
			b.Prix = prix
			m.noter("Vous vendez votre %s à %v.", minuscule(p.Nom), prix)
		}
		return nil
	})
}

// Agrandir monte d'un niveau un bâtiment du joueur.
func Agrandir(avant Monde, id string) (Monde, error) {
	return agir(avant, id, func(m *Monde, a *Maison, b *Batiment) error {
		prix, possible := b.PrixAgrandir()
		if !possible {
			return ErrNiveauMax
		}
		if a.Tresorerie < prix {
			return ErrArgent
		}
		a.Tresorerie -= prix
		b.Niveau++
		m.noter("Travaux : votre %s passe au niveau %d.", b.Genre, b.Niveau)
		return nil
	})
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
