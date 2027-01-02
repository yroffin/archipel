package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

// grossiste ajoute la vente en gros à ceux qui vendent des matières et au transport.
var grossiste = func() Catalogue {
	c := routier
	c.Gros = ReglesDuGros{Avis: 7, Prix: 130, Plafond: 150}
	return c
}()

// entrepots a une ville et trois maisons. La Régie a une chaîne de vaisselle trop grande pour sa boutique. Le joueur et Vantour ont chacun un atelier et une
// boutique, sans matières. Une autre ville a une boutique du joueur.
func entrepots() Carte {
	return Carte{Id: "entrepots", Nom: "Entrepôts",
		Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(900_000), ""}, {"regie", "Régie Brumeval", false, Euros(900_000), ""}, {"vantour", "Maison Vantour", false, Euros(900_000), ""}},
		Noeuds: []Noeud{
			{Id: "nord", Genre: CentreVille, Nom: "Nord", Habitants: 2000},
			{Id: "sud", Genre: CentreVille, Nom: "Sud", Habitants: 2000},
			{Id: "j-poterie", Ville: "nord", Genre: Atelier, Maison: "joueur", Produit: "vaisselle"},
			{Id: "j-boutique", Ville: "nord", Genre: Boutique, Maison: "joueur", Produit: "vaisselle"},
			{Id: "j-argile", Ville: "nord", Genre: Extraction, Maison: "joueur", Produit: "argile"},
			{Id: "j-sud", Ville: "sud", Genre: Boutique, Maison: "joueur", Produit: "vaisselle"},
			{Id: "r-argile", Ville: "nord", Genre: Extraction, Maison: "regie", Produit: "argile"},
			{Id: "r-gaz", Ville: "nord", Genre: Extraction, Maison: "regie", Produit: "gaz"},
			{Id: "r-poterie", Ville: "nord", Genre: Atelier, Maison: "regie", Produit: "vaisselle"},
			{Id: "r-boutique", Ville: "nord", Genre: Boutique, Maison: "regie", Produit: "vaisselle"},
			{Id: "v-poterie", Ville: "nord", Genre: Atelier, Maison: "vantour", Produit: "vaisselle"},
			{Id: "v-boutique", Ville: "nord", Genre: Boutique, Maison: "vantour", Produit: "vaisselle"},
		},
		Liens: []Lien{{De: "r-argile", A: "r-poterie"}, {De: "r-gaz", A: "r-poterie"}, {De: "r-poterie", A: "r-boutique"}, {De: "v-poterie", A: "v-boutique"},
			{"j-boutique", "nord", 1}, {"r-boutique", "nord", 1}, {"v-boutique", "nord", 1}, {"j-sud", "sud", 1}},
	}.Disposer()
}

// auxEntrepots commence une partie où la Régie vend son gaz et sa vaisselle, et où rien d'autre n'est en vente.
func auxEntrepots(t *testing.T) Monde {
	t.Helper()
	k := entrepots()
	if err := k.Verifier(grossiste); err != nil {
		t.Fatal(err)
	}
	m := NouveauMonde(grossiste, k, 1)
	for _, x := range []struct {
		id, client string
		prix       Centimes
	}{{"r-gaz", "r-poterie", 140}, {"r-poterie", "r-boutique", 600}} {
		b := batiment(&m, x.id)
		b.Gros.Prix = x.prix
		b.Sortie = Stock{Produit: b.Produit}
		b.Sortie.ajouter(1000, 0.7, 1000*grossiste.Cout(b.Produit))
		// La réserve de son propre client est pleine : tout le reste est en trop.
		s, place := batiment(&m, x.client).reserve(grossiste, b.Produit)
		s.ajouter(place-s.Quantite, 0.5, Centimes(place-s.Quantite)*grossiste.Cout(b.Produit))
	}
	return m
}

func negocier(m Monde, jours int) Monde {
	for range jours {
		m = Journee(grossiste, m)
	}
	return m
}

// caisses réunit l'argent de toutes les maisons.
func caisses(m Monde) (total Centimes) {
	for _, a := range m.Maisons {
		total += a.Tresorerie
	}
	return total
}

func offertes(m Monde, ville string) (ids []string) {
	for _, o := range m.OffresEnGros(ville) {
		ids = append(ids, o.Batiment.Id)
	}
	return ids
}

func TestLArgentPasseDUneCaisseALAutre(t *testing.T) {
	m := reussir(t)(SeFournir(grossiste, auxEntrepots(t), "r-gaz", "j-poterie", 123))
	s := entree(&m, "j-poterie", "gaz")
	*s = Stock{Produit: "gaz"}
	avant := m.Copie()
	m.commercer(grossiste)
	x := m.Negoces[0]
	if x.Recu != 123 || x.Paye != 123*140 {
		t.Fatalf("%+v", x)
	}
	a, r := m.Maisons[0], m.Maisons[1]
	if a.Tresorerie != avant.Maisons[0].Tresorerie-x.Paye || r.Tresorerie != avant.Maisons[1].Tresorerie+x.Paye || caisses(m) != caisses(avant) {
		t.Errorf("le joueur passe de %v à %v, la Régie de %v à %v", avant.Maisons[0].Tresorerie, a.Tresorerie, avant.Maisons[1].Tresorerie, r.Tresorerie)
	}
	if b := batiment(&m, "r-gaz"); b.Sortie.Quantite != 1000-123 || b.Ventes != x.Paye || b.Gros != (EnGros{Prix: 140, Vendu: 123, Recette: x.Paye, Cout: 123 * 100}) {
		t.Errorf("le puits : %+v", b)
	}
	if s := entree(&m, "j-poterie", "gaz"); s.Quantite != 123 || s.Valeur != x.Paye || s.Cout != 140 || s.Qualite != 0.7 {
		t.Errorf("la réserve : %+v", s)
	}
	// Sur des mois, les caisses ne bougent que de ce que les clients, le travail et les frais y mettent et y prennent.
	for range 60 {
		avant := caisses(m)
		m = negocier(m, 1)
		attendu := avant
		vendu, paye := Centimes(0), Centimes(0)
		for _, a := range m.Maisons {
			for _, b := range a.Batiments {
				vendu += b.Gros.Recette
				attendu -= b.Frais(grossiste) + Centimes(b.Fait)*travailDe(b)
				for _, r := range b.Rayons {
					attendu += Centimes(r.Fait) * r.Prix
				}
			}
		}
		for _, x := range m.Negoces {
			paye += x.Paye
		}
		if m.Jour%joursEntrePrix == 0 {
			continue // un concurrent a changé un prix après les ventes
		}
		if caisses(m) != attendu {
			t.Fatalf("jour %d : %v en caisse, attendu %v", m.Jour, caisses(m), attendu)
		}
		if vendu != paye {
			t.Fatalf("jour %d : %v vendus, %v payés", m.Jour, vendu, paye)
		}
	}
}

func travailDe(b Batiment) Centimes {
	p, _ := grossiste.Produit(b.Produit)
	return p.Travail
}

func TestUneOffreReserveeNeSeVoitPas(t *testing.T) {
	m := auxEntrepots(t)
	if ids := offertes(m, "nord"); !slices.Equal(ids, []string{"r-gaz", "r-poterie"}) {
		t.Fatalf("en vente : %v", ids)
	}
	if ids := offertes(m, "sud"); len(ids) != 0 {
		t.Errorf("au sud : %v", ids)
	}
	if _, err := SeFournir(grossiste, m, "r-argile", "j-poterie", 10); !errors.Is(err, ErrReserve) {
		t.Errorf("l'argile est réservée : %v", err)
	}
	// Vantour manque d'argile. Il ne prend celle du joueur que si elle est en vente.
	acheteurs := func(m Monde) (n int) {
		for _, x := range m.Negoces {
			if x.De == "j-argile" {
				n++
			}
		}
		return n
	}
	pleine := func(m Monde) Monde {
		m = m.Copie()
		batiment(&m, "j-argile").Sortie.ajouter(3000, 0.5, 300_000)
		return m
	}
	reservee := negocier(pleine(m), 20)
	if acheteurs(reservee) != 0 || slices.Contains(offertes(reservee, "nord"), "j-argile") {
		t.Errorf("réservée, et pourtant : %+v", reservee.Negoces)
	}
	ouverte := negocier(pleine(reussir(t)(VendreEnGros(grossiste, m, "j-argile", 120))), 20)
	if acheteurs(ouverte) != 1 || batiment(&ouverte, "j-argile").Gros.Vendu == 0 || citer(ouverte, "Maison Vantour vous achète en gros") != 1 {
		t.Errorf("en vente, et pourtant : %+v\n%+v", ouverte.Negoces, ouverte.Journal)
	}
}

func TestLExcedentEstPartageEgalement(t *testing.T) {
	for _, x := range []struct {
		n       int
		voulus  []int
		attendu []int
	}{
		{100, []int{80, 80}, []int{50, 50}},
		{101, []int{80, 80}, []int{50, 50}}, // l'unité de trop reste au vendeur
		{100, []int{10, 80}, []int{10, 80}},
		{100, []int{20, 90, 90}, []int{20, 40, 40}},
		{100, []int{0, 300}, []int{0, 100}},
		{1, []int{5, 5}, []int{0, 0}},
		{100, nil, []int{}},
	} {
		if parts := partsEgales(x.n, x.voulus); !slices.Equal(parts, x.attendu) {
			t.Errorf("%d pour %v : %v, attendu %v", x.n, x.voulus, parts, x.attendu)
		}
	}
}

// Les mêmes maisons, rangées autrement : chaque bâtiment reçoit et paie la même chose, jusqu'à ce que les
// concurrents aient choisi leurs fournisseurs. Ensuite, leurs prix en boutique se suivent encore dans l'ordre des maisons : ce n'est pas du gros.
func TestLOrdreDesMaisonsNeComptePasEnGros(t *testing.T) {
	depart := auxEntrepots(t)
	batiment(&depart, "r-gaz").Sortie = Stock{Produit: "gaz"}
	batiment(&depart, "r-gaz").Sortie.ajouter(61, 0.7, 6_100)
	for _, id := range []string{"j-poterie", "v-poterie"} {
		*entree(&depart, id, "gaz") = Stock{Produit: "gaz"}
	}
	depart = reussir(t)(SeFournir(grossiste, depart, "r-gaz", "j-poterie", 500))
	depart.Negoces = append(depart.Negoces, Negoce{De: "r-gaz", A: "v-poterie", Produit: "gaz", ParJour: 500})
	lire := func(m Monde) map[string]Negoce {
		tous := map[string]Negoce{}
		for _, x := range m.Negoces {
			tous[x.De+">"+x.A] = x
		}
		return tous
	}
	var temoins []map[string]Negoce
	for essai, ordre := range [][]int{{0, 1, 2}, {2, 1, 0}, {1, 0, 2}} {
		m := depart.Copie()
		maisons := slices.Clone(m.Maisons)
		for i, j := range ordre {
			m.Maisons[i] = maisons[j]
		}
		if essai > 0 {
			slices.Reverse(m.Negoces)
		}
		for jour := range 7 {
			m = negocier(m, 1)
			recus := lire(m)
			if jour == 0 && (recus["r-gaz>j-poterie"].Recu != 30 || recus["r-gaz>v-poterie"].Recu != 30 || m.maison("regie").batiments("r-gaz").Gros.Vendu != 60) {
				t.Fatalf("61 pour deux : %+v", m.Negoces)
			}
			if essai == 0 {
				temoins = append(temoins, recus)
			} else if !reflect.DeepEqual(recus, temoins[jour]) {
				t.Fatalf("ordre %v, jour %d : %+v, attendu %+v", ordre, m.Jour, recus, temoins[jour])
			}
		}
	}
}

func (a *Maison) batiments(id string) *Batiment {
	return &a.Batiments[slices.IndexFunc(a.Batiments, func(b Batiment) bool { return b.Id == id })]
}

func TestUneFailliteArreteLesLivraisons(t *testing.T) {
	m := reussir(t)(SeFournir(grossiste, auxEntrepots(t), "r-gaz", "j-poterie", 50))
	m = negocier(m, 1)
	if m.Negoces[0].Recu != 50 {
		t.Fatalf("%+v", m.Negoces)
	}
	m.maison("regie").Tresorerie = -Euros(90_000)
	m = negocier(m, 1)
	if !m.maison("regie").Faillite || slices.ContainsFunc(m.Negoces, func(x Negoce) bool { return strings.HasPrefix(x.De, "r-") }) || len(offertes(m, "nord")) != 0 {
		t.Errorf("elle vend encore : %+v, %v", m.Negoces, offertes(m, "nord"))
	}
	if citer(m, "les livraisons en gros s'arrêtent, Régie Brumeval a fait faillite (gaz)") != 1 {
		t.Errorf("le journal : %+v", m.Journal)
	}
	if g := batiment(&m, "r-gaz").Gros; g != (EnGros{}) {
		t.Errorf("%+v", g)
	}
	recu := entree(&m, "j-poterie", "gaz").Quantite
	if m = negocier(m, 1); entree(&m, "j-poterie", "gaz").Quantite > recu {
		t.Error("le gaz arrive encore")
	}
	if _, err := SeFournir(grossiste, m, "r-gaz", "j-poterie", 50); !errors.Is(err, ErrReserve) {
		t.Errorf("on peut encore lui acheter : %v", err)
	}
}

func TestUnConcurrentVendAuDessusDeSonCout(t *testing.T) {
	m, vues := auxEntrepots(t), 0
	for id, cout := range map[string]Centimes{"r-gaz": 1, "r-argile": 90_000, "r-poterie": 250_000} { // des coûts vrais, loin de ceux du catalogue
		b := batiment(&m, id)
		b.Gros = EnGros{}
		b.Sortie = Stock{Produit: b.Produit}
		b.Sortie.ajouter(100, 0.5, cout)
	}
	for range 200 {
		m = negocier(m, 1)
		for _, a := range m.Maisons {
			for _, b := range a.Batiments {
				if a.Joueur || b.Gros.Prix == 0 {
					continue
				}
				vues++
				if cout := b.Sortie.CoutDeRevient(grossiste); b.Gros.Prix <= cout {
					t.Fatalf("jour %d : %s vend à %v ce qui lui coûte %v", m.Jour, b.Id, b.Gros.Prix, cout)
				}
			}
		}
	}
	if vues == 0 {
		t.Error("rien n'a été mis en vente")
	}
}

func TestLeCoutDUneBoutiqueEstCeQuElleAPaye(t *testing.T) {
	m := auxEntrepots(t)
	batiment(&m, "j-boutique").Rayons[0].Stock = Stock{Produit: "vaisselle"}
	m = negocier(reussir(t)(SeFournir(grossiste, m, "r-poterie", "j-boutique", 200)), 1)
	r := batiment(&m, "j-boutique").Rayons[0]
	if m.Negoces[0].Recu != 200 || r.CoutDeRevient(grossiste) != 600 || r.CoutVendu != Centimes(r.Fait)*600 || r.Fait == 0 {
		t.Errorf("%+v, reçu %+v", r, m.Negoces[0])
	}
	if grossiste.Cout("vaisselle") == 600 {
		t.Error("l'essai ne distingue pas le prix payé de celui du catalogue")
	}
	// Un concurrent aussi fixe ses prix sur ce qu'il a payé.
	m.Negoces = nil
	v := batiment(&m, "v-boutique")
	v.Rayons[0].Stock = Stock{Produit: "vaisselle"}
	v.Rayons[0].ajouter(900, 0.5, 900*700)
	batiment(&m, "v-poterie").Sortie = Stock{Produit: "vaisselle"}
	m.Jour = 2*joursEntrePrix - 1 // il revoit ses prix demain
	m = negocier(m, 1)
	if prix := batiment(&m, "v-boutique").Rayons[0].Prix; prix < 700*Centimes(sage.Marge)/100 {
		t.Errorf("il revend à %v ce qu'il a payé 7,00 €", prix)
	}
}

// Les siens d'abord, chez le vendeur comme chez l'acheteur.
func TestLesSiensPassentDAbord(t *testing.T) {
	m := auxEntrepots(t)
	*entree(&m, "r-poterie", "gaz") = Stock{Produit: "gaz"}
	batiment(&m, "r-gaz").Sortie = Stock{Produit: "gaz"}
	besoin := batiment(&m, "r-poterie").PlaceEntree(grossiste, "gaz")
	batiment(&m, "r-gaz").Sortie.ajouter(besoin+20, 0.5, 1000)
	*entree(&m, "j-poterie", "gaz") = Stock{Produit: "gaz"}
	m = negocier(reussir(t)(SeFournir(grossiste, m, "r-gaz", "j-poterie", 1000)), 1)
	if m.Negoces[0].Recu != 20 || flux(Monde{Maisons: m.Maisons[1:]}, "r-gaz", "r-poterie") != besoin {
		t.Errorf("sa poterie a reçu %d sur %d, le joueur %d", flux(Monde{Maisons: m.Maisons[1:]}, "r-gaz", "r-poterie"), besoin, m.Negoces[0].Recu)
	}
	// Le joueur livre lui-même son argile : le gros ne remplit que la place qui reste.
	m = auxEntrepots(t)
	batiment(&m, "r-argile").Gros.Prix = 120
	batiment(&m, "r-argile").Sortie.ajouter(9000, 0.5, 9000)
	m = reussir(t)(Relier(m, "j-argile", "j-poterie", true))
	*entree(&m, "j-poterie", "argile") = Stock{Produit: "argile"}
	batiment(&m, "j-argile").Sortie.ajouter(400, 0.5, 400)
	m = negocier(reussir(t)(SeFournir(grossiste, m, "r-argile", "j-poterie", quantiteMaxi)), 1)
	if place := batiment(&m, "j-poterie").PlaceEntree(grossiste, "argile"); flux(m, "j-argile", "j-poterie") != 400 || m.Negoces[0].Recu != place-400 {
		t.Errorf("les siens en livrent %d, le gros %d, pour %d de place", flux(m, "j-argile", "j-poterie"), m.Negoces[0].Recu, place)
	}
}

func TestUneCaisseTropPetiteAcheteCeQuElleEnPaie(t *testing.T) {
	m := reussir(t)(SeFournir(grossiste, auxEntrepots(t), "r-gaz", "j-poterie", 50))
	*entree(&m, "j-poterie", "gaz") = Stock{Produit: "gaz"}
	m.Maisons[0].Tresorerie = 7*140 + 139
	m.commercer(grossiste)
	if x := m.Negoces[0]; x.Recu != 7 || !x.Bloque || m.Maisons[0].Tresorerie != 139 {
		t.Errorf("%+v, reste %v", x, m.Maisons[0].Tresorerie)
	}
	m.Maisons[0].Tresorerie = -500
	if m.commercer(grossiste); m.Negoces[0].Recu != 0 || m.Maisons[0].Tresorerie != -500 {
		t.Errorf("à découvert : %+v", m.Negoces[0])
	}
}

func TestUnFournisseurQuiArretePrevientSeptJoursAvant(t *testing.T) {
	ok := reussir(t)
	// Le joueur vend son argile à Vantour, puis la réserve.
	m := ok(VendreEnGros(grossiste, auxEntrepots(t), "j-argile", 110))
	m.Negoces = append(m.Negoces, Negoce{De: "j-argile", A: "v-poterie", Produit: "argile", ParJour: 30})
	batiment(&m, "j-argile").Sortie.ajouter(3000, 0.5, 300_000)
	*entree(&m, "v-poterie", "argile") = Stock{Produit: "argile"}
	if _, err := Revendre(grossiste, m, "j-argile"); !errors.Is(err, ErrPreavis) {
		t.Errorf("avec un client : %v", err)
	}
	m = negocier(m, 1)
	m = ok(VendreEnGros(grossiste, m, "j-argile", 0))
	fin := m.Jour + 7
	if g := batiment(&m, "j-argile").Gros; g.Fin != fin || slices.Contains(offertes(m, "nord"), "j-argile") {
		t.Fatalf("%+v, en vente : %v", g, offertes(m, "nord"))
	}
	if _, err := Revendre(grossiste, m, "j-argile"); !errors.Is(err, ErrPreavis) {
		t.Errorf("pendant le préavis : %v", err)
	}
	livres := 0
	for m.Jour < fin+3 {
		*entree(&m, "v-poterie", "argile") = Stock{Produit: "argile"}
		if m = negocier(m, 1); batiment(&m, "j-argile").Gros.Vendu > 0 {
			livres++
		}
	}
	if livres != 7 || m.ClientsEnGros("j-argile") != 0 || citer(m, "votre offre de gros est finie") != 1 {
		t.Errorf("%d jours de livraison après l'avis, %+v", livres, m.Negoces)
	}
	if _, err := Revendre(grossiste, m, "j-argile"); err != nil {
		t.Errorf("après le préavis : %v", err)
	}
	// Sans client, l'offre se retire aussitôt.
	m = ok(VendreEnGros(grossiste, auxEntrepots(t), "j-argile", 110))
	if m = ok(VendreEnGros(grossiste, m, "j-argile", 0)); batiment(&m, "j-argile").Gros != (EnGros{}) {
		t.Errorf("%+v", batiment(&m, "j-argile").Gros)
	}
	// Transformer un atelier qui a un client est refusé aussi.
	m = ok(VendreEnGros(grossiste, m, "j-poterie", 700))
	m.Negoces = append(m.Negoces, Negoce{De: "j-poterie", A: "v-boutique", Produit: "vaisselle", ParJour: 3})
	if _, err := ChangerProduit(grossiste, m, "j-poterie", "pain"); !errors.Is(err, ErrPreavis) {
		t.Errorf("transformer : %v", err)
	}
}

// Un concurrent dont la chaîne manque garde sa production, et doit le même préavis au joueur.
func TestUnConcurrentQuiManqueGardeSaProduction(t *testing.T) {
	m := reussir(t)(SeFournir(grossiste, auxEntrepots(t), "r-gaz", "j-poterie", 20))
	m.Jour = 6
	c := grossiste
	batiment(&m, "r-poterie").Etat = Manque
	*entree(&m, "r-poterie", "gaz") = Stock{Produit: "gaz"}
	m.Jour = 7
	m.deciderLeGros(c)
	if g := batiment(&m, "r-gaz").Gros; g.Fin != 14 || citer(m, "Régie Brumeval garde sa production : dernière livraison en gros le jour 14 (gaz") != 1 {
		t.Fatalf("%+v, %+v", g, m.Journal)
	}
	if batiment(&m, "r-poterie").Gros.Fin != 0 {
		t.Error("sa vaisselle ne manque à personne")
	}
}

func TestUnConcurrentNAchetePasTropCher(t *testing.T) {
	m := auxEntrepots(t)
	batiment(&m, "r-gaz").Gros, batiment(&m, "r-poterie").Gros = EnGros{}, EnGros{}
	v := batiment(&m, "v-boutique")
	accepte := func(prix Centimes) bool { return m.accepte(grossiste, m.maison("vantour"), v, "vaisselle", prix, prix) }
	plafond := grossiste.Cout("vaisselle") * 150 / 100
	v.Rayons[0].Prix = 10_000
	if !accepte(plafond) || accepte(plafond+1) {
		t.Errorf("le plafond est de %v", plafond)
	}
	v.Rayons[0].Prix = 460
	if !accepte(400) || accepte(401) {
		t.Error("il ne garde pas 15 % de marge")
	}
	// Un prix qui monte trop arrête ses achats le jour même.
	m = reussir(t)(VendreEnGros(grossiste, m, "j-argile", 100))
	batiment(&m, "j-argile").Sortie.ajouter(3000, 0.5, 300_000)
	*entree(&m, "v-poterie", "argile") = Stock{Produit: "argile"}
	m.Negoces = []Negoce{{De: "j-argile", A: "v-poterie", Produit: "argile", ParJour: 30}}
	if m = negocier(m, 1); m.Negoces[0].Recu != 30 {
		t.Fatalf("%+v", m.Negoces)
	}
	m = reussir(t)(VendreEnGros(grossiste, m, "j-argile", 300))
	if m = negocier(m, 1); m.Negoces[0].Recu != 0 {
		t.Errorf("il paie 3,00 € : %+v", m.Negoces)
	}
}

func TestLesOrdresDuGrosImpossiblesSontRefuses(t *testing.T) {
	m := auxEntrepots(t)
	for _, x := range []struct {
		de, a   string
		n       int
		attendu error
	}{
		{"r-gaz", "j-boutique", 5, ErrInutile},
		{"r-gaz", "j-sud", 5, ErrReserve}, // l'autre ville
		{"r-poterie", "j-sud", 5, ErrReserve},
		{"r-argile", "j-poterie", 5, ErrReserve}, // réservée
		{"j-argile", "j-poterie", 5, ErrReserve}, // à soi
		{"inconnu", "j-poterie", 5, ErrReserve},
		{"r-gaz", "v-poterie", 5, ErrBatiment},
		{"r-gaz", "j-poterie", 0, ErrQuantite},
		{"r-gaz", "j-poterie", -1, ErrQuantite},
		{"r-gaz", "j-poterie", quantiteMaxi + 1, ErrQuantite},
	} {
		if n, err := SeFournir(grossiste, m, x.de, x.a, x.n); !errors.Is(err, x.attendu) || !reflect.DeepEqual(n, m) {
			t.Errorf("%+v : %v", x, err)
		}
	}
	for _, x := range []struct {
		id      string
		prix    Centimes
		attendu error
	}{{"j-boutique", 100, ErrSansGros}, {"r-gaz", 100, ErrBatiment}, {"j-argile", -1, ErrPrix}, {"j-argile", 301, ErrPrix}} {
		if n, err := VendreEnGros(grossiste, m, x.id, x.prix); !errors.Is(err, x.attendu) || !reflect.DeepEqual(n, m) {
			t.Errorf("%+v : %v", x, err)
		}
	}
	if _, err := VendreEnGros(routier, m, "j-argile", 100); !errors.Is(err, ErrSansGros) {
		t.Errorf("sans règle : %v", err)
	}
	// Changer la quantité ne fait pas un second achat, et arrêter l'efface.
	m = reussir(t)(SeFournir(grossiste, m, "r-gaz", "j-poterie", 5))
	m = reussir(t)(SeFournir(grossiste, m, "r-gaz", "j-poterie", 9))
	if len(m.Negoces) != 1 || m.Negoces[0].ParJour != 9 {
		t.Errorf("%+v", m.Negoces)
	}
	if m = reussir(t)(SeFournir(grossiste, m, "r-gaz", "j-poterie", 0)); len(m.Negoces) != 0 {
		t.Errorf("%+v", m.Negoces)
	}
}

// Un seul ordre ouvre le rayon et choisit le fournisseur : il est livré dès le lendemain.
func TestUnRayonEnGrosEstLivreDesLeLendemain(t *testing.T) {
	m := auxEntrepots(t)
	batiment(&m, "j-boutique").Rayons = []Rayon{{Stock: Stock{Produit: "pain"}, Prix: 160}}
	m = reussir(t)(OuvrirRayonEnGros(grossiste, m, "r-poterie", "j-boutique", 40))
	if b := batiment(&m, "j-boutique"); len(b.Rayons) != 2 || b.Rayons[1].Produit != "vaisselle" || len(m.Negoces) != 1 || !reflect.DeepEqual(m.Negoces[0], Negoce{De: "r-poterie", A: "j-boutique", Produit: "vaisselle", ParJour: 40}) {
		t.Fatalf("%+v, %+v", b.Rayons, m.Negoces)
	}
	m = negocier(m, 1)
	if x := m.Negoces[0]; x.Recu != 40 || x.Paye != 40*600 {
		t.Errorf("le lendemain : %+v", x)
	}
	if r := batiment(&m, "j-boutique").Rayons[1]; r.Prix == 0 || r.Fait != 40 {
		t.Errorf("le rayon : %+v", r)
	}
}

// Une moitié d'ordre ne laisse jamais un rayon vide, ni un fournisseur sans rayon.
func TestUnRayonEnGrosSOuvreToutEntierOuPasDuTout(t *testing.T) {
	m := auxEntrepots(t)
	vide := func() []Rayon { return []Rayon{{Stock: Stock{Produit: "pain"}, Prix: 160}} }
	batiment(&m, "j-boutique").Rayons, batiment(&m, "j-sud").Rayons = vide(), vide()
	fermee, pleine, garnie, reservee := m.Copie(), m.Copie(), m.Copie(), m.Copie()
	batiment(&fermee, "j-boutique").Etat = Arret
	for range RayonsMax - 1 {
		b := batiment(&pleine, "j-boutique")
		b.Rayons = append(b.Rayons, vide()...)
	}
	batiment(&garnie, "j-boutique").Rayons[0].Produit = "vaisselle"
	batiment(&reservee, "r-poterie").Gros = EnGros{}
	for nom, x := range map[string]struct {
		m       Monde
		de, a   string
		n       int
		attendu error
	}{
		"rayons pleins":          {pleine, "r-poterie", "j-boutique", 5, ErrRayonsMax},
		"déjà en rayon":          {garnie, "r-poterie", "j-boutique", 5, ErrDeja},
		"pas pour les clients":   {m, "r-gaz", "j-boutique", 5, ErrUsage},
		"pas une boutique":       {m, "r-poterie", "j-argile", 5, ErrUsage},
		"chez un autre":          {m, "r-poterie", "v-boutique", 5, ErrBatiment},
		"vendeur inconnu":        {m, "inconnu", "j-boutique", 5, ErrReserve},
		"offre réservée":         {reservee, "r-poterie", "j-boutique", 5, ErrReserve},
		"dans une autre ville":   {m, "r-poterie", "j-sud", 5, ErrReserve},
		"fermée pour travaux":    {fermee, "r-poterie", "j-boutique", 5, ErrFerme},
		"sans quantité":          {m, "r-poterie", "j-boutique", 0, ErrQuantite},
		"une quantité négative":  {m, "r-poterie", "j-boutique", -3, ErrQuantite},
		"une quantité démesurée": {m, "r-poterie", "j-boutique", quantiteMaxi + 1, ErrQuantite},
	} {
		if n, err := OuvrirRayonEnGros(grossiste, x.m, x.de, x.a, x.n); !errors.Is(err, x.attendu) || !reflect.DeepEqual(n, x.m) {
			t.Errorf("%s : %v, %d négoces", nom, err, len(n.Negoces))
		}
	}
	for _, x := range []struct {
		m       Monde
		attendu error
	}{{m, nil}, {pleine, ErrRayonsMax}, {garnie, ErrDeja}, {fermee, ErrFerme}} {
		if err := batiment(&x.m, "j-boutique").RefusDeRayonEnGros(grossiste, "vaisselle"); !errors.Is(err, x.attendu) {
			t.Errorf("%v attendu, reçu %v", x.attendu, err)
		}
	}
}

func TestUnAcheteurQuiChangeArreteSesAchats(t *testing.T) {
	ok := reussir(t)
	m := ok(SeFournir(grossiste, auxEntrepots(t), "r-gaz", "j-poterie", 5))
	m = ok(SeFournir(grossiste, m, "r-poterie", "j-boutique", 5))
	if n := ok(Revendre(grossiste, m, "j-poterie")); len(n.Negoces) != 1 {
		t.Errorf("vendue : %+v", n.Negoces)
	}
	if n := ok(ChangerProduit(grossiste, m, "j-poterie", "pain")); len(n.Negoces) != 1 {
		t.Errorf("transformée : %+v", n.Negoces)
	}
	m = ok(AjouterRayon(grossiste, m, "j-boutique", "pain"))
	if n := ok(RetirerRayon(grossiste, m, "j-boutique", "vaisselle")); len(n.Negoces) != 1 || n.Negoces[0].A != "j-poterie" {
		t.Errorf("sans rayon : %+v", n.Negoces)
	}
}

// Ce qui se vend et s'achète en gros se retrouve au centime dans les comptes de la ville et des produits.
func TestLeGrosEstDansLesComptes(t *testing.T) {
	ok := reussir(t)
	m := ok(VendreEnGros(grossiste, auxEntrepots(t), "j-argile", 110))
	m = ok(Relier(m, "j-argile", "j-poterie", true))
	m = ok(SeFournir(grossiste, m, "r-gaz", "j-poterie", 60))
	m = ok(SeFournir(grossiste, m, "r-poterie", "j-boutique", 40))
	vendu, achete := Centimes(0), Centimes(0)
	for range 90 {
		avant, caisse := enReserve(m), m.Maisons[0].Tresorerie
		m = negocier(m, 1)
		j := dernier(m)
		for _, v := range j.Villes {
			var produits Centimes
			for _, p := range v.Produits {
				produits += p.Resultat()
			}
			if produits != v.Ventes-v.Depenses {
				t.Fatalf("jour %d : les produits font %v, la ville %+v", m.Jour, produits, v)
			}
		}
		if m.Maisons[0].Tresorerie-caisse != j.Resultat() {
			t.Fatalf("jour %d : la caisse bouge de %v, le résultat est de %v", m.Jour, m.Maisons[0].Tresorerie-caisse, j.Resultat())
		}
		if entre := duProduit(j, "").Cout; entre != enReserve(m)-avant {
			t.Fatalf("jour %d : %v non attribués, les réserves changent de %v", m.Jour, entre, enReserve(m)-avant)
		}
		vendu += duProduit(j, "argile").Ventes
		achete += j.Achats
	}
	if vendu == 0 || achete == 0 {
		t.Errorf("%v d'argile vendue, %v d'achats", vendu, achete)
	}
}

// Une importation ne part pas pour ce que le gros apporte déjà.
func TestLeGrosReduitLImportation(t *testing.T) {
	m := auxEntrepots(t)
	m.Negoces = []Negoce{{De: "r-gaz", A: "j-poterie", Produit: "gaz", ParJour: 30, Recu: 30}}
	b := batiment(&m, "j-poterie")
	*entree(&m, "j-poterie", "gaz") = Stock{Produit: "gaz"}
	besoin := b.Consommation(grossiste, "gaz")
	if n := m.Manque(grossiste, *b, "gaz"); n != besoin-30 {
		t.Errorf("il manque %d sur %d", n, besoin)
	}
	if n := m.manque(grossiste, b, Achat{Atelier: b.Id, Produit: "gaz", Voie: Importation}, 9999); n != besoin-30 {
		t.Errorf("il part %d sur %d", n, besoin)
	}
}

func TestReglesDuGrosRefusees(t *testing.T) {
	for attendu, r := range map[string]ReglesDuGros{"préavis": {Prix: 130, Plafond: 150}, "au-dessus de son coût": {Avis: 7, Prix: 100, Plafond: 150}, "plafond": {Avis: 7, Prix: 130, Plafond: 99},
		"distance": {Avis: 7, Prix: 130, Plafond: 150, Distance: -1}, "seuil": {Avis: 7, Prix: 130, Plafond: 150, Seuil: 101}} {
		c := grossiste
		c.Gros = r
		if err := c.Verifier(); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("%+v : %v", r, err)
		}
	}
	if err := grossiste.Verifier(); err != nil {
		t.Error(err)
	}
}
