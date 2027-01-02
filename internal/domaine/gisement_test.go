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
), Batiments: essai.Batiments, Caracteres: essai.Caracteres, Gisements: ReglesDesGisements{Richesse: 100, Filon: 25}}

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
	r, _ := m.Reste(fouille, m.Carte.Noeud(id))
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
		if r := reste(m, "argile"); r != max(0, 4500-sorti) {
			t.Fatalf("jour %d : il reste %d après %d", m.Jour, r, sorti)
		}
	}
	if sorti <= 4500 || m.Gisements[0].Extrait != 4500 {
		t.Errorf("il est sorti %d, dont %d du gisement", sorti, m.Gisements[0].Extrait)
	}
	if _, fini := m.Reste(fouille, k.Noeud("gaz")); fini || batiment(&m, "gaz").Etat == Epuise {
		t.Error("un gisement sans quantité a une fin")
	}
}

func TestLeJournalPrevientUneFoisAvantLaFin(t *testing.T) {
	m := NouveauMonde(fouille, bassin(140_000), 1)
	alerte := 0
	for reste(m, "argile") > 0 {
		if m = creuser(m, 1); m.Jour > 400 {
			t.Fatal("le gisement ne s'épuise pas")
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
				if e.Texte != "Carrière : le gisement s'épuise (argile), il reste moins de 90 jours au rythme actuel. Il en sortira ensuite 250 par jour, au lieu de 1000." {
					t.Errorf("« %s »", e.Texte)
				}
			}
		}
	}
	if alerte == 0 || citer(m, "Carrière : le gisement est épuisé, il n'en sortira plus que 250 par jour.") != 1 {
		t.Errorf("alerte le jour %d, journal : %+v", alerte, m.Journal)
	}
}

// vider emporte chaque jour ce qui est sorti : rien ne freine le site. Il donne ce qui en sort chaque jour.
func vider(c Catalogue, m Monde, id string, jours int) (Monde, []int) {
	var sorti []int
	for range jours {
		batiment(&m, id).Sortie.Quantite = 0
		m = Journee(c, m)
		sorti = append(sorti, batiment(&m, id).Fait)
	}
	return m, sorti
}

func TestUnGisementRicheDonneQuatreFoisCeQueDitLaMap(t *testing.T) {
	riche := fouille
	riche.Gisements.Richesse = 400
	m, sorti := vider(riche, NouveauMonde(riche, bassin(60_000), 1), "argile", 300)
	total := 0
	for jour, n := range sorti {
		attendu := 1000
		if jour >= 240 {
			attendu = 250
		}
		if n != attendu {
			t.Fatalf("jour %d : il sort %d, attendu %d", jour+1, n, attendu)
		}
		if jour < 240 {
			total += n
		}
	}
	if n := m.Carte.Noeud("argile").Gisement; total != 240_000 || m.Gisements[0].Extrait != total || n != 60_000 {
		t.Errorf("il est sorti %d avant la baisse, %+v ; la map dit %d", total, m.Gisements, n)
	}
}

func TestUnSiteEpuiseResteOuvertEtDonneSonFilon(t *testing.T) {
	m, sorti := vider(fouille, NouveauMonde(fouille, bassin(3100), 1), "argile", 60)
	// Le dernier jour plein donne au moins le filon.
	if !slices.Equal(sorti[:5], []int{1000, 1000, 1000, 250, 250}) || slices.Max(sorti[5:]) != 250 || slices.Min(sorti[5:]) != 250 {
		t.Errorf("%v", sorti)
	}
	b := batiment(&m, "argile")
	if b.Etat != Epuise || b.Frais(fouille) != fouille.Fiche(Extraction).Frais || b.Depenses != b.Frais(fouille)+Euros(250) || m.Frein(fouille, *b) != FreinPlace {
		t.Errorf("%+v, %v", b, m.Frein(fouille, *b))
	}
	// Plein, il s'arrête comme un autre : le filon ne déborde pas.
	b.Sortie.Quantite = b.PlaceSortie(fouille) - 100
	m.Coupes = append(m.Coupes, Lien{De: "argile", A: "poterie"})
	if m = creuser(m, 1); batiment(&m, "argile").Fait != 100 || batiment(&m, "argile").Etat != Plein {
		t.Errorf("%+v", batiment(&m, "argile"))
	}
}

func TestAgrandirUnSiteEpuiseAugmenteSonFilon(t *testing.T) {
	m, _ := vider(fouille, NouveauMonde(fouille, bassin(3000), 1), "argile", 10)
	for niveau := 2; niveau <= 3; niveau++ {
		var sorti []int
		if m, sorti = vider(fouille, reussir(t)(Agrandir(fouille, m, "argile")), "argile", 5); slices.Min(sorti) != 250*niveau || slices.Max(sorti) != 250*niveau {
			t.Errorf("niveau %d : %v", niveau, sorti)
		}
	}
}

func TestUnSiteEpuiseSeVendEtSeRachete(t *testing.T) {
	m, _ := vider(fouille, NouveauMonde(fouille, bassin(3000), 1), "argile", 10)
	m = reussir(t)(Revendre(fouille, m, "argile"))
	m = reussir(t)(Acheter(fouille, m, "argile"))
	if m, sorti := vider(fouille, m, "argile", 3); !slices.Equal(sorti, []int{250, 250, 250}) || reste(m, "argile") != 0 {
		t.Errorf("%v, il reste %d", sorti, reste(m, "argile"))
	}
}

func TestUnePanneArreteAussiLeFilon(t *testing.T) {
	c := fouille
	m, _ := vider(c, NouveauMonde(c, bassin(3000), 1), "argile", 10)
	m.Aleas = []Alea{{Sorte: EnPanne, Genre: Extraction, Debut: m.Jour + 1, Fin: m.Jour + 2}}
	if _, sorti := vider(c, m, "argile", 3); !slices.Equal(sorti, []int{0, 0, 250}) {
		t.Errorf("%v", sorti)
	}
}

// La richesse se lit chaque jour : la baisser ne rend pas un reste négatif, la monter rend tout ce qu'elle promet.
func TestLaRichesseVautAussitot(t *testing.T) {
	m, _ := vider(fouille, NouveauMonde(fouille, bassin(4000), 1), "argile", 10)
	for richesse, attendu := range map[int]int{50: 0, 100: 0, 200: 4000, 400: 12_000} {
		c := fouille
		c.Gisements.Richesse = richesse
		if r, fini := m.Reste(c, m.Carte.Noeud("argile")); !fini || r != attendu {
			t.Errorf("à %d %%, il reste %d, attendu %d", richesse, r, attendu)
		}
	}
}

func TestUnGisementSansFinNeChangePas(t *testing.T) {
	riche := fouille
	riche.Gisements = ReglesDesGisements{Richesse: 400, Filon: 60}
	a, b := NouveauMonde(fouille, bassin(0), 5), NouveauMonde(riche, bassin(0), 5)
	for range 200 {
		a, b = Journee(fouille, a), Journee(riche, b)
	}
	if !reflect.DeepEqual(a, b) || a.Gisements != nil || citer(a, "gisement") != 0 || batiment(&a, "argile").Etat == Epuise {
		t.Errorf("%+v", a.Gisements)
	}
}

// Un site que son atelier freine plus que son filon ne baissera pas : rien à annoncer.
func TestRienNeSAnnonceQuandLeFilonSuffit(t *testing.T) {
	m := NouveauMonde(fouille, bassin(60_000), 1)
	batiment(&m, "argile").Niveau = 5
	m = creuser(m, 12)
	if b := batiment(&m, "argile"); b.Fait == 0 || b.Fait > b.Filon(fouille) || m.SEpuise(fouille, *b) {
		t.Fatalf("l'essai ne prouve rien : %+v", b)
	}
	batiment(&m, "argile").Fait = batiment(&m, "argile").Filon(fouille) + 1
	if !m.SEpuise(fouille, *batiment(&m, "argile")) {
		t.Error("il donne plus que son filon, et n'en a plus pour longtemps")
	}
}

func TestUneCommandeCompteLeFilon(t *testing.T) {
	m := creuser(NouveauMonde(fouille, bassin(3000), 1), 20)
	if b := batiment(&m, "argile"); b.Etat != Epuise || b.Fait != 250 || batiment(&m, "poterie").Fait != 125 {
		t.Fatalf("l'essai ne prouve rien : %+v", b)
	}
	if clients := m.clientsPossiblesDe(fouille, false); !slices.Contains(clients, "ville vaisselle") {
		t.Errorf("la ville ne la demande plus : %v", clients)
	}
	commande := Commande{Parue: m.Jour, Ville: "ville", Produit: "vaisselle", Quantite: 1000, Prix: Euros(8), Montant: Euros(9600), Echeance: m.Jour + 20, Maison: "joueur", Vite: true}
	if p := m.Prevoir(fouille, commande, "joueur"); !p.Suffit || p.ParJour != 125 {
		t.Errorf("%+v", p)
	}
	trop := commande
	trop.Quantite = 10_000
	if m.Prevoir(fouille, trop, "joueur").Suffit {
		t.Error("elle compte plus que le filon")
	}
	m.Commandes = append(m.Commandes, commande)
	if m = creuser(m, 20); m.Honorees != 1 {
		t.Errorf("%+v", m.Commandes)
	}
}

func TestRouvrirRendUnSiteFerme(t *testing.T) {
	m := NouveauMonde(fouille, bassin(3000), 1)
	batiment(&m, "argile").Etat = "vide"
	m.Gisements = []Gisement{{Noeud: "argile", Extrait: 3000, Annonce: true}}
	m.Rouvrir()
	riche := fouille
	riche.Gisements.Richesse = 400
	if m, sorti := vider(riche, m, "argile", 12); !slices.Equal(sorti[:9], slices.Repeat([]int{1000}, 9)) || sorti[9] != 250 || citer(m, "il reste moins de 90 jours") != 1 {
		t.Errorf("%v, journal : %+v", sorti, m.Journal)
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

// Un concurrent garde le filon d'un site épuisé, et son sous-sol ne se raconte pas.
func TestUnConcurrentGardeUnSiteEpuise(t *testing.T) {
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
	if b := batiment(&m, "argile"); b.Fait == 0 || b.Fait > b.Filon(fouille) || b.Depenses == 0 {
		t.Errorf("%+v", b)
	}
	if batiment(&m, "gaz").Niveau != 5 || citer(m, "gisement") != 0 {
		t.Errorf("il n'investit plus, ou se raconte : %+v", m.Journal)
	}
	if m = creuser(NouveauMonde(fouille, k, 1), 10); citer(m, "90 jours") != 0 {
		t.Errorf("son sous-sol est public : %+v", m.Journal)
	}
}
