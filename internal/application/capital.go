package application

import (
	"cmp"
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// joursDeLaMenace est ce que l'on remonte pour dire si un rival achète encore.
const joursDeLaMenace = 30

// VueChezVous est la maison du joueur vue de la bourse : à qui elle est, et qui peut la prendre.
type VueChezVous struct {
	// Entree dit ce qu'elle vaudrait en entrant en bourse ce soir. Nulle quand elle y est, ou si la map n'en a pas.
	Entree *VueEntree `json:"entree"`
	// Emission est le premier jour où elle pourra de nouveau créer des actions, 0 si elle le peut déjà.
	Emission int `json:"emission"`
	// Abri dit qu'aucun rival ne peut en avoir plus de la moitié : le joueur l'a.
	Abri bool `json:"abri"`
	// Menace est le rival qui en a le plus, nulle s'il n'y en a aucun.
	Menace *VueMenace `json:"menace"`
	// Partages dit à qui elle est, d'un changement au suivant, sur les jours de la courbe. Autres nomme les maisons dont ils donnent la part.
	Autres   []VueNom     `json:"autres"`
	Partages []VuePartage `json:"partages"`
}

// VueNom est une maison, et sa couleur.
type VueNom struct {
	Nom    string `json:"nom"`
	Teinte Teinte `json:"teinte"`
}

// VuePartage dit à qui est la maison du joueur à partir d'un soir, en pourcentage.
type VuePartage struct {
	Jour   int       `json:"jour"`
	Vous   float64   `json:"vous"`
	Public float64   `json:"public"`
	Autres []float64 `json:"autres"` // dans l'ordre de leurs noms
}

// VueEntree est ce que donnerait l'entrée en bourse du joueur, puis sa première émission.
type VueEntree struct {
	Actions  int              `json:"actions"` // toutes à lui
	Cours    domaine.Centimes `json:"cours"`
	Valeur   domaine.Centimes `json:"valeur"`
	Jours    int              `json:"jours"` // ceux que couvre le résultat compté
	Morceaux VueMorceaux      `json:"morceaux"`
	// Ce qu'il pourrait créer d'un coup, ce que cela lui rapporterait, et la part qui lui resterait.
	Emission int              `json:"emission"`
	Rapport  domaine.Centimes `json:"rapport"`
	Part     float64          `json:"part"`
}

// VueMenace est un rival qui a des actions du joueur. Tout y est public. Ses parts sont celles de la maison du joueur, en pourcentage.
type VueMenace struct {
	Maison string  `json:"maison"` // son id
	Nom    string  `json:"nom"`
	Teinte Teinte  `json:"teinte"`
	Part   float64 `json:"part"`
	Avant  float64 `json:"avant"`  // il y a trente jours
	Achat  int     `json:"achat"`  // le jour de son dernier achat
	Manque float64 `json:"manque"` // pour passer la moitié
	Public float64 `json:"public"` // ce que le public peut encore lui vendre
	// Cout est ce que vaut ce qui lui manque, au cours du jour. Caisse est celle de son dernier résultat publié, nulle s'il n'en a publié aucun.
	Cout   domaine.Centimes  `json:"cout"`
	Caisse *domaine.Centimes `json:"caisse"`
	// Alerte est le dernier avertissement qu'il a passé, en pourcentage de la maison, 0 s'il n'en a passé aucun.
	Alerte int `json:"alerte"`
}

// VueControle dit ce qui manque au joueur pour prendre la tête d'une maison, puis pour l'absorber.
type VueControle struct {
	// Filiale dit qu'il en a plus de la moitié. Sinon, Manque est ce qu'il lui faut encore, au cours du jour.
	Filiale bool            `json:"filiale"`
	Manque  VuePartDActions `json:"manque"`
	// Fondateur est ce que celui d'une filiale vend aujourd'hui. Il ne vend à personne d'autre.
	Fondateur VueSens `json:"fondateur"`
	// Absorption est ce que coûte tout le reste d'une filiale, et Refus ce qui l'empêche aujourd'hui, vide si rien ne l'empêche.
	Absorption domaine.Centimes `json:"absorption"`
	Refus      string           `json:"refus"`
}

// EntrerEnBourse met la maison du joueur en bourse. Toutes ses actions sont à lui.
func (v *MondeVivant) EntrerEnBourse() error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.EntrerEnBourse(v.catalogue, m) })
}

// FixerDividende choisit ce que versent la maison du joueur ou une de ses filiales, en pourcentage du résultat.
func (v *MondeVivant) FixerDividende(maison string, pourcentage int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.FixerDividende(v.catalogue, m, maison, pourcentage)
	})
}

// AcheterAuFondateur lui achète des actions d'une filiale.
func (v *MondeVivant) AcheterAuFondateur(maison string, actions int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.AcheterAuFondateur(v.catalogue, m, maison, actions)
	})
}

// Absorber paie tous les autres actionnaires d'une filiale, et la joint à la maison du joueur.
func (v *MondeVivant) Absorber(maison string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Absorber(v.catalogue, m, maison) })
}

// ChiffrerFondateur dit ce que donnerait un achat au fondateur d'une filiale, ou pourquoi il serait refusé. Rien ne change.
func (v *MondeVivant) ChiffrerFondateur(maison string, actions int) (VueOrdre, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	o, err := v.monde.Negocier(v.catalogue, maison, actions)
	if err != nil {
		return VueOrdre{}, err
	}
	return v.voirOrdre(maison, o), nil
}

// cotation donne une maison de la bourse, ou rien.
func (v *MondeVivant) cotation(maison string) *domaine.Cotation {
	if i := slices.IndexFunc(v.monde.Cotations, func(x domaine.Cotation) bool { return x.Maison == maison && x.Cotee() }); i >= 0 {
		return &v.monde.Cotations[i]
	}
	return nil
}

func (v *MondeVivant) maison(id string) domaine.Maison {
	return v.monde.Maisons[slices.IndexFunc(v.monde.Maisons, func(a domaine.Maison) bool { return a.Id == id })]
}

// voirChezVous montre la maison du joueur, avec ses partages depuis ce jour.
func (v *MondeVivant) voirChezVous(debut int) VueChezVous {
	vue := VueChezVous{Abri: true, Autres: []VueNom{}, Partages: []VuePartage{}}
	b, x := v.catalogue.Bourse, v.cotation(v.joueur().Id)
	if x == nil {
		vue.Entree = v.voirEntree()
		return vue
	}
	if jour := b.ProchaineEmission(*x); jour > v.monde.Jour {
		vue.Emission = jour
	}
	vue.Abri, vue.Menace = 2*x.Fondateur >= x.Actions, v.voirMenace()
	premier := 0
	for premier < len(x.Partages)-1 && x.Partages[premier+1].Jour <= debut {
		premier++
	}
	var noms []string
	for _, y := range x.Partages[premier:] {
		for _, p := range y.Parts {
			if !slices.Contains(noms, p.Maison) {
				noms = append(noms, p.Maison)
				vue.Autres = append(vue.Autres, VueNom{v.maison(p.Maison).Nom, v.teinte(p.Maison)})
			}
		}
	}
	for _, y := range x.Partages[premier:] {
		partage, public := VuePartage{Jour: max(debut, y.Jour), Vous: pourcents(y.Fondateur, y.Actions), Autres: make([]float64, len(noms))}, y.Actions-y.Fondateur
		for _, p := range y.Parts {
			public -= p.Actions
			partage.Autres[slices.Index(noms, p.Maison)] = pourcents(p.Actions, y.Actions)
		}
		partage.Public = pourcents(public, y.Actions)
		vue.Partages = append(vue.Partages, partage)
	}
	return vue
}

func (v *MondeVivant) voirEntree() *VueEntree {
	b := v.catalogue.Bourse
	x, err := v.monde.Presenter(v.catalogue)
	if err != nil {
		return nil
	}
	n := x.Actions * b.Emission / 100
	return &VueEntree{Actions: x.Actions, Cours: x.ParAction(x.Valeur), Valeur: x.Valeur, Jours: x.Publications[0].Jours, Morceaux: decouper(b, x),
		Emission: n, Rapport: b.Chiffrer(x, -n).Total, Part: pourcents(x.Fondateur, x.Actions+n)}
}

// voirMenace montre le rival qui a le plus d'actions du joueur. Une filiale n'en est pas une.
func (v *MondeVivant) voirMenace() *VueMenace {
	x := v.cotation(v.joueur().Id)
	if x == nil {
		return nil
	}
	rivaux := slices.DeleteFunc(slices.Clone(x.Porteurs), func(p domaine.Porteur) bool { return v.monde.Filiale(p.Maison) })
	if len(rivaux) == 0 {
		return nil
	}
	p := slices.MaxFunc(rivaux, func(a, b domaine.Porteur) int { return cmp.Compare(a.Actions, b.Actions) })
	manque := x.PourLaMoitie(p.Actions)
	vue := &VueMenace{Maison: p.Maison, Nom: v.maison(p.Maison).Nom, Teinte: v.teinte(p.Maison), Part: pourcents(p.Actions, x.Actions),
		Manque: pourcents(manque, x.Actions), Public: pourcents(x.Public(), x.Actions), Cout: x.ValeurDe(manque)}
	for _, y := range x.Partages {
		if y.Jour <= v.monde.Jour-joursDeLaMenace {
			vue.Avant = 0
			for _, q := range y.Parts {
				if q.Maison == p.Maison {
					vue.Avant = pourcents(q.Actions, y.Actions)
				}
			}
		}
	}
	for _, o := range x.Mouvements {
		if o.Maison == p.Maison {
			vue.Achat = o.Jour
		}
	}
	if y := v.cotation(p.Maison); y != nil {
		caisse := y.Publications[len(y.Publications)-1].Caisse
		vue.Caisse = &caisse
	}
	for _, part := range v.catalogue.Bourse.Alertes {
		if 100*p.Actions >= part*x.Actions {
			vue.Alerte = part
		}
	}
	return vue
}

// voirControle dit où en est le joueur avec une maison qui n'est pas la sienne.
func (v *MondeVivant) voirControle(x domaine.Cotation) *VueControle {
	moi, c := v.joueur().Id, v.catalogue
	manque := x.PourLaMoitie(x.Porteur(moi).Actions)
	vue := &VueControle{Filiale: manque == 0, Manque: VuePartDActions{Actions: manque, Part: pourcents(manque, x.Actions), Valeur: x.ValeurDe(manque)}, Fondateur: VueSens{Prix: []VuePrix{}}}
	vue.Fondateur.AuPlus, vue.Fondateur.Limite = v.monde.AuPlusDuFondateur(c, x.Maison)
	prix, err := v.monde.ChiffrerAbsorption(c, x.Maison)
	if vue.Absorption = prix; err != nil {
		vue.Refus = err.Error()
	}
	return vue
}
