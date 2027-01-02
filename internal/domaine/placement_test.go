package domaine

import (
	"errors"
	"math"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// urbain donne des zones à ce catalogue. Une ville de 3 000 habitants y a tant de places.
func urbain(c Catalogue, places int) Catalogue {
	c.Placement = Placement{Places: places, Habitants: 5000, CentreMax: 15.5, CentreDes: 60_000, CentrePar: 25_000, Marge: 3, Noms: []string{"des Tilleuls", "du Gué"}, Zones: []Zone{
		{Nom: Centre, Rayon: 12, Terrain: Euros(3_600), Genres: []Genre{Boutique}, Distance: 1},
		{Nom: Faubourgs, Rayon: 20, Terrain: Euros(2_400), Genres: []Genre{Boutique, Atelier}, Distance: 2},
		{Nom: Campagne, Rayon: 30, Terrain: Euros(1_500), Genres: []Genre{Atelier, Ferme}},
	}}
	return c
}

// auCalme donne le même catalogue avec des concurrents qui ne s'étendent pas.
func auCalme(places int) Catalogue { return urbain(ambitieux(sage), places) }

func routeDe(m Monde, boutique string) (r Route) {
	for _, v := range m.Villes {
		for _, x := range v.Routes {
			if x.Boutique == boutique {
				r = x
			}
		}
	}
	return r
}

// Critères : une boutique posée ouvre là, se relie seule aux siens, et coûte le prix de la zone. Dans les faubourgs, ses clients la comptent à distance 2.
func TestPoserUneBoutique(t *testing.T) {
	c := auCalme(20)
	m := ouvrirLesComptoirs(t, c, comptoirs(3))
	parts := map[int]float64{}
	for _, x := range []struct {
		ou       Place
		prix     Centimes
		distance int
	}{{Place{X: 9.04, Z: 0}, Euros(3_600), 1}, {Place{X: 16, Z: 0}, Euros(2_400), 2}} {
		apres := reussir(t)(Poser(c, m, "nord", Boutique, []string{"pain"}, x.ou))
		if len(apres.Poses) != 1 || len(m.Poses) != 0 {
			t.Fatalf("%+v, et avant %+v", apres.Poses, m.Poses)
		}
		p := apres.Poses[0]
		b := apres.batiment(p.Id)
		if p.Ville != "nord" || p.Place != x.ou.arrondir() || p.Prix != x.prix || b == nil || b.Genre != Boutique || b.Nom != "Boutique des Tilleuls" || enRayon(*b)[0] != "pain" {
			t.Errorf("%+v, %+v", p, b)
		}
		if paye := m.Maisons[0].Tresorerie - apres.Maisons[0].Tresorerie; paye != x.prix || apres.Maisons[0].Investi != x.prix || apres.PrixDeRevente(c, *b) != x.prix/2 {
			t.Errorf("payé %v, investi %v, attendu %v", paye, apres.Maisons[0].Investi, x.prix)
		}
		if !slices.Contains(apres.LiensOuverts(), Lien{De: "j-atelier", A: p.Id}) || apres.Noeud(p.Id).Ville != "nord" {
			t.Errorf("elle n'est pas reliée : %v", apres.Liens)
		}
		if r := routeDe(apres, p.Id); r.Distance != x.distance {
			t.Errorf("à distance %d, attendu %d", r.Distance, x.distance)
		}
		for range 10 {
			apres = Journee(c, apres)
		}
		parts[x.distance] = routeDe(apres, p.Id).Part
	}
	if parts[2] <= 0 || parts[1] <= parts[2] {
		t.Errorf("les parts par distance : %v", parts)
	}
}

// Critère : trop près, dans la mauvaise zone ou hors de la ville, le serveur refuse et dit pourquoi. Le verdict demandé avant le clic est le même.
func TestUnePlaceSeRefuseAvecSaRaison(t *testing.T) {
	c := auCalme(20)
	m := ouvrirLesComptoirs(t, c, comptoirs(3))
	chez := *m.Carte.Noeud("j-atelier").Place
	for _, x := range []struct {
		ville string
		genre Genre
		quoi  string
		ou    Place
		refus error
		dit   string
	}{
		{"nord", Boutique, "pain", Place{X: 4}, ErrTropPres, "centre-ville"},
		{"nord", Atelier, "pain", Place{X: chez.X + 4, Z: chez.Z}, ErrTropPres, "Atelier"},
		{"nord", Atelier, "pain", Place{X: 9}, ErrZone, "Au centre, on n'ouvre qu'une boutique"},
		{"nord", Ferme, "ble", Place{X: 9}, ErrZone, "une boutique"},
		{"nord", Ferme, "ble", Place{X: 16}, ErrZone, "Dans les faubourgs"},
		{"nord", Boutique, "pain", Place{X: 25}, ErrZone, "À la campagne"},
		{"nord", Ferme, "ble", Place{X: 31}, ErrHorsVille, "hors"},
		{"nord", Ferme, "ble", Place{X: math.NaN()}, ErrHorsVille, "hors"},
		{"nord", Ferme, "ble", Place{X: math.Inf(1)}, ErrHorsVille, "hors"},
		{"lune", Ferme, "ble", Place{X: 25}, ErrVille, "ville"},
		{"nord", Extraction, "ble", Place{X: 25}, ErrSol, "gisement"},
	} {
		_, verdict := m.Juger(c, x.ville, x.genre, x.ou)
		apres, err := Poser(c, m, x.ville, x.genre, []string{x.quoi}, x.ou)
		if !errors.Is(verdict, x.refus) || !strings.Contains(verdict.Error(), x.dit) || err == nil || err.Error() != verdict.Error() || len(apres.Poses) > 0 {
			t.Errorf("%+v : verdict %v, ordre %v", x, verdict, err)
		}
	}
	for _, x := range []struct {
		genre Genre
		quoi  []string
		refus error
	}{{Atelier, []string{"pain", "vin"}, ErrUnSeul}, {Atelier, []string{"ble"}, ErrUsage}, {Boutique, nil, ErrUsage}} {
		if _, err := Poser(c, m, "nord", x.genre, x.quoi, Place{X: 16}); !errors.Is(err, x.refus) {
			t.Errorf("%+v : %v", x, err)
		}
	}
	m.Maisons[0].Tresorerie = Euros(2_399)
	if _, err := Poser(c, m, "nord", Atelier, []string{"pain"}, Place{X: 16}); !errors.Is(err, ErrArgent) {
		t.Errorf("sans la caisse : %v", err)
	}
}

// avecPuits ajoute un gisement à vendre, loin dans la campagne du nord.
func avecPuits() Carte {
	k := comptoirs(0)
	k.Noeuds = append(k.Noeuds, Noeud{Id: "puits", Ville: "nord", Genre: Extraction, Produit: "gaz", AVendre: Euros(1_000), Gisement: 50_000, Place: &Place{X: -28}})
	return k
}

// Critères : à sa limite, une ville n'accepte plus ni boutique ni atelier, de personne. On y ouvre encore une ferme ou une extraction, et l'on agrandit.
func TestUneVillePleineNAcceptePlusDeBoutiqueNiDAtelier(t *testing.T) {
	c := urbain(ambitieux(audacieux), 4)
	c.Produits = fouille.Produits
	m := ouvrirLesComptoirs(t, c, avecPuits())
	if prises, limite := m.Occupation(c, "nord"); prises != 4 || limite != 4 {
		t.Fatalf("%d places prises sur %d", prises, limite)
	}
	for _, genre := range []Genre{Boutique, Atelier} {
		if _, err := Poser(c, m, "nord", genre, []string{"pain"}, Place{X: 16}); !errors.Is(err, ErrPleine) || !strings.Contains(err.Error(), "4 places prises sur 4") {
			t.Errorf("%s : %v", genre, err)
		}
	}
	joueur := reussir(t)(Poser(c, m, "nord", Ferme, []string{"lait"}, Place{X: 25}))
	joueur = reussir(t)(Acheter(c, joueur, "puits"))
	joueur = reussir(t)(Agrandir(c, joueur, "j-atelier"))
	if prises, _ := joueur.Occupation(c, "nord"); prises != 4 {
		t.Errorf("une ferme ou une extraction prend une place : %d", prises)
	}
	for range 30 {
		m = Journee(c, m)
	}
	if prises, _ := m.Occupation(c, "nord"); prises != 4 {
		t.Errorf("un concurrent a ouvert : %d places prises", prises)
	}
	if len(m.Poses) == 0 {
		t.Error("il ne s'étend nulle part : l'essai ne prouve rien")
	}
}

// Critère : sous le nombre de ses bâtiments, une ville n'en ferme aucun. La limite suit les habitants, et les zones gardent la taille du premier jour.
func TestUneVilleQuiChangeDeTailleNeFermeRien(t *testing.T) {
	c := auCalme(1)
	c.Placement.Habitants = 1000
	m := ouvrirLesComptoirs(t, c, comptoirs(0))
	zones := m.Zones(c, "nord")
	m.Villes[0].Habitants = 1500
	ouverts := len(m.Presents())
	for range 30 {
		m = Journee(c, m)
	}
	if prises, limite := m.Occupation(c, "nord"); prises != 4 || limite != 2 || len(m.Presents()) != ouverts {
		t.Errorf("%d places prises sur %d, %d bâtiments et villes, attendu %d", prises, limite, len(m.Presents()), ouverts)
	}
	if _, err := Poser(c, m, "nord", Atelier, []string{"pain"}, Place{X: 16}); !errors.Is(err, ErrPleine) {
		t.Errorf("au-dessus de sa limite : %v", err)
	}
	m.Villes[0].Habitants = 90_000
	if _, limite := m.Occupation(c, "nord"); limite != 91 || !reflect.DeepEqual(m.Zones(c, "nord"), zones) {
		t.Errorf("limite %d, zones %+v, attendu %+v", limite, m.Zones(c, "nord"), zones)
	}
	reussir(t)(Poser(c, m, "nord", Atelier, []string{"pain"}, Place{X: 16}))
}

func TestLesZonesSuiventLaTailleDeLaVille(t *testing.T) {
	r := auCalme(20).Placement
	for _, x := range []struct {
		habitants        int
		loin             float64
		centre, campagne float64
		limite           int
	}{{39_000, 20, 12, 30, 27}, {61_000, 27, 12.04, 30, 32}, {85_000, 28, 13, 31, 37}, {236_000, 37, 15.5, 40, 67}} {
		z := r.zones(x.habitants, x.loin)
		if math.Abs(z[0].Rayon-x.centre) > 1e-9 || z[1].Rayon != 20 || z[2].Rayon != x.campagne || r.Limite(x.habitants) != x.limite {
			t.Errorf("%+v : %+v, %d places", x, z, r.Limite(x.habitants))
		}
	}
}

// Critère : la place d'un bâtiment vendu redevient libre pour tous, qu'il vienne de la map ou qu'il ait été posé. Seul un gisement revient en vente, et garde son sol.
func TestLaPlaceDUnBatimentVenduRedevientLibre(t *testing.T) {
	c := auCalme(4)
	c.Produits = fouille.Produits
	m := ouvrirLesComptoirs(t, c, avecPuits())
	boutique := *m.Carte.Noeud("j-boutique").Place
	if _, err := m.Juger(c, "nord", Boutique, boutique); !errors.Is(err, ErrTropPres) {
		t.Fatalf("elle est prise : %v", err)
	}
	m = reussir(t)(Revendre(c, m, "j-boutique"))
	m = Journee(c, m)
	if m.batiment("j-boutique") != nil || slices.Contains(enVente(c, m), "j-boutique") {
		t.Error("le bâtiment vendu est revenu")
	}
	if trouvee, existe := m.sols(c, m.Plateaux())["nord"].trouver(Boutique, nil); !existe || trouvee.Zone != Centre {
		t.Errorf("un concurrent ne la trouve pas : %+v", trouvee)
	}
	m = reussir(t)(Poser(c, m, "nord", Boutique, []string{"pain"}, boutique))
	premiere := m.Poses[0].Id
	m = reussir(t)(Revendre(c, m, premiere))
	if len(m.Poses) != 0 || len(m.Revendus) != 1 || slices.ContainsFunc(m.LiensOuverts(), func(l Lien) bool { return l.A == premiere }) || routeDe(m, premiere).Boutique != "" {
		t.Errorf("il reste quelque chose de %s : %+v, %v", premiere, m.Poses, m.Revendus)
	}
	m = reussir(t)(Poser(c, m, "nord", Boutique, []string{"pain"}, boutique))
	if id := m.Poses[0].Id; id == premiere {
		t.Errorf("%s sert deux fois", id)
	}

	m = reussir(t)(Acheter(c, m, "puits"))
	m = reussir(t)(Revendre(c, m, "puits"))
	if !slices.Equal(enVente(c, m), []string{"puits"}) {
		t.Errorf("à vendre : %v", enVente(c, m))
	}
	if _, err := m.Juger(c, "nord", Ferme, Place{X: -27, Z: 1}); !errors.Is(err, ErrTropPres) {
		t.Errorf("on construit sur un gisement : %v", err)
	}
	m.entamer("puits").Extrait = 50_000
	if _, err := m.Juger(c, "nord", Ferme, Place{X: -27, Z: 1}); !errors.Is(err, ErrTropPres) || !slices.Equal(enVente(c, m), []string{"puits"}) {
		t.Errorf("épuisé, il se rachète encore, et garde son sol : %v, à vendre : %v", err, enVente(c, m))
	}
}

// Une route finit d'arriver après la vente de son départ : elle garde le nom et la ville d'où elle vient.
func TestUneRouteSeSouvientDUnBatimentPoseEtVendu(t *testing.T) {
	c := auCalme(20)
	m := ouvrirLesComptoirs(t, c, comptoirs(0))
	m = reussir(t)(Poser(c, m, "sud", Boutique, []string{"pain"}, Place{X: 8}))
	m = reussir(t)(Poser(c, m, "nord", Atelier, []string{"pain"}, Place{X: 16}))
	boutique, atelier := m.Poses[0].Id, m.Poses[1].Id
	m = reussir(t)(Expedier(c, m, atelier, boutique, 100))
	if x := m.Trajets[0]; x.Km != 100 {
		t.Fatalf("%+v", x)
	}
	for range 30 {
		if m = Journee(c, m); m.Trajets[0].Attendu() > 0 {
			break
		}
	}
	m = reussir(t)(Revendre(c, m, atelier))
	if n := m.Noeud(atelier); m.batiment(atelier) != nil || len(m.Trajets) != 1 || n.Ville != "nord" || n.Nom == "" {
		t.Fatalf("%+v, %+v", n, m.Trajets)
	}
	if _, err := m.Juger(c, "nord", Atelier, Place{X: 16}); err != nil {
		t.Errorf("sa place est pourtant libre : %v", err)
	}
	for range 30 {
		m = Journee(c, m)
	}
	if len(m.Trajets) != 0 || len(m.Poses) != 1 {
		t.Errorf("%+v, %+v", m.Trajets, m.Poses)
	}
}

// Critère : une commande ne porte sur un produit que le joueur ne fait pas que s'il reste assez de places pour l'ouvrir, et personne ne les prend tant qu'elle attend.
func TestUneCommandeLaisseLaPlaceDeLOuvrir(t *testing.T) {
	for _, x := range []struct{ places, atelier int }{{4, 0}, {5, 1}} {
		c := urbain(vendeurs, x.places)
		m := ouvrirLesComptoirs(t, c, comptoirs(3))
		offres := 0
		for _, o := range m.clientsPossibles(c, true) {
			if o.Produit == "vin" {
				offres++
				reussir(t)(Poser(c, m, "nord", Atelier, []string{"vin"}, Place{X: 16}))
			}
		}
		if offres != x.atelier {
			t.Errorf("%d places : %d offres de vin", x.places, offres)
		}
	}
	// Sur un sol trop petit, la limite ne suffit pas.
	c := urbain(vendeurs, 20)
	c.Placement.Zones[1].Genres, c.Placement.Zones[2].Genres = []Genre{Boutique}, []Genre{Ferme, Atelier}
	m := ouvrirLesComptoirs(t, c, comptoirs(3))
	s := m.sols(c, m.Plateaux())["nord"]
	if !s.accueille(c, map[string]bool{"vin": true}) {
		t.Error("la campagne a pourtant de la place")
	}
	for r := 20.0; r < 31; r += 2 {
		for angle := 0.0; angle < 2*math.Pi; angle += 0.1 {
			s.pris = append(s.pris, voisin{Place{X: r * math.Cos(angle), Z: r * math.Sin(angle)}, "Ferme"})
		}
	}
	s.recherches = map[Genre]*recherche{}
	if s.accueille(c, map[string]bool{"vin": true}) {
		t.Error("il n'y a plus un mètre de campagne")
	}

	c = urbain(ambitieux(audacieux), 20)
	m = ouvrirLesComptoirs(t, c, comptoirs(0))
	for _, ville := range []string{"nord", "sud"} {
		m.Commandes = append(m.Commandes, Commande{Parue: len(m.Commandes) + 1, Ville: ville, Produit: "vin", Quantite: 10, Expire: 100, Echeance: 200})
	}
	if m.sEtendre(c); len(m.Poses) != 0 {
		t.Errorf("il construit où une commande attend : %+v", m.Poses)
	}
}

// Critère : une partie d'avant le placement garde ses bâtiments où ils sont, et le sol des terrains sans gisement est libre.
func TestUnePartieDAvantLePlacementGardeSesPlaces(t *testing.T) {
	avant, c := ambitieux(sage), auCalme(20)
	k := comptoirs(3)
	k.noeud("nord-b").Place = &Place{X: 24}
	m := ouvrirLesComptoirs(t, avant, k)
	m = reussir(t)(Construire(avant, m, "nord-a", Atelier, []string{"vin"}))
	prix := m.PrixDeRevente(avant, *m.batiment("nord-a"))
	m = Journee(c, m)
	if b := m.batiment("nord-a"); b == nil || m.Noeud("nord-a").Place != k.noeud("nord-a").Place || m.PrixDeRevente(c, *b) != prix {
		t.Errorf("%+v, %v", b, prix)
	}
	if len(m.Terrains(c)) != 0 {
		t.Errorf("encore à vendre : %v", enVente(c, m))
	}
	if _, err := Construire(c, m, "nord-b", Atelier, []string{"vin"}); !errors.Is(err, ErrTerrain) {
		t.Errorf("un terrain se vend encore : %v", err)
	}
	m = reussir(t)(Poser(c, m, "nord", Ferme, []string{"raisin"}, *k.Noeud("nord-b").Place))
	if m = reussir(t)(Revendre(c, m, "nord-a")); len(m.Terrains(c)) != 0 {
		t.Errorf("revendu, il revient en vente : %v", enVente(c, m))
	}
}

// Critère : une map à un niveau garde ses terrains.
func TestUneMapAUnNiveauGardeSesTerrains(t *testing.T) {
	c := urbain(essai, 20)
	m := NouveauMonde(c, carte, 1)
	for m.Jour < 3 {
		m = Journee(c, m)
	}
	if !slices.Equal(enVente(c, m), []string{"terrain"}) || m.PlacesLibres(c) {
		t.Errorf("à vendre : %v", enVente(c, m))
	}
	if _, err := Poser(c, m, "pres", Boutique, []string{"pain"}, Place{X: 9}); !errors.Is(err, ErrTerrains) {
		t.Errorf("on y pose : %v", err)
	}
	reussir(t)(Acheter(c, m, "terrain"))
}

// Un concurrent suit les règles du joueur : des places permises, au prix de la zone. Sa boutique est au plus près du centre, le reste au moins cher. Il laisse une part des places.
func TestUnConcurrentPoseCommeLeJoueur(t *testing.T) {
	x := audacieux
	x.Laisse = 50
	c := urbain(ambitieux(x), 12) // huit places libres au départ dans le nord, douze dans le sud
	m := ouvrirLesComptoirs(t, c, comptoirs(3))
	genres := map[Genre]int{}
	for range 120 {
		avant := m
		m = Journee(c, m)
		// Le joueur, la veille, à la même place : même verdict et même prix.
		rejoue := avant.Copie()
		rejoue.Maisons[0].Tresorerie = Euros(1_000_000)
		for _, p := range m.Poses[len(avant.Poses):] {
			b := m.batiment(p.Id)
			produits := enRayon(*b)
			if b.Genre != Boutique {
				produits = []string{b.Produit}
			}
			genres[b.Genre]++
			rejoue = reussir(t)(Poser(c, rejoue, p.Ville, b.Genre, produits, p.Place))
			siennes, moins := rejoue.Poses[len(rejoue.Poses)-1], Euros(1_500)
			if b.Genre == Boutique {
				moins = p.Prix
			}
			if siennes.Prix != p.Prix || siennes.Distance != p.Distance || p.Prix > moins {
				t.Errorf("il paie %v pour %+v, le joueur %v", p.Prix, p, siennes.Prix)
			}
			if b.Genre != Boutique {
				continue
			}
			for r := float64(EcartMinimal); r < math.Hypot(p.Place.X, p.Place.Z)-pasDEssai; r += pasDEssai {
				for angle := 0.0; angle < 2*math.Pi; angle += 0.05 {
					if _, err := avant.Juger(c, p.Ville, Boutique, Place{X: r * math.Cos(angle), Z: r * math.Sin(angle)}); err == nil {
						t.Fatalf("%+v n'est pas au plus près : %.1f est libre", p.Place, r)
					}
				}
			}
		}
		for _, v := range m.Villes {
			if prises, limite := m.Occupation(c, v.Id); limite-prises < (map[string]int{"nord": 4, "sud": 6})[v.Id] {
				t.Fatalf("%s : il ne laisse que %d places", v.Nom, limite-prises)
			}
		}
	}
	if genres[Boutique] == 0 || genres[Atelier] == 0 || genres[Ferme] == 0 {
		t.Errorf("il n'a posé que %v", genres)
	}
}

// Critère : même graine et mêmes ordres, même partie, places des concurrents comprises.
func TestLesPlacesSeRejouent(t *testing.T) {
	c := urbain(ambitieux(audacieux), 20)
	vivre := func() Monde {
		m := ouvrirLesComptoirs(t, c, comptoirs(3))
		for range 60 {
			if m.Jour == 1 {
				m = reussir(t)(Poser(c, m, "sud", Boutique, []string{"pain"}, Place{X: 0, Z: -18}))
			}
			m = Journee(c, m)
		}
		return m
	}
	m := vivre()
	if len(m.Poses) < 4 {
		t.Fatalf("les concurrents n'ont rien posé : %+v", m.Poses)
	}
	for range 3 {
		if autre := vivre(); !reflect.DeepEqual(autre, m) {
			t.Fatalf("une autre partie : %+v, et %+v", autre.Poses, m.Poses)
		}
	}
	ids, noms := map[string]bool{}, map[string]bool{}
	for _, p := range m.Poses {
		ids[p.Id], noms[p.Ville+p.Nom] = true, true
	}
	if len(ids) != len(m.Poses) || len(noms) != len(m.Poses) {
		t.Errorf("des id ou des noms servent deux fois : %+v", m.Poses)
	}
}

// Un nœud de la map ne peut pas prendre l'id d'un bâtiment posé.
func TestUnIdDeBatimentPoseEstRefuseDansUneMap(t *testing.T) {
	k := comptoirs(1)
	k.Noeuds[len(k.Noeuds)-1].Id = idPose(3)
	if err := k.Verifier(varie); err == nil || !strings.Contains(err.Error(), "pose:3") {
		t.Errorf("%v", err)
	}
}
