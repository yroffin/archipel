package domaine

import (
	"errors"
	"fmt"
	"slices"
	"strconv"
)

// Centimes compte l'argent, toujours en entiers. Un euro vaut 100 centimes.
type Centimes int64

// Euros donne un montant rond.
func Euros(n int) Centimes { return Centimes(n) * 100 }

func (c Centimes) String() string {
	signe := ""
	if c < 0 {
		signe, c = "-", -c
	}
	if c < Euros(100) {
		return fmt.Sprintf("%s%d,%02d €", signe, c/100, c%100)
	}
	lu := strconv.Itoa(int((c + 50) / 100))
	for i := len(lu) - 3; i > 0; i -= 3 {
		lu = lu[:i] + "\u202f" + lu[i:] // l'espace fine que met aussi la page
	}
	return signe + lu + " €"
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
	// Taille est la place et le travail que demande une unité. Nulle, elle vaut 1 : un pain.
	Taille int
	// Site est le nom du bâtiment qui l'extrait du sol, « Carrière » ou « Puits ». Vide, il se cultive ou se fabrique.
	Site string
	// Rare dit que seules quelques villes en ont : ailleurs, aucun producteur n'en vend sous contrat.
	Rare bool
	// PrixReference et Besoin, par jour pour 1 000 habitants, sont nuls pour ce que les clients n'achètent pas. Un besoin peut être de moins d'une unité.
	PrixReference Centimes
	Besoin        float64
	// Regard et Famille sont vides, eux aussi, pour ce qui ne se vend pas.
	Regard  Regard
	Famille Famille
}

// parTaille réduit une capacité comptée en pains à celle de ce produit.
func (p Produit) parTaille(capacite int) int { return capacite / max(1, p.Taille) }

// Regard est ce que les clients d'un produit regardent surtout.
type Regard string

const (
	RegardPrix    Regard = "prix"
	RegardQualite Regard = "qualite"
)

// Regards les donne tous.
var Regards = []Regard{RegardPrix, RegardQualite}

// Famille range ce qui se vend, pour s'y retrouver dans les écrans. Elle ne compte dans aucune règle.
type Famille string

const (
	Alimentation Famille = "alimentation"
	Foyer        Famille = "maison"
	Habillement  Famille = "habillement"
	Loisirs      Famille = "loisirs"
	Equipement   Famille = "equipement"
)

// Familles les donne toutes, dans l'ordre des écrans.
var Familles = []Famille{Alimentation, Foyer, Habillement, Loisirs, Equipement}

// PasDePrix est l'écart entre deux prix voisins d'un réglage : assez fin pour compter, assez grand pour se voir.
func (p Produit) PasDePrix() Centimes {
	switch {
	case p.PrixReference < Euros(10):
		return 5
	case p.PrixReference < Euros(100):
		return 50
	default:
		return Euros(5)
	}
}

// Catalogue est ce qui se règle sans toucher aux règles : tous les produits, les chiffres des bâtiments, les événements, les
// fournisseurs, le gros, les commandes, la banque, le transport, la bourse, la publicité, le placement, les gisements et les caractères des concurrents.
type Catalogue struct {
	Produits  []Produit
	Batiments []Fiche // une par genre
	// Regles dit les événements possibles, et Intervalle combien de jours les séparent en moyenne. À 0, il n'arrive rien.
	Regles     []Regle
	Intervalle int
	// Fournisseurs dit ce que coûte une matière achetée ailleurs. Vide, personne n'en vend.
	Fournisseurs Fournisseurs
	// Commandes dit ce que les villes demandent au joueur.
	Commandes ReglesDesCommandes
	// Banque dit ce qui se prête, et ce que coûte un découvert.
	Banque Banque
	// Transport dit ce que coûte une route entre deux villes.
	Transport Transport
	// Gros dit comment les maisons se vendent entre elles.
	Gros ReglesDuGros
	// Bourse dit comment s'échangent les actions des concurrents.
	Bourse Bourse
	// Publicite dit comment une maison se fait connaître.
	Publicite Publicite
	// Placement dit où l'on construit dans une ville. Vide, seulement sur les terrains de la map.
	Placement Placement
	// Gisements dit ce que donne le sol. Vide, un gisement fini ne donne rien.
	Gisements ReglesDesGisements
	// Caracteres dit comment se conduisent les concurrents. Vide, ils ne s'étendent pas.
	Caracteres []Caractere
}

// Fiche donne les chiffres d'un genre de bâtiment au niveau 1. Capacite et Travaux sont multipliés par le niveau.
type Fiche struct {
	Genre    Genre
	Capacite int
	Frais    Centimes // par jour
	// FraisParNiveau est ce que chaque niveau de plus ajoute aux frais, en pourcentage de Frais.
	FraisParNiveau int
	Travaux        Centimes // pour passer au niveau suivant
	NiveauMax      int
	// Terrain est le prix d'un terrain avec son bâtiment, pour ceux du début : la map ne leur en donne pas.
	Terrain Centimes
}

// Fiche donne celle d'un genre. Verifier garantit que chacun a la sienne.
func (c Catalogue) Fiche(g Genre) Fiche {
	for _, f := range c.Batiments {
		if f.Genre == g {
			return f
		}
	}
	return Fiche{}
}

// Produit cherche un produit par son id.
func (c Catalogue) Produit(id string) (Produit, bool) {
	for _, p := range c.Produits {
		if p.Id == id {
			return p, true
		}
	}
	return Produit{}, false
}

// PeutFaire dit si un genre de bâtiment peut produire, ou vendre pour une boutique, ce produit.
func (c Catalogue) PeutFaire(g Genre, produit string) bool {
	p, connu := c.Produit(produit)
	return connu && g.peutFaire(p)
}

func (g Genre) peutFaire(p Produit) bool {
	switch g {
	case Ferme:
		return len(p.Recette) == 0 && p.Site == ""
	case Extraction:
		return p.Site != ""
	case Atelier:
		return len(p.Recette) > 0
	case Boutique:
		return p.Besoin > 0
	default:
		return false
	}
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

// Verifier refuse un catalogue avec lequel on ne peut pas jouer.
func (c Catalogue) Verifier() error {
	return errors.Join(c.verifierProduits(), c.verifierBatiments(), c.verifierRegles(), c.Fournisseurs.verifier(), c.Commandes.verifier(c.Fournisseurs), c.Banque.verifier(), c.Transport.verifier(), c.Gros.verifier(), c.Bourse.verifier(), c.Publicite.verifier(), c.Placement.verifier(), c.Gisements.verifier(), verifierCaracteres(c.Caracteres))
}

// Un ingrédient se déclare avant ce qui l'utilise, ce qui interdit les recettes en boucle.
func (c Catalogue) verifierProduits() error {
	if len(c.Produits) == 0 {
		return errors.New("aucun produit")
	}
	for rang, p := range c.Produits {
		avant := Catalogue{Produits: c.Produits[:rang]}
		if p.Id == "" || p.Nom == "" {
			return fmt.Errorf("produit %d : il faut un id et un nom", rang+1)
		}
		if _, deja := avant.Produit(p.Id); deja {
			return fmt.Errorf("%s : déclaré deux fois", p.Id)
		}
		if p.Travail <= 0 || p.PrixReference < 0 || p.Besoin < 0 || p.Taille < 0 {
			return fmt.Errorf("%s : montant, besoin ou taille impossible", p.Id)
		}
		if (p.PrixReference > 0) != (p.Besoin > 0) {
			return fmt.Errorf("%s : prix_reference et besoin vont ensemble", p.Id)
		}
		if p.Besoin > 0 && !slices.Contains(Regards, p.Regard) {
			return fmt.Errorf("%s : clients doit être prix ou qualite", p.Id)
		}
		if p.Besoin == 0 && p.Regard != "" {
			return fmt.Errorf("%s : clients ne sert que pour ce qui se vend", p.Id)
		}
		if p.Besoin > 0 && !slices.Contains(Familles, p.Famille) {
			return fmt.Errorf("%s : ce qui se vend a une famille : alimentation, maison, habillement, loisirs ou equipement", p.Id)
		}
		if p.Besoin == 0 && p.Famille != "" {
			return fmt.Errorf("%s : famille ne sert que pour ce qui se vend", p.Id)
		}
		if p.Site != "" && len(p.Recette) > 0 {
			return fmt.Errorf("%s : ce qui a un site s'extrait du sol, et n'a pas de recette", p.Id)
		}
		if p.Rare && p.Site == "" {
			return fmt.Errorf("%s : rare ne sert que pour ce qui s'extrait du sol", p.Id)
		}
		for _, i := range p.Recette {
			if _, connu := avant.Produit(i.Produit); !connu || i.Quantite <= 0 {
				return fmt.Errorf("%s : l'ingrédient %q doit être déclaré avant, avec une quantité", p.Id, i.Produit)
			}
		}
	}
	return nil
}

func (c Catalogue) verifierBatiments() error {
	var fautes []error
	for i, f := range c.Batiments {
		if !slices.Contains(Genres, f.Genre) {
			fautes = append(fautes, fmt.Errorf("le genre %q n'existe pas", f.Genre))
		}
		if slices.ContainsFunc(c.Batiments[:i], func(autre Fiche) bool { return autre.Genre == f.Genre }) {
			fautes = append(fautes, fmt.Errorf("%s : déclaré deux fois", f.Genre))
		}
		if f.Frais < 0 || f.Travaux < 0 {
			fautes = append(fautes, fmt.Errorf("%s : un montant ne peut pas être négatif", f.Genre))
		}
		if f.FraisParNiveau < 1 || f.FraisParNiveau > 100 {
			fautes = append(fautes, fmt.Errorf("%s : frais_par_niveau va de 1 à 100 %% des frais du niveau 1", f.Genre))
		}
		if f.Terrain <= 0 {
			fautes = append(fautes, fmt.Errorf("%s : il faut un prix de terrain", f.Genre))
		}
		if f.Capacite <= 0 || f.NiveauMax < 1 {
			fautes = append(fautes, fmt.Errorf("%s : il faut une capacité et un niveau_max d'au moins 1", f.Genre))
		}
	}
	for _, g := range Genres {
		if c.Fiche(g).Genre == "" {
			fautes = append(fautes, fmt.Errorf("il manque le genre %q", g))
		}
	}
	return errors.Join(fautes...)
}
