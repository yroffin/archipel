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

// Cartes donne les maps, relues à chaque appel.
type Cartes interface{ Lister() []CarteLue }

// CarteLue est une map, ou ce qui ne va pas dans son fichier.
type CarteLue struct {
	Carte  domaine.Carte
	Erreur error
}

// cartePremiere est celle de la toute première partie.
const cartePremiere = "trois-villes"

// ErrCarte refuse une map qui n'existe pas.
var ErrCarte = errors.New("cette map n'existe pas")

// MondeVivant est l'unique partie du serveur. Le temps n'avance que si une page la regarde.
type MondeVivant struct {
	depot      Depot
	catalogue  domaine.Catalogue
	cartes     Cartes
	graine     func() uint64
	sauvegarde sync.Mutex // une à la fois, prise avant mu

	mu      sync.Mutex
	monde   domaine.Monde
	vitesse int
	a       time.Time            // heure réelle atteinte par le monde
	change  bool                 // depuis la dernière sauvegarde
	pages   map[chan Etat]string // la ville que chacune regarde, ou rien
}

// Reveiller reprend la partie enregistrée, ou en commence une. Elle est toujours en pause au début.
func Reveiller(ctx context.Context, depot Depot, c domaine.Catalogue, cartes Cartes, graine func() uint64) (*MondeVivant, error) {
	v := &MondeVivant{depot: depot, catalogue: c, cartes: cartes, graine: graine, pages: map[chan Etat]string{}}
	m, trouve, err := depot.Charger(ctx)
	if err != nil {
		return nil, fmt.Errorf("charger la partie : %w", err)
	}
	if !trouve || m.Carte.Id == "" { // une partie d'avant les maps se jouait sur la première
		k, err := v.carte(cartePremiere)
		if err != nil {
			return nil, err
		}
		if trouve {
			m = domaine.Reprendre(c, m, k)
		} else {
			m = domaine.NouveauMonde(c, k, graine())
		}
		v.change = true
	}
	if r := v.reliefArrive(m.Carte); r != nil {
		m.Carte.Relief, v.change = r, true
	}
	v.monde = m.Estimer(c)
	return v, nil
}

// reliefArrive donne le relief que la map a reçu depuis le début de la partie. Il ne va qu'à des terres restées les mêmes.
func (v *MondeVivant) reliefArrive(k domaine.Carte) *domaine.Relief {
	if k.Relief != nil || len(k.Fond) == 0 {
		return nil
	}
	actuelle, err := v.carte(k.Id)
	if err != nil || !slices.EqualFunc(k.Fond, actuelle.Fond, slices.Equal[domaine.Contour]) {
		return nil
	}
	return actuelle.Relief
}

// Avancer vit les jours dus à cette heure réelle.
func (v *MondeVivant) Avancer(maintenant time.Time) {
	v.mu.Lock()
	defer v.mu.Unlock()
	if v.vitesse == 0 || len(v.pages) == 0 || v.a.IsZero() || v.monde.Finie() || v.monde.BilanAttend() {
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
		if v.monde.BilanAttend() { // le temps attend le joueur, le jour même où l'objectif finit
			break
		}
	}
	if dus > 0 {
		v.a = v.a.Add(time.Duration(dus) * jour)
		v.change = true
		v.publier()
	}
}

// publier remplace l'état qu'une page n'a pas encore lu : seul le dernier compte.
func (v *MondeVivant) publier() {
	for page, ville := range v.pages {
		select {
		case <-page:
		default:
		}
		page <- v.voir(ville)
	}
}

// Suivre donne l'état actuel, puis chaque nouveau, vus d'une ville ou de la carte si ville est vide. Appeler arreter à la fin.
func (v *MondeVivant) Suivre(ville string) (etats <-chan Etat, arreter func()) {
	v.mu.Lock()
	defer v.mu.Unlock()
	page := make(chan Etat, 1)
	page <- v.voir(ville)
	v.pages[page] = ville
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

// FixerPrix change le prix d'un produit dans une boutique du joueur.
func (v *MondeVivant) FixerPrix(batiment, produit string, prix domaine.Centimes) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.FixerPrix(v.catalogue, m, batiment, produit, prix)
	})
}

// Agrandir lance des travaux dans un bâtiment du joueur.
func (v *MondeVivant) Agrandir(batiment string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Agrandir(v.catalogue, m, batiment) })
}

// Acheter construit sur un terrain dont la map fixe l'usage.
func (v *MondeVivant) Acheter(noeud string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Acheter(v.catalogue, m, noeud) })
}

// Construire fait de même sur un terrain libre.
func (v *MondeVivant) Construire(noeud string, genre domaine.Genre, produits []string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.Construire(v.catalogue, m, noeud, genre, produits)
	})
}

// Deviser donne le devis d'un usage choisi sur un terrain libre, sans rien construire.
func (v *MondeVivant) Deviser(noeud string, genre domaine.Genre, produits []string) (VueDevis, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	for _, n := range v.monde.Terrains(v.catalogue) {
		if n.Id != noeud {
			continue
		}
		choix, err := n.Choisir(v.catalogue, genre, produits)
		if err != nil {
			return VueDevis{}, err
		}
		return v.deviserTerrain(choix), nil
	}
	return VueDevis{}, domaine.ErrTerrain
}

// Relier rétablit ou coupe un lien entre deux bâtiments du joueur.
func (v *MondeVivant) Relier(de, a string, ouvert bool) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Relier(m, de, a, ouvert) })
}

// Prioriser choisit l'atelier qu'un bâtiment du joueur livre d'abord, ou aucun.
func (v *MondeVivant) Prioriser(de, a string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Prioriser(m, de, a) })
}

// ChangerProduit transforme une ferme ou un atelier du joueur.
func (v *MondeVivant) ChangerProduit(batiment, produit string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.ChangerProduit(v.catalogue, m, batiment, produit)
	})
}

// ChangerRayon ajoute ou retire un produit dans une boutique du joueur.
func (v *MondeVivant) ChangerRayon(batiment, produit string, ouvert bool) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		if ouvert {
			return domaine.AjouterRayon(v.catalogue, m, batiment, produit)
		}
		return domaine.RetirerRayon(v.catalogue, m, batiment, produit)
	})
}

// Continuer ferme le bilan de l'objectif. Le temps reprend à la vitesse d'avant.
func (v *MondeVivant) Continuer() error { return v.ordonner(domaine.Continuer) }

// Revendre vend un bâtiment du joueur.
func (v *MondeVivant) Revendre(batiment string) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Revendre(v.catalogue, m, batiment) })
}

func (v *MondeVivant) carte(id string) (domaine.Carte, error) {
	for _, l := range v.cartes.Lister() {
		if l.Carte.Id == id {
			if l.Erreur != nil {
				return domaine.Carte{}, fmt.Errorf("map %s : %w", id, l.Erreur)
			}
			return l.Carte, nil
		}
	}
	return domaine.Carte{}, ErrCarte
}

// Recommencer abandonne la partie pour une neuve sur cette map, en pause.
func (v *MondeVivant) Recommencer(carte string) error {
	k, err := v.carte(carte)
	if err != nil {
		return err
	}
	return v.ordonner(func(domaine.Monde) (domaine.Monde, error) {
		v.vitesse = 0
		return domaine.NouveauMonde(v.catalogue, k, v.graine()), nil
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
