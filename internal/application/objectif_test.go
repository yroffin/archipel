package application

import (
	"errors"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// viser donne un objectif à la partie.
func viser(v *MondeVivant, o domaine.Objectif) { v.monde.Carte.Objectif = &o }

func TestUnePartieLibreNAPasDObjectif(t *testing.T) {
	v := ouvrir(t, &memoire{})
	if o := v.voir("").Objectif; o != nil {
		t.Errorf("%+v", o)
	}
	if err := v.Continuer(); !errors.Is(err, domaine.ErrBilan) {
		t.Errorf("%v", err)
	}
}

func TestLObjectifDitOuOnEnEst(t *testing.T) {
	v := quartierDEssai(t)
	viser(v, domaine.Objectif{But: domaine.ButCaisse, Montant: domaine.Euros(1_000_000), Echeance: 365})
	caisse := int(v.joueur().Tresorerie)
	for _, ville := range []string{"", "v"} { // le même, vu de partout
		o := v.voir(ville).Objectif
		if o == nil || o.But != domaine.ButCaisse || o.Fait != caisse || o.Voulu != 100_000_000 || o.Jours != 363 || o.Issue != nil || o.Texte == "" {
			t.Errorf("depuis « %s » : %+v", ville, o)
		}
	}
}

// Le temps s'arrête sur le bilan, même au milieu de plusieurs jours dus, et reprend quand le joueur continue.
func TestLeTempsAttendDevantLeBilan(t *testing.T) {
	d := &memoire{}
	v := ouvrir(t, d)
	viser(v, domaine.Objectif{But: domaine.ButCaisse, Montant: domaine.Euros(1_000_000), Echeance: 3})
	_, arreter := v.Suivre("")
	defer arreter()
	_ = v.ChangerVitesse(1)
	v.Avancer(midi)
	v.Avancer(midi.Add(4 * JourDure))
	v.Avancer(midi.Add(8 * JourDure))
	o := v.voir("").Objectif
	if v.monde.Jour != 3 || o.Issue == nil || o.Issue.Jour != 3 || o.Issue.Gagnee || !o.Issue.Bilan {
		t.Fatalf("jour %d, %+v", v.monde.Jour, o.Issue)
	}
	if err := v.Sauver(t.Context()); err != nil {
		t.Fatal(err)
	}
	if o := ouvrir(t, d).voir("").Objectif; o == nil || o.Issue == nil || !o.Issue.Bilan {
		t.Errorf("rechargé avant d'avoir continué : %+v", o)
	}
	if err := v.Continuer(); err != nil {
		t.Fatal(err)
	}
	v.Avancer(midi.Add(9 * JourDure))
	if v.monde.Jour != 4 || v.voir("").Objectif.Issue.Bilan {
		t.Errorf("la suite : jour %d, %+v", v.monde.Jour, v.voir("").Objectif.Issue)
	}
	if err := v.Sauver(t.Context()); err != nil {
		t.Fatal(err)
	}
	if o := ouvrir(t, d).voir("").Objectif; o.Issue == nil || o.Issue.Bilan {
		t.Errorf("le bilan revient après un rechargement : %+v", o.Issue)
	}
}

// Une fois fini, l'objectif garde le chiffre de ce jour-là.
func TestLeBilanGardeLeChiffreDuJour(t *testing.T) {
	v := ouvrir(t, &memoire{})
	viser(v, domaine.Objectif{But: domaine.ButCaisse, Montant: 100, Echeance: 30})
	v.monde = domaine.Journee(v.catalogue, v.monde)
	fait := v.voir("").Objectif.Fait
	v.monde = domaine.Journee(v.catalogue, v.monde)
	if o := v.voir("").Objectif; !o.Issue.Gagnee || o.Issue.Jour != 2 || o.Fait != fait || int(v.joueur().Tresorerie) == fait {
		t.Errorf("%+v, %+v", o, o.Issue)
	}
}

func TestLeChoixDUneMapDitSonObjectif(t *testing.T) {
	v := ouvrir(t, &memoire{})
	avec := essais[0]
	avec.Carte.Objectif = &domaine.Objectif{But: domaine.ButCommandes, Nombre: 3, Echeance: 90}
	v.cartes = maps{avec, essais[0]}
	if c := v.VoirCartes(); c[0].Objectif != "livrer 3 commandes à temps, avant le jour 90" || c[1].Objectif != "" {
		t.Errorf("%+v", c)
	}
}
