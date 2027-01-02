package domaine

import (
	"errors"
	"fmt"
	"slices"
)

// Temperament est le nom d'un caractère, tel que l'écrit une map.
type Temperament string

const (
	Prudent   Temperament = "prudent"
	Batisseur Temperament = "batisseur"
	Casseur   Temperament = "casseur_de_prix"
)

// Temperaments les donne tous. Le premier est celui d'une maison dont la map ne dit rien.
var Temperaments = []Temperament{Prudent, Batisseur, Casseur}

// Caractere règle la conduite d'un concurrent (décision 0031). Ce sont des choix, pas des avantages : il paie tout comme le joueur.
type Caractere struct {
	Temperament Temperament
	Rythme      int // jours entre deux décisions
	Marge       int // son prix le plus bas, en pourcentage de ce que le produit a coûté
	Reserve     int // la caisse qu'il garde, en jours de ses dépenses
	Retour      int // jours au plus pour qu'un achat rembourse ce qu'il coûte
	// En pourcentage : ce qu'il laisse en vente des terrains d'une ville, ce qu'il accepte de devoir sur ce que la banque lui prêterait, et ce qu'il met en
	// publicité de ce que lui achète une ville.
	Laisse, Dette, Publicite int
	// Convoite est la part de la maison du joueur qu'il voudrait avoir, et Offre le cours le plus haut qu'il accepte d'en payer, en pourcentage de ce qu'elle vaut
	// d'après ses comptes publiés (décision 0032).
	Convoite, Offre int
}

// caractere donne celui d'une maison. Sans aucun caractère au catalogue, personne ne s'étend, et personne ne vend à perte.
func (m Monde) caractere(c Catalogue, maison string) Caractere {
	voulu := Prudent
	for _, a := range m.Carte.Maisons {
		if a.Id == maison && a.Caractere != "" {
			voulu = a.Caractere
		}
	}
	for _, x := range c.Caracteres {
		if x.Temperament == voulu {
			return x
		}
	}
	return Caractere{Temperament: voulu, Marge: 100}
}

func verifierCaracteres(tous []Caractere) error {
	if len(tous) == 0 {
		return nil
	}
	var fautes []error
	for i, x := range tous {
		faute := func(quoi string) { fautes = append(fautes, fmt.Errorf("caractère %s : %s", x.Temperament, quoi)) }
		pourcentage := func(n int) bool { return n >= 0 && n <= 100 }
		switch {
		case !slices.Contains(Temperaments, x.Temperament):
			faute("il n'existe pas (prudent, batisseur ou casseur_de_prix)")
		case slices.ContainsFunc(tous[:i], func(y Caractere) bool { return y.Temperament == x.Temperament }):
			faute("déclaré deux fois")
		case x.Rythme < 1 || x.Retour < 1:
			faute("rythme et retour sont d'au moins un jour")
		case x.Marge <= 100:
			faute("la marge est de plus de 100, pour ne pas vendre à perte")
		case x.Reserve < 1:
			faute("la réserve est d'au moins un jour de dépenses")
		case !pourcentage(x.Laisse) || !pourcentage(x.Dette) || !pourcentage(x.Publicite) || !pourcentage(x.Convoite):
			faute("laisse, dette, publicite et convoite vont de 0 à 100")
		case x.Convoite > 0 && x.Offre < 1:
			faute("qui convoite le joueur offre au moins 1 % de ce que vaut sa maison")
		}
	}
	for _, t := range Temperaments {
		if !slices.ContainsFunc(tous, func(x Caractere) bool { return x.Temperament == t }) {
			fautes = append(fautes, fmt.Errorf("il manque le caractère %s", t))
		}
	}
	return errors.Join(fautes...)
}
