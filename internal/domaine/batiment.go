package domaine

import "slices"

// Genre dit à quoi sert un bâtiment.
type Genre string

const (
	Ferme      Genre = "ferme"
	Extraction Genre = "extraction" // une carrière ou un puits, sur un gisement
	Atelier    Genre = "atelier"
	Boutique   Genre = "boutique"
)

// Genres les donne tous, dans l'ordre de la chaîne.
var Genres = []Genre{Ferme, Extraction, Atelier, Boutique}

// Etat dit comment s'est passée la dernière journée d'un bâtiment.
type Etat string

const (
	Marche Etat = "marche"
	Manque Etat = "manque" // il manque de quoi produire ou vendre
	Plein  Etat = "plein"  // le stock bloque la production
	Sature Etat = "sature" // plus de clients que la boutique peut en servir
	Arret  Etat = "arret"  // il change de produit
	Epuise Etat = "epuise" // son gisement est épuisé : il n'en sort plus que le filon
	Panne  Etat = "panne"  // un événement l'arrête
)

// Etats les donne tous.
var Etats = []Etat{Marche, Manque, Plein, Sature, Arret, Epuise, Panne}

// RayonsMax est le nombre de produits qu'une boutique peut vendre.
const RayonsMax = 4

// joursDeStock est ce que chaque stock peut contenir, en journées de travail.
const joursDeStock = 3

const (
	// JoursDArret est ce que dure un changement de produit.
	JoursDArret = 10
	// joursDeRemplissage est le temps laissé à des réserves neuves pour se remplir. Ensuite, un vide vient d'autre chose.
	joursDeRemplissage = 10
)

// Stock est une quantité d'un produit, de qualité moyenne connue, de 0 à 1.
type Stock struct {
	Produit  string
	Quantite int
	Qualite  float64
	// Valeur est ce qu'il a vraiment coûté, et Cout ce que cela fait par unité. Vidé, il garde le dernier coût connu.
	Valeur Centimes
	Cout   Centimes
	// Etapes dit à quoi est allée Valeur, chez le joueur seulement. Vide, tout est à ce produit. Vidé, il garde les dernières connues.
	Etapes []Etape `json:",omitempty"`
}

// ajouter range une quantité, avec ce qu'elle a coûté et, si on le sait, à quelles étapes.
func (s *Stock) ajouter(quantite int, qualite float64, valeur Centimes, etapes ...Etape) {
	if quantite <= 0 {
		return
	}
	if s.Quantite == 0 {
		s.Etapes = nil
	}
	if len(s.Etapes) > 0 || len(etapes) > 0 {
		s.Etapes = reunir(detail(s.Produit, s.Valeur, s.Etapes), detail(s.Produit, valeur, etapes))
	}
	total := s.Quantite + quantite
	s.Qualite = (s.Qualite*float64(s.Quantite) + qualite*float64(quantite)) / float64(total)
	s.Quantite = total
	s.Valeur += valeur
	s.Cout = (s.Valeur + Centimes(total/2)) / Centimes(total)
}

// retirer enlève une quantité, et donne ce qu'elle avait coûté. Rien ne se perd dans les arrondis : le dernier emporte le reste.
func (s *Stock) retirer(quantite int) Centimes {
	valeur, _ := s.detacher(quantite)
	return valeur
}

// detacher fait de même, et dit à quelles étapes était allée cette valeur.
func (s *Stock) detacher(quantite int) (Centimes, []Etape) {
	if quantite <= 0 {
		return 0, nil
	}
	valeur, etapes := s.Valeur, s.Etapes
	if quantite < s.Quantite {
		valeur = s.Valeur * Centimes(quantite) / Centimes(s.Quantite)
		if len(s.Etapes) > 0 {
			etapes = repartir(s.Etapes, valeur)
			s.Etapes = enlever(s.Etapes, etapes)
		}
	}
	s.Quantite -= quantite
	s.Valeur -= valeur
	return valeur, etapes
}

// CoutDeRevient est ce que coûte une unité de ce stock, au prix vraiment payé. Tant que rien n'y est passé, c'est celui du catalogue.
func (s Stock) CoutDeRevient(c Catalogue) Centimes {
	if s.Cout > 0 {
		return s.Cout
	}
	return c.Cout(s.Produit)
}

// Rayon est un produit en vente dans une boutique, à son prix.
type Rayon struct {
	Stock
	Prix    Centimes
	Demande int // les clients de la veille
	Fait    int // ceux qui ont été servis
	Part    float64
	// Achete dit qu'un concurrent a ouvert ce rayon pour vendre ce qu'il achète en gros (décision 0036).
	Achete bool `json:",omitempty"`
	// CoutVendu est ce qu'avait coûté ce qui leur a été vendu.
	CoutVendu Centimes
}

// EnRupture dit si des clients sont repartis parce que le rayon était vide.
func (r Rayon) EnRupture() bool { return r.Fait < r.Demande && r.Quantite == 0 }

// Batiment est un maillon de la chaîne.
type Batiment struct {
	Id      string
	Nom     string
	Genre   Genre
	Produit string // ce qu'il produit, vide pour une boutique
	Niveau  int
	Entrees []Stock // les ingrédients
	Sortie  Stock   // vide pour une boutique
	Rayons  []Rayon // pour une boutique seulement
	Etat    Etat
	Fait    int // produit ou vendu la veille, tous rayons ensemble
	// Ses comptes de la veille. Une boutique a des ventes, et ce qui se vend en gros.
	Ventes   Centimes
	Depenses Centimes
	Achats   Centimes // la part des dépenses payée à d'autres, pour ce qu'il consomme ou revend
	Honore   int      // ce qui est parti la veille pour une commande
	Gros     EnGros   // ce qu'il vend aux autres maisons, vide pour une boutique
	// Alerte est le jour du dernier incident raconté dans le journal.
	Alerte int
	// Reprise est le jour où il a été construit, agrandi ou transformé pour la dernière fois, 0 s'il est du début. Quand il change de
	// produit, c'est celui où il rouvrira.
	Reprise int
}

// Capacite est ce qu'il peut produire ou vendre en un jour. Un gros produit en demande plus ; une vente reste une vente.
func (b Batiment) Capacite(c Catalogue) int {
	p, _ := c.Produit(b.Produit)
	return p.parTaille(c.Fiche(b.Genre).Capacite * b.Niveau)
}

// Frais est ce qu'il coûte chaque jour, même arrêté. Chaque niveau ajoute moins que le premier : un grand bâtiment coûte moins cher par
// unité.
func (b Batiment) Frais(c Catalogue) Centimes {
	f := c.Fiche(b.Genre)
	return f.Frais * Centimes(100+f.FraisParNiveau*(b.Niveau-1)) / 100
}

// PrixAgrandir est le coût du niveau suivant. possible est faux au niveau maximal.
func (b Batiment) PrixAgrandir(c Catalogue) (prix Centimes, possible bool) {
	f := c.Fiche(b.Genre)
	return f.Travaux * Centimes(b.Niveau), b.Niveau < f.NiveauMax
}

// PlaceSortie est ce que peut contenir le stock de sortie.
func (b Batiment) PlaceSortie(c Catalogue) int { return joursDeStock * b.Capacite(c) }

// PlaceRayon est ce que peut contenir un rayon : ils se partagent la réserve.
func (b Batiment) PlaceRayon(c Catalogue, produit string) int {
	p, _ := c.Produit(produit)
	return p.parTaille(joursDeStock * b.Capacite(c) / max(1, len(b.Rayons)))
}

// PlaceEntree est ce que peut contenir le stock d'un ingrédient.
func (b Batiment) PlaceEntree(c Catalogue, produit string) int {
	p, _ := c.Produit(b.Produit)
	for _, i := range p.Recette {
		if i.Produit == produit {
			return joursDeStock * b.Capacite(c) * i.Quantite
		}
	}
	return 0
}

// Remplissage est ce que coûtera, au plus, de remplir ses réserves : la place qui reste, au coût de revient.
func (b Batiment) Remplissage(c Catalogue) Centimes {
	var total Centimes
	compter := func(s Stock, place int) { total += Centimes(max(0, place-s.Quantite)) * c.Cout(s.Produit) }
	for _, s := range b.Entrees {
		compter(s, b.PlaceEntree(c, s.Produit))
	}
	for _, r := range b.Rayons {
		compter(r.Stock, b.PlaceRayon(c, r.Produit))
	}
	if b.Sortie.Produit != "" {
		compter(b.Sortie, b.PlaceSortie(c))
	}
	return total
}

// RemplissageDesTravaux est ce que les réserves coûteront de plus au niveau suivant.
func (b Batiment) RemplissageDesTravaux(c Catalogue) Centimes {
	apres := b
	apres.Niveau++
	return apres.Remplissage(c) - b.Remplissage(c)
}

// reserve donne le stock où arrive un produit, et sa place. Il est nul si le bâtiment n'en a pas besoin.
func (b *Batiment) reserve(c Catalogue, produit string) (s *Stock, place int) {
	for i := range b.Rayons {
		if b.Rayons[i].Produit == produit {
			return &b.Rayons[i].Stock, b.PlaceRayon(c, produit)
		}
	}
	for i := range b.Entrees {
		if b.Entrees[i].Produit == produit {
			return &b.Entrees[i], b.PlaceEntree(c, produit)
		}
	}
	return nil, 0
}

// rayon donne celui d'un produit, ou rien.
func (b *Batiment) rayon(produit string) *Rayon {
	for i := range b.Rayons {
		if b.Rayons[i].Produit == produit {
			return &b.Rayons[i]
		}
	}
	return nil
}

// Recoit dit s'il a besoin d'un produit, ou s'il le vend.
func (b Batiment) Recoit(produit string) bool {
	return slices.ContainsFunc(b.Entrees, func(s Stock) bool { return s.Produit == produit }) ||
		slices.ContainsFunc(b.Rayons, func(r Rayon) bool { return r.Produit == produit })
}

// Manquants donne les ingrédients qui ont arrêté un atelier la veille : ceux dont il ne reste pas de quoi faire une unité de plus.
func (b Batiment) Manquants(c Catalogue) []string {
	var ids []string
	if b.Genre != Atelier || b.Etat != Manque {
		return ids
	}
	p, _ := c.Produit(b.Produit)
	for i, besoin := range p.Recette {
		if b.Entrees[i].Quantite < besoin.Quantite {
			ids = append(ids, besoin.Produit)
		}
	}
	return ids
}

// Manques les nomme.
func (b Batiment) Manques(c Catalogue) []string {
	var noms []string
	for _, id := range b.Manquants(c) {
		ingredient, _ := c.Produit(id)
		noms = append(noms, ingredient.Nom)
	}
	return noms
}

// savoirFaire est la qualité qu'apporte le bâtiment lui-même.
func (b Batiment) savoirFaire() float64 { return 0.5 + 0.1*float64(b.Niveau-1) }
