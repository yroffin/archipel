package application

import "github.com/yroffin/archipel/internal/domaine"

// joursPrevus est l'avance que donne la prévision d'un budget.
const joursPrevus = 30

// VueNotoriete est ce qu'une ville sait d'une maison. Son budget, lui, reste secret.
type VueNotoriete struct {
	Maison string  `json:"maison"`
	Teinte Teinte  `json:"teinte"`
	Part   float64 `json:"part"` // des habitants qui la connaissent
}

// VuePublicite est ce que le joueur dépense pour se faire connaître d'une ville.
type VuePublicite struct {
	Budget  domaine.Centimes `json:"budget"`  // par jour
	Maximum domaine.Centimes `json:"maximum"` // le plus grand budget possible ici
	Bloquee bool             `json:"bloquee"` // la caisse n'a pas suffi la veille
	// Être connu attire quand la réputation dépasse la moyenne, et nuit quand elle est dessous.
	Reputation float64 `json:"reputation"`
	Moyenne    float64 `json:"moyenne"`
	Nuit       bool    `json:"nuit"`
}

// VueOffrePublicite est ce que donnerait un budget tenu chaque jour, avant de le fixer.
type VueOffrePublicite struct {
	Part   float64 `json:"part"`   // la notoriété d'aujourd'hui
	Jours  int     `json:"jours"`  // l'avance de la prévision
	Alors  float64 `json:"alors"`  // celle que l'on aura ce jour-là
	ATerme float64 `json:"aTerme"` // celle que ce budget finit par donner
}

// Promouvoir fixe ce que le joueur dépense chaque jour en publicité dans une ville.
func (v *MondeVivant) Promouvoir(ville string, budget domaine.Centimes) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Promouvoir(v.catalogue, m, ville, budget) })
}

// ChiffrerPublicite dit ce que donnerait un budget, ou pourquoi il serait refusé. Rien ne change.
func (v *MondeVivant) ChiffrerPublicite(ville string, budget domaine.Centimes) (VueOffrePublicite, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if _, err := domaine.Promouvoir(v.catalogue, v.monde, ville, budget); err != nil {
		return VueOffrePublicite{}, err
	}
	o := VueOffrePublicite{Jours: joursPrevus}
	for _, x := range v.monde.Villes {
		if x.Id == ville {
			o.Part = x.Notoriete(v.joueur().Id).Part
			o.Alors, o.ATerme = v.catalogue.Publicite.Prevoir(x, o.Part, budget, o.Jours)
		}
	}
	return o, nil
}

// voirNotorietes donne celle de chaque maison qui vend dans une ville ou que l'on y connaît encore, et la publicité du joueur, s'il y vend.
func (v *MondeVivant) voirNotorietes(ville domaine.Ville) ([]VueNotoriete, *VuePublicite) {
	vues := []VueNotoriete{}
	var publicite *VuePublicite
	for _, m := range v.monde.Maisons {
		n, vend := ville.Notoriete(m.Id), v.monde.VendA(m.Id, ville)
		if !m.Faillite && (vend || n.Part >= 0.005) { // en dessous, la page montrerait 0 %
			vues = append(vues, VueNotoriete{Maison: m.Nom, Teinte: v.teinte(m.Id), Part: n.Part})
		}
		if m.Joueur && vend {
			publicite = &VuePublicite{Budget: n.Budget, Maximum: v.catalogue.Publicite.BudgetMaximal(ville), Bloquee: n.Bloquee,
				Reputation: m.Reputation, Moyenne: domaine.ReputationMoyenne, Nuit: m.Reputation < domaine.ReputationMoyenne}
		}
	}
	return vues, publicite
}
