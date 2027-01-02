package application

import (
	"encoding/json"
	"errors"
	"strings"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// enAffiche est le quartier d'essai à deux villes, avec de la publicité. Le concurrent ne vend qu'à V.
func enAffiche(t *testing.T) *MondeVivant {
	v := quartierAuLoin(t)
	v.catalogue.Publicite = domaine.Publicite{Gain: 400, Oubli: 150, DemiEffet: 1_000, Maximum: 10_000, Effet: 3}
	v.monde.Maisons[0].Tresorerie = 10_000_000
	return v
}

func TestLaNotorieteSeVoitDansSaVilleSansLesBudgets(t *testing.T) {
	v := enAffiche(t)
	v.monde.Villes[0].Notorietes[1].Budget = 777 // celui du concurrent
	if err := v.Promouvoir("v", 2_500); err != nil {
		t.Fatal(err)
	}
	e := v.voir("v")
	x := e.Villes[0]
	if len(x.Notorietes) != 2 || x.Notorietes[0].Teinte != "joueur" || x.Notorietes[0].Part != 0.2 || x.Notorietes[1].Teinte != "rival" || x.Notorietes[1].Part != 0.2 {
		t.Errorf("%+v", x.Notorietes)
	}
	if p := x.Publicite; p == nil || *p != (VuePublicite{Budget: 2_500, Maximum: 10_000, Reputation: 0.3, Moyenne: 0.5, Nuit: true}) {
		t.Errorf("%+v", p)
	}
	if texte, err := json.Marshal(e); err != nil || strings.Contains(string(texte), ":777") {
		t.Errorf("le budget du concurrent part vers la page, %v", err)
	}
	if w := v.voir("w").Villes[0]; len(w.Notorietes) != 1 || w.Publicite == nil || w.Publicite.Budget != 0 {
		t.Errorf("à W : %+v, %+v", w.Notorietes, w.Publicite)
	}
	for _, y := range v.voir("").Villes {
		if y.Notorietes == nil || len(y.Notorietes) != 0 || y.Publicite != nil {
			t.Errorf("sur la carte : %+v", y)
		}
	}
}

func TestUnePubliciteSeChiffreAvantDeSePayer(t *testing.T) {
	v := enAffiche(t)
	rien, err := v.ChiffrerPublicite("v", 0)
	if err != nil || rien.Part != 0.2 || rien.Alors >= rien.Part || rien.ATerme != 0 || rien.Jours != 30 {
		t.Errorf("sans budget : %+v, %v", rien, err)
	}
	o, err := v.ChiffrerPublicite("v", 2_500)
	if err != nil || o.Alors <= o.Part || o.ATerme <= o.Alors || o.ATerme >= 1 {
		t.Errorf("%+v, %v", o, err)
	}
	if v.voir("v").Villes[0].Publicite.Budget != 0 {
		t.Error("chiffrer a changé le budget")
	}
	if _, err := v.ChiffrerPublicite("v", 10_001); !errors.Is(err, domaine.ErrBudget) {
		t.Error(err)
	}
	if _, err := v.ChiffrerPublicite("lune", 10); !errors.Is(err, domaine.ErrInconnu) {
		t.Error(err)
	}
	if err := v.Promouvoir("v", 2_500); err != nil {
		t.Fatal(err)
	}
	vivre(v, 30) // la prévision est celle que suit la partie
	if n := v.voir("v").Villes[0].Notorietes[0].Part; n != o.Alors {
		t.Errorf("prévu %v, obtenu %v", o.Alors, n)
	}
	total := domaine.Centimes(0)
	for _, x := range v.voir("").Maisons[0].Comptes.Bilan.Villes {
		total += x.Publicite
	}
	if b := v.voir("").Maisons[0].Comptes.Bilan; total != 30*2_500 || b.Total.Publicite != total {
		t.Errorf("les comptes : %v, %+v", total, b.Total)
	}
}
