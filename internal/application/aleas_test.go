package application

import (
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

func TestUneVilleCompteLesJoursDeSesEvenements(t *testing.T) {
	v := quartierDEssai(t)
	v.monde.Jour = 10
	v.monde.Aleas = []domaine.Alea{
		{Sorte: domaine.Foire, Ville: "v", Famille: domaine.Alimentation, Effet: 200, Debut: 12, Fin: 21},
		{Sorte: domaine.Mode, Produit: "gateau", Effet: 150, Debut: 5, Fin: 34},
		{Sorte: domaine.Canicule, Ville: "w", Genre: domaine.Ferme, Effet: 60, Debut: 10, Fin: 10},
	}
	carte, ici, ailleurs := v.voir(""), v.voir("v"), v.voir("w")
	if len(carte.Evenements) != 3 || len(ici.Evenements) != 2 || len(ailleurs.Evenements) != 2 {
		t.Fatalf("%d sur la carte, %d et %d dans les villes", len(carte.Evenements), len(ici.Evenements), len(ailleurs.Evenements))
	}
	mode, foire, canicule := ici.Evenements[0], ici.Evenements[1], ailleurs.Evenements[1]
	if foire.Commence || foire.Jours != 2 || foire.Effet != 100 || *foire.Famille != domaine.Alimentation || foire.NomVille != "V" || foire.Genre != nil {
		t.Errorf("foire : %+v", foire)
	}
	if !mode.Commence || mode.Jours != 24 || mode.Produit != "Gâteau" || mode.Ville != "" || mode.Famille != nil {
		t.Errorf("mode : %+v", mode)
	}
	if !canicule.Commence || canicule.Jours != 0 || canicule.Effet != -40 || *canicule.Genre != domaine.Ferme {
		t.Errorf("canicule : %+v", canicule)
	}
	if a, b := carte.Villes[0].Evenement, carte.Villes[1].Evenement; a == nil || *a != domaine.Foire || b == nil || *b != domaine.Canicule {
		t.Errorf("repères : %v et %v", a, b)
	}
	// La mode compte déjà, la foire pas encore.
	for _, attendu := range []struct {
		jour         int
		pain, gateau float64
	}{{10, 1000, 60}, {12, 2000, 120}} {
		v.monde.Jour = attendu.jour
		b := v.voir("v").Villes[0].Besoins
		if b[0].Quantite != attendu.pain || b[0].Habituel != 1000 || b[1].Quantite != attendu.gateau || b[1].Habituel != 40 {
			t.Errorf("jour %d : %+v", attendu.jour, b)
		}
	}
}

func TestUnBatimentEnPanneDitQuandIlReprend(t *testing.T) {
	v := quartierDEssai(t)
	v.monde.Aleas = []domaine.Alea{{Sorte: domaine.EnPanne, Ville: "v", Genre: domaine.Ferme, Effet: 0, Debut: 1, Fin: 5}}
	regler(v, "ferme", func(b *domaine.Batiment) { b.Etat = domaine.Panne })
	for _, b := range v.voir("v").Maisons[0].Batiments {
		if voulu := map[string]int{"ferme": 6}[b.Id]; b.Details.Reprise != voulu {
			t.Errorf("%s reprend le jour %d au lieu de %d", b.Id, b.Details.Reprise, voulu)
		}
	}
	if m := v.voir("v").Chaines[0].Maillons[0]; m.Etat != domaine.Panne {
		t.Errorf("dans la chaîne, la ferme est %q", m.Etat)
	}
}
