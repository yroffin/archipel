// Package application contient les cas d'usage : la partie en cours, qui la regarde, et ce qu'on lui demande.
package application

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"sync"
	"time"

	"github.com/yroffin/archipel/internal/domaine"
)

const (
	// JourDure est la durée réelle d'un jour de jeu à la vitesse 1.
	JourDure = 2 * time.Second
	// joursParAppel évite un saut dans le temps après une mise en veille de l'ordinateur.
	joursParAppel = 5
)

// Vitesses donne les vitesses permises. 0 est la pause.
var Vitesses = []int{0, 1, 2, 5}

// ErrVitesse refuse une vitesse qui n'existe pas.
var ErrVitesse = errors.New("cette vitesse n'existe pas")

// Depot garde la partie entre deux lancements.
type Depot interface {
	Charger(ctx context.Context) (m domaine.Monde, trouve bool, err error)
	Sauver(ctx context.Context, m domaine.Monde) error
}

// MondeVivant est l'unique partie du serveur. Le temps n'avance que si une page la regarde.
type MondeVivant struct {
	depot      Depot
	catalogue  domaine.Catalogue
	graine     func() uint64
	sauvegarde sync.Mutex // une à la fois, prise avant mu

	mu      sync.Mutex
	monde   domaine.Monde
	vitesse int
	a       time.Time // heure réelle atteinte par le monde
	change  bool      // depuis la dernière sauvegarde
	pages   map[chan Etat]struct{}
}

// Reveiller reprend la partie enregistrée, ou en commence une. Elle est toujours en pause au début.
func Reveiller(ctx context.Context, depot Depot, c domaine.Catalogue, graine func() uint64) (*MondeVivant, error) {
	v := &MondeVivant{depot: depot, catalogue: c, graine: graine, pages: map[chan Etat]struct{}{}}
	m, trouve, err := depot.Charger(ctx)
	if err != nil {
		return nil, fmt.Errorf("charger la partie : %w", err)
	}
	if !trouve {
		m, v.change = domaine.NouveauMonde(c, graine()), true
	}
	v.monde = m
	return v, nil
}

// Avancer vit les jours dus à cette heure réelle.
func (v *MondeVivant) Avancer(maintenant time.Time) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.vitesse == 0 || len(v.pages) == 0 || v.a.IsZero() || v.monde.Finie() {
		v.a = maintenant
		return
	}
	jour := JourDure / time.Duration(v.vitesse)
	dus := int(maintenant.Sub(v.a) / jour)
	if dus < 0 || dus > joursParAppel { // horloge reculée, ou machine endormie
		v.a = maintenant
		return
	}
	for range dus {
		v.monde = domaine.Journee(v.catalogue, v.monde)
	}
	if dus > 0 {
		v.a = v.a.Add(time.Duration(dus) * jour)
		v.change = true
		v.publier()
	}
}

// publier remplace l'état qu'une page n'a pas encore lu : seul le dernier compte.
func (v *MondeVivant) publier() {
	etat := v.voir()
	for page := range v.pages {
		select {
		case <-page:
		default:
		}
		page <- etat
	}
}

// Suivre donne l'état actuel, puis chaque nouveau. Appeler arreter à la fin.
func (v *MondeVivant) Suivre() (etats <-chan Etat, arreter func()) {
	v.mu.Lock()
	defer v.mu.Unlock()
	page := make(chan Etat, 1)
	page <- v.voir()
	v.pages[page] = struct{}{}
	return page, func() {
		v.mu.Lock()
		defer v.mu.Unlock()
		delete(v.pages, page)
	}
}

// ChangerVitesse règle le temps. 0 met en pause.
func (v *MondeVivant) ChangerVitesse(vitesse int) error {
	if !slices.Contains(Vitesses, vitesse) {
		return ErrVitesse
	}
	v.mu.Lock()
	defer v.mu.Unlock()
	v.vitesse = vitesse
	v.a = time.Time{}
	v.publier()
	return nil
}

// FixerPrix change le prix d'une boutique du joueur.
func (v *MondeVivant) FixerPrix(batiment string, prix domaine.Centimes) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.FixerPrix(v.catalogue, m, batiment, prix)
	})
}

// Agrandir lance des travaux dans un bâtiment du joueur.
func (v *MondeVivant) Agrandir(batiment string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Agrandir(m, batiment) })
}

// Recommencer abandonne la partie pour une neuve, en pause.
func (v *MondeVivant) Recommencer() error {
	return v.ordonner(func(domaine.Monde) (domaine.Monde, error) {
		v.vitesse = 0
		return domaine.NouveauMonde(v.catalogue, v.graine()), nil
	})
}

func (v *MondeVivant) ordonner(ordre func(domaine.Monde) (domaine.Monde, error)) error {
	v.mu.Lock()
	defer v.mu.Unlock()
	m, err := ordre(v.monde)
	if err != nil {
		return err
	}
	v.monde, v.change = m, true
	v.publier()
	return nil
}

// Sauver enregistre la partie si elle a changé.
func (v *MondeVivant) Sauver(ctx context.Context) error {
	v.sauvegarde.Lock()
	defer v.sauvegarde.Unlock()
	v.mu.Lock()
	m, change := v.monde, v.change // Journee et les ordres ne modifient jamais un monde existant
	v.change = false
	v.mu.Unlock()
	if !change {
		return nil
	}
	if err := v.depot.Sauver(ctx, m); err != nil {
		v.mu.Lock()
		v.change = true
		v.mu.Unlock()
		return fmt.Errorf("enregistrer la partie : %w", err)
	}
	return nil
}
