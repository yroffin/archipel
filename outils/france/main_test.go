package main

import (
	"maps"
	"math"
	"slices"
	"testing"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
	"github.com/yroffin/archipel/internal/infrastructure/catalogue"
)

func commune(nom, departement string, population int, lon, lat float64) ville {
	v := ville{Nom: nom, Code: nom, Departement: departement, Population: population}
	v.Centre.Coordinates = [2]float64{lon, lat}
	return v
}

func TestChoisirSauteLesVillesTropProches(t *testing.T) {
	villes := choisir([]ville{
		commune("Petite", "36", 5_000, 2.5, 46.5), commune("Banlieue", "92", 90_000, 2.24, 48.84), commune("Outre-mer", "974", 150_000, 55.5, -21),
		commune("Capitale", "75", 2_000_000, 2.35, 48.86), commune("Lointaine", "13", 800_000, 5.4, 43.3),
	}, 3, 60)
	if len(villes) != 3 || villes[0].Nom != "Capitale" || villes[1].Nom != "Lointaine" || villes[2].Nom != "Petite" {
		t.Fatalf("%+v", villes)
	}
	if p := villes[2]; p.x != 0 || p.z != 0 || villes[0].z > 0 || villes[1].x < 0 {
		t.Errorf("mal placées : %+v", villes)
	}
}

func TestLaMapEcriteEstJouable(t *testing.T) {
	produits, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	villes := choisir([]ville{commune("L'Île-d'Été", "75", 2_000_000, 2.35, 48.86), commune("Tours", "37", 140_000, 0.7, 47.4)}, 2, 60)
	for _, boutiques := range []int{6, 10, len(quartiers)} {
		k, err := catalogue.LireCarte(rediger(villes, [][]point{{{0, 0}, {9, 0}, {0, 9}}}, boutiques, []string{"Tours"}, "essai", relief{cadre: cadre{-1, -1, 10, 10}, hauteur: 3}, produits), "essai", produits)
		if err != nil {
			t.Fatal(err)
		}
		if !k.DeuxNiveaux() || len(k.Fond) != 1 || k.Relief.Image != "essai-satellite.jpg" || k.Relief.Sud != 10 || k.Noeud("l-ile-d-ete").Habitants <= k.Noeud("tours").Habitants {
			t.Errorf("%d boutiques : %+v", boutiques, k.Relief)
		}
		if n := k.Noeud("tours"); k.KmParUnite != kmParUnite || k.Bonus(k.Noeud("tours-boutique-1"), "raisin") != terres["Tours"]["raisin"] || len(k.Noeud("l-ile-d-ete").Recoltes) != 0 {
			t.Errorf("échelle %v, Tours : %+v", k.KmParUnite, n.Recoltes)
		}
		if d := k.Distance("tours", "l-ile-d-ete"); d < 190 || d > 220 {
			t.Errorf("%d km entre Tours et Paris", d)
		}
		parVille, libres := map[string]int{}, map[string]int{}
		for _, n := range k.Noeuds {
			if n.Genre == domaine.Boutique {
				parVille[n.Ville]++
			}
			if n.Genre == domaine.Libre {
				libres[n.Ville]++
			}
		}
		for _, ville := range []string{"tours", "l-ile-d-ete"} { // une chaîne sur les boutiques demandées laisse ses places libres
			if parVille[ville] != boutiques-1 || libres[ville] < 3 {
				t.Errorf("%d chaînes demandées à %s : %d boutiques et %d terrains libres", boutiques, ville, parVille[ville], libres[ville])
			}
		}
	}
}

// Les rivaux et les terrains se partagent les chaînes, et chaque produit d'une maison a de quoi être fabriqué chez elle. Celles de la grande industrie ne sont
// qu'aux rivaux, là où est leur matière.
func TestLesChainesSePartagentLesVilles(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	rivaux, terrains := map[string]map[string]bool{}, map[string]int{}
	for rang := range 13 { // autant que de chaînes qui tournent
		for _, cas := range []struct {
			chezSoi bool
			ici     []chaine
		}{{chezSoi: true}, {}, {ici: bassins["Bordeaux"].chaines}, {ici: bassins["Metz"].chaines}, {ici: bassins["Clermont-Ferrand"].chaines}, {ici: bassins["Avignon"].chaines},
			{ici: bassins["Brest"].chaines}, {ici: bassins["Strasbourg"].chaines}} {
			fabrique := map[string]bool{}
			tous := partager(rang, 60_000, 10, cas.chezSoi, cas.ici, grands, c)
			for _, q := range tous {
				fabrique[q.proprietaire()+q.dernier.produit] = true
				if q.libre {
					continue
				}
				if q.maison == "" {
					terrains[q.dernier.produit]++
				} else if q.maison != "joueur" {
					if rivaux[q.dernier.produit] == nil {
						rivaux[q.dernier.produit] = map[string]bool{}
					}
					rivaux[q.dernier.produit][q.maison] = true
				}
			}
			for _, q := range tous {
				for _, r := range q.rayons {
					if !fabrique[q.proprietaire()+r] {
						t.Errorf("ville %d : %s vend %s sans le fabriquer", rang, q.proprietaire(), r)
					}
				}
			}
		}
	}
	for _, p := range []string{"pain", "fromage", "brioche", "vin", "manteau", "vaisselle", "carafe", "confiture", "biscuit", "soupe", "meuble", "fauteuil", "chaussures", "livre"} {
		if len(rivaux[p]) != 2 || terrains[p] == 0 {
			t.Errorf("%s : %v, %d terrains", p, rivaux[p], terrains[p])
		}
	}
	for _, p := range []string{"jouet", "outils", "lampe", "radio", "telephone", "frigo", "velo", "voiture"} {
		if len(rivaux[p]) != 2 {
			t.Errorf("%s : %v", p, rivaux[p])
		}
	}
}

// Chaque ville d'une matière rare en a un gisement à vendre, limité, et un concurrent au moins l'exploite. L'électrique n'est qu'à un seul des deux, et l'autre
// se sert aussi du bassin. La map reste jouable avec moins ou plus de chaînes, même
// quand le joueur commence dans l'une d'elles.
func TestLesMatieresRaresOntLeursVilles(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	parMatiere := map[string]int{}
	var communes []ville
	for i, nom := range slices.Sorted(maps.Keys(bassins)) {
		communes = append(communes, commune(nom, "75", 900_000-i*50_000, -7+float64(i), 47))
		for _, matiere := range bassins[nom].rares {
			parMatiere[matiere]++
		}
	}
	for _, p := range c.Produits {
		if p.Rare != (parMatiere[p.Id] > 0) || parMatiere[p.Id] > 6 {
			t.Errorf("%s : rare %v, dans %d villes", p.Id, p.Rare, parMatiere[p.Id])
		}
	}
	if parMatiere["lithium"] > 3 {
		t.Errorf("du lithium dans %d villes", parMatiere["lithium"])
	}
	villes := choisir(communes, len(communes), 60)
	for boutiques := 6; boutiques <= len(quartiers); boutiques++ {
		k, err := catalogue.LireCarte(rediger(villes, [][]point{{{0, 0}, {9, 0}, {0, 9}}}, boutiques, []string{villes[0].Nom}, "essai", relief{cadre: cadre{-1, -1, 10, 10}, hauteur: 3}, c), "essai", c)
		if err != nil {
			t.Fatalf("%d boutiques : %v", boutiques, err)
		}
		for i, v := range villes {
			auBassin := map[string]bool{}
			for _, matiere := range bassins[v.Nom].rares {
				aVendre, tenus := 0, map[string]bool{}
				for _, n := range k.Noeuds {
					if n.Ville != identifiant(v.Nom) || n.Produit != matiere {
						continue
					}
					if n.AVendre > 0 && n.Gisement > 0 {
						aVendre++
					} else {
						tenus[n.Maison] = true
					}
				}
				maps.Copy(auBassin, tenus)
				if aVendre != 1 || (boutiques == 10 && i > 0 && (len(tenus) == 0 || (matiere == "cuivre" && len(tenus) != 1))) {
					t.Errorf("%d boutiques, %s, %s : %d à vendre, exploité par %v", boutiques, v.Nom, matiere, aVendre, tenus)
				}
			}
			if boutiques == 10 && i > 0 && len(auBassin) != 2 {
				t.Errorf("%s : le bassin n'est qu'à %v", v.Nom, auBassin)
			}
		}
	}
}

// Une chaîne peut prendre ce qui lui manque à une autre de la même maison. Dans la map publiée, chaque atelier d'un concurrent reçoit de chez lui tous ses ingrédients.
func TestChaqueAtelierDUnRivalEstServi(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	source, err := cartes.Fichiers.ReadFile("france.yaml")
	if err != nil {
		t.Fatal(err)
	}
	k, err := catalogue.LireCarte(source, "france", c)
	if err != nil {
		t.Fatal(err)
	}
	recus, ateliers := map[string][]string{}, 0
	for _, l := range k.Liens {
		if de, a := k.Noeud(l.De), k.Noeud(l.A); de.Maison == a.Maison {
			recus[a.Id] = append(recus[a.Id], de.Produit)
		}
	}
	for _, n := range k.Noeuds {
		if n.Genre != domaine.Atelier || n.Maison == "" {
			continue
		}
		ateliers++
		p, _ := c.Produit(n.Produit)
		for _, i := range p.Recette {
			if !slices.Contains(recus[n.Id], i.Produit) {
				t.Errorf("%s ne reçoit pas de %s", n.Id, i.Produit)
			}
		}
	}
	if ateliers < 200 {
		t.Errorf("seulement %d ateliers", ateliers)
	}
}

// Quelle que soit la place d'une ville dans la rotation, ses chaînes et ses gisements tiennent sur son plateau.
func TestChaqueVilleASesGisements(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	var communes []ville
	var noms []string // toute la rotation des chaînes, puis des villes de départ
	for i := range 19 {
		noms = append(noms, string(rune('A'+i)))
	}
	for i, nom := range noms {
		communes = append(communes, commune(nom, "75", 900_000-i*50_000, -7+float64(i), 47))
	}
	for boutiques := 6; boutiques <= len(quartiers); boutiques++ {
		villes := choisir(communes, len(noms), 60)
		k, err := catalogue.LireCarte(rediger(villes, [][]point{{{0, 0}, {9, 0}, {0, 9}}}, boutiques, noms[13:], "essai", relief{cadre: cadre{-1, -1, 10, 10}, hauteur: 3}, c), "essai", c)
		if err != nil {
			t.Fatalf("%d boutiques : %v", boutiques, err)
		}
		aVendre := map[string]map[string]bool{}
		for _, n := range k.Noeuds {
			if n.Genre != domaine.Extraction {
				continue
			}
			if (n.AVendre > 0) != (n.Gisement > 0) {
				t.Errorf("%s : à vendre %v, gisement %d", n.Id, n.AVendre, n.Gisement)
			}
			if n.AVendre > 0 {
				if aVendre[n.Ville] == nil {
					aVendre[n.Ville] = map[string]bool{}
				}
				aVendre[n.Ville][n.Produit] = true
			}
		}
		for i, v := range villes {
			if ici := aVendre[identifiant(v.Nom)]; !ici["gaz"] || len(ici) < 2 || (i >= 13 && len(ici) != 3) {
				t.Errorf("%s : %v", v.Nom, ici)
			}
		}
	}
}

// Un produit mal écrit ne se verrait que le jour où sa ville est choisie.
func TestLesBonnesTerresExistent(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	for ville, bonus := range terres {
		for produit, n := range bonus {
			if !c.PeutFaire(domaine.Ferme, produit) || n < 1 || n > domaine.BonusMax {
				t.Errorf("%s : %s, %d %%", ville, produit, n)
			}
		}
	}
}

// Le joueur commence sans choisir ses fermes : un bonus sur ce qu'elles font déjà lui coûterait un surplus qu'il ne vend pas. La map publiée et ce que
// l'outil écrirait sont vérifiés tous les deux.
func TestLesVillesDeDepartNOntPasDeBonusSurCeQuiSYFait(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	source, err := cartes.Fichiers.ReadFile("france.yaml")
	if err != nil {
		t.Fatal(err)
	}
	k, err := catalogue.LireCarte(source, "france", c)
	if err != nil {
		t.Fatal(err)
	}
	fermes := 0
	for _, n := range k.Noeuds {
		if n.Maison != "joueur" || n.Genre != domaine.Ferme {
			continue
		}
		fermes++
		ville := k.Noeud(n.Ville).Nom
		if publie, ecrit := k.Bonus(n, n.Produit), terres[ville][n.Produit]; publie != 0 || ecrit != 0 {
			t.Errorf("%s, %s : %d %% dans la map, %d %% dans l'outil", ville, n.Produit, publie, ecrit)
		}
	}
	if fermes == 0 {
		t.Error("aucune ferme de départ")
	}
}

func TestSimplifierGardeLesCaps(t *testing.T) {
	ligne := simplifier([]point{{0, 0}, {1, detail / 2}, {2, 0}, {3, 4}, {4, 0}})
	if len(ligne) != 4 || math.Abs(ligne[2][1]-4) > 0 {
		t.Errorf("%v", ligne)
	}
}

// Une petite maison tient la place d'un des deux grands dans ses villes, et n'est nulle part ailleurs. Une map où aucune de ses villes n'est choisie ne la nomme pas.
func TestLesPetitesMaisonsTiennentLeursVilles(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	ecrire := func(noms ...string) domaine.Carte {
		var communes []ville
		for i, nom := range noms {
			communes = append(communes, commune(nom, "75", 900_000-i*50_000, -7+float64(i), 47))
		}
		villes := choisir(communes, len(communes), 60)
		k, err := catalogue.LireCarte(rediger(villes, [][]point{{{0, 0}, {9, 0}, {0, 9}}}, 10, noms[:1], "essai", relief{cadre: cadre{-1, -1, 10, 10}, hauteur: 3}, c), "essai", c)
		if err != nil {
			t.Fatal(err)
		}
		return k
	}
	noms := append([]string{"Tours", "Dijon"}, slices.Sorted(maps.Keys(petits))...)
	k := ecrire(noms...)
	if len(k.Maisons) != 1+len(concurrents) {
		t.Fatalf("%+v", k.Maisons)
	}
	tenues := map[string]map[string]bool{}
	for _, n := range k.Noeuds {
		if n.Maison != "" && n.Maison != "joueur" {
			if tenues[n.Ville] == nil {
				tenues[n.Ville] = map[string]bool{}
			}
			tenues[n.Ville][n.Maison] = true
		}
	}
	for _, nom := range noms {
		ici := chez(nom)
		if got := slices.Sorted(maps.Keys(tenues[identifiant(nom)])); !slices.Equal(got, slices.Sorted(slices.Values(ici[:]))) {
			t.Errorf("%s est à %v, attendu %v", nom, got, ici)
		}
	}
	for nom, ici := range petits {
		if slices.Contains(grands[:], ici[0]) == slices.Contains(grands[:], ici[1]) {
			t.Errorf("%s : un grand et un petit, et non %v", nom, ici)
		}
	}
	for _, x := range k.Maisons[1:] {
		if i := slices.IndexFunc(concurrents, func(y concurrent) bool { return y.id == x.Id }); i < 0 || concurrents[i].nom != x.Nom || concurrents[i].caractere != string(x.Caractere) || x.Tresorerie <= 0 {
			t.Errorf("%+v", x)
		}
	}
	if k := ecrire("Tours", "Dijon"); len(k.Maisons) != 3 {
		t.Errorf("sans leurs villes : %+v", k.Maisons)
	}
}
