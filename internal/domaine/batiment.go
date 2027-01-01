package domaine

// Genre dit à quoi sert un bâtiment.
type Genre string

const (
	Ferme    Genre = "ferme"
	Atelier  Genre = "atelier"
	Boutique Genre = "boutique"
)

// Genres les donne tous, dans l'ordre de la chaîne.
var Genres = []Genre{Ferme, Atelier, Boutique}

// Etat dit comment s'est passée la dernière journée d'un bâtiment.
type Etat string

const (
	Marche Etat = "marche"
	Manque Etat = "manque" // il manque de quoi produire ou vendre
	Plein  Etat = "plein"  // le stock bloque la production
	Sature Etat = "sature" // plus de clients que la boutique peut en servir
)

// Etats les donne tous.
var Etats = []Etat{Marche, Manque, Plein, Sature}

// NiveauMax est la plus grande taille d'un bâtiment.
const NiveauMax = 5

// joursDeStock est ce que chaque stock peut contenir, en journées de travail.
const joursDeStock = 3

// Stock est une quantité d'un produit, de qualité moyenne connue, de 0 à 1.
type Stock struct {
	Produit  string
	Quantite int
	Qualite  float64
}

func (s *Stock) ajouter(quantite int, qualite float64) {
	if quantite <= 0 {
		return
	}
	total := s.Quantite + quantite
	s.Qualite = (s.Qualite*float64(s.Quantite) + qualite*float64(quantite)) / float64(total)
	s.Quantite = total
}

// Batiment est un maillon de la chaîne.
type Batiment struct {
	Id      string
	Nom     string
	Genre   Genre
	Produit string // ce qu'il produit ou vend
	Niveau  int
	Entrees []Stock // les ingrédients, ou ce qui est en rayon
	Sortie  Stock   // vide pour une boutique
	Etat    Etat
	Fait    int // produit ou vendu la veille
	// Ses comptes de la veille. Seule une boutique a des ventes.
	Ventes   Centimes
	Depenses Centimes
	// Pour une boutique seulement.
	Prix    Centimes
	Demande int
	Part    float64
	// Alerte est le jour du dernier incident raconté dans le journal.
	Alerte int
}

type fiche struct {
	capacite int
	frais    Centimes // par jour et par niveau
	travaux  Centimes // pour passer du niveau 1 au niveau 2
}

func (g Genre) fiche() fiche {
	switch g {
	case Ferme:
		return fiche{capacite: 1000, frais: Euros(100), travaux: Euros(12_000)}
	case Atelier:
		return fiche{capacite: 500, frais: Euros(200), travaux: Euros(18_000)}
	default:
		return fiche{capacite: 600, frais: Euros(150), travaux: Euros(15_000)}
	}
}

// Capacite est ce qu'il peut produire ou vendre en un jour.
func (b Batiment) Capacite() int { return b.Genre.fiche().capacite * b.Niveau }

// Frais est ce qu'il coûte chaque jour, même arrêté.
func (b Batiment) Frais() Centimes { return b.Genre.fiche().frais * Centimes(b.Niveau) }

// PrixAgrandir est le coût du niveau suivant. possible est faux au niveau maximal.
func (b Batiment) PrixAgrandir() (prix Centimes, possible bool) {
	return b.Genre.fiche().travaux * Centimes(b.Niveau), b.Niveau < NiveauMax
}

// PlaceSortie est ce que peut contenir le stock de sortie.
func (b Batiment) PlaceSortie() int { return joursDeStock * b.Capacite() }

// PlaceEntree est ce que peut contenir le stock d'un ingrédient ou d'un rayon.
func (b Batiment) PlaceEntree(c Catalogue, produit string) int {
	if b.Genre == Boutique {
		return joursDeStock * b.Capacite()
	}
	p, _ := c.Produit(b.Produit)
	for _, i := range p.Recette {
		if i.Produit == produit {
			return joursDeStock * b.Capacite() * i.Quantite
		}
	}
	return 0
}

// savoirFaire est la qualité qu'apporte le bâtiment lui-même.
func (b Batiment) savoirFaire() float64 { return 0.5 + 0.1*float64(b.Niveau-1) }
