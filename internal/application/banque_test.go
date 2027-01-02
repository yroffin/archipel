package application

import (
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// avecBanque ouvre l'essai, avec une banque et de quoi payer.
func avecBanque(t *testing.T) *MondeVivant {
	v := ouvrir(t, &memoire{})
	v.catalogue.Banque = domaine.Banque{Durees: []int{1, 2}, Minimum: 100_000, Revente: 100, Resultat: 100, TauxMin: 600, TauxMax: 1800, TauxDecouvert: 3600}
	v.monde.Maisons[0].Tresorerie = 20_000_000
	return v
}

func TestLaBanqueMontreCeQuiEstDuEtCeQuiRestePossible(t *testing.T) {
	v := avecBanque(t)
	depart := v.voir("").Banque
	if depart.Emprunts == nil || depart.Dette != 0 || depart.Libre < 200_000 || depart.Plafond != depart.Revente || depart.Jours != 90 || len(depart.Durees) != 2 {
		t.Fatalf("le premier jour : %+v", depart)
	}
	offre, err := v.ChiffrerEmprunt(200_000, 1)
	if err != nil {
		t.Fatal(err)
	}
	if v.voir("").Banque.Dette != 0 {
		t.Error("chiffrer a signé")
	}
	if err := v.Emprunter(200_000, 1); err != nil {
		t.Fatal(err)
	}
	b := v.voir("").Banque
	e := b.Emprunts[0]
	var capital, interets domaine.Centimes
	for _, x := range e.Echeances {
		capital += x.Capital
		interets += x.Interets
	}
	if b.Dette != 200_000 || b.Libre >= depart.Libre || len(e.Echeances) != 12 || capital != 200_000 || interets != offre.Interets || e.Taux != offre.Taux || e.Mensualite != offre.Mensualite ||
		e.Echeances[0].Jour != offre.Premiere || offre.Mois != 12 {
		t.Errorf("signé : %+v ; proposé : %+v", b, offre)
	}
	if e.Solde != 200_000 || e.Epargne != interets || !e.PeutSolder {
		t.Errorf("à solder le jour même : %+v", e)
	}
	vivre(v, 40)
	e = v.voir("").Banque.Emprunts[0]
	courus := e.Solde - e.Reste
	if e.Payees != 1 || courus <= 0 || e.Reste != e.Echeances[0].Reste || e.Epargne != interets-e.Echeances[0].Interets-courus {
		t.Errorf("après une échéance et dix jours : %+v", e)
	}
	v.monde.Maisons[0].Tresorerie = e.Solde - 1
	if v.voir("").Banque.Emprunts[0].PeutSolder {
		t.Error("la caisse ne suffit pas à solder")
	}
	v.monde.Maisons[0].Tresorerie = e.Solde
	if err := v.Rembourser(e.Numero); err != nil {
		t.Fatal(err)
	}
	if b := v.voir("").Banque; b.Dette != 0 || len(b.Emprunts) != 0 || v.monde.Maisons[0].Tresorerie != 0 {
		t.Errorf("soldé : %+v", b)
	}
	if _, err := v.ChiffrerEmprunt(1, 1); err == nil {
		t.Error("un centime a été chiffré")
	}
}

// Les intérêts ne sont à aucune ville ni à aucun produit, mais les deux vues gardent le même total. Ce qui est emprunté reste à part.
func TestLesInteretsSontDansLesDeuxTotaux(t *testing.T) {
	v := avecBanque(t)
	if err := v.Emprunter(200_000, 1); err != nil {
		t.Fatal(err)
	}
	if b := v.voir("").Maisons[0].Comptes.Bilan; b.Emprunte != 200_000 || b.Investi != 0 {
		t.Errorf("le soir de la signature : %+v", b)
	}
	vivre(v, 30)
	e := v.voir("").Banque.Emprunts[0].Echeances[0]
	b := v.voir("").Maisons[0].Comptes.Bilan
	var villes domaine.Centimes
	for _, x := range b.Villes {
		villes += x.Resultat
	}
	if b.Interets != e.Interets || b.Interets == 0 || b.Emprunte != 200_000-e.Capital || b.Total.Resultat != villes-b.Interets || b.ParProduit.Total.Resultat != b.Total.Resultat {
		t.Errorf("les villes font %v ; %+v", villes, b)
	}
	produits := b.ParProduit.NonAttribue.Resultat
	for _, p := range b.ParProduit.Produits {
		produits += p.Resultat
	}
	if produits != b.Total.Resultat {
		t.Errorf("les produits font %v, le total %v", produits, b.Total.Resultat)
	}
}
