package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// fouille ajoute le sable, l'argile, le gaz et la vaisselle.
var fouille = Catalogue{Produits: append(slices.Clone(varie.Produits),
	Produit{Id: "sable", Nom: "Sable", Travail: Euros(1), Site: "Carrière"},
	Produit{Id: "argile", Nom: "Argile", Travail: Euros(1), Site: "Carrière"},
	Produit{Id: "gaz", Nom: "Gaz", Travail: Euros(1), Site: "Puits"},
	Produit{Id: "vaisselle", Nom: "Vaisselle", Travail: Euros(1), Recette: []Ingredient{{"argile", 2}, {"gaz", 1}}, PrixReference: Euros(8), Besoin: 250, Regard: RegardPrix, Famille: Alimentation},
), Batiments: essai.Batiments, Caracteres: essai.Caracteres}

// bassin donne au joueur une poterie, sa carrière de tant d'argile et un puits sans fin, à côté d'une ferme. Un puits est à vendre.
func bassin(argile int) Carte {
	return Carte{Id: "bassin", Nom: "Bassin",
		Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(900_000), ""}},
		Noeuds: []Noeud{
			{Id: "ville", Genre: CentreVille, Nom: "Ville", Habitants: 4000},
			{Id: "argile", Genre: Extraction, Maison: "joueur", Produit: "argile", Gisement: argile},
			{Id: "gaz", Genre: Extraction, Maison: "joueur", Produit: "gaz"},
			{Id: "ble", Genre: Ferme, Maison: "joueur", Produit: "ble"},
			{Id: "poterie", Genre: Atelier, Maison: "joueur", Produit: "vaisselle"},
			{Id: "boutique", Genre: Boutique, Maison: "joueur", Produit: "vaisselle"},
			{Id: "puits", Genre: Extraction, Produit: "gaz", AVendre: Euros(8_000), Gisement: 50_000},
			{Id: "quai", Genre: Libre, AVendre: Euros(6_000)},
		},
		Liens: []Lien{{De: "argile", A: "poterie"}, {De: "gaz", A: "poterie"}, {De: "poterie", A: "boutique"}, {"boutique", "ville", 1}, {"quai", "ville", 1}},
	}.Disposer()
}

func creuser(m Monde, jours int) Monde {
	for range jours {
		m = Journee(fouille, m)
	}
	return m
}

func reste(m Monde, id string) int {
	r, _ := m.Reste(m.Carte.Noeud(id))
	return r
}

// citer compte les lignes du journal qui contiennent ce texte.
func citer(m Monde, texte string) (n int) {
	for _, e := range m.Journal {
		if strings.Contains(e.Texte, texte) {
			n++
		}
	}
	return n
}

func TestLeGisementBaisseDeCeQuiSort(t *testing.T) {
	k := bassin(4500)
	if err := k.Verifier(fouille); err != nil {
		t.Fatal(err)
	}
	m, sorti := NouveauMonde(fouille, k, 1), 0
	for range 60 {
		avant := m.Copie()
		n := creuser(m, 1)
		if !reflect.DeepEqual(avant, m) {
			t.Fatalf("jour %d : le monde reçu a changé", m.Jour)
		}
		m = n
		sorti += batiment(&m, "argile").Fait
		if r := reste(m, "argile"); r < 0 || r != 4500-sorti {
			t.Fatalf("jour %d : il reste %d après %d", m.Jour, r, sorti)
		}
	}
	if sorti != 4500 {
		t.Errorf("il est sorti %d", sorti)
	}
	if _, fini := m.Reste(k.Noeud("gaz")); fini || batiment(&m, "gaz").Etat == Vide {
		t.Error("un gisement sans quantité a une fin")
	}
}

func TestLeJournalPrevientUneFoisAvantLaFin(t *testing.T) {
	m := NouveauMonde(fouille, bassin(140_000), 1)
	alerte := 0
	for batiment(&m, "argile").Etat != Vide {
		if m = creuser(m, 1); m.Jour > 400 {
			t.Fatal("le gisement ne se vide pas")
		}
		// Le journal n'a que 60 lignes : on regarde celles du jour.
		for _, e := range m.Journal {
			if e.Jour == m.Jour && strings.Contains(e.Texte, "moins de 90 jours") {
				if alerte > 0 {
					t.Fatalf("prévenu les jours %d et %d", alerte, m.Jour)
				}
				alerte = m.Jour
				if jours, _ := JoursRestants(reste(m, "argile"), batiment(&m, "argile").Fait); jours != 89 {
					t.Errorf("prévenu à %d jours de la fin", jours)
				}
				if e.Texte != "Carrière : le gisement s'épuise (argile), il reste moins de 90 jours au rythme actuel." {
					t.Errorf("« %s »", e.Texte)
				}
			}
		}
	}
	if alerte == 0 || citer(m, "Carrière : le gisement est vide") != 1 {
		t.Errorf("alerte le jour %d, journal : %+v", alerte, m.Journal)
	}
}

func TestUnGisementVideNeCoutePlusRien(t *testing.T) {
	m := NouveauMonde(fouille, bassin(3000), 1)
	for batiment(&m, "argile").Etat != Vide {
		m = creuser(m, 1)
	}
	if b := batiment(&m, "argile"); b.Depenses < Euros(300) {
		t.Errorf("le dernier jour de travail est gratuit : %+v", b)
	}
	m = creuser(m, 1)
	if b := batiment(&m, "argile"); b.Depenses != 0 || b.Frais(fouille) != 0 || b.Fait != 0 || b.Remplissage(fouille) != 0 {
		t.Errorf("%+v", b)
	}
	// Ce qui était déjà sorti part encore à l'atelier, qui dit ensuite ce qui lui manque.
	m = creuser(m, 20)
	if b := batiment(&m, "argile"); b.Sortie.Quantite != 0 || b.Depenses != 0 {
		t.Errorf("%+v", b)
	}
	if b := batiment(&m, "poterie"); b.Etat != Manque || !slices.Equal(b.Manques(fouille), []string{"Argile"}) || citer(m, "il manque des matières (argile)") != 1 {
		t.Errorf("%v, %+v, journal : %+v", b.Manques(fouille), b, m.Journal)
	}
	if _, err := Agrandir(fouille, m, "argile"); !errors.Is(err, ErrVide) {
		t.Errorf("agrandi pour rien : %v", err)
	}
	// Vendu, il ne revient pas en vente.
	m = reussir(t)(Revendre(fouille, m, "argile"))
	if _, err := Acheter(fouille, m, "argile"); !errors.Is(err, ErrTerrain) {
		t.Errorf("un gisement vide est à vendre : %v", err)
	}
}

func TestLeTempsNeCompteQuePourLaRecolte(t *testing.T) {
	m := NouveauMonde(fouille, bassin(0), 3)
	recoltes := map[int]bool{}
	for range 20 {
		batiment(&m, "ble").Sortie.Quantite, batiment(&m, "gaz").Sortie.Quantite = 0, 0
		m = creuser(m, 1)
		recoltes[batiment(&m, "ble").Fait] = true
		if f := batiment(&m, "gaz").Fait; f != 1000 {
			t.Fatalf("jour %d : le puits a sorti %d", m.Jour, f)
		}
	}
	if len(recoltes) < 10 {
		t.Errorf("la récolte ne suit pas le temps : %v", recoltes)
	}
}

func TestUneExtractionRevendueGardeSonReste(t *testing.T) {
	ok := reussir(t)
	m := creuser(ok(Acheter(fouille, NouveauMonde(fouille, bassin(100_000), 1), "puits")), 10)
	if b := batiment(&m, "puits"); b.Nom != "Puits" || b.Genre != Extraction {
		t.Errorf("%+v", b)
	}
	for _, id := range []string{"puits", "argile"} { // un terrain de la map, et un bâtiment du début
		avant := reste(m, id)
		if depart := m.Carte.Noeud(id).Gisement; avant >= depart {
			t.Fatalf("%s : rien n'est sorti, l'essai ne prouve rien", id)
		}
		m = creuser(ok(Revendre(fouille, m, id)), 5)
		i := slices.IndexFunc(m.Terrains(fouille), func(n Noeud) bool { return n.Id == id })
		if i < 0 || reste(m, id) != avant {
			t.Fatalf("%s : à vendre %v, il reste %d après %d", id, i >= 0, reste(m, id), avant)
		}
		if m = ok(Acheter(fouille, m, id)); reste(m, id) != avant {
			t.Errorf("%s : il reste %d après %d", id, reste(m, id), avant)
		}
		if m = creuser(m, 1); reste(m, id) != avant-batiment(&m, id).Fait || batiment(&m, id).Fait == 0 {
			t.Errorf("%s : il reste %d, sorti %d", id, reste(m, id), batiment(&m, id).Fait)
		}
	}
}

func TestUneExtractionNeChangePasDeProduit(t *testing.T) {
	m := NouveauMonde(fouille, bassin(9000), 1)
	if n, err := ChangerProduit(fouille, m, "argile", "sable"); !errors.Is(err, ErrGisement) || !reflect.DeepEqual(n, m) {
		t.Errorf("%v", err)
	}
	if _, err := ChangerProduit(fouille, m, "ble", "sable"); !errors.Is(err, ErrUsage) {
		t.Errorf("une ferme passe au sable : %v", err)
	}
	if n, err := Construire(fouille, m, "quai", Extraction, []string{"sable"}); !errors.Is(err, ErrSol) || !reflect.DeepEqual(n, m) {
		t.Errorf("une carrière sans gisement : %v", err)
	}
	if _, err := Construire(fouille, m, "quai", Ferme, []string{"sable"}); !errors.Is(err, ErrUsage) {
		t.Errorf("une ferme de sable : %v", err)
	}
}

func TestGisementRefuse(t *testing.T) {
	for attendu, changer := range map[string]func(*Carte){
		"il faut le genre extraction":   func(k *Carte) { k.Noeuds[3].Produit = "sable" },
		"qui ne vient pas du sol":       func(k *Carte) { k.Noeuds[1].Produit = "ble" },
		"seule une extraction en a un":  func(k *Carte) { k.Noeuds[3].Gisement = 10 },
		"un gisement est une quantité":  func(k *Carte) { k.Noeuds[1].Gisement = -1 },
		"ni habitants, ni gisement":     func(k *Carte) { k.Noeuds[7].Gisement = 10 },
		"ni gisement pour une ville":    func(k *Carte) { k.Noeuds[0].Gisement = 10 },
		"rien ne part d'ici":            func(k *Carte) { k.Liens = append(k.Liens, Lien{De: "boutique", A: "argile"}) },
		"argile n'a pas besoin de":      func(k *Carte) { k.Liens = append(k.Liens, Lien{De: "gaz", A: "argile"}) },
		"seule une boutique mène à une": func(k *Carte) { k.Liens = append(k.Liens, Lien{"argile", "ville", 1}) },
	} {
		k := bassin(9000)
		changer(&k)
		if err := k.Verifier(fouille); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

// Une map sans gisement se joue comme avant : les mêmes tirages, les mêmes places, rien de compté sous terre.
func TestUneMapSansGisementNeChangePas(t *testing.T) {
	avant, apres := NouveauMonde(varie, halles, 4), NouveauMonde(fouille, halles, 4)
	for range 100 {
		avant, apres = Journee(varie, avant), Journee(fouille, apres)
	}
	if !reflect.DeepEqual(avant, apres) || apres.Gisements != nil {
		t.Error("la partie a changé")
	}
}

// Un concurrent n'agrandit pas un site vide, et son sous-sol ne se raconte pas.
func TestUnConcurrentLaisseUnSiteVide(t *testing.T) {
	k := bassin(3000)
	k.Maisons = append(slices.Clone(k.Maisons), MaisonDeCarte{"rival", "Régie", false, Euros(900_000), ""})
	for i := range k.Noeuds {
		if k.Noeuds[i].Maison != "" {
			k.Noeuds[i].Maison = "rival"
		}
	}
	m := creuser(NouveauMonde(fouille, k, 1), 200)
	batiment(&m, "gaz").Etat = Sature
	for range 5 {
		batiment(&m, "gaz").Reprise = 0
		m.agrandirLesFreins(fouille, m.maison("rival"), sage)
	}
	if b := batiment(&m, "argile"); b.Etat != Vide || b.Niveau != 1 {
		t.Errorf("%+v", b)
	}
	if batiment(&m, "gaz").Niveau != 5 || citer(m, "gisement") != 0 {
		t.Errorf("il n'investit plus, ou se raconte : %+v", m.Journal)
	}
	if m = creuser(NouveauMonde(fouille, k, 1), 10); citer(m, "90 jours") != 0 {
		t.Errorf("son sous-sol est public : %+v", m.Journal)
	}
}
