package domaine

import (
	"errors"
	"reflect"
	"slices"
	"testing"
)

// exportateur ajoute la vente en gros, jusqu'à 300 km, à des concurrents qui décident chaque jour.
func exportateur() Catalogue {
	c := ambitieux(audacieux)
	c.Gros = ReglesDuGros{Avis: 7, Prix: 160, Plafond: 150, Distance: 300, Seuil: 50}
	return c
}

// faubourgs a deux villes à tant de kilomètres. Le joueur y a une fromagerie pleine et une boutique au nord. La Régie ne fait que du pain, et a une boutique dans
// chaque ville. Il n'y a rien à construire.
func faubourgs(t *testing.T, c Catalogue, km float64) Monde {
	t.Helper()
	k := comptoirs(0)
	k.Noeuds[1].Place = &Place{X: km / 10}
	k.Noeuds = append(k.Noeuds,
		Noeud{Id: "j-etable", Ville: "nord", Genre: Ferme, Maison: "joueur", Produit: "lait"},
		Noeud{Id: "j-fromagerie", Ville: "nord", Genre: Atelier, Maison: "joueur", Produit: "fromage"},
		Noeud{Id: "r-sud", Ville: "sud", Genre: Boutique, Maison: "regie", Produit: "pain"})
	k.Liens = append(k.Liens, Lien{De: "j-etable", A: "j-fromagerie"}, Lien{"r-sud", "sud", 1})
	m := ouvrirLesComptoirs(t, c, k.Disposer())
	remplirLaFromagerie(c, &m)
	return m
}

func remplirLaFromagerie(c Catalogue, m *Monde) {
	b := batiment(m, "j-fromagerie")
	b.Sortie = Stock{Produit: "fromage"}
	b.Sortie.ajouter(1000, 0.6, 1000*c.Cout("fromage"))
}

// clientsDuFromage donne les négoces du joueur.
func clientsDuFromage(m Monde) (tous []Negoce) {
	for _, x := range m.Negoces {
		if x.De == "j-fromagerie" {
			tous = append(tous, x)
		}
	}
	return tous
}

// Critère : à un prix qui lui laisse sa marge, un rival ouvre un rayon, d'abord là où personne ne vend ce produit.
func TestUnConcurrentOuvreUnRayonAvecLesProduitsDuJoueur(t *testing.T) {
	c := exportateur()
	depart := faubourgs(t, c, 100)
	if m := jouer(c, depart, 10); len(m.Negoces) != 0 || citer(m, "Nouveau client") != 0 {
		t.Fatalf("rien n'est en vente : %+v", m.Negoces)
	}
	m := reussir(t)(AjouterRayon(c, depart, "j-boutique", "fromage")) // le nord en a déjà
	m = reussir(t)(VendreEnGros(c, m, "j-fromagerie", c.Cout("fromage")*130/100))
	for m = jouer(c, m, 1); len(clientsDuFromage(m)) == 0 && m.Jour < 20; {
		m = jouer(c, m, 1)
	}
	siens := clientsDuFromage(m)
	if len(siens) != 1 || siens[0].A != "r-sud" || siens[0].Km != 100 || citer(m, "Nouveau client en gros : Régie Brumeval") != 1 {
		t.Fatalf("%+v, %+v", siens, m.Journal)
	}
	if r := batiment(&m, "r-sud").rayon("fromage"); r == nil || !r.Achete {
		t.Fatalf("%+v", batiment(&m, "r-sud").Rayons)
	}
	m = jouer(c, m, 12)
	if r := batiment(&m, "r-sud").rayon("fromage"); r.Fait == 0 || m.maison("joueur").Ventes == 0 {
		t.Errorf("il n'en vend pas : %+v", r)
	}
}

// Critère : trop cher, personne n'en ouvre, et le prix à ne pas dépasser est au centime celui où l'on commence à acheter.
func TestLePrixANePasDepasser(t *testing.T) {
	c := exportateur()
	depart := faubourgs(t, c, 100)
	prixMax := Centimes(0)
	tous := depart.Debouches(c, "j-fromagerie")
	for _, d := range tous {
		prixMax = max(prixMax, d.PrixMax)
	}
	if len(tous) != 2 || prixMax > c.plafondEnGros("fromage") {
		t.Fatalf("%+v", tous)
	}
	vendre := func(c Catalogue, prix Centimes) int {
		return len(clientsDuFromage(jouer(c, reussir(t)(VendreEnGros(c, depart, "j-fromagerie", prix)), 20)))
	}
	if n := vendre(c, prixMax); n == 0 {
		t.Errorf("à %v, personne", prixMax)
	}
	if n := vendre(c, prixMax+1); n != 0 {
		t.Errorf("à %v, %d clients", prixMax+1, n)
	}
	// Sans plafond, c'est la marge de son caractère qui compte, transport payé.
	c.Gros.Plafond = 1000
	p, _ := c.Produit("fromage")
	for _, d := range depart.Debouches(c, "j-fromagerie") {
		attendu := p.PrixReference * 100 / 115
		if d.Ville == "sud" {
			attendu -= c.Transport.auPlus(p, 100)
		}
		if d.PrixMax != attendu {
			t.Errorf("%s : %v, attendu %v", d.Ville, d.PrixMax, attendu)
		}
	}
	if depart.Debouches(c, "j-etable") != nil {
		t.Error("aucune boutique ne vend de lait")
	}
}

// Critère : dans une autre ville, l'acheteur paie le transport au départ, et attend le délai de la route. Trop loin, il n'achète pas.
func TestUnClientLointainPaieLeTransport(t *testing.T) {
	c := exportateur()
	m := faubourgs(t, c, 300) // deux jours de route
	c.Caracteres = nil        // personne ne décide
	prix := c.Cout("fromage") * 130 / 100
	m = reussir(t)(VendreEnGros(c, m, "j-fromagerie", prix))
	p, _ := c.Produit("fromage")
	b := batiment(&m, "r-sud")
	r := nouveauRayon(p)
	r.Achete = true
	b.Rayons = append(b.Rayons, r)
	m.Negoces = []Negoce{{De: "j-fromagerie", A: "r-sud", Produit: "fromage", ParJour: 50, Km: 300}}
	rien := m.Copie()
	rien.Negoces = nil
	avec, sans := jouer(c, m, 1), jouer(c, rien, 1)
	x := avec.Negoces[0]
	if x.Parti != 50 || x.Recu != 0 || x.Paye != 50*prix || x.EnChemin() != 50 || batiment(&avec, "r-sud").rayon("fromage").Quantite != 0 {
		t.Fatalf("au départ : %+v", x)
	}
	transport := c.Transport.Cout(p, 300, 50)
	if paye := sans.maison("regie").Tresorerie - avec.maison("regie").Tresorerie; paye != 50*prix+transport {
		t.Errorf("il paie %v, pour %v de fromage et %v de route", paye, 50*prix, transport)
	}
	if recu := avec.maison("joueur").Tresorerie - sans.maison("joueur").Tresorerie; recu != 50*prix {
		t.Errorf("le joueur reçoit %v", recu)
	}
	if avec = jouer(c, avec, 1); avec.Negoces[0].Recu != 0 {
		t.Errorf("le lendemain : %+v", avec.Negoces[0])
	}
	if avec = jouer(c, avec, 1); avec.Negoces[0].Recu != 50 {
		t.Errorf("deux jours plus tard : %+v", avec.Negoces[0])
	}
	if r := batiment(&avec, "r-sud").rayon("fromage"); r.CoutDeRevient(c) != prix+transport/50 {
		t.Errorf("une unité lui revient à %v", r.CoutDeRevient(c))
	}
	// Une caisse vide n'achète que ce qu'elle peut payer, route comprise.
	pauvre := m.Copie()
	pauvre.maison("regie").Tresorerie = Euros(50)
	if x := jouer(c, pauvre, 1).Negoces[0]; !x.Bloque || x.Paye+c.Transport.Cout(p, 300, x.Parti) > Euros(50) {
		t.Errorf("%+v", x)
	}
	c = exportateur()
	loin := faubourgs(t, c, 310)
	for _, d := range loin.Debouches(c, "j-fromagerie") {
		if d.Ville == "sud" {
			t.Errorf("à 310 km : %+v", d)
		}
	}
}

// Critère : une ville exclue n'achète plus. Ses clients sont livrés pendant le préavis, puis plus rien.
func TestUneVilleExclueNAchetePlus(t *testing.T) {
	c := exportateur()
	ok := reussir(t)
	m := ok(VendreEnGros(c, faubourgs(t, c, 100), "j-fromagerie", c.Cout("fromage")*130/100))
	if _, err := ExclureDuGros(c, m, "sud", true); !errors.Is(err, ErrSansBoutique) {
		t.Errorf("il n'y a pas de boutique : %v", err)
	}
	exclu := ok(ExclureDuGros(c, m, "nord", true))
	if slices.ContainsFunc(exclu.Debouches(c, "j-fromagerie"), func(d Debouche) bool { return d.Ville == "nord" }) {
		t.Errorf("%+v", exclu.Debouches(c, "j-fromagerie"))
	}
	for range 60 {
		exclu = jouer(c, exclu, 1)
		if batiment(&exclu, "r-boutique").rayon("fromage") != nil {
			t.Fatalf("jour %d : un rival y vend son fromage", exclu.Jour)
		}
	}
	if len(clientsDuFromage(exclu)) != 1 { // le sud, lui, achète
		t.Errorf("%+v", exclu.Negoces)
	}
	// Un client d'avant l'exclusion.
	for m = jouer(c, m, 1); batiment(&m, "r-boutique").rayon("fromage") == nil; m = jouer(c, m, 1) {
		if m.Jour > 60 {
			t.Fatal("le nord n'achète jamais")
		}
	}
	jour := m.Jour
	m = ok(ExclureDuGros(c, m, "nord", true))
	for m.Jour < jour+20 {
		m = jouer(c, m, 1)
		i := m.negoce("j-fromagerie", "r-boutique")
		if livre := i >= 0; livre != (m.Jour <= jour+7) {
			t.Fatalf("jour %d, préavis jusqu'au %d : %+v", m.Jour, jour+7, m.Negoces)
		}
	}
	if m.negoce("j-fromagerie", "r-sud") < 0 {
		t.Error("le sud n'est pas exclu")
	}
	if m = ok(ExclureDuGros(c, m, "nord", false)); m.Exclue("nord") || len(m.Excluables()) != 1 {
		t.Errorf("%v", m.Exclues)
	}
}

// Critère : les boutiques du joueur sont servies avant ses clients en gros.
func TestLesBoutiquesDuJoueurPassentAvantSesClients(t *testing.T) {
	c := exportateur()
	ok := reussir(t)
	m := ok(AjouterRayon(c, faubourgs(t, c, 100), "j-boutique", "fromage"))
	m = ok(VendreEnGros(c, m, "j-fromagerie", c.Cout("fromage")*130/100))
	m = jouer(c, m, 20)
	if len(clientsDuFromage(m)) == 0 {
		t.Fatal("pas de client")
	}
	b := batiment(&m, "j-fromagerie")
	b.Etat, b.Reprise = Arret, 1000
	b.Sortie = Stock{Produit: "fromage"}
	b.Sortie.ajouter(30, 0.6, 30*c.Cout("fromage"))
	r := batiment(&m, "j-boutique").rayon("fromage")
	r.Quantite, r.Valeur = 0, 0
	m = jouer(c, m, 1)
	if n := m.Livre("j-boutique", "fromage"); n != 30 || batiment(&m, "j-fromagerie").Gros.Vendu != 0 {
		t.Errorf("la boutique reçoit %d, les clients %d", n, batiment(&m, "j-fromagerie").Gros.Vendu)
	}
}

// Critère : une offre retirée livre pendant le préavis, puis le rayon ferme une fois vide.
func TestUnRayonSansFournisseurFerme(t *testing.T) {
	c := exportateur()
	ok := reussir(t)
	m := jouer(c, ok(VendreEnGros(c, faubourgs(t, c, 100), "j-fromagerie", c.Cout("fromage")*130/100)), 10)
	if len(clientsDuFromage(m)) != 2 {
		t.Fatalf("%+v", m.Negoces)
	}
	jour := m.Jour
	m = ok(VendreEnGros(c, m, "j-fromagerie", 0))
	livre := 0
	for m.Jour < jour+7 {
		m = jouer(c, m, 1)
		livre += batiment(&m, "j-fromagerie").Gros.Vendu
		if len(clientsDuFromage(m)) != 2 {
			t.Fatalf("jour %d, avant la fin du préavis : %+v", m.Jour, m.Negoces)
		}
	}
	if m = jouer(c, m, 1); livre == 0 || len(m.Negoces) != 0 || batiment(&m, "j-fromagerie").Gros != (EnGros{}) {
		t.Errorf("livré %d, puis %+v", livre, m.Negoces)
	}
	if m = ok(Revendre(c, m, "j-fromagerie")); batiment(&m, "j-fromagerie") != nil {
		t.Error("elle se vend, maintenant")
	}
	m = jouer(c, m, 40)
	for _, id := range []string{"r-boutique", "r-sud"} {
		if b := batiment(&m, id); b.rayon("fromage") != nil || b.rayon("pain") == nil {
			t.Errorf("%s : %v", id, enRayon(*b))
		}
	}
	if slices.ContainsFunc(m.Villes[1].Routes, func(r Route) bool { return r.Produit == "fromage" }) {
		t.Error("des clients y vont encore")
	}
}

// Un rival qui perd son fournisseur prend le moins cher des autres.
func TestUnRayonChangeDeFournisseur(t *testing.T) {
	c := grossiste
	m := NouveauMonde(c, entrepots(), 1)
	p, _ := c.Produit("vaisselle")
	b := batiment(&m, "v-boutique")
	b.Rayons = []Rayon{nouveauRayon(p), {Stock: Stock{Produit: "pain"}, Prix: 160}}
	b.Rayons[0].Achete = true
	m.maison("vantour").Batiments = slices.DeleteFunc(m.maison("vantour").Batiments, func(b Batiment) bool { return b.Id == "v-poterie" })
	for _, x := range []struct {
		id   string
		prix Centimes
	}{{"j-poterie", c.Cout("vaisselle") * 11 / 10}, {"r-poterie", c.Cout("vaisselle") * 12 / 10}} {
		b := batiment(&m, x.id)
		b.Gros.Prix, b.Sortie = x.prix, Stock{Produit: "vaisselle"}
		b.Sortie.ajouter(500, 0.6, 500*c.Cout("vaisselle"))
	}
	m.Jour = 7
	m.choisirEnGros(c)
	if len(m.Negoces) != 1 || m.Negoces[0].De != "j-poterie" || citer(m, "Nouveau client en gros : Maison Vantour") != 1 {
		t.Fatalf("%+v", m.Negoces)
	}
	batiment(&m, "j-poterie").Gros.Prix = c.plafondEnGros("vaisselle") + 1
	m.choisirEnGros(c)
	if len(m.Negoces) != 1 || m.Negoces[0].De != "r-poterie" {
		t.Errorf("%+v", m.Negoces)
	}
	if citer(m, "Client en gros perdu : Maison Vantour ne vous achète plus rien") != 1 || citer(m, "c'est trop cher") != 1 {
		t.Errorf("%+v", m.Journal)
	}
}

// Le journal dit pourquoi un client part : il en fabrique lui-même, ou le joueur n'en a plus assez.
func TestLeJournalDitPourquoiUnClientPart(t *testing.T) {
	c := exportateur()
	m := jouer(c, reussir(t)(VendreEnGros(c, faubourgs(t, c, 100), "j-fromagerie", c.Cout("fromage")*130/100)), 10)
	p, _ := c.Produit("fromage")
	fabrique := m.Copie()
	fabrique.maison("regie").Batiments = append(fabrique.maison("regie").Batiments, NouveauBatiment(c, Noeud{Id: "r-fromagerie", Genre: Atelier, Produit: p.Id}, false))
	fabrique.Carte.Noeuds = append(slices.Clone(fabrique.Carte.Noeuds), Noeud{Id: "r-fromagerie", Ville: "nord", Genre: Atelier, Produit: p.Id})
	fabrique.choisirEnGros(c)
	if citer(fabrique, "il en fabrique lui-même") != 1 || fabrique.negoce("j-fromagerie", "r-sud") < 0 {
		t.Errorf("%+v, %+v", fabrique.Negoces, fabrique.Journal)
	}
	if r := batiment(&fabrique, "r-boutique").rayon("fromage"); r == nil || r.Achete {
		t.Errorf("son rayon reste ouvert, et il est à lui : %+v", r)
	}
	batiment(&m, "j-fromagerie").Sortie = Stock{Produit: "fromage"}
	r := batiment(&m, "r-boutique").rayon("fromage")
	r.Quantite, r.Demande, r.Fait = 0, 10, 0
	m.Negoces[m.negoce("j-fromagerie", "r-boutique")].Recu = 0
	if m.choisirEnGros(c); citer(m, "vous n'en avez plus assez") != 1 {
		t.Errorf("%+v", m.Journal)
	}
}

// Critère : la même graine et les mêmes ordres donnent la même partie. Ce que l'on garde secret ne change pas la décision d'un rival.
func TestLesVentesEnGrosSeRejouent(t *testing.T) {
	c := exportateur()
	jeu := func() Monde {
		m := reussir(t)(VendreEnGros(c, faubourgs(t, c, 100), "j-fromagerie", c.Cout("fromage")*130/100))
		m = jouer(c, m, 30)
		m = reussir(t)(ExclureDuGros(c, m, "nord", true))
		return jouer(c, m, 30)
	}
	if x, y := jeu(), jeu(); !reflect.DeepEqual(x, y) {
		t.Error("deux parties différentes")
	}
	m := reussir(t)(VendreEnGros(c, faubourgs(t, c, 100), "j-fromagerie", c.Cout("fromage")*130/100))
	avant := m.Copie()
	_ = m.Debouches(c, "j-fromagerie")
	jouer(c, m, 3)
	if !reflect.DeepEqual(m, avant) {
		t.Error("regarder a changé le monde")
	}
}

// Un rayon garni par le joueur ne passe devant que s'il vaut assez face au meilleur projet, ou si celui-ci ne peut pas se payer.
func TestRevendreSeCompareAuMeilleurProjet(t *testing.T) {
	c := exportateur()
	k := comptoirs(8)
	k.Noeuds = append(k.Noeuds, Noeud{Id: "j-etable", Ville: "nord", Genre: Ferme, Maison: "joueur", Produit: "lait"}, Noeud{Id: "j-fromagerie", Ville: "nord", Genre: Atelier, Maison: "joueur", Produit: "fromage"})
	m := ouvrirLesComptoirs(t, c, k.Disposer())
	remplirLaFromagerie(c, &m)
	m = reussir(t)(VendreEnGros(c, m, "j-fromagerie", c.Cout("fromage")*130/100))
	premier := func(seuil int) projet {
		x := c
		x.Gros.Seuil = seuil
		tous := m.etudier(x, m.maison("regie"), audacieux).preferes()
		if len(tous) != 2 {
			t.Fatalf("%+v", tous)
		}
		return tous[0]
	}
	if premier(0).vendeur == "" || premier(100).vendeur != "" {
		t.Errorf("sans seuil : %+v, face à tout : %+v", premier(0), premier(100))
	}
	c.Gros.Seuil = 100
	m.maison("regie").Tresorerie = premier(0).cout // de quoi garnir le rayon, pas de quoi construire
	if m.sEtendre(c); len(neufs(m)) != 0 || len(clientsDuFromage(m)) != 1 {
		t.Errorf("il construit %v, et achète %+v", neufs(m), m.Negoces)
	}
}

// Une maison absorbée garde ses livraisons : ce qui venait en gros d'une autre ville vient par une route.
func TestUnClientAbsorbeEstLivreParUneRoute(t *testing.T) {
	c := exportateur()
	m := jouer(c, reussir(t)(VendreEnGros(c, faubourgs(t, c, 100), "j-fromagerie", c.Cout("fromage")*130/100)), 10)
	i := m.negoce("j-fromagerie", "r-sud")
	m.Negoces[i].EnRoute = []Envoi{{Arrivee: m.Jour + 1, Quantite: 12, Valeur: 3000, Qualite: 0.6}}
	parJour := m.Negoces[i].ParJour
	m.reunir(m.maison("joueur"), m.maison("regie"))
	x := m.trajet("j-fromagerie", "r-sud", "fromage")
	if x == nil || x.Km != 100 || x.ParJour != parJour || x.Attendu() != 12 || x.Maison != "joueur" || len(m.Negoces) != 0 {
		t.Fatalf("%+v, %+v", x, m.Negoces)
	}
	if r := batiment(&m, "r-sud").rayon("fromage"); r.Achete {
		t.Error("ce rayon est au joueur")
	}
	if m = jouer(c, m, 1); m.trajet("j-fromagerie", "r-sud", "fromage").Recu != 12 {
		t.Errorf("%+v", m.Trajets)
	}
}

// Ce que les clients demandent en plus vide plus tôt les gisements de la chaîne, et seulement eux.
func TestVendreEnGrosAvanceLaFinDUnGisement(t *testing.T) {
	c := grossiste
	k := entrepots()
	k.Noeuds[4].Gisement = 40_000
	k.Liens = append(k.Liens, Lien{De: "j-argile", A: "j-poterie"})
	m := NouveauMonde(c, k, 1)
	p, _ := c.Produit("vaisselle")
	argile := p.Recette[slices.IndexFunc(p.Recette, func(i Ingredient) bool { return i.Produit == "argile" })].Quantite
	poterie, carriere := batiment(&m, "j-poterie"), batiment(&m, "j-argile")
	poterie.Fait, carriere.Fait = 20, 20*argile
	tous := m.Epuisements(c, "j-poterie", 10)
	if len(tous) != 1 || tous[0] != (Epuisement{Site: "j-argile", Avant: 40_000 / (20 * argile), Apres: 40_000 / (30 * argile)}) {
		t.Errorf("%+v", tous)
	}
	if poterie.Fait = poterie.Capacite(c); m.Epuisements(c, "j-poterie", 10) != nil {
		t.Error("elle ne peut pas en faire plus")
	}
}

// Critère : qui ne vend rien en gros a la même partie que si aucun concurrent ne savait lui acheter.
func TestSansVenteEnGrosRienNeChange(t *testing.T) {
	c := exportateur()
	m := jouer(c, faubourgs(t, c, 100), 365)
	for _, a := range m.Maisons {
		for _, b := range a.Batiments {
			if slices.ContainsFunc(b.Rayons, func(r Rayon) bool { return r.Achete }) {
				t.Errorf("%s revend ce que personne ne vend", b.Id)
			}
		}
	}
	c.Gros = ReglesDuGros{}
	sans := jouer(c, faubourgs(t, c, 100), 365)
	if x, y := m.maison("joueur").Tresorerie, sans.maison("joueur").Tresorerie; x < y*95/100 || x > y*105/100 {
		t.Errorf("%v, et %v sans la vente en gros", x, y)
	}
}
