package application

import (
	"cmp"
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// VueAlea est un événement annoncé ou en cours : une foire, une mode, une canicule ou une panne.
type VueAlea struct {
	Sorte    domaine.Sorte    `json:"sorte"`
	Ville    string           `json:"ville"`    // vide s'il touche toute la map
	NomVille string           `json:"nomVille"` // celui de la ville
	Famille  *domaine.Famille `json:"famille"`  // celle d'une foire
	Produit  string           `json:"produit"`  // le nom de celui d'une mode
	Genre    *domaine.Genre   `json:"genre"`    // celui des bâtiments qu'il gêne
	Effet    int              `json:"effet"`    // en pourcentage de plus ou de moins : -100 arrête tout
	Debut    int              `json:"debut"`
	Fin      int              `json:"fin"` // le dernier jour
	Commence bool             `json:"commence"`
	Jours    int              `json:"jours"` // avant le début, ou encore à vivre une fois commencé
}

// voirAleas donne ceux du plateau : tous sur la carte, et dans une ville les siens et ceux qui touchent toute la map.
func (v *MondeVivant) voirAleas(pl plateau) []VueAlea {
	vues := []VueAlea{}
	for _, a := range v.monde.Aleas {
		if pl.ville != "" && a.Ville != "" && a.Ville != pl.ville {
			continue
		}
		vue := VueAlea{Sorte: a.Sorte, Ville: a.Ville, Effet: a.Effet - 100, Debut: a.Debut, Fin: a.Fin, Commence: a.EnCours(v.monde.Jour)}
		if a.Ville != "" {
			vue.NomVille = v.monde.Carte.Noeud(a.Ville).Nom
		}
		if a.Famille != "" {
			vue.Famille = &a.Famille
		}
		if a.Produit != "" {
			vue.Produit = v.nommer(a.Produit)
		}
		if a.Genre != "" {
			vue.Genre = &a.Genre
		}
		if vue.Jours = a.Debut - v.monde.Jour; vue.Commence {
			vue.Jours = a.Fin - v.monde.Jour
		}
		vues = append(vues, vue)
	}
	slices.SortStableFunc(vues, func(a, b VueAlea) int { return cmp.Compare(a.Debut, b.Debut) })
	return vues
}
