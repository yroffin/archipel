package application

import "github.com/yroffin/archipel/internal/domaine"

// VueObjectif est ce que la map demande, et où en est le joueur.
type VueObjectif struct {
	But   domaine.But `json:"but"`
	Texte string      `json:"texte"` // l'objectif et son échéance, en une phrase sans majuscule
	// Fait et Voulu sont des centimes pour une caisse, sinon des villes, des commandes ou des rivaux. Une fois l'objectif fini, Fait ne bouge plus.
	Fait  int       `json:"fait"`
	Voulu int       `json:"voulu"`
	Jours int       `json:"jours"` // ceux qui restent pour l'atteindre
	Issue *VueIssue `json:"issue"` // nulle tant qu'il se joue
}

// VueIssue dit comment l'objectif a fini.
type VueIssue struct {
	Jour   int  `json:"jour"`
	Gagnee bool `json:"gagnee"`
	Bilan  bool `json:"bilan"` // il attend que le joueur choisisse de continuer
}

func (v *MondeVivant) voirObjectif() *VueObjectif {
	o := v.monde.Carte.Objectif
	if o == nil {
		return nil
	}
	vue := &VueObjectif{But: o.But, Texte: o.Dire(v.catalogue), Jours: o.JoursRestants(v.monde.Jour)}
	vue.Fait, vue.Voulu = v.monde.Avancement()
	if x := v.monde.Issue; x.Jour > 0 {
		vue.Fait, vue.Issue = x.Fait, &VueIssue{Jour: x.Jour, Gagnee: x.Gagnee, Bilan: v.monde.BilanAttend()}
	}
	return vue
}
