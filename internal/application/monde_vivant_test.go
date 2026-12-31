package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yroffin/archipel/internal/domaine"
)

var essai = domaine.Catalogue{
	{Id: "ble", Nom: "Blé", Travail: 200},
	{Id: "pain", Nom: "Pain", Travail: 100, Recette: []domaine.Ingredient{{Produit: "ble", Quantite: 2}}, PrixReference: 800, Besoin: 1000},
}

type memoire struct {
	monde  domaine.Monde
	plein  bool
	panne  error
	nombre int
}

func (d *memoire) Charger(context.Context) (domaine.Monde, bool, error) { return d.monde, d.plein, nil }
func (d *memoire) Sauver(_ context.Context, m domaine.Monde) error {
	if d.panne != nil {
		return d.panne
	}
	d.monde, d.plein = m, true
	d.nombre++
	return nil
}

func ouvrir(t *testing.T, d *memoire) *MondeVivant {
	t.Helper()
	v, err := Reveiller(t.Context(), d, essai, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	return v
}

var midi = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func TestLeTempsAttendUnePageEtLaFinDeLaPause(t *testing.T) {
	v := ouvrir(t, &memoire{})
	jour := func() int { return v.monde.Jour }
	passer := func(debut time.Time) { v.Avancer(debut); v.Avancer(debut.Add(JourDure)) }
	if err := v.ChangerVitesse(1); err != nil {
		t.Fatal(err)
	}
	if passer(midi); jour() != 1 {
		t.Error("le temps avance sans page")
	}
	etats, arreter := v.Suivre()
	if passer(midi.Add(time.Hour)); jour() != 2 {
		t.Errorf("jour %d", jour())
	}
	if e := <-etats; e.Jour != 2 {
		t.Errorf("la page a reçu le jour %d", e.Jour)
	}
	if err := v.ChangerVitesse(0); err != nil {
		t.Fatal(err)
	}
	if passer(midi.Add(2 * time.Hour)); jour() != 2 {
		t.Error("le temps avance en pause")
	}
	_ = v.ChangerVitesse(1)
	arreter()
	if passer(midi.Add(3 * time.Hour)); jour() != 2 {
		t.Error("le temps avance après le départ de la page")
	}
	if err := v.ChangerVitesse(3); !errors.Is(err, ErrVitesse) {
		t.Errorf("vitesse 3 : %v", err)
	}
}

func TestUnOrdreEstObeiEnPauseEtEnregistre(t *testing.T) {
	d := &memoire{}
	v := ouvrir(t, d)
	if err := v.FixerPrix("joueur-boutique", 900); err != nil {
		t.Fatal(err)
	}
	d.panne = errors.New("disque plein")
	if err := v.Sauver(t.Context()); !errors.Is(err, d.panne) {
		t.Fatalf("panne cachée : %v", err)
	}
	d.panne = nil
	for range 2 {
		if err := v.Sauver(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if d.nombre != 1 {
		t.Errorf("%d sauvegardes", d.nombre)
	}
	if e := ouvrir(t, d).voir(); e.Maisons[0].Batiments[2].Etal.Prix != 900 {
		t.Error("le prix est perdu")
	}
}

func TestLesComptesDuRivalRestentSecrets(t *testing.T) {
	rival := ouvrir(t, &memoire{}).voir().Maisons[1]
	if rival.Comptes != nil || rival.Batiments[0].Details != nil || rival.Batiments[2].Etal == nil {
		t.Errorf("%+v", rival)
	}
}

func TestRecommencer(t *testing.T) {
	v := ouvrir(t, &memoire{})
	v.monde.Jour = 50
	_ = v.ChangerVitesse(5)
	if err := v.Recommencer(); err != nil {
		t.Fatal(err)
	}
	if e := v.voir(); e.Jour != 1 || e.Vitesse != 0 {
		t.Errorf("jour %d, vitesse %d", e.Jour, e.Vitesse)
	}
}
