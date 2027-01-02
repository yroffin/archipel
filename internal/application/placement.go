package application

import "github.com/yroffin/archipel/internal/domaine"

// VuePlacement dit ce que l'on peut construire dans une ville, et où. Le verdict d'une place précise se demande à part.
type VuePlacement struct {
	Zones     []VueZone  `json:"zones"` // du centre vers dehors
	Choix     []VueChoix `json:"choix"` // un par genre et par produit
	RayonsMax int        `json:"rayonsMax"`
}

// VueZone est une couronne autour du centre.
type VueZone struct {
	Nom      domaine.NomDeZone `json:"nom"`
	Rayon    float64           `json:"rayon"` // jusqu'où elle va
	Prix     domaine.Centimes  `json:"prix"`
	Genres   []domaine.Genre   `json:"genres"`
	Distance int               `json:"distance"` // d'une boutique à ses clients, 0 si elle n'en accepte pas
}

// VueChoix est un bâtiment que l'on peut poser.
type VueChoix struct {
	Genre    domaine.Genre    `json:"genre"`
	Produit  string           `json:"produit"`  // son id
	Nom      string           `json:"nom"`      // celui du produit
	Famille  *domaine.Famille `json:"famille"`  // celle du produit, nulle s'il ne se vend pas
	Capacite int              `json:"capacite"` // avec ce qu'y ajoute la terre
	Bonus    int              `json:"bonus"`    // ce qu'elle ajoute à une ferme, en pourcentage
	Frais    domaine.Centimes `json:"frais"`
}

// VuePlace est le verdict du serveur sur une place.
type VuePlace struct {
	Refus    string            `json:"refus"` // pourquoi l'on ne peut pas y construire, vide si elle est bonne
	Zone     domaine.NomDeZone `json:"zone"`  // vide hors de la ville
	Prix     domaine.Centimes  `json:"prix"`
	Distance int               `json:"distance"` // d'une boutique à ses clients, 0 pour les autres
	Devis    VueDevis          `json:"devis"`
}

// Poser construit un bâtiment du joueur à une place qu'il a choisie.
func (v *MondeVivant) Poser(ville string, genre domaine.Genre, produits []string, ou domaine.Place) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.Poser(v.catalogue, m, ville, genre, produits, ou)
	})
}

// JugerPlace dit ce que donnerait cet ordre, sans rien construire. L'erreur est celle d'un choix qui n'existe pas ; une place refusée n'en est pas une.
func (v *MondeVivant) JugerPlace(ville string, genre domaine.Genre, produits []string, ou domaine.Place) (VuePlace, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	choix, err := (domaine.Noeud{Genre: domaine.Libre}).Choisir(v.catalogue, genre, produits)
	if err != nil {
		return VuePlace{}, err
	}
	ici, err := v.monde.Juger(v.catalogue, ville, genre, ou)
	choix.AVendre = ici.Prix
	vue := VuePlace{Zone: ici.Zone, Prix: ici.Prix, Distance: ici.Distance, Devis: v.deviserTerrain(choix)}
	switch {
	case err != nil:
		vue.Refus = err.Error()
	case v.monde.Finie():
		vue.Refus = domaine.ErrFinie.Error()
	case v.joueur().Tresorerie < ici.Prix:
		vue.Refus = domaine.ErrArgent.Error()
	}
	return vue, nil
}

func (v *MondeVivant) voirPlacement(pl plateau) *VuePlacement {
	if pl.ville == "" || !v.monde.PlacesLibres(v.catalogue) {
		return nil
	}
	vue := &VuePlacement{Zones: []VueZone{}, Choix: []VueChoix{}, RayonsMax: domaine.RayonsMax}
	for _, z := range v.monde.Zones(v.catalogue, pl.ville) {
		vue.Zones = append(vue.Zones, VueZone{Nom: z.Nom, Rayon: z.Rayon, Prix: z.Terrain, Genres: z.Genres, Distance: z.Distance})
	}
	for _, choix := range v.usages(domaine.Noeud{Genre: domaine.Libre, Ville: pl.ville}) {
		futur := domaine.NouveauBatiment(v.catalogue, choix, false)
		p, _ := v.catalogue.Produit(choix.EnRayon()[0])
		terre := v.bonus(choix, choix.Genre, choix.Produit)
		vue.Choix = append(vue.Choix, VueChoix{Genre: choix.Genre, Produit: p.Id, Nom: p.Nom, Famille: famille(p), Capacite: futur.Capacite(v.catalogue) * (100 + terre) / 100, Bonus: terre, Frais: futur.Frais(v.catalogue)})
	}
	return vue
}
