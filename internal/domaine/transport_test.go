package domaine

import (
	"errors"
	"reflect"
	"strings"
	"testing"
)

// routier ajoute le transport à ceux qui vendent des matières. Une unité de taille 1 coûte 10 centimes pour 100 km.
var routier = func() Catalogue {
	c := vendeurs
	c.Transport = Transport{Prix: 10, Vitesse: 200}
	return c
}()

// loin met les deux villes à tant de kilomètres.
func loin(km float64) Carte {
	k := deuxBassins()
	k.KmParUnite = 10
	k.Noeuds[0].Place, k.Noeuds[6].Place = &Place{}, &Place{X: km / 10}
	return k
}

func rouler(m Monde, jours int) Monde {
	for range jours {
		m = Journee(routier, m)
	}
	return m
}

// sansArgile donne deux villes à tant de kilomètres. La carrière de l'ouest est vide, celle de l'est est pleine et n'a plus d'atelier à servir.
func sansArgile(t *testing.T, km float64) Monde {
	m := NouveauMonde(routier, loin(km), 1)
	batiment(&m, "ouest-argile").Etat = Vide
	batiment(&m, "ouest-argile").Sortie = Stock{Produit: "argile"}
	entree(&m, "ouest-poterie", "argile").Quantite, entree(&m, "ouest-poterie", "argile").Valeur = 0, 0
	batiment(&m, "est-argile").Sortie.ajouter(100, 1, 20_000)
	return reussir(t)(Relier(m, "est-argile", "est-poterie", false))
}

func TestUneLivraisonMetUnJourParTrancheDe200Km(t *testing.T) {
	for _, x := range []struct {
		km    float64
		jours int
	}{{1, 1}, {200, 1}, {201, 2}, {400, 2}, {950, 5}} {
		m := reussir(t)(Expedier(routier, sansArgile(t, x.km), "est-argile", "ouest-poterie", 20))
		if r := m.Trajets[0]; r.Km != int(x.km) {
			t.Fatalf("%v km : %+v", x.km, r)
		}
		caisse := m.Maisons[0].Tresorerie
		m = rouler(m, 1)
		depart, cout := m.Jour, routier.Transport.Cout(Produit{Taille: 1}, int(x.km), 20)
		r := m.Trajets[0]
		if r.Parti != 20 || r.Cout != cout || len(r.EnRoute) != 1 || r.EnRoute[0].Valeur != r.Valeur+cout {
			t.Fatalf("%v km : %+v, attendu %v de transport", x.km, r, cout)
		}
		// La caisse baisse au départ de ce que disent les bâtiments, et du transport.
		a := m.Maisons[0]
		attendu := caisse - cout
		for _, b := range a.Batiments {
			attendu += b.Ventes - b.Depenses
		}
		if a.Tresorerie != attendu {
			t.Errorf("%v km : il reste %v, attendu %v", x.km, a.Tresorerie, attendu)
		}
		for m.Trajets[0].Recu == 0 && m.Jour < depart+20 {
			m = rouler(m, 1)
		}
		if m.Jour != depart+x.jours || m.Trajets[0].Recu != 20 || batiment(&m, "ouest-poterie").Fait != 10 {
			t.Errorf("%v km : %d arrivés après %d jours, %d pots", x.km, m.Trajets[0].Recu, m.Jour-depart, batiment(&m, "ouest-poterie").Fait)
		}
	}
}

func TestLeTransportCouteSelonLaDistanceLaQuantiteEtLaTaille(t *testing.T) {
	tarif := Transport{Prix: 10, Vitesse: 200}
	for _, x := range []struct {
		taille, km, n int
		cout          Centimes
	}{{1, 100, 1, 10}, {0, 100, 1, 10}, {1, 250, 30, 750}, {10, 250, 30, 7_500}, {1, 104, 1, 10}, {1, 105, 1, 11}} {
		if n := tarif.Cout(Produit{Taille: x.taille}, x.km, x.n); n != x.cout {
			t.Errorf("%+v : %v", x, n)
		}
	}
}

func TestLaPlaceALArriveeReduitLEnvoi(t *testing.T) {
	m := sansArgile(t, 100)
	batiment(&m, "est-argile").Sortie.ajouter(3000, 1, 0)
	s := entree(&m, "ouest-poterie", "argile")
	p := batiment(&m, "ouest-poterie")
	// L'atelier est freiné et ne fait rien : il ne reste que la place libre.
	p.Etat, p.Fait = Plein, 0
	s.Quantite = p.PlaceEntree(routier, "argile") - 7
	batiment(&m, "est-argile").Etat = Vide
	m = reussir(t)(Expedier(routier, m, "est-argile", "ouest-poterie", 50))
	m = rouler(m, 1)
	if r := m.Trajets[0]; r.Parti != 7 || r.Cout != 70 {
		t.Errorf("il y avait de la place pour 7 : %+v", r)
	}
	// Sur un an, rien n'attend jamais devant une porte pleine tant que l'atelier tourne.
	m = reussir(t)(Expedier(routier, sansArgile(t, 700), "est-argile", "ouest-poterie", 10_000))
	for range 60 {
		m = rouler(m, 1)
		for _, e := range m.Trajets[0].EnRoute {
			if e.Arrivee <= m.Jour {
				t.Fatalf("jour %d : %+v attend à la porte", m.Jour, e)
			}
		}
	}
	if batiment(&m, "ouest-poterie").Fait == 0 {
		t.Error("la poterie ne reçoit rien")
	}
}

func TestSaVillePasseAvantLaRoute(t *testing.T) {
	temoin := rouler(NouveauMonde(routier, loin(100), 1), 30)
	m := NouveauMonde(routier, loin(100), 1)
	batiment(&m, "ouest-gaz").Etat = Vide
	m = rouler(reussir(t)(Expedier(routier, m, "est-gaz", "ouest-poterie", 10_000)), 30)
	if a, b := flux(m, "est-gaz", "est-poterie"), flux(temoin, "est-gaz", "est-poterie"); a != b || a == 0 {
		t.Errorf("la poterie de la ville reçoit %d au lieu de %d", a, b)
	}
	if m.Trajets[0].Parti == 0 {
		t.Error("la route ne prend pas ce qui reste")
	}
}

func TestSansArgentRienNePartParLaRoute(t *testing.T) {
	m := reussir(t)(Expedier(routier, sansArgile(t, 100), "est-argile", "ouest-poterie", 20))
	for range 3 {
		m = m.Copie()
		m.Maisons[0].Faillite = false // la maison d'essai perd trop : seule sa caisse compte ici
		m.Maisons[0].Tresorerie = 199 // un centime de moins que les 20 unités
		stock := batiment(&m, "est-argile").Sortie.Quantite
		m = rouler(m, 1)
		if r := m.Trajets[0]; r.Parti != 0 || r.Cout != 0 || !r.Bloquee || len(r.EnRoute) != 0 || batiment(&m, "est-argile").Sortie.Quantite < stock {
			t.Fatalf("jour %d : %+v", m.Jour, r)
		}
	}
	if n := citer(m, "la caisse ne suffit pas au transport"); n != 1 {
		t.Errorf("le journal le dit %d fois", n)
	}
	m.Maisons[0].Tresorerie, m.Maisons[0].Faillite = Euros(1000), false
	if m = rouler(m, 1); m.Trajets[0].Parti != 20 || m.Trajets[0].Bloquee {
		t.Errorf("la caisse est pleine : %+v", m.Trajets[0])
	}
}

// Ce qui part est soit en route, soit arrivé, quoi qu'il arrive à la route.
func TestRienNeSePerdNiNeSeDoubleEnRoute(t *testing.T) {
	ok := reussir(t)
	m := ok(Expedier(routier, sansArgile(t, 700), "est-argile", "ouest-poterie", 30))
	parti, recu := 0, 0
	for jour := range 40 {
		switch jour {
		case 10:
			m = ok(Expedier(routier, m, "est-argile", "ouest-poterie", 12))
		case 15: // fermée, elle livre encore
			m = ok(Expedier(routier, m, "est-argile", "ouest-poterie", 0))
		case 17: // rouverte pendant ce temps
			m = ok(Expedier(routier, m, "est-argile", "ouest-poterie", 5))
		case 22: // et son départ est vendu
			m = ok(Revendre(routier, m, "est-argile"))
		}
		m = rouler(m, 1)
		if len(m.Trajets) > 0 {
			r := m.Trajets[0]
			parti, recu = parti+r.Parti, recu+r.Recu
			if parti != recu+r.Attendu() {
				t.Fatalf("jour %d : %d partis, %d arrivés, %d en route", m.Jour, parti, recu, r.Attendu())
			}
		}
	}
	if len(m.Trajets) != 0 || parti == 0 {
		t.Errorf("%d partis, reste %+v", parti, m.Trajets)
	}
}

func TestVendreLArriveePerdCeQuiEstEnRoute(t *testing.T) {
	ok := reussir(t)
	m := rouler(ok(Expedier(routier, sansArgile(t, 700), "est-argile", "ouest-poterie", 30)), 2)
	if _, n := m.ResteDu("ouest-poterie"); n != 60 {
		t.Errorf("%d en route", n)
	}
	if n := rouler(ok(Revendre(routier, m, "ouest-poterie")), 5); len(n.Trajets) != 0 {
		t.Errorf("vendue : %+v", n.Trajets)
	}
	if n := rouler(ok(ChangerProduit(routier, m, "ouest-poterie", "pain")), 5); len(n.Trajets) != 0 {
		t.Errorf("transformée : %+v", n.Trajets)
	}
	// Une route vers un rayon disparaît avec lui.
	m = ok(Expedier(routier, m, "est-poterie", "ouest-boutique", 5))
	m = ok(AjouterRayon(routier, m, "ouest-boutique", "pain"))
	if m = ok(RetirerRayon(routier, m, "ouest-boutique", "vaisselle")); len(m.Trajets) != 1 || m.Trajets[0].A != "ouest-poterie" {
		t.Errorf("%+v", m.Trajets)
	}
}

func TestUneRouteRelieDeuxVillesDuJoueur(t *testing.T) {
	m := NouveauMonde(routier, loin(300), 1)
	for _, x := range []struct {
		de, a   string
		n       int
		attendu error
	}{
		{"est-argile", "est-poterie", 5, ErrRoute},
		{"est-argile", "ouest-boutique", 5, ErrRoute},
		{"est-argile", "ouest-ble", 5, ErrRoute},
		{"est-argile", "ouest", 5, ErrRoute},
		{"est-argile", "inconnu", 5, ErrRoute},
		{"est-boutique", "ouest-boutique", 5, ErrRoute},
		{"est-argile", "ouest-poterie", 0, ErrQuantite},
		{"est-argile", "ouest-poterie", -1, ErrQuantite},
		{"est-argile", "ouest-poterie", quantiteMaxi + 1, ErrQuantite},
		{"inconnu", "ouest-poterie", 5, ErrBatiment},
	} {
		if n, err := Expedier(routier, m, x.de, x.a, x.n); !errors.Is(err, x.attendu) || !reflect.DeepEqual(n, m) {
			t.Errorf("%+v : %v", x, err)
		}
	}
	if _, err := Expedier(vendeurs, m, "est-argile", "ouest-poterie", 5); !errors.Is(err, ErrSansPrix) {
		t.Errorf("sans transport : %v", err)
	}
	if d := m.Destinations(routier, "est-argile"); len(d) != 1 || d[0].Id != "ouest-poterie" {
		t.Errorf("%+v", d)
	}
	// Changer la quantité n'ouvre pas une deuxième route.
	m = reussir(t)(Expedier(routier, m, "est-argile", "ouest-poterie", 5))
	m = reussir(t)(Expedier(routier, m, "est-argile", "ouest-poterie", 9))
	if len(m.Trajets) != 1 || m.Trajets[0].ParJour != 9 || citer(m, "Route ouverte") != 1 {
		t.Errorf("%+v", m.Trajets)
	}
}

func TestLEchelleDeLaMapDonneLesKilometres(t *testing.T) {
	k := loin(300)
	if n := k.Distance("est", "ouest"); n != 300 {
		t.Errorf("%d km", n)
	}
	k.KmParUnite = 0
	if n := k.Distance("ouest", "est"); n != 240 {
		t.Errorf("sans échelle : %d km", n)
	}
	k.KmParUnite = -1
	if err := k.Verifier(routier); err == nil || !strings.Contains(err.Error(), "échelle") {
		t.Errorf("%v", err)
	}
}

// Le transport est dans les comptes de la ville qui reçoit, et tout s'y retrouve au centime.
func TestLaRouteEstDansLesComptesDesDeuxVilles(t *testing.T) {
	ok := reussir(t)
	m := NouveauMonde(routier, loin(500), 3)
	m = ok(Expedier(routier, m, "est-argile", "ouest-poterie", 40))
	m = ok(Expedier(routier, m, "ouest-poterie", "est-boutique", 15))
	m = ok(Expedier(routier, m, "est-gaz", "ouest-poterie", 30))
	m = ok(Relier(m, "ouest-argile", "ouest-poterie", false))
	transport := Centimes(0)
	for jour := range 90 {
		if jour == 50 {
			m = ok(Revendre(routier, m, "est-gaz"))
		}
		avant, caisse := enReserve(m), m.Maisons[0].Tresorerie
		m = Journee(routier, m)
		j := dernier(m)
		var resultat Centimes
		paye := Centimes(0)
		for _, v := range j.Villes {
			var produits Centimes
			for _, p := range v.Produits {
				produits += p.Resultat()
			}
			if produits != v.Ventes-v.Depenses {
				t.Fatalf("jour %d : les produits font %v, la ville %+v", m.Jour, produits, v)
			}
			resultat += produits
			paye += v.Transport
		}
		attendu := Centimes(0)
		for _, r := range m.Trajets {
			attendu += r.Cout
		}
		if resultat != j.Resultat() || m.Maisons[0].Tresorerie-caisse != resultat || paye != attendu {
			t.Fatalf("jour %d : villes %v, maison %v, caisse %v, transport %v sur %v", m.Jour, resultat, j.Resultat(), m.Maisons[0].Tresorerie-caisse, paye, attendu)
		}
		if entre := duProduit(j, "").Cout; entre != enReserve(m)-avant {
			t.Fatalf("jour %d : %v non attribués, les réserves changent de %v", m.Jour, entre, enReserve(m)-avant)
		}
		transport += paye
	}
	if transport == 0 {
		t.Error("rien n'a roulé")
	}
}

// bonnesVignes donne à l'est un bonus sur le blé.
func bonnesVignes(k Carte, produit string) Carte {
	k.Noeuds[0].Recoltes = []Recolte{{Produit: produit, Bonus: 30}}
	return k
}

func TestUneBonneTerreNeMonteQueSaRecolte(t *testing.T) {
	recolte := func(k Carte, ferme string) int {
		m := NouveauMonde(routier, k, 1)
		return rouler(m, 1).batiments(ferme)
	}
	sans, avec := recolte(loin(100), "est-ble"), recolte(bonnesVignes(loin(100), "ble"), "est-ble")
	if avec != sans*130/100 && avec != sans*130/100+1 {
		t.Errorf("%d de blé au lieu de %d, attendu 30 %% de plus", avec, sans)
	}
	if n := recolte(bonnesVignes(loin(100), "lait"), "est-ble"); n != sans {
		t.Errorf("le bonus du lait change le blé : %d au lieu de %d", n, sans)
	}
	if a, b := recolte(loin(100), "ouest-ble"), recolte(bonnesVignes(loin(100), "ble"), "ouest-ble"); a != b {
		t.Errorf("l'autre ville passe de %d à %d", a, b)
	}
	if a, b := recolte(loin(100), "est-argile"), recolte(bonnesVignes(loin(100), "ble"), "est-argile"); a != b {
		t.Errorf("l'argile passe de %d à %d", a, b)
	}
}

// batiments est ce qu'un bâtiment a fait la veille.
func (m Monde) batiments(id string) int { return batiment(&m, id).Fait }

func TestUnBonusImpossibleEstRefuse(t *testing.T) {
	if err := bonnesVignes(loin(100), "ble").Verifier(routier); err != nil {
		t.Fatal(err)
	}
	for _, x := range []struct {
		ou      int
		r       Recolte
		attendu string
	}{{0, Recolte{"pain", 30}, "ne se récolte pas"}, {0, Recolte{"gaz", 30}, "ne se récolte pas"}, {0, Recolte{"rien", 30}, "ne se récolte pas"},
		{0, Recolte{"ble", 0}, "de 1 à 100"}, {0, Recolte{"ble", 101}, "de 1 à 100"}, {1, Recolte{"ble", 30}, "seule une ville"}} {
		k := loin(100)
		k.Noeuds[x.ou].Recoltes = []Recolte{x.r}
		if err := k.Verifier(routier); err == nil || !strings.Contains(err.Error(), x.attendu) {
			t.Errorf("%+v : %v", x, err)
		}
	}
	k := carte
	k.Noeuds = append([]Noeud{}, carte.Noeuds...)
	k.Noeuds[0].Recoltes = []Recolte{{"ble", 30}}
	if err := k.Verifier(essai); err == nil || !strings.Contains(err.Error(), "deux niveaux") {
		t.Errorf("un seul plateau : %v", err)
	}
}

func TestCeQuiEtaitEnRouteAvantLesRoutesAUneQualite(t *testing.T) {
	m := sansGaz()
	m.Achats = []Achat{{Atelier: "poterie", Produit: "gaz", Voie: Importation, ParJour: 50, EnRoute: []Envoi{{Arrivee: 9, Quantite: 50, Valeur: 9_000}}}}
	if e := m.Estimer(vendeurs).Achats[0].EnRoute[0]; e.Qualite != qualiteAchetee || m.Achats[0].EnRoute[0].Qualite != 0 {
		t.Errorf("%+v", e)
	}
}
