package domaine

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// Les chiffres de ces tests sont les leurs : régler le jeu ne les change pas.
var essai = Catalogue{Produits: []Produit{
	{Id: "ble", Nom: "Blé", Travail: Euros(2)},
	{Id: "pain", Nom: "Pain", Travail: Euros(1), Recette: []Ingredient{{"ble", 2}}, PrixReference: Euros(8), Besoin: 250, Regard: RegardPrix, Famille: Alimentation},
}, Batiments: []Fiche{
	{Genre: Ferme, Capacite: 1000, Frais: Euros(100), FraisParNiveau: 60, Travaux: Euros(12_000), NiveauMax: 5, Terrain: Euros(4_000)},
	{Genre: Extraction, Capacite: 1000, Frais: Euros(300), FraisParNiveau: 60, Travaux: Euros(20_000), NiveauMax: 5, Terrain: Euros(8_000)},
	{Genre: Atelier, Capacite: 500, Frais: Euros(200), FraisParNiveau: 60, Travaux: Euros(18_000), NiveauMax: 5, Terrain: Euros(6_000)},
	{Genre: Boutique, Capacite: 600, Frais: Euros(150), FraisParNiveau: 60, Travaux: Euros(15_000), NiveauMax: 5, Terrain: Euros(5_000)},
}, Caracteres: sages(sage)}

// sage est le caractère des concurrents de ces tests : il n'a pas encore l'occasion de s'étendre. Ce qu'ils font quand ils s'étendent est dans expansion_test.go.
var sage = Caractere{Temperament: Prudent, Rythme: jamais, Marge: 115, Reserve: 2, Retour: 360, Laisse: 50, Publicite: 3}

const jamais = 1_000_000

// sages donne la même conduite à tous les caractères.
func sages(x Caractere) (tous []Caractere) {
	for _, t := range Temperaments {
		x.Temperament = t
		tous = append(tous, x)
	}
	return tous
}

// carte a deux villes, une chaîne par maison, une seconde boutique à acheter le jour 3 et une ville le jour 10.
var carte = Carte{Id: "essai", Nom: "Essai",
	Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(20_000), ""}, {"brumeval", "Régie Brumeval", false, Euros(20_000), ""}},
	Noeuds: []Noeud{
		{Id: "pres", Genre: CentreVille, Nom: "Près", Habitants: 3000},
		{Id: "loin", Genre: CentreVille, Nom: "Loin", Habitants: 1000},
		{Id: "joueur-ferme", Genre: Ferme, Maison: "joueur", Produit: "ble"},
		{Id: "joueur-atelier", Genre: Atelier, Maison: "joueur", Produit: "pain"},
		{Id: "joueur-boutique", Genre: Boutique, Maison: "joueur", Produit: "pain"},
		{Id: "brumeval-ferme", Genre: Ferme, Maison: "brumeval", Produit: "ble"},
		{Id: "brumeval-atelier", Genre: Atelier, Maison: "brumeval", Produit: "pain"},
		{Id: "brumeval-boutique", Genre: Boutique, Maison: "brumeval", Produit: "pain"},
		{Id: "terrain", Genre: Boutique, Nom: "Terrain", Produit: "pain", AVendre: Euros(5_000), Apparait: 3},
		{Id: "neuve", Genre: CentreVille, Nom: "Neuve", Habitants: 2000, Apparait: 10},
	},
	Liens: []Lien{
		{De: "joueur-ferme", A: "joueur-atelier"}, {De: "joueur-atelier", A: "joueur-boutique"}, {De: "joueur-atelier", A: "terrain"},
		{De: "brumeval-ferme", A: "brumeval-atelier"}, {De: "brumeval-atelier", A: "brumeval-boutique"},
		{"joueur-boutique", "pres", 1}, {"brumeval-boutique", "pres", 1}, {"joueur-boutique", "loin", 4}, {"brumeval-boutique", "loin", 1},
		{"terrain", "loin", 1}, {"joueur-boutique", "neuve", 2},
	},
}.Disposer()

func vivre(m Monde, jours int) Monde {
	for range jours {
		m = Journee(essai, m)
	}
	return m
}

func batiment(m *Monde, id string) *Batiment {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			if b := &m.Maisons[i].Batiments[j]; b.Id == id {
				return b
			}
		}
	}
	return nil
}

// Les chiffres du document de conception.
func TestPartsDeMarche(t *testing.T) {
	normal, cher := essai.Produits[1].attrait(0.5, 0.3, Euros(8)), essai.Produits[1].attrait(0.5, 0.3, 960)
	for _, cas := range []struct {
		nom      string
		attraits []float64
		attendu  float64
	}{
		{"seul", []float64{normal}, 0.79},
		{"seul et plus cher", []float64{cher}, 0.67},
		{"face à un rival identique", []float64{normal, normal}, 0.44},
		{"plus cher que le rival", []float64{cher, normal}, 0.30},
	} {
		if part := Parts(cas.attraits)[0]; math.Abs(part-cas.attendu) > 0.005 {
			t.Errorf("%s : %.3f au lieu de %.2f", cas.nom, part, cas.attendu)
		}
	}
}

func TestUnMontantSeLitEnEuros(t *testing.T) {
	for montant, lu := range map[Centimes]string{800: "8,00 €", -1200: "-12,00 €", -5: "-0,05 €", 0: "0,00 €", 9_950: "99,50 €", 9_999: "99,99 €", 10_000: "100 €", -10_050: "-101 €", 1_200_050: "12\u202f001 €", 123_456_789: "1\u202f234\u202f568 €"} {
		if montant.String() != lu {
			t.Errorf("%d centimes : « %s », attendu « %s »", int64(montant), montant, lu)
		}
	}
}

func TestCoutDuPain(t *testing.T) {
	if c := essai.Cout("pain"); c != Euros(5) {
		t.Errorf("le pain coûte %v", c)
	}
}

func TestUneHausseDePrixFaitPerdreDesClients(t *testing.T) {
	m := NouveauMonde(essai, carte, 1)
	cher, err := FixerPrix(essai, m, "joueur-boutique", "pain", 960)
	if err != nil {
		t.Fatal(err)
	}
	m, cher = vivre(m, 1), vivre(cher, 1)
	if a, b := batiment(&m, "joueur-boutique").Rayons[0].Demande, batiment(&cher, "joueur-boutique").Rayons[0].Demande; b >= a {
		t.Errorf("%d clients au prix normal, %d plus cher", a, b)
	}
}

func TestSansBleLAtelierSArrete(t *testing.T) {
	m := NouveauMonde(essai, carte, 1)
	batiment(&m, "joueur-atelier").Entrees[0].Quantite = 0
	m = vivre(m, 1)
	if b := batiment(&m, "joueur-atelier"); b.Etat != Manque || b.Fait != 0 {
		t.Errorf("l'atelier est %q et a fait %d pains", b.Etat, b.Fait)
	}
}

func TestUnStockPleinBloqueLaFerme(t *testing.T) {
	m := NouveauMonde(essai, carte, 1)
	batiment(&m, "joueur-atelier").Entrees[0].Quantite = 3000
	batiment(&m, "joueur-ferme").Sortie.Quantite = 3000
	m = vivre(m, 1)
	if b := batiment(&m, "joueur-ferme"); b.Etat != Plein || b.Fait != 0 {
		t.Errorf("la ferme est %q et a récolté %d", b.Etat, b.Fait)
	}
}

func TestLaMemeGraineDonneLaMemePartie(t *testing.T) {
	a, b := vivre(NouveauMonde(essai, carte, 7), 200), vivre(NouveauMonde(essai, carte, 7), 200)
	if !reflect.DeepEqual(a, b) {
		t.Error("deux parties différentes")
	}
	if reflect.DeepEqual(a.Maisons, vivre(NouveauMonde(essai, carte, 8), 200).Maisons) {
		t.Error("la graine ne change rien")
	}
}

func TestJourneeNeTouchePasLeMondeRecu(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 3), 40)
	copie := m.Copie()
	vivre(m, 10)
	if !reflect.DeepEqual(m, copie) {
		t.Error("le monde reçu a changé")
	}
}

func TestLeRivalRepondAuxPrix(t *testing.T) {
	m, err := FixerPrix(essai, NouveauMonde(essai, carte, 1), "joueur-boutique", "pain", 750)
	if err != nil {
		t.Fatal(err)
	}
	m = vivre(m, 60)
	if p := batiment(&m, "brumeval-boutique").Rayons[0].Prix; p >= Euros(8) || p < 575 {
		t.Errorf("la régie vend à %v", p)
	}
}

// L'argent ne sort que des comptes affichés, et les stocks restent dans leurs murs, pendant deux ans.
func TestLesComptesTombentJuste(t *testing.T) {
	m := NouveauMonde(essai, carte, 5)
	for range 730 {
		n := Journee(essai, m)
		for i, a := range n.Maisons {
			ecart := a.Tresorerie - m.Maisons[i].Tresorerie - a.Ventes + a.Depenses
			if ecart != 0 && (a.Joueur || ecart > 0) { // le rival paie aussi ses travaux
				t.Fatalf("jour %d, %s : écart de %v", n.Jour, a.Nom, ecart)
			}
			for _, b := range a.Batiments {
				if b.Sortie.Quantite < 0 || b.Sortie.Quantite > b.PlaceSortie(essai) || b.Fait < 0 {
					t.Fatalf("jour %d, %s : %+v", n.Jour, b.Id, b)
				}
				for _, s := range b.Entrees {
					if s.Quantite < 0 || s.Quantite > b.PlaceEntree(essai, s.Produit) {
						t.Fatalf("jour %d, %s : %+v", n.Jour, b.Id, s)
					}
				}
			}
		}
		m = n
	}
	if m.Finie() {
		t.Error("un joueur qui ne fait rien ne doit pas être ruiné par les réglages de départ")
	}
}

func TestFaillite(t *testing.T) {
	m := NouveauMonde(essai, carte, 1)
	m.Maisons[0].Tresorerie = -Euros(20_000)
	m = vivre(m, 1)
	if !m.Finie() {
		t.Fatal("la partie continue")
	}
	if jour := m.Jour; vivre(m, 3).Jour != jour {
		t.Error("le temps avance après la fin")
	}
	if _, err := Agrandir(essai, m, "joueur-ferme"); !errors.Is(err, ErrFinie) {
		t.Errorf("ordre accepté : %v", err)
	}
}

func TestOrdresRefuses(t *testing.T) {
	m := NouveauMonde(essai, carte, 1)
	pauvre := m.Copie()
	pauvre.Maisons[0].Tresorerie = 0
	grand := m.Copie()
	batiment(&grand, "joueur-ferme").Niveau = 5
	for nom, cas := range map[string]struct {
		ordre   func() (Monde, error)
		attendu error
	}{
		"chez le rival":     {func() (Monde, error) { return Agrandir(essai, m, "brumeval-ferme") }, ErrBatiment},
		"sans argent":       {func() (Monde, error) { return Agrandir(essai, pauvre, "joueur-ferme") }, ErrArgent},
		"trop grand":        {func() (Monde, error) { return Agrandir(essai, grand, "joueur-ferme") }, ErrNiveauMax},
		"prix nul":          {func() (Monde, error) { return FixerPrix(essai, m, "joueur-boutique", "pain", 0) }, ErrPrix},
		"prix fou":          {func() (Monde, error) { return FixerPrix(essai, m, "joueur-boutique", "pain", Euros(25)) }, ErrPrix},
		"prix d'une ferme":  {func() (Monde, error) { return FixerPrix(essai, m, "joueur-ferme", "pain", Euros(8)) }, ErrPrix},
		"bâtiment inconnu ": {func() (Monde, error) { return Agrandir(essai, m, "lune") }, ErrBatiment},
	} {
		if _, err := cas.ordre(); !errors.Is(err, cas.attendu) {
			t.Errorf("%s : %v", nom, err)
		}
	}
}

func TestAgrandirCouteEtAgrandit(t *testing.T) {
	m, err := Agrandir(essai, NouveauMonde(essai, carte, 1), "joueur-ferme")
	if err != nil {
		t.Fatal(err)
	}
	if b := batiment(&m, "joueur-ferme"); b.Capacite(essai) != 2000 || m.Maisons[0].Tresorerie != Euros(8_000) {
		t.Errorf("capacité %d, caisse %v", b.Capacite(essai), m.Maisons[0].Tresorerie)
	}
}

// Critère : au niveau 5, 3,4 fois les frais du niveau 1, pour cinq fois sa capacité. Un concurrent qui agrandit paie pareil.
func TestUnGrandBatimentCouteMoinsCherParUnite(t *testing.T) {
	for _, g := range Genres {
		petit, grand := Batiment{Genre: g, Niveau: 1}, Batiment{Genre: g, Niveau: 5}
		if grand.Frais(essai)*10 != petit.Frais(essai)*34 || grand.Capacite(essai) != 5*petit.Capacite(essai) {
			t.Errorf("%s : %v puis %v de frais, pour %d puis %d", g, petit.Frais(essai), grand.Frais(essai), petit.Capacite(essai), grand.Capacite(essai))
		}
	}
	m := vivre(NouveauMonde(essai, carte, 1), 2)
	rival := m.maison("brumeval")
	rival.Tresorerie = Euros(1_000_000)
	for batiment(&m, "brumeval-ferme").Niveau < 5 {
		for i := range rival.Batiments {
			rival.Batiments[i].Etat = Plein
		}
		ferme := batiment(&m, "brumeval-ferme")
		ferme.Etat, ferme.Reprise = Sature, 0 // ce qui le décide
		avant := ferme.Niveau
		if m.agrandirLesFreins(essai, rival, sage); ferme.Niveau != avant+1 {
			t.Fatal("le concurrent n'agrandit pas ce qui le bride")
		}
	}
	batiment(&m, "joueur-ferme").Niveau = 5
	m = vivre(m, 1)
	travail := func(b *Batiment) Centimes { return Centimes(b.Fait) * Euros(2) }
	lui, moi := batiment(&m, "brumeval-ferme"), batiment(&m, "joueur-ferme")
	if paye := lui.Depenses - travail(lui); paye != Euros(340) || paye != moi.Depenses-travail(moi) {
		t.Errorf("le concurrent paie %v, le joueur %v", paye, moi.Depenses-travail(moi))
	}
}

func TestCatalogueRefuse(t *testing.T) {
	if err := essai.Verifier(); err != nil {
		t.Fatal(err)
	}
	vendu := Produit{Id: "a", Nom: "A", Travail: 1, PrixReference: 5, Besoin: 1, Regard: RegardPrix, Famille: Alimentation}
	avec := func(changer func(*Produit)) []Produit { p := vendu; changer(&p); return []Produit{p} }
	if err := (Catalogue{Produits: []Produit{vendu}, Batiments: essai.Batiments}).Verifier(); err != nil {
		t.Fatal(err)
	}
	for nom, produits := range map[string][]Produit{
		"vide":               {},
		"en double":          {essai.Produits[0], essai.Produits[0]},
		"ingrédient inconnu": {essai.Produits[1]},
		"sans besoin":        avec(func(p *Produit) { p.Besoin = 0 }),
		"sans regard":        avec(func(p *Produit) { p.Regard = "" }),
		"regard inconnu":     avec(func(p *Produit) { p.Regard = "odeur" }),
		"regard inutile":     avec(func(p *Produit) { p.Besoin, p.PrixReference = 0, 0 }),
		"sans famille":       avec(func(p *Produit) { p.Famille = "" }),
		"famille inconnue":   avec(func(p *Produit) { p.Famille = "garage" }),
		"famille inutile":    avec(func(p *Produit) { p.Besoin, p.PrixReference, p.Regard = 0, 0, "" }),
		"site et recette":    {essai.Produits[0], {Id: "b", Nom: "B", Travail: 1, Site: "Puits", Recette: []Ingredient{{"ble", 1}}}},
	} {
		c := Catalogue{Produits: produits, Batiments: essai.Batiments}
		if c.Verifier() == nil {
			t.Errorf("%s : accepté", nom)
		}
	}
}

func TestUneVilleLointaineVientMoins(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 1)
	pres, loin := m.Villes[0].Routes, m.Villes[1].Routes
	if loin[0].Part >= pres[0].Part || loin[1].Part <= pres[1].Part {
		t.Errorf("près : %+v, loin : %+v", pres, loin)
	}
	if b := m.Villes[0].Besoin(essai.Produits[1]); b != 750 {
		t.Errorf("besoin : %v", b)
	}
}

// Ce qui part des villes est exactement ce que vend la boutique, même en rupture.
func TestLesVentesDesVillesFontCellesDeLaBoutique(t *testing.T) {
	m := NouveauMonde(essai, carte, 1)
	batiment(&m, "joueur-boutique").Rayons[0].Quantite = 101
	batiment(&m, "joueur-atelier").Sortie.Quantite = 0
	m = vivre(m, 1)
	clients, ventes := 0, 0
	for _, v := range m.Villes {
		clients += v.Routes[0].Clients
		ventes += v.Routes[0].Ventes
	}
	if b := batiment(&m, "joueur-boutique"); b.Etat != Manque || ventes != 101 || b.Fait != 101 || clients != b.Rayons[0].Demande {
		t.Errorf("%d clients et %d ventes dans les villes, boutique : %+v", clients, ventes, b)
	}
}

func TestLesFluxSontCeuxDeLaChaine(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 5)
	flux := m.Maisons[0].Flux
	if len(flux) != 2 || flux[0].De != "joueur-ferme" || flux[0].A != "joueur-atelier" || flux[1].A != "joueur-boutique" || flux[0].Quantite == 0 {
		t.Errorf("%+v", flux)
	}
}

func TestUnNoeudApparaitASonJour(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 8)
	if m.Presents()["neuve"] || len(m.Villes) != 2 {
		t.Fatalf("jour %d : la ville est déjà là", m.Jour)
	}
	m = vivre(m, 1)
	if !m.Presents()["neuve"] || len(m.Villes[2].Routes) != 1 || m.Villes[2].Routes[0].Clients == 0 {
		t.Errorf("jour %d : %+v", m.Jour, m.Villes)
	}
}

func TestAcheterUnTerrain(t *testing.T) {
	m := NouveauMonde(essai, carte, 1)
	if _, err := Acheter(essai, m, "terrain"); !errors.Is(err, ErrTerrain) {
		t.Errorf("acheté trop tôt : %v", err)
	}
	m = vivre(m, 2)
	caisse := m.Maisons[0].Tresorerie
	n, err := Acheter(essai, m, "terrain")
	if err != nil {
		t.Fatal(err)
	}
	if n.Maisons[0].Tresorerie != caisse-Euros(5_000) || len(n.Terrains(essai)) != 0 || len(m.Terrains(essai)) != 1 {
		t.Errorf("caisse %v, terrains %v", n.Maisons[0].Tresorerie, n.Terrains(essai))
	}
	if _, err := Acheter(essai, n, "terrain"); !errors.Is(err, ErrTerrain) {
		t.Errorf("acheté deux fois : %v", err)
	}
	n = vivre(n, 2)
	if b := batiment(&n, "terrain"); b.Fait == 0 || len(n.Villes[1].Routes) != 3 {
		t.Errorf("la boutique ne vend rien : %+v, %+v", b, n.Villes[1])
	}
	m.Maisons[0].Tresorerie = 0
	if _, err := Acheter(essai, m, "terrain"); !errors.Is(err, ErrArgent) {
		t.Errorf("acheté sans argent : %v", err)
	}
}

func TestUneSortieSePartageEntreSesLiens(t *testing.T) {
	m, err := Acheter(essai, vivre(NouveauMonde(essai, carte, 1), 2), "terrain")
	if err != nil {
		t.Fatal(err)
	}
	batiment(&m, "joueur-atelier").Sortie.Quantite = 1001
	batiment(&m, "joueur-boutique").Rayons[0].Quantite = 1700 // il reste 100 places
	batiment(&m, "terrain").Rayons[0].Quantite = 0
	m.Maisons[0].livrer(essai, carte.Liens, nil)
	if a, b := batiment(&m, "joueur-boutique").Rayons[0].Quantite, batiment(&m, "terrain").Rayons[0].Quantite; a != 1800 || b != 901 {
		t.Errorf("%d et %d", a, b)
	}
}

func TestDisposerNeSuperposeRien(t *testing.T) {
	for i, n := range carte.Noeuds {
		if n.Place == nil {
			t.Fatalf("%s n'a pas de place", n.Id)
		}
		for _, b := range carte.Noeuds[:i] {
			if math.Hypot(n.Place.X-b.Place.X, n.Place.Z-b.Place.Z) < EcartMinimal {
				t.Errorf("%s est sur %s", n.Id, b.Id)
			}
		}
	}
}

func TestCarteRefusee(t *testing.T) {
	if err := carte.Verifier(essai); err != nil {
		t.Fatal(err)
	}
	for attendu, changer := range map[string]func(*Carte){
		"une seule":            func(k *Carte) { k.Maisons[0].Joueur = false },
		"déclaré deux fois":    func(k *Carte) { k.Noeuds[3].Id = "pres" },
		"genre \"moulin\"":     func(k *Carte) { k.Noeuds[2].Genre = "moulin" },
		"produit \"or\"":       func(k *Carte) { k.Noeuds[2].Produit = "or" },
		"a une recette":        func(k *Carte) { k.Noeuds[2].Produit = "pain" },
		"maison \"lune\"":      func(k *Carte) { k.Noeuds[2].Maison = "lune" },
		"des habitants":        func(k *Carte) { k.Noeuds[0].Habitants = 0 },
		"trop près de":         func(k *Carte) { k.Noeuds[1].Place = k.Noeuds[0].Place },
		"nœuds n'existe pas":   func(k *Carte) { k.Liens[0].A = "lune" },
		"il faut une distance": func(k *Carte) { k.Liens[5].Distance = 0 },
		"seule une boutique":   func(k *Carte) { k.Liens[5].De = "joueur-ferme" },
		"pas la même maison":   func(k *Carte) { k.Liens[0].A = "brumeval-atelier" },
		"n'a pas besoin de":    func(k *Carte) { k.Liens[1].De = "joueur-ferme" },
		"une ville dès":        func(k *Carte) { k.Noeuds[0].Apparait, k.Noeuds[1].Apparait = 5, 5 },
		"pas encore de maison": func(k *Carte) { k.Noeuds[8].Maison = "joueur" },
	} {
		k := carte
		k.Maisons, k.Noeuds, k.Liens = slices.Clone(k.Maisons), slices.Clone(k.Noeuds), slices.Clone(k.Liens)
		changer(&k)
		if err := k.Verifier(essai); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

// pays a deux villes, chacune avec son plateau. Le joueur n'est que dans la première.
func pays() Carte {
	k := Carte{Id: "pays", Nom: "Pays", Maisons: slices.Clone(carte.Maisons)}
	for _, v := range []struct {
		ville   string
		maisons []string
	}{{"nord", []string{"joueur", "brumeval", ""}}, {"sud", []string{"brumeval"}}} {
		k.Noeuds = append(k.Noeuds, Noeud{Id: v.ville, Genre: CentreVille, Nom: v.ville, Habitants: 3000})
		for i, maison := range v.maisons {
			id := func(g Genre) string { return v.ville + "-" + string(g) + "-" + string(rune('1'+i)) }
			for _, g := range []Genre{Ferme, Atelier, Boutique} {
				n := Noeud{Id: id(g), Genre: g, Ville: v.ville, Maison: maison, Produit: "pain"}
				if g == Ferme {
					n.Produit = "ble"
				}
				if maison == "" {
					n.AVendre = Euros(1000)
				}
				k.Noeuds = append(k.Noeuds, n)
			}
			k.Liens = append(k.Liens, Lien{De: id(Ferme), A: id(Atelier)}, Lien{De: id(Atelier), A: id(Boutique)}, Lien{id(Boutique), v.ville, 1})
		}
	}
	return k.Disposer()
}

func TestUnConcurrentNeSuitQueLesPrixDeSaVille(t *testing.T) {
	m, err := FixerPrix(essai, NouveauMonde(essai, pays(), 1), "nord-boutique-1", "pain", 600)
	if err != nil {
		t.Fatal(err)
	}
	m.Jour = joursEntrePrix
	m.revoirPrix(essai, m.ouvrirMarche(essai), m.maison("brumeval"))
	if nord, sud := batiment(&m, "nord-boutique-2").Rayons[0].Prix, batiment(&m, "sud-boutique-1").Rayons[0].Prix; nord != 582 || sud != Euros(8) {
		t.Errorf("au nord %v, au sud %v", nord, sud)
	}
	if dernier := m.Journal[len(m.Journal)-1].Texte; !strings.Contains(dernier, "Boutique, nord") {
		t.Errorf("journal : %s", dernier)
	}
}

func TestLaPartDUneBoutiqueEstCelleDeSaVille(t *testing.T) {
	m := vivre(NouveauMonde(essai, pays(), 1), 1)
	if b := batiment(&m, "sud-boutique-1"); math.Abs(b.Rayons[0].Part-m.Villes[1].Routes[0].Part) > 0.01 {
		t.Errorf("part %v, dans la ville %v", b.Rayons[0].Part, m.Villes[1].Routes[0].Part)
	}
}

func TestDisposerRangeChaqueVilleSurSonPlateau(t *testing.T) {
	k := pays()
	if err := k.Verifier(essai); err != nil { // dit aussi si deux nœuds se touchent
		t.Error(err)
	}
	loin := func(id string) float64 { p := k.Noeud(id).Place; return math.Hypot(p.X, p.Z) }
	if b, a, f := loin("nord-boutique-1"), loin("nord-atelier-1"), loin("nord-ferme-1"); b < EcartMinimal || a <= b || f <= a {
		t.Errorf("boutique à %v, atelier à %v, ferme à %v", b, a, f)
	}
}

func TestCarteADeuxNiveauxRefusee(t *testing.T) {
	for attendu, changer := range map[string]func(*Carte){
		"la ville \"lune\"":    func(k *Carte) { k.Noeuds[1].Ville = "lune" },
		"tous en ont une":      func(k *Carte) { k.Noeuds[1].Ville = "" },
		"la même ville":        func(k *Carte) { k.Liens[2].A = "sud" },
		"avant sa ville":       func(k *Carte) { k.Noeuds[0].Apparait = 9 },
		"du centre":            func(k *Carte) { k.Noeuds[1].Place = &Place{1, 1} },
		"au moins trois point": func(k *Carte) { k.Fond = []Contour{{{0, 0}, {1, 1}}} },
	} {
		k := pays()
		changer(&k)
		if err := k.Verifier(essai); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}

func TestReliefRefuse(t *testing.T) {
	avec := func(changer func(*Carte)) error {
		k := pays()
		k.Fond = []Contour{{{X: -9}, {X: 9}, {Z: 9}}}
		k.Relief = &Relief{Altitudes: "a.png", Image: "b.jpg", Ouest: -9, Nord: 0, Est: 9, Sud: 9, Hauteur: 3}
		changer(&k)
		return k.Verifier(essai)
	}
	if err := avec(func(*Carte) {}); err != nil {
		t.Fatal(err)
	}
	for i, cas := range []struct {
		attendu string
		changer func(*Carte)
	}{
		{"il lui faut un fond", func(k *Carte) { k.Fond = nil }},
		{"n'est pas un nom de fichier", func(k *Carte) { k.Relief.Image = "../b.jpg" }},
		{"n'est pas un nom de fichier", func(k *Carte) { k.Relief.Altitudes = "france.yaml" }},
		{"[ouest, nord, est, sud]", func(k *Carte) { k.Relief.Ouest = 10 }},
		{"la hauteur va jusqu'à", func(k *Carte) { k.Relief.Hauteur = 0 }},
		{"la hauteur va jusqu'à", func(k *Carte) { k.Relief.Hauteur = HauteurMax + 1 }},
	} {
		if err := avec(cas.changer); err == nil || !strings.Contains(err.Error(), cas.attendu) {
			t.Errorf("%d : « %s » attendu, reçu : %v", i, cas.attendu, err)
		}
	}
}
