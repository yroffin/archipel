package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// chantier a deux villes. Le joueur a deux fermes, un four, une fromagerie et une boutique de pain dans la première, avec deux terrains
// libres ; il a aussi une ferme de blé dans la seconde, avec un terrain de fromagerie.
var chantier = Carte{Id: "chantier", Nom: "Chantier",
	Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(100_000), ""}},
	Noeuds: []Noeud{
		{Id: "ville", Genre: CentreVille, Nom: "Ville", Habitants: 4000},
		{Id: "bourg", Genre: CentreVille, Nom: "Bourg", Habitants: 1000},
		{Id: "ble", Ville: "ville", Genre: Ferme, Maison: "joueur", Produit: "ble"},
		{Id: "lait", Ville: "ville", Genre: Ferme, Maison: "joueur", Produit: "lait"},
		{Id: "four", Ville: "ville", Genre: Atelier, Maison: "joueur", Produit: "pain", Niveau: 2},
		{Id: "fromagerie", Ville: "ville", Genre: Atelier, Maison: "joueur", Produit: "fromage"},
		{Id: "boutique", Ville: "ville", Genre: Boutique, Maison: "joueur", Produit: "pain"},
		{Id: "quai", Ville: "ville", Genre: Libre, Nom: "Terrain du Quai", AVendre: Euros(6_000)},
		{Id: "pre", Ville: "ville", Genre: Libre, Nom: "Grand pré", AVendre: Euros(6_000)},
		{Id: "loin", Ville: "bourg", Genre: Ferme, Maison: "joueur", Produit: "ble"},
		{Id: "fixe", Ville: "bourg", Genre: Atelier, Produit: "fromage", AVendre: Euros(5_000)},
	},
	Liens: []Lien{{De: "ble", A: "four"}, {De: "lait", A: "fromagerie"}, {De: "four", A: "boutique"}, {"boutique", "ville", 1}, {"quai", "ville", 2}, {"pre", "ville", 1}},
}.Disposer()

// auTravail commence une partie le deuxième jour : le premier, un bâtiment reçoit une journée d'avance.
func auTravail() Monde {
	m := NouveauMonde(varie, chantier, 1)
	m.Jour = 2
	return m
}

// reussir rend le monde d'un ordre qui doit passer.
func reussir(t *testing.T) func(Monde, error) Monde {
	return func(m Monde, err error) Monde {
		t.Helper()
		if err != nil {
			t.Fatal(err)
		}
		return m
	}
}

func ouverts(m Monde) []string {
	var l []string
	for _, x := range m.LiensOuverts() {
		l = append(l, x.De+">"+x.A)
	}
	return l
}

func flux(m Monde, de, a string) int {
	for _, f := range m.Maisons[0].Flux {
		if f.De == de && f.A == a {
			return f.Quantite
		}
	}
	return 0
}

func TestUnAtelierSeRelieASesFermesEtASaBoutique(t *testing.T) {
	if err := chantier.Verifier(varie); err != nil {
		t.Fatal(err)
	}
	ok := reussir(t)
	m := ok(Construire(varie, auTravail(), "quai", Atelier, []string{"brioche"}))
	if l := ouverts(m); len(l) != 8 || !slices.Contains(l, "ble>quai") || !slices.Contains(l, "lait>quai") || slices.Contains(l, "loin>quai") {
		t.Errorf("liens : %v", l)
	}
	b := batiment(&m, "quai")
	if b.Genre != Atelier || b.Nom != "Atelier du Quai" || b.Entrees[0].Quantite != 0 || m.Maisons[0].Tresorerie != Euros(94_000) {
		t.Errorf("%+v, caisse %v", b, m.Maisons[0].Tresorerie)
	}
	m = vivre2(m)
	if flux(m, "ble", "quai") == 0 || flux(m, "lait", "quai") == 0 || batiment(&m, "quai").Fait == 0 {
		t.Errorf("rien n'arrive : %+v", m.Maisons[0].Flux)
	}
	// Une boutique se relie aussi à la ville, à la distance que dit la map.
	m = ok(Construire(varie, m, "pre", Boutique, []string{"brioche"}))
	if l := ouverts(m); !slices.Contains(l, "quai>pre") || batiment(&m, "pre").Nom != "Boutique, Grand pré" {
		t.Errorf("%v, %s", l, batiment(&m, "pre").Nom)
	}
	if m = vivre2(m); batiment(&m, "pre").Fait == 0 {
		t.Errorf("la boutique ne vend rien : %+v", batiment(&m, "pre"))
	}
}

func TestUnLienCoupeNeLivreRien(t *testing.T) {
	ok := reussir(t)
	m := vivre2(auTravail())
	coupe := ok(Relier(m, "ble", "four", false))
	if len(m.Coupes) != 0 {
		t.Error("le monde d'avant a changé")
	}
	coupe = Journee(varie, coupe)
	if flux(Journee(varie, m), "ble", "four") == 0 || flux(coupe, "ble", "four") != 0 {
		t.Errorf("il circule encore %d blés", flux(coupe, "ble", "four"))
	}
	// Le choix tient quand le bâtiment change, et un lien se rétablit.
	coupe = ok(ChangerProduit(varie, ok(ChangerProduit(varie, coupe, "four", "brioche")), "four", "pain"))
	if slices.Contains(ouverts(coupe), "ble>four") {
		t.Error("le lien coupé s'est rouvert seul")
	}
	remis := ok(Relier(coupe, "ble", "four", true))
	if l := ouverts(remis); !slices.Contains(l, "ble>four") || slices.Index(l, "ble>four") != 0 {
		t.Errorf("%v", l)
	}
	for nom, paire := range map[string][2]string{"autre ville": {"loin", "four"}, "sans besoin": {"lait", "four"}, "à l'envers": {"four", "ble"}, "vers la ville": {"boutique", "ville"}} {
		if _, err := Relier(m, paire[0], paire[1], true); !errors.Is(err, ErrLien) {
			t.Errorf("%s : %v", nom, err)
		}
	}
}

func TestRevendreRendLaMoitieDuCout(t *testing.T) {
	ok := reussir(t)
	m := ok(Construire(varie, auTravail(), "quai", Atelier, []string{"brioche"}))
	m = ok(Agrandir(varie, m, "quai"))
	m = Journee(varie, m)
	caisse := m.Maisons[0].Tresorerie
	v := ok(Revendre(varie, m, "quai"))
	if gain := v.Maisons[0].Tresorerie - caisse; gain != Euros(12_000) || v.Maisons[0].Investi != -gain { // la moitié de 6 000 et de 18 000
		t.Errorf("rendu %v, investi %v", gain, v.Maisons[0].Investi)
	}
	terrains := v.Terrains(varie)
	if batiment(&v, "quai") != nil || len(terrains) != 3 || terrains[0].Genre != Libre || len(v.Liens) != 0 || batiment(&m, "quai") == nil {
		t.Errorf("terrains %+v, liens %v", terrains, v.Liens)
	}
	v = ok(Construire(varie, Journee(varie, v), "quai", Ferme, []string{"raisin"}))
	if b := batiment(&v, "quai"); b.Niveau != 1 || b.Genre != Ferme || b.Sortie.Quantite != 0 {
		t.Errorf("le stock ou les travaux sont revenus : %+v", b)
	}
}

func TestUnBatimentDuDebutSeRevendAussi(t *testing.T) {
	ok := reussir(t)
	m := ok(Agrandir(varie, auTravail(), "four")) // du niveau 2 au niveau 3
	caisse := m.Maisons[0].Tresorerie
	m = ok(Revendre(varie, m, "four"))
	if gain := m.Maisons[0].Tresorerie - caisse; gain != Euros(21_000) { // la moitié de 6 000 et de 36 000
		t.Errorf("rendu %v", gain)
	}
	for range 3 {
		m = Journee(varie, m)
	}
	terrains := m.Terrains(varie)
	i := slices.IndexFunc(terrains, func(n Noeud) bool { return n.Id == "four" })
	if batiment(&m, "four") != nil || i < 0 || terrains[i].Genre != Atelier || terrains[i].AVendre != Euros(6_000) {
		t.Fatalf("il est revenu seul, ou n'est pas à vendre : %+v", terrains)
	}
	m = vivre2(ok(Acheter(varie, m, "four")))
	if b := batiment(&m, "four"); b.Fait == 0 || flux(m, "ble", "four") == 0 {
		t.Errorf("racheté, il ne travaille pas : %+v", b)
	}
	// Une boutique vendue quitte sa ville.
	if m = ok(Revendre(varie, m, "boutique")); len(m.Villes[0].Routes) != 0 {
		t.Errorf("%+v", m.Villes[0].Routes)
	}
	Journee(varie, m)
}

func TestUnRayonAjouteSeRemplitLeLendemain(t *testing.T) {
	ok := reussir(t)
	m := vivre2(auTravail()) // la fromagerie a du stock, et n'a pas de boutique
	m = ok(AjouterRayon(varie, m, "boutique", "fromage"))
	if r := batiment(&m, "boutique").Rayons[1]; r.Quantite != 0 || r.Prix != Euros(8) {
		t.Errorf("%+v", r)
	}
	m = Journee(varie, m)
	if r := batiment(&m, "boutique").Rayons[1]; flux(m, "fromagerie", "boutique") == 0 || r.Fait == 0 {
		t.Errorf("le rayon reste vide : %+v", r)
	}
	avec := m
	m = Journee(varie, ok(RetirerRayon(varie, m, "boutique", "fromage")))
	if len(batiment(&m, "boutique").Rayons) != 1 || len(m.Villes[0].Routes) != 1 || flux(m, "fromagerie", "boutique") != 0 {
		t.Errorf("%+v, %+v", batiment(&m, "boutique").Rayons, m.Villes[0].Routes)
	}
	if len(batiment(&avec, "boutique").Rayons) != 2 || len(avec.Villes[0].Routes) != 2 || avec.Villes[0].Routes[1].Produit != "fromage" {
		t.Error("le monde d'avant a changé")
	}
}

func TestUneBoutiqueAUnAQuatreRayons(t *testing.T) {
	ok := reussir(t)
	c := varie
	c.Produits = append(slices.Clone(varie.Produits), Produit{Id: "tarte", Nom: "Tarte", Travail: 1, Recette: []Ingredient{{"ble", 1}}, PrixReference: 2, Besoin: 1, Regard: RegardPrix, Famille: Alimentation})
	m := NouveauMonde(c, chantier, 1)
	if _, err := RetirerRayon(c, m, "boutique", "pain"); !errors.Is(err, ErrRayonSeul) {
		t.Errorf("le dernier rayon : %v", err)
	}
	for _, p := range []string{"fromage", "brioche", "vin"} {
		m = ok(AjouterRayon(c, m, "boutique", p))
	}
	for attendu, ordre := range map[error]func() (Monde, error){
		ErrRayonsMax: func() (Monde, error) { return AjouterRayon(c, m, "boutique", "tarte") },
		ErrDeja:      func() (Monde, error) { return AjouterRayon(c, m, "boutique", "vin") },
		ErrUsage:     func() (Monde, error) { return AjouterRayon(c, m, "boutique", "ble") },
		ErrRayon:     func() (Monde, error) { return RetirerRayon(c, m, "boutique", "tarte") },
	} {
		if n, err := ordre(); !errors.Is(err, attendu) || !reflect.DeepEqual(n, m) {
			t.Errorf("« %v » attendu, reçu : %v", attendu, err)
		}
	}
}

func TestChangerDeProduitArreteDixJours(t *testing.T) {
	ok := reussir(t)
	m := vivre2(auTravail())
	if batiment(&m, "four").Sortie.Quantite+batiment(&m, "four").Entrees[0].Quantite == 0 {
		t.Fatal("pas de stock à perdre : l'essai ne prouve rien")
	}
	m = ok(ChangerProduit(varie, m, "four", "brioche"))
	b := batiment(&m, "four")
	if !reflect.DeepEqual(b.Sortie, Stock{Produit: "brioche"}) || len(b.Entrees) != 2 || b.Entrees[0].Quantite != 0 || b.Etat != Arret {
		t.Errorf("%+v", b)
	}
	for jour := 1; jour <= JoursDArret; jour++ {
		m = Journee(varie, m)
		if b := batiment(&m, "four"); b.Etat != Arret || b.Fait != 0 || b.Entrees[0].Quantite != 0 || b.Depenses != b.Frais(varie) {
			t.Fatalf("jour %d : %+v", jour, b)
		}
	}
	m = Journee(varie, m)
	if b := batiment(&m, "four"); b.Etat == Arret || b.Fait == 0 || flux(m, "lait", "four") == 0 {
		t.Errorf("il ne rouvre pas le onzième jour : %+v", b)
	}
	for attendu, produit := range map[error]string{ErrDeja: "brioche", ErrUsage: "ble"} {
		if _, err := ChangerProduit(varie, m, "four", produit); !errors.Is(err, attendu) {
			t.Errorf("%s : %v", produit, err)
		}
	}
	if _, err := ChangerProduit(varie, m, "boutique", "vin"); !errors.Is(err, ErrUsage) {
		t.Errorf("une boutique change ses rayons : %v", err)
	}
}

func TestUnUsageImpossibleNEstPasPaye(t *testing.T) {
	m := auTravail()
	for nom, cas := range map[string]struct {
		terrain string
		genre   Genre
		produit string
		attendu error
	}{
		"ferme de pain":         {"quai", Ferme, "pain", ErrUsage},
		"atelier de blé":        {"quai", Atelier, "ble", ErrUsage},
		"boutique de blé":       {"quai", Boutique, "ble", ErrUsage},
		"produit inconnu":       {"quai", Atelier, "or", ErrUsage},
		"genre inconnu":         {"quai", "moulin", "pain", ErrUsage},
		"une ville":             {"quai", CentreVille, "pain", ErrUsage},
		"l'usage est fixé":      {"fixe", Ferme, "ble", ErrFixe},
		"pas à vendre":          {"four", Atelier, "pain", ErrTerrain},
		"pas à vendre non plus": {"lune", Atelier, "pain", ErrTerrain},
	} {
		if n, err := Construire(varie, m, cas.terrain, cas.genre, []string{cas.produit}); !errors.Is(err, cas.attendu) || !reflect.DeepEqual(n, m) {
			t.Errorf("%s : %v, caisse %v", nom, err, n.Maisons[0].Tresorerie)
		}
	}
	if _, err := Acheter(varie, m, "quai"); !errors.Is(err, ErrLibre) {
		t.Errorf("sans choisir : %v", err)
	}
}

func TestUnTerrainDecritAvecSonUsageResteFixe(t *testing.T) {
	ok := reussir(t)
	m := ok(Acheter(varie, auTravail(), "fixe"))
	if b := batiment(&m, "fixe"); b.Genre != Atelier || b.Produit != "fromage" || b.Entrees[0].Quantite != 0 {
		t.Errorf("%+v", b)
	}
	m = ok(Revendre(varie, ok(ChangerProduit(varie, m, "fixe", "pain")), "fixe"))
	if _, err := Construire(varie, m, "fixe", Ferme, []string{"ble"}); !errors.Is(err, ErrFixe) {
		t.Errorf("revendu, il est devenu libre : %v", err)
	}
	if m = ok(Acheter(varie, m, "fixe")); batiment(&m, "fixe").Produit != "fromage" {
		t.Errorf("%+v", batiment(&m, "fixe"))
	}
}

// Le remplissage annoncé est celui qui est payé : toutes les réserves d'une chaîne neuve, au coût de revient.
func TestLeRemplissageSeCompteAuCoutDeRevient(t *testing.T) {
	for _, cas := range []struct {
		genre   Genre
		produit string
		attendu Centimes
	}{
		{Ferme, "ble", Euros(3000 * 2)},
		{Atelier, "pain", Euros(1500*5 + 3000*2)},
		{Boutique, "pain", Euros(1800 * 5)},
	} {
		b := NouveauBatiment(varie, Noeud{Genre: cas.genre, Produit: cas.produit}, false)
		if r := b.Remplissage(varie); r != cas.attendu {
			t.Errorf("%s : %v au lieu de %v", cas.genre, r, cas.attendu)
		}
		if r := b.RemplissageDesTravaux(varie); r != cas.attendu { // le niveau 2 double la place
			t.Errorf("%s, travaux : %v au lieu de %v", cas.genre, r, cas.attendu)
		}
	}
	ok := reussir(t)
	m := auTravail()
	if r := m.ResteARemplir(varie, m.Maisons[0]); r != 0 {
		t.Errorf("les bâtiments du début comptent : %v", r)
	}
	m = ok(Construire(varie, m, "quai", Ferme, []string{"raisin"}))
	if r := m.ResteARemplir(varie, m.Maisons[0]); r != Euros(6000) {
		t.Errorf("il reste %v", r)
	}
	for range joursDeRemplissage {
		m = Journee(varie, m)
	}
	if r := m.ResteARemplir(varie, m.Maisons[0]); r != 0 {
		t.Errorf("dix jours après, il reste %v", r)
	}
}

func TestLaFailliteApprocheSousZero(t *testing.T) {
	for caisse, attendu := range map[Centimes]struct {
		reste   Centimes
		menacee bool
	}{0: {Euros(2_000), false}, -1: {Euros(2_000) - 1, true}, -Euros(2_000): {0, true}, -Euros(3_000): {0, true}} {
		if reste, menacee := (Maison{Tresorerie: caisse}).AvantFaillite(); menacee != attendu.menacee || reste != attendu.reste {
			t.Errorf("caisse %v : %v, %v", caisse, reste, menacee)
		}
	}
}

func TestTerrainLibreRefuse(t *testing.T) {
	for attendu, changer := range map[string]func(*Carte){
		"un prix a_vendre":        func(k *Carte) { k.Noeuds[7].AVendre = 0 },
		"ni maison, ni produit":   func(k *Carte) { k.Noeuds[7].Produit = "pain" },
		"un lien vers une ville":  func(k *Carte) { k.Liens = k.Liens[:4] },
		"se relie seul":           func(k *Carte) { k.Liens = append(k.Liens, Lien{De: "ble", A: "quai"}) },
		"la ville \"lune\"":       func(k *Carte) { k.Noeuds[7].Ville = "lune" },
		"il faut une distance, d": func(k *Carte) { k.Liens[4].Distance = 0 },
	} {
		k := chantier
		k.Noeuds, k.Liens = slices.Clone(k.Noeuds), slices.Clone(k.Liens)
		changer(&k)
		if err := k.Verifier(varie); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

// Tous les ordres, mêlés aux jours : la même graine donne la même partie, et la caisse s'explique jour après jour.
func TestUnePartiePleineDOrdresResteJuste(t *testing.T) {
	jouer := func() Monde {
		ok := reussir(t)
		m := NouveauMonde(varie, chantier, 9)
		m.Maisons[0].Tresorerie = Euros(400_000)
		caisse := m.Maisons[0].Tresorerie
		for jour := range 120 {
			switch jour {
			case 3:
				m = ok(Construire(varie, m, "quai", Atelier, []string{"brioche"}))
			case 5:
				m = ok(AjouterRayon(varie, ok(AjouterRayon(varie, m, "boutique", "brioche")), "boutique", "fromage"))
			case 20:
				m = ok(Relier(m, "ble", "quai", false))
			case 30:
				m = ok(ChangerProduit(varie, m, "quai", "fromage"))
			case 50:
				m = ok(Revendre(varie, ok(Agrandir(varie, m, "lait")), "quai"))
			case 60:
				m = ok(Construire(varie, ok(RetirerRayon(varie, m, "boutique", "pain")), "quai", Ferme, []string{"lait"}))
			case 80:
				m = ok(Revendre(varie, m, "four"))
			}
			avant := m.Copie()
			n := Journee(varie, m)
			if !reflect.DeepEqual(avant, m) {
				t.Fatalf("jour %d : le monde reçu a changé", m.Jour)
			}
			m = n
			a := m.Maisons[0]
			j := a.Historique[len(a.Historique)-1]
			if a.Tresorerie-caisse != j.Resultat()-j.Investi {
				t.Fatalf("jour %d : %v après %v, %+v", m.Jour, a.Tresorerie, caisse, j)
			}
			caisse = a.Tresorerie
		}
		return m
	}
	if !reflect.DeepEqual(jouer(), jouer()) {
		t.Error("deux parties différentes")
	}
}

func TestUneBoutiqueOuvreAvecPlusieursRayons(t *testing.T) {
	ok := reussir(t)
	depart := auTravail()
	m := ok(Construire(varie, depart, "quai", Boutique, []string{"pain", "fromage", "vin"}))
	b := batiment(&m, "quai")
	if len(b.Rayons) != 3 || b.Rayons[1].Produit != "fromage" || b.Rayons[2].Prix != Euros(8) || b.Produit != "" {
		t.Errorf("%+v", b)
	}
	if m.Maisons[0].Tresorerie != Euros(94_000) { // le même prix qu'avec un seul
		t.Errorf("caisse %v", m.Maisons[0].Tresorerie)
	}
	if l := ouverts(m); !slices.Contains(l, "four>quai") || !slices.Contains(l, "fromagerie>quai") {
		t.Errorf("%v", l)
	}
	// Trois jours de ventes, partagés entre les rayons : 600 de chaque, à 5 euros.
	if r := b.Remplissage(varie); r != Euros(600*5*3) {
		t.Errorf("remplissage %v", r)
	}
	m = vivre2(m)
	if b := batiment(&m, "quai"); b.Rayons[0].Fait == 0 || b.Rayons[1].Fait == 0 || len(m.Villes[0].Routes) != 4 {
		t.Errorf("%+v, %+v", b.Rayons, m.Villes[0].Routes)
	}
	for attendu, cas := range map[error]struct {
		genre    Genre
		produits []string
	}{
		ErrUnSeul:    {Atelier, []string{"pain", "fromage"}},
		ErrRayonsMax: {Boutique, []string{"pain", "fromage", "brioche", "vin", "pain"}},
		ErrDeja:      {Boutique, []string{"pain", "pain"}},
		ErrUsage:     {Boutique, []string{"pain", "ble"}},
	} {
		if n, err := Construire(varie, depart, "quai", cas.genre, cas.produits); !errors.Is(err, attendu) || !reflect.DeepEqual(n, depart) {
			t.Errorf("« %v » attendu, reçu : %v", attendu, err)
		}
	}
	if _, err := Construire(varie, depart, "quai", Boutique, nil); !errors.Is(err, ErrUsage) {
		t.Errorf("sans produit : %v", err)
	}
	ok(Construire(varie, depart, "quai", Boutique, []string{"pain", "fromage", "brioche", "vin"}))
}
