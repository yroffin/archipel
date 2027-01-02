package domaine

import (
	"errors"
	"fmt"
	"slices"
)

// But dit ce qu'il faut réussir pour gagner.
type But string

const (
	ButCaisse    But = "caisse"         // de l'argent, sans ce qui est dû à la banque ni ce que le public a mis dans la maison
	ButPart      But = "part_de_marche" // une part des clients d'un produit, dans plusieurs villes le même jour
	ButCommandes But = "commandes"      // des commandes livrées à temps
	ButDernier   But = "dernier_debout" // plus aucun rival
)

// Buts les donne tous.
var Buts = []But{ButCaisse, ButPart, ButCommandes, ButDernier}

// Objectif est ce qu'une map demande au joueur. Chaque but n'a que les champs qui lui servent.
type Objectif struct {
	But      But
	Echeance int // le jour où il est trop tard : le dernier soir qui compte est celui de la veille
	Montant  Centimes
	Produit  string
	Part     int // en pourcentage
	Villes   int
	Nombre   int // de commandes
}

// Issue dit comment l'objectif a fini. Son jour est nul tant qu'il se joue.
type Issue struct {
	Jour   int
	Gagnee bool
	Fait   int  // où il en était ce jour-là
	Lue    bool // le joueur a fermé le bilan
}

// ErrBilan refuse de fermer un bilan qui ne l'attend pas.
var ErrBilan = errors.New("il n'y a pas de bilan à fermer")

// Dire écrit l'objectif, échéance comprise.
func (o Objectif) Dire(c Catalogue) string {
	var quoi string
	switch o.But {
	case ButCaisse:
		quoi = fmt.Sprintf("avoir %v en caisse, dette et émissions déduites", o.Montant)
	case ButPart:
		p, _ := c.Produit(o.Produit)
		ou := "une ville"
		if o.Villes > 1 {
			ou = fmt.Sprintf("%d villes", o.Villes)
		}
		quoi = fmt.Sprintf("servir %d %% des clients dans %s (%s)", o.Part, ou, minuscule(p.Nom))
	case ButCommandes:
		quoi = "livrer une commande à temps"
		if o.Nombre > 1 {
			quoi = fmt.Sprintf("livrer %d commandes à temps", o.Nombre)
		}
	case ButDernier:
		quoi = "être la dernière maison debout"
	}
	return fmt.Sprintf("%s, avant le jour %d", quoi, o.Echeance)
}

// JoursRestants compte les soirs où il peut encore être atteint.
func (o Objectif) JoursRestants(jour int) int { return max(0, o.Echeance-1-jour) }

// Avancement mesure l'objectif de la map, et ce qu'il demande : des centimes, des villes, des commandes ou des rivaux.
func (m Monde) Avancement() (fait, voulu int) {
	o := m.Carte.Objectif
	if o == nil {
		return 0, 0
	}
	joueur := m.maison(m.Carte.joueur())
	switch o.But {
	case ButCaisse:
		return int(joueur.Tresorerie - joueur.Dette() - m.Apport()), int(o.Montant)
	case ButPart:
		for _, v := range m.Villes {
			if v.partServie(joueur, o.Produit)*100 >= float64(o.Part) {
				fait++
			}
		}
		return fait, o.Villes
	case ButCommandes:
		return m.Honorees, o.Nombre
	case ButDernier:
		for _, a := range m.Maisons {
			if !a.Joueur {
				voulu++
				if a.HorsJeu() {
					fait++
				}
			}
		}
	}
	return fait, voulu
}

// partServie est la part des clients d'un produit qui repartent servis de chez une maison. Une boutique vide en attire, mais ne les sert pas.
func (v Ville) partServie(a *Maison, produit string) (part float64) {
	for _, r := range v.Routes {
		if r.Produit != produit {
			continue
		}
		i := slices.IndexFunc(a.Batiments, func(b Batiment) bool { return b.Id == r.Boutique })
		if i < 0 {
			continue
		}
		switch {
		case r.Clients > 0:
			part += r.Part * float64(r.Ventes) / float64(r.Clients)
		case slices.ContainsFunc(a.Batiments[i].Rayons, func(x Rayon) bool { return x.Produit == produit && x.Quantite > 0 }):
			part += r.Part // personne n'est venu ce jour-là, mais il y avait de quoi servir
		}
	}
	return part
}

// juger dit le soir si l'objectif est atteint, ou s'il est trop tard. Cela n'arrive qu'une fois, et la partie peut continuer.
func (m *Monde) juger(c Catalogue) {
	o := m.Carte.Objectif
	if o == nil || m.Issue.Jour > 0 || m.Finie() {
		return
	}
	fait, voulu := m.Avancement()
	switch {
	case m.Jour >= o.Echeance:
		m.Issue = Issue{Jour: m.Jour, Fait: fait}
		m.noter("L'échéance est passée, l'objectif est manqué : %s.", o.Dire(c))
	case fait >= voulu:
		m.Issue = Issue{Jour: m.Jour, Fait: fait, Gagnee: true}
		m.noter("Objectif atteint : %s.", o.Dire(c))
	}
}

// BilanAttend dit si l'objectif vient de finir, et que le joueur n'a pas encore choisi de continuer.
func (m Monde) BilanAttend() bool { return m.Issue.Jour > 0 && !m.Issue.Lue }

// Continuer ferme le bilan, pour de bon : la suite est une partie libre.
func Continuer(avant Monde) (Monde, error) {
	if !avant.BilanAttend() {
		return avant, ErrBilan
	}
	m := avant.Copie()
	m.Issue.Lue = true
	return m, nil
}

// verifierObjectif refuse un objectif que personne ne pourrait atteindre, ou que la map décrit mal.
func (k Carte) verifierObjectif(c Catalogue, faute func(string, ...any)) {
	o := *k.Objectif
	utile := Objectif{But: o.But, Echeance: o.Echeance}
	var champs string
	switch o.But {
	case ButCaisse:
		utile.Montant, champs = o.Montant, "montant"
		if o.Montant <= 0 {
			faute("objectif : il faut un montant positif")
		}
	case ButPart:
		utile.Produit, utile.Part, utile.Villes, champs = o.Produit, o.Part, o.Villes, "produit, part, villes"
		if p, connu := c.Produit(o.Produit); !connu {
			faute("objectif : le produit %q n'existe pas", o.Produit)
		} else if p.Besoin == 0 {
			faute("objectif : personne n'achète %q", o.Produit)
		}
		if o.Part < 1 || o.Part > 99 {
			faute("objectif : la part va de 1 à 99 %%")
		}
		villes := 0
		for _, n := range k.Noeuds {
			if n.Genre == CentreVille && n.Apparait < o.Echeance {
				villes++
			}
		}
		if o.Villes < 1 {
			faute("objectif : il faut au moins une ville")
		} else if o.Villes > villes {
			faute("objectif : %d villes demandées, la map n'en a que %d avant l'échéance", o.Villes, villes)
		}
	case ButCommandes:
		utile.Nombre, champs = o.Nombre, "nombre"
		if o.Nombre < 1 {
			faute("objectif : il faut un nombre de commandes, d'au moins 1")
		}
	case ButDernier:
		if len(k.Maisons) < 2 {
			faute("objectif : il faut au moins un rival")
		}
	default:
		faute("objectif : le but %q n'existe pas (caisse, part_de_marche, commandes ou dernier_debout)", o.But)
		return
	}
	if o != utile {
		if champs != "" {
			champs += " et "
		}
		faute("objectif : pour le but %s, seulement %secheance", o.But, champs)
	}
	if o.Echeance < 3 { // le premier soir jugé est celui du jour 2
		faute("objectif : il faut une échéance, au jour 3 ou après")
	}
}
