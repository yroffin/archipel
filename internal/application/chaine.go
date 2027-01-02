package application

import (
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// VueAmont est un ingrédient qui arrête un atelier du joueur, plus haut dans la chaîne de celui que l'on regarde.
type VueAmont struct {
	Produit  string `json:"produit"`  // le nom de ce qui manque
	Batiment string `json:"batiment"` // l'id de l'atelier qui s'arrête
	Nom      string `json:"nom"`
	NomVille string `json:"nomVille"` // vide s'il est dans la même ville
}

// VueRevient est le coût de revient d'une unité, étape par étape. La somme des étapes est le total.
type VueRevient struct {
	Produit string           `json:"produit"`
	Total   domaine.Centimes `json:"total"`
	Etapes  []VueEtape       `json:"etapes"` // de la matière au produit, le transport à la fin
	Estime  bool             `json:"estime"` // rien n'a encore été produit : c'est le coût du catalogue
}

// VueEtape est ce qui est allé à un produit de la chaîne : son travail, ou son achat.
type VueEtape struct {
	Produit string           `json:"produit"` // son nom, vide pour le transport
	Cout    domaine.Centimes `json:"cout"`
	Part    float64          `json:"part"` // du total
}

// voirRevient détaille ce que fait un atelier. Il est nul pour les autres bâtiments : ils n'ont qu'une étape, ou vendent plusieurs produits.
func (v *MondeVivant) voirRevient(b domaine.Batiment) *VueRevient {
	if b.Genre != domaine.Atelier {
		return nil
	}
	r := &VueRevient{Produit: v.nommer(b.Produit), Total: b.Sortie.CoutDeRevient(v.catalogue), Etapes: []VueEtape{}, Estime: b.Sortie.Cout == 0}
	for _, e := range b.Sortie.EtapesDuCout(v.catalogue) {
		vue := VueEtape{Cout: e.Valeur, Part: float64(e.Valeur) / float64(r.Total)}
		if e.Produit != "" {
			vue.Produit = v.nommer(e.Produit)
		}
		r.Etapes = append(r.Etapes, vue)
	}
	return r
}

// amont dit qui livre chaque bâtiment du joueur, par un lien ou par une route ouverte.
type amont map[string][]*domaine.Batiment

func (v *MondeVivant) remonter(m domaine.Maison) amont {
	siens := make(map[string]*domaine.Batiment, len(m.Batiments))
	for i := range m.Batiments {
		siens[m.Batiments[i].Id] = &m.Batiments[i]
	}
	g := amont{}
	livrer := func(de, a string) {
		if x, y := siens[de], siens[a]; x != nil && y != nil && y.Recoit(x.Sortie.Produit) {
			g[a] = append(g[a], x)
		}
	}
	for _, l := range v.monde.LiensOuverts() {
		livrer(l.De, l.A)
	}
	for _, x := range v.monde.Trajets {
		if !x.Fermee {
			livrer(x.De, x.A)
		}
	}
	return g
}

// voirAmont remonte la chaîne d'un atelier, et nomme ce qui manque à sa source. Ce qui manque à un atelier parce qu'un autre s'est arrêté avant lui n'est
// pas une cause. Ce qui lui manque à lui est dans ses alertes.
func (v *MondeVivant) voirAmont(g amont, b domaine.Batiment) []VueAmont {
	vues, vus := []VueAmont{}, map[string]bool{b.Id: true}
	if b.Genre != domaine.Atelier {
		return vues
	}
	ville := v.monde.Carte.Noeud(b.Id).Ville
	var suivre func(id string)
	suivre = func(id string) {
		for _, f := range g[id] {
			if vus[f.Id] {
				continue
			}
			vus[f.Id] = true
			suivre(f.Id)
			for _, produit := range f.Manquants(v.catalogue) {
				arrete := func(x *domaine.Batiment) bool { return x.Produit == produit && len(x.Manquants(v.catalogue)) > 0 }
				if slices.ContainsFunc(g[f.Id], arrete) {
					continue
				}
				vue := VueAmont{Produit: v.nommer(produit), Batiment: f.Id, Nom: f.Nom}
				if ou := v.monde.Carte.Noeud(f.Id).Ville; ou != ville {
					vue.NomVille = v.monde.Carte.Noeud(ou).Nom
				}
				vues = append(vues, vue)
			}
		}
	}
	suivre(b.Id)
	return vues
}
