package domaine

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

// audacieux est le caractère des concurrents de ces tests : il décide chaque jour.
var audacieux = Caractere{Temperament: Prudent, Rythme: 1, Marge: 115, Reserve: 2, Retour: 360, Laisse: 10, Publicite: 3}

// ambitieux donne ce caractère, le transport et la banque aux produits de varie.
func ambitieux(x Caractere) Catalogue {
	c := varie
	c.Transport, c.Banque, c.Caracteres = routier.Transport, prete().Banque, sages(x)
	return c
}

// comptoirs a deux villes à 100 km. Le joueur et la Régie font du pain dans la première. Chacune a des terrains libres, et la seconde n'a personne.
func comptoirs(libres int) Carte {
	k := Carte{Id: "comptoirs", Nom: "Comptoirs", KmParUnite: 10,
		Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(50_000), ""}, {"regie", "Régie Brumeval", false, Euros(900_000), ""}},
		Noeuds: []Noeud{
			{Id: "nord", Genre: CentreVille, Nom: "Nord", Habitants: 3000, Place: &Place{}},
			{Id: "sud", Genre: CentreVille, Nom: "Sud", Habitants: 3000, Place: &Place{X: 10}},
			{Id: "j-ferme", Ville: "nord", Genre: Ferme, Maison: "joueur", Produit: "ble"},
			{Id: "j-atelier", Ville: "nord", Genre: Atelier, Maison: "joueur", Produit: "pain"},
			{Id: "j-boutique", Ville: "nord", Genre: Boutique, Maison: "joueur", Produit: "pain"},
			{Id: "r-ferme", Ville: "nord", Genre: Ferme, Maison: "regie", Produit: "ble"},
			{Id: "r-atelier", Ville: "nord", Genre: Atelier, Maison: "regie", Produit: "pain"},
			{Id: "r-boutique", Ville: "nord", Genre: Boutique, Maison: "regie", Produit: "pain"},
		},
		Liens: []Lien{{De: "j-ferme", A: "j-atelier"}, {De: "j-atelier", A: "j-boutique"}, {De: "r-ferme", A: "r-atelier"}, {De: "r-atelier", A: "r-boutique"},
			{"j-boutique", "nord", 1}, {"r-boutique", "nord", 1}},
	}
	for _, ville := range []string{"nord", "sud"} {
		for i := range libres {
			id := ville + "-" + string(rune('a'+i))
			k.Noeuds = append(k.Noeuds, Noeud{Id: id, Ville: ville, Genre: Libre, Nom: "Terrain " + id, AVendre: Euros(2_000)})
			k.Liens = append(k.Liens, Lien{id, ville, 1})
		}
	}
	return k.Disposer()
}

func ouvrirLesComptoirs(t *testing.T, c Catalogue, k Carte) Monde {
	t.Helper()
	if err := c.Verifier(); err != nil {
		t.Fatal(err)
	}
	if err := k.Verifier(c); err != nil {
		t.Fatal(err)
	}
	return NouveauMonde(c, k, 1)
}

// neufs donne ce que la Régie a de plus que le premier jour.
func neufs(m Monde) (ids []string) {
	for _, b := range m.maison("regie").Batiments[3:] {
		ids = append(ids, b.Id)
	}
	return ids
}

func enVente(c Catalogue, m Monde) (ids []string) {
	for _, n := range m.Terrains(c) {
		ids = append(ids, n.Id)
	}
	return ids
}

// Critère : il achète ce qui lui convient, au prix du joueur, et le terrain n'est plus à vendre. Sans la caisse voulue, il n'achète rien.
func TestUnConcurrentAcheteUnTerrainAuPrixDuJoueur(t *testing.T) {
	c := ambitieux(audacieux)
	depart := ouvrirLesComptoirs(t, c, comptoirs(6))
	m := depart.Copie()
	m.sEtendre(c)
	achetes := neufs(m)
	if len(achetes) == 0 {
		t.Fatal("il n'achète rien")
	}
	prix := Centimes(0)
	for _, id := range achetes {
		if slices.Contains(enVente(c, m), id) {
			t.Errorf("%s est encore à vendre", id)
		}
		b := batiment(&m, id)
		produits := enRayon(*b)
		if b.Genre != Boutique {
			produits = []string{b.Produit}
		}
		// Le joueur, le même jour, sur le même terrain.
		avant := depart.Maisons[0].Tresorerie
		joueur := reussir(t)(Construire(c, depart, id, b.Genre, produits))
		prix += avant - joueur.Maisons[0].Tresorerie
		if lui := batiment(&joueur, id); !reflect.DeepEqual(lui, b) {
			t.Errorf("le joueur aurait reçu %+v, et lui %+v", lui, b)
		}
		if _, err := Construire(c, m, id, b.Genre, produits); err == nil {
			t.Errorf("le joueur peut encore acheter %s", id)
		}
	}
	if paye := depart.maison("regie").Tresorerie - m.maison("regie").Tresorerie; paye != prix || m.maison("regie").Investi != prix {
		t.Errorf("il paie %v, le joueur aurait payé %v", paye, prix)
	}
	pauvre := depart.Copie()
	pauvre.maison("regie").Tresorerie = Euros(1_000)
	if pauvre.sEtendre(c); len(neufs(pauvre)) != 0 {
		t.Errorf("sans la caisse, il achète %v", neufs(pauvre))
	}
}

func enRayon(b Batiment) (produits []string) {
	for _, r := range b.Rayons {
		produits = append(produits, r.Produit)
	}
	return produits
}

// alimente dit si un bâtiment reçoit tout ce qu'il lui faut des siens, par des liens ouverts ou par la route.
func alimente(c Catalogue, m Monde, b Batiment) bool {
	ouverts := m.LiensOuverts()
	recoit := func(produit string) bool {
		return slices.ContainsFunc(m.maison("regie").Batiments, func(s Batiment) bool {
			return s.Produit == produit && (m.trajet(s.Id, b.Id, produit) != nil || slices.ContainsFunc(ouverts, func(l Lien) bool { return l.De == s.Id && l.A == b.Id }))
		})
	}
	voulus := enRayon(b)
	if b.Genre != Boutique {
		p, _ := c.Produit(b.Produit)
		voulus = nil
		for _, i := range p.Recette {
			voulus = append(voulus, i.Produit)
		}
	}
	return !slices.ContainsFunc(voulus, func(p string) bool { return !recoit(p) })
}

// Critère : la chaîne entière, ou ce qui complète la sienne. Jamais une boutique sans atelier, jour après jour.
func TestUnConcurrentOuvreDesChainesEntieres(t *testing.T) {
	c := ambitieux(audacieux)
	m := ouvrirLesComptoirs(t, c, comptoirs(12))
	for range 120 {
		m = Journee(c, m)
		for _, b := range m.maison("regie").Batiments {
			if !alimente(c, m, b) {
				t.Fatalf("jour %d : %s (%s %v) ne reçoit pas ce qu'il lui faut", m.Jour, b.Id, b.Produit, enRayon(b))
			}
		}
	}
	if len(neufs(m)) < 4 {
		t.Errorf("il n'a ouvert que %v", neufs(m))
	}
	// Il lui manque une boutique : il n'achète qu'elle.
	k := comptoirs(6)
	k.Noeuds = slices.DeleteFunc(k.Noeuds, func(n Noeud) bool { return n.Id == "r-boutique" || n.Genre == Libre && n.Ville == "sud" })
	k.Liens = slices.DeleteFunc(k.Liens, func(l Lien) bool { return l.A == "r-boutique" || l.De == "r-boutique" || l.A == "sud" })
	seuls := c
	seuls.Produits = essai.Produits // du pain, et rien d'autre
	m = NouveauMonde(seuls, k, 1)
	m = Journee(seuls, m)
	batiment(&m, "r-ferme").Etat, batiment(&m, "r-atelier").Etat = Plein, Plein
	m.maison("regie").Batiments = m.maison("regie").Batiments[:2]
	batiment(&m, "r-ferme").Fait, batiment(&m, "r-atelier").Fait = 0, 0
	p, existe := m.etudier(seuls, m.maison("regie"), audacieux).meilleur()
	if !existe || len(p.terrains) != 1 || p.terrains[0].Genre != Boutique {
		t.Errorf("le maillon qui manque : %v, %+v", existe, p.terrains)
	}
	// Trop peu de terrains pour toute une chaîne : il n'en ouvre pas un morceau.
	m = ouvrirLesComptoirs(t, c, comptoirs(1))
	if m = jouer(c, m, 60); len(neufs(m)) != 0 && !alimente(c, m, *batiment(&m, neufs(m)[0])) {
		t.Errorf("il ouvre %v", neufs(m))
	}
}

// Critère : ce qui n'est pas public ne change pas sa décision, et ce qui l'est la change.
func TestUnConcurrentNeVoitQueCeQuiEstPublic(t *testing.T) {
	c := ambitieux(audacieux)
	m := jouer(c, ouvrirLesComptoirs(t, c, comptoirs(8)), 1)
	decider := func(changer func(*Maison)) (Maison, []string) {
		x := m.Copie()
		changer(&x.Maisons[0])
		x.sEtendre(c)
		return *x.maison("regie"), enVente(c, x)
	}
	lui, restent := decider(func(*Maison) {})
	if len(lui.Batiments) == len(m.maison("regie").Batiments) {
		t.Fatal("il ne décide rien ce jour-là")
	}
	autre, encore := decider(func(a *Maison) {
		a.Tresorerie, a.Ventes, a.Depenses, a.Investi = Euros(-40_000), Euros(9_000), Euros(77), Euros(5)
		a.Historique = nil
		a.Emprunts = []Emprunt{{Numero: 1, Montant: Euros(5_000), Reste: Euros(5_000), Mensualite: Euros(500), Mois: 12}}
		for i := range a.Batiments {
			b := &a.Batiments[i]
			b.Sortie.Quantite, b.Fait, b.Etat, b.Depenses, b.Ventes = 0, 0, Manque, Euros(1), Euros(1)
			for j := range b.Rayons {
				b.Rayons[j].Quantite, b.Rayons[j].Fait, b.Rayons[j].Demande = 0, 0, 9_999
			}
		}
	})
	if !reflect.DeepEqual(lui, autre) || !reflect.DeepEqual(restent, encore) {
		t.Errorf("il a vu les comptes du joueur : %v puis %v", restent, encore)
	}
}

// Critère : même graine et mêmes ordres, mêmes terrains les mêmes jours.
func TestLesAchatsDUnConcurrentSeRejouent(t *testing.T) {
	c := ambitieux(audacieux)
	var parties [2]Monde
	for i := range parties {
		m := ouvrirLesComptoirs(t, c, comptoirs(10))
		for jour := range 90 {
			if jour == 20 {
				m = reussir(t)(Construire(c, m, enVente(c, m)[0], Ferme, []string{"ble"}))
			}
			m = Journee(c, m)
		}
		parties[i] = m
	}
	if !reflect.DeepEqual(parties[0], parties[1]) || len(neufs(parties[0])) == 0 {
		t.Errorf("%v puis %v", neufs(parties[0]), neufs(parties[1]))
	}
}

// Critère : sur un terrain libre, il choisit d'après ce que tout le monde voit. Le pain est bien servi, le fromage pas encore ; quand le joueur vend du fromage,
// il regarde ailleurs.
func TestUnConcurrentChoisitSonProduit(t *testing.T) {
	c := ambitieux(audacieux)
	k := comptoirs(6)
	k.Noeuds = slices.DeleteFunc(k.Noeuds, func(n Noeud) bool { return n.Genre == Libre && n.Ville == "sud" })
	k.Liens = slices.DeleteFunc(k.Liens, func(l Lien) bool { return l.A == "sud" })
	m := jouer(c, ouvrirLesComptoirs(t, c, k), 1)
	choisir := func() string {
		p, existe := m.etudier(c, m.maison("regie"), audacieux).meilleur()
		if !existe {
			t.Fatal("rien ne lui convient")
		}
		return p.produit
	}
	premier := choisir()
	if premier == "pain" {
		t.Fatal("il fait encore du pain")
	}
	// Le joueur prend ce marché, et le vend peu cher.
	b := batiment(&m, "j-boutique")
	p, _ := c.Produit(premier)
	b.Rayons = append(b.Rayons, Rayon{Stock: Stock{Produit: premier}, Prix: p.PrixReference / 2})
	v := &m.Villes[0]
	v.Routes = append(v.Routes, Route{Boutique: "j-boutique", Produit: premier, Part: 0.9})
	if second := choisir(); second == premier || second == "pain" {
		t.Errorf("il fait %s, puis %s", premier, second)
	}
}

// Critère : une route, quand elle coûte moins que de tout construire sur place. Elle se paie au prix du joueur.
func TestUnConcurrentOuvreUneRoute(t *testing.T) {
	c := ambitieux(audacieux)
	c.Produits = essai.Produits
	m := jouer(c, ouvrirLesComptoirs(t, c, comptoirs(8)), 1)
	for _, id := range []string{"r-ferme", "r-atelier"} { // de quoi en faire bien plus
		b := batiment(&m, id)
		b.Niveau, b.Etat, b.Fait = 5, Plein, 0
	}
	for i := range m.Villes[0].Routes { // le pain est bien servi au nord
		m.Villes[0].Routes[i].Part = 0.47
	}
	m.sEtendre(c)
	siennes := m.TrajetsDe("regie")
	if len(siennes) != 1 || siennes[0].De != "r-atelier" || siennes[0].Km != 100 || len(m.TrajetsDe("joueur")) != 0 {
		t.Fatalf("%+v, il achète %v", m.Trajets, neufs(m))
	}
	if ville := m.Carte.Noeud(siennes[0].A).Ville; ville != "sud" {
		t.Errorf("elle va à %s", ville)
	}
	// Il paie le transport que paierait le joueur, et ce qui arrive se vend.
	livre := false
	for range 8 {
		m = Journee(c, m)
		if x := m.TrajetsDe("regie")[0]; x.Parti > 0 {
			livre = true
			if pain, _ := c.Produit("pain"); x.Cout != c.Transport.Cout(pain, 100, x.Parti) {
				t.Errorf("%d pains pour %v", x.Parti, x.Cout)
			}
		}
	}
	if b := batiment(&m, siennes[0].A); !livre || b.Ventes == 0 {
		t.Errorf("rien ne part, ou ne se vend : %+v", b)
	}
	// Trop chère, elle ne s'ouvre pas.
	c.Transport.Prix = 10_000
	if x := jouer(c, ouvrirLesComptoirs(t, c, comptoirs(8)), 60); len(x.Trajets) != 0 {
		t.Errorf("à 100 € le pain : %+v", x.Trajets)
	}
}

// Critère : il emprunte comme le joueur, avec les mêmes comptes, et s'arrête à la dette que veut son caractère.
func TestUnConcurrentEmprunteAuxConditionsDuJoueur(t *testing.T) {
	endette := audacieux
	endette.Dette = 50
	c := ambitieux(endette)
	m := jouer(ambitieux(audacieux), ouvrirLesComptoirs(t, c, comptoirs(10)), 30) // sans encore rien devoir
	a := m.maison("regie")
	a.Tresorerie = Centimes(endette.Reserve)*a.Depenses + m.ResteARemplir(c, *a) // sa réserve, et rien de plus
	// Le joueur, avec les mêmes comptes et les mêmes bâtiments, demande la même somme.
	moi := m.Copie()
	*moi.maison("joueur") = *m.maison("regie")
	moi.Maisons[0].Id, moi.Maisons[0].Joueur = "joueur", true
	moi.Maisons = moi.Maisons[:1]
	x := m.Copie()
	if !x.financer(c, x.maison("regie"), endette, Euros(1_000)) {
		t.Fatal("la banque ne lui prête rien")
	}
	lui := x.maison("regie")
	e := lui.Emprunts[0]
	if propose, err := moi.Proposer(c, e.Montant, e.Mois/12); err != nil || propose != e || lui.Tresorerie != a.Tresorerie+e.Montant {
		t.Errorf("il signe %+v ; le joueur aurait %+v, %v", e, propose, err)
	}
	// Jour après jour, il ne doit jamais plus que son caractère et la banque ne le veulent.
	m.maison("regie").Tresorerie = Euros(3_000)
	emprunts := 0
	for range 90 {
		avant := len(m.maison("regie").Emprunts)
		m.sEtendre(c)
		lui := m.maison("regie")
		if len(lui.Emprunts) > avant {
			emprunts++
			if credit := m.Credit(c, *lui); credit.Dette > credit.Plafond*Centimes(endette.Dette)/100 {
				t.Errorf("jour %d : il doit %v, sur un plafond de %v", m.Jour, credit.Dette, credit.Plafond)
			}
		}
		m = Journee(c, m)
	}
	if emprunts == 0 || auJournal(m, "mprunt") {
		t.Errorf("%d emprunts, ou le journal les dit : %+v", emprunts, m.Journal)
	}
	prudent := ambitieux(audacieux)
	m = ouvrirLesComptoirs(t, prudent, comptoirs(10))
	m.maison("regie").Tresorerie = Euros(3_000)
	if m = jouer(prudent, m, 90); len(m.maison("regie").Emprunts) != 0 {
		t.Error("il emprunte sans que son caractère le veuille")
	}
}

// Critère : sans caractère dans la map, une maison est prudente.
func TestUneMaisonSansCaractereEstPrudente(t *testing.T) {
	c := ambitieux(audacieux)
	c.Caracteres[1].Marge, c.Caracteres[2].Marge = 130, 140
	k := comptoirs(1)
	for caractere, marge := range map[Temperament]int{"": 115, Prudent: 115, Batisseur: 130, Casseur: 140} {
		k.Maisons[1].Caractere = caractere
		if x := NouveauMonde(c, k, 1).caractere(c, "regie"); x.Marge != marge {
			t.Errorf("« %s » : %+v", caractere, x)
		}
	}
	for voulu, changer := range map[string]func(*Carte){
		"colérique": func(k *Carte) { k.Maisons[1].Caractere = "colérique" },
		"joueur":    func(k *Carte) { k.Maisons[1].Caractere, k.Maisons[0].Caractere = "", Prudent },
	} {
		k := comptoirs(1)
		if changer(&k); k.Verifier(c) == nil || !strings.Contains(k.Verifier(c).Error(), voulu) {
			t.Errorf("« %s » : %v", voulu, k.Verifier(c))
		}
	}
}

// Son caractère règle quand il décide, et le prix le plus bas qu'il accepte.
func TestLeCaractereRegleLeRythmeEtLaMarge(t *testing.T) {
	lent := audacieux
	lent.Rythme = 10
	c := ambitieux(lent)
	m := ouvrirLesComptoirs(t, c, comptoirs(10))
	avant := 0
	for range 60 {
		m = Journee(c, m)
		if n := len(neufs(m)); n != avant && m.Jour%10 != 0 {
			t.Errorf("il achète le jour %d", m.Jour)
		} else {
			avant = n
		}
	}
	if avant == 0 {
		t.Error("il n'achète rien")
	}
	bas := func(marge int) Centimes {
		x := sage
		x.Marge = marge
		c := ambitieux(x)
		m := ouvrirLesComptoirs(t, c, comptoirs(1))
		batiment(&m, "j-boutique").Rayons[0].Prix = 100
		return batiment(ptr(jouer(c, m, 60)), "r-boutique").Rayons[0].Prix
	}
	if large, serre := bas(130), bas(105); large <= serre {
		t.Errorf("%v à 130 %% du coût, %v à 105 %%", large, serre)
	}
}

func ptr[T any](x T) *T { return &x }

// Il laisse au joueur de quoi construire : une part des terrains de chaque ville, et toujours un.
func TestUnConcurrentLaisseDesTerrains(t *testing.T) {
	for _, x := range []struct{ laisse, reste int }{{0, 1}, {50, 6}} {
		gourmand := audacieux
		gourmand.Laisse = x.laisse
		c := ambitieux(gourmand)
		m := ouvrirLesComptoirs(t, c, comptoirs(12))
		m.maison("regie").Tresorerie = Euros(9_000_000)
		m = jouer(c, m, 200)
		for _, ville := range []string{"nord", "sud"} {
			n := 0
			for _, y := range m.Terrains(c) {
				if y.Ville == ville {
					n++
				}
			}
			if n < x.reste {
				t.Errorf("il laisse %d %% : %d terrains à %s", x.laisse, n, ville)
			}
		}
	}
}

// Une offre attend une réponse : il ne prend pas les terrains dont le joueur aurait besoin pour la livrer. Un gisement qui finit ne l'intéresse jamais.
func TestUnConcurrentAttendQueLOffreSoitPrise(t *testing.T) {
	c := ambitieux(audacieux)
	m := jouer(c, ouvrirLesComptoirs(t, c, comptoirs(8)), 1)
	deja := len(neufs(m))
	m.Commandes = []Commande{{Parue: 1, Ville: "nord", Produit: "fromage", Quantite: 50, Echeance: 120}, {Parue: 2, Ville: "sud", Produit: "fromage", Quantite: 50, Echeance: 120}}
	attend := m.Copie()
	if attend.sEtendre(c); len(neufs(attend)) != deja {
		t.Errorf("il achète %v", neufs(attend))
	}
	m.Commandes[0].Maison = "joueur"
	if m.sEtendre(c); len(neufs(m)) == deja || slices.ContainsFunc(neufs(m)[deja:], func(id string) bool { return m.Carte.Noeud(id).Ville != "nord" }) {
		t.Errorf("il achète %v", neufs(m)[deja:])
	}
}

func TestUnConcurrentNAchetePasUnGisementQuiFinit(t *testing.T) {
	c := ambitieux(audacieux)
	c.Produits = fouille.Produits
	for _, x := range []struct{ gisement, achete int }{{0, 1}, {50_000, 0}} {
		k := comptoirs(4)
		k.Noeuds = append(k.Noeuds, Noeud{Id: "carriere", Ville: "nord", Genre: Extraction, Produit: "argile", AVendre: Euros(1_000), Gisement: x.gisement},
			Noeud{Id: "puits", Ville: "nord", Genre: Extraction, Produit: "gaz", AVendre: Euros(1_000), Gisement: x.gisement})
		m := ouvrirLesComptoirs(t, c, k)
		e := m.etudier(c, m.maison("regie"), audacieux)
		argile, _ := c.Produit("argile")
		if _, existe := e.terrainPour(&projet{plateau: "nord"}, argile, map[string]int{}); existe != (x.achete == 1) {
			t.Errorf("un gisement de %d : %v", x.gisement, existe)
		}
	}
}

// Le journal dit une ouverture là où le joueur est présent, et nulle part ailleurs.
func TestLeJournalDitUneOuvertureChezLeJoueur(t *testing.T) {
	c := ambitieux(audacieux)
	for _, x := range []struct {
		vides string
		dit   int
	}{{"sud", 1}, {"nord", 0}} {
		k := comptoirs(8)
		k.Noeuds = slices.DeleteFunc(k.Noeuds, func(n Noeud) bool { return n.Genre == Libre && n.Ville == x.vides })
		k.Liens = slices.DeleteFunc(k.Liens, func(l Lien) bool { return strings.HasPrefix(l.De, x.vides+"-") })
		m := ouvrirLesComptoirs(t, c, k)
		for range 20 {
			if m = Journee(c, m); len(neufs(m)) > 0 {
				break
			}
		}
		if n := citer(m, "Régie Brumeval ouvre : "); len(neufs(m)) == 0 || n != x.dit {
			t.Errorf("sans terrain au %s : %d annonces pour %v, %+v", x.vides, n, neufs(m), m.Journal)
		}
	}
}

// Les liens que la map donne à un terrain valent pour son acheteur : ils ne livrent jamais d'une maison à l'autre.
func TestUnTerrainDuConcurrentNeSertPasLeJoueur(t *testing.T) {
	c := ambitieux(audacieux)
	k := comptoirs(8)
	k.Noeuds = append(k.Noeuds, Noeud{Id: "fournil", Ville: "nord", Genre: Atelier, Produit: "brioche", AVendre: Euros(1_500)})
	k.Liens = append(k.Liens, Lien{De: "j-ferme", A: "fournil"})
	m := jouer(c, ouvrirLesComptoirs(t, c, k.Disposer()), 60)
	if !slices.Contains(neufs(m), "fournil") || batiment(&m, "fournil").Fait == 0 {
		t.Fatalf("il n'achète pas le fournil, ou ne s'en sert pas : %v", neufs(m))
	}
	siens := neufs(m)
	for _, f := range m.maison("joueur").Flux {
		if slices.Contains(siens, f.A) {
			t.Errorf("le joueur livre %s depuis %s", f.A, f.De)
		}
	}
	for _, f := range m.maison("regie").Flux {
		if strings.HasPrefix(f.De, "j-") {
			t.Errorf("%s est livré par %s", f.A, f.De)
		}
	}
}
