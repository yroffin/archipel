package domaine

import (
	"errors"
	"fmt"
	"reflect"
	"testing"
)

// vendeurs ajoute à la fouille ceux qui vendent des matières.
var vendeurs = Catalogue{Produits: fouille.Produits, Batiments: fouille.Batiments, Caracteres: essai.Caracteres, Gisements: fouille.Gisements,
	Fournisseurs: Fournisseurs{PrixContrat: 150, Part: 50, Duree: 60, Avis: 7, PrixImport: 200, Ecart: 15, Delai: 10}}

func vivreAvec(m Monde, jours int) Monde {
	for range jours {
		m = Journee(vendeurs, m)
	}
	return m
}

// sansGaz donne une poterie dont le puits est fermé, et la réserve de gaz aussi. Ses pots se vendent tous.
func sansGaz() Monde {
	m := NouveauMonde(vendeurs, bassin(0), 1)
	fermer(&m, "gaz")
	entree(&m, "poterie", "gaz").Quantite, entree(&m, "poterie", "gaz").Valeur = 0, 0
	return m
}

// fermer arrête un bâtiment pour tout l'essai.
func fermer(m *Monde, id string) {
	b := batiment(m, id)
	b.Etat, b.Reprise = Arret, 100_000
}

func entree(m *Monde, id, produit string) *Stock {
	s, _ := batiment(m, id).reserve(vendeurs, produit)
	return s
}

// plein est ce qu'une poterie de niveau 1 consomme de gaz en un jour.
func plein(m Monde) int { return batiment(&m, "poterie").Consommation(vendeurs, "gaz") }

func TestUnContratLivreLeLendemainAuPrixSigne(t *testing.T) {
	m := sansGaz()
	offre := m.Offre(vendeurs, "poterie", "gaz")
	if offre != plein(m)/2 {
		t.Fatalf("le producteur offre %d, pour un besoin de %d", offre, plein(m))
	}
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Contrat, offre))
	m = vivreAvec(m, 1)
	a, b := m.Achats[0], batiment(&m, "poterie")
	if a.Prix != vendeurs.Cout("gaz")*3/2 || a.Recu != offre || b.Fait != offre || b.Achats != Centimes(offre)*a.Prix {
		t.Fatalf("%+v, %d pots, %v d'achats", a, b.Fait, b.Achats)
	}
	// Le joueur ne le reconduit pas : il s'arrête après 60 livraisons, toutes payées au même prix.
	m = reussir(t)(Reconduire(m, "poterie", "gaz", false))
	total := b.Achats
	for range 70 {
		m = vivreAvec(m, 1)
		total += batiment(&m, "poterie").Achats
	}
	if total != Centimes(60*offre)*a.Prix || len(m.Achats) != 0 {
		t.Errorf("%v payés, reste %+v", total, m.Achats)
	}
	if citer(m, "le contrat finit dans 7 jours") != 1 || citer(m, "le contrat est fini") != 1 {
		t.Errorf("le journal : %+v", m.Journal)
	}
}

func TestUneImportationArriveDixJoursApres(t *testing.T) {
	m := sansGaz()
	commande := m.Jour
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Importation, 50))
	for m.Jour < commande+40 {
		m = vivreAvec(m, 1)
		attendu := 0
		if m.Jour >= commande+10 {
			attendu = 50
		}
		if a := m.Achats[0]; a.Recu != attendu || batiment(&m, "poterie").Fait != attendu {
			t.Fatalf("jour %d : %d reçus, attendu %d", m.Jour, a.Recu, attendu)
		}
	}
	// Arrêtée, elle n'envoie plus rien, mais ce qui est en route arrive.
	enRoute := m.Achats[0].Attendu()
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Importation, 0))
	recu := 0
	for range 15 {
		m = vivreAvec(m, 1)
		recu += batiment(&m, "poterie").Fait
		if p := batiment(&m, "poterie").Achats; p != 0 {
			t.Fatalf("jour %d : %v payés après l'arrêt", m.Jour, p)
		}
	}
	if recu != enRoute || enRoute == 0 || len(m.Achats) != 0 {
		t.Errorf("%d reçus sur %d, reste %+v", recu, enRoute, m.Achats)
	}
}

func TestLePuitsDuJoueurPasseDAbord(t *testing.T) {
	m := vivreAvec(NouveauMonde(vendeurs, bassin(0), 1), 5)
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Importation, 1000))
	for range 15 {
		if m = vivreAvec(m, 1); batiment(&m, "poterie").Achats != 0 || len(m.Achats[0].EnRoute) != 0 {
			t.Fatalf("jour %d : le puits suffit, et pourtant %+v", m.Jour, m.Achats[0])
		}
	}
	// Il n'en livre plus que 30 : le reste seulement part, et se paie.
	fermer(&m, "gaz")
	batiment(&m, "gaz").Sortie.Quantite = 30
	entree(&m, "poterie", "gaz").Quantite = 0
	prix := m.PrixImport(vendeurs, "gaz")
	if (m.Jour+1)%joursDeSemaine == 0 {
		t.Fatal("le prix change pendant l'essai")
	}
	m = vivreAvec(m, 1)
	part := m.Achats[0].EnRoute[0].Quantite
	if part != plein(m)-30 || batiment(&m, "poterie").Achats != Centimes(part)*prix {
		t.Errorf("%d partis pour %v, attendu %d à %v", part, batiment(&m, "poterie").Achats, plein(m)-30, prix)
	}
}

func TestUnContratSePaieMemeSiLaReserveEstPleine(t *testing.T) {
	m := vivreAvec(NouveauMonde(vendeurs, bassin(0), 1), 3)
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Contrat, 50))
	s := entree(&m, "poterie", "gaz")
	s.Quantite = batiment(&m, "poterie").PlaceEntree(vendeurs, "gaz")
	m = vivreAvec(m, 1)
	if a := m.Achats[0]; a.Recu != 0 || a.Perdu != 50 || batiment(&m, "poterie").Achats != 50*a.Prix {
		t.Errorf("%+v, %v payés", a, batiment(&m, "poterie").Achats)
	}
}

func TestLeProducteurNOffrePasPlusQuIlNeProduit(t *testing.T) {
	m := sansGaz()
	offre := m.Offre(vendeurs, "poterie", "gaz")
	n, err := Fournir(vendeurs, m, "poterie", "gaz", Contrat, offre+1)
	if !errors.Is(err, ErrOffre) || !reflect.DeepEqual(n, m) {
		t.Errorf("%v, %+v", err, n.Achats)
	}
	// Deux ateliers d'une ville se partagent le même producteur ; celui d'une autre ville a le sien.
	m = NouveauMonde(vendeurs, deuxBassins(), 1)
	m = reussir(t)(Fournir(vendeurs, m, "est-poterie", "gaz", Contrat, offre-10))
	batiment(&m, "est-ble").Genre = Atelier
	if a, b := m.Offre(vendeurs, "est-ble", "gaz"), m.Offre(vendeurs, "ouest-poterie", "gaz"); a != 10 || b != offre {
		t.Errorf("il reste %d ici et %d ailleurs", a, b)
	}
}

// Critère : ce qui manquera quand un gisement sera épuisé se dit avant, et tient compte de tout ce qui continue d'arriver.
func TestCeQuiManqueraQuandUnGisementSEpuise(t *testing.T) {
	m := vivreAvec(NouveauMonde(vendeurs, bassin(40_000), 1), 15)
	lire := func(m Monde) int { return m.Manquera(vendeurs, *batiment(&m, "poterie"), "argile") }
	besoin := batiment(&m, "poterie").besoinDuJour(vendeurs, "argile")
	if b := batiment(&m, "argile"); !m.SEpuise(vendeurs, *b) || besoin <= 500 {
		t.Fatalf("l'essai ne prouve rien : besoin %d, %+v", besoin, b)
	}
	if n := lire(m); n != besoin-250 {
		t.Errorf("il manquera %d, attendu %d", n, besoin-250)
	}
	if n := m.Manquera(vendeurs, *batiment(&m, "poterie"), "gaz"); n != 0 {
		t.Errorf("le puits est sans fin : %d", n)
	}
	contrat := m.Copie()
	contrat.Achats = []Achat{{Atelier: "poterie", Produit: "argile", Voie: Contrat, ParJour: 100}}
	if n := lire(contrat); n != besoin-350 {
		t.Errorf("avec un contrat de 100, il manquera %d, attendu %d", n, besoin-350)
	}
	// Deux ateliers se partagent le filon.
	deux := m.Copie()
	autre := *batiment(&deux, "poterie")
	autre.Id = "poterie-2"
	deux.Maisons[0].Batiments = append(deux.Maisons[0].Batiments, autre)
	deux.Liens = append(deux.Liens, Lien{De: "argile", A: "poterie-2"})
	if n := lire(deux); n != besoin-125 {
		t.Errorf("à deux, il manquera %d, attendu %d", n, besoin-125)
	}
	// Loin de la fin, rien ne manquera.
	m.Gisements = nil
	riche := vendeurs
	riche.Gisements.Richesse = 400
	if n := m.Manquera(riche, *batiment(&m, "poterie"), "argile"); n != 0 {
		t.Errorf("le gisement est loin d'être épuisé : %d", n)
	}
}

func TestSansArgentRienNePartDeLEtranger(t *testing.T) {
	m := sansGaz()
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Importation, 50))
	for _, id := range []string{"argile", "ble"} { // ce qu'ils coûtent mènerait à la faillite
		fermer(&m, id)
	}
	for range 3 { // ses ventes la renflouent chaque jour
		m.Maisons[0].Tresorerie = Euros(10)
		m = vivreAvec(m, 1)
	}
	if a := m.Achats[0]; len(a.EnRoute) != 0 || !a.Bloquee || batiment(&m, "poterie").Achats != 0 {
		t.Errorf("%+v", a)
	}
	if n := citer(m, "la caisse ne suffit pas, rien ne part de l'étranger (gaz)"); n != 1 {
		t.Errorf("dit %d fois", n)
	}
	m.Maisons[0].Tresorerie = Euros(90_000)
	if m = vivreAvec(m, 1); m.Achats[0].Attendu() != 50 || m.Achats[0].Bloquee {
		t.Errorf("elle reprend : %+v", m.Achats[0])
	}
}

func TestVendreOuTransformerSoldeLesContrats(t *testing.T) {
	m := sansGaz()
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Contrat, 40))
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Importation, 20))
	m = vivreAvec(m, 12)
	du, enRoute := m.ResteDu("poterie")
	if du != 48*40*m.Achats[0].Prix || enRoute != m.Achats[1].Attendu() || enRoute == 0 {
		t.Fatalf("%v dus, %d en route : %+v", du, enRoute, m.Achats)
	}
	caisse := m.Maisons[0].Tresorerie
	autre := reussir(t)(ChangerProduit(vendeurs, m, "poterie", "pain"))
	if len(autre.Achats) != 0 || autre.Maisons[0].Tresorerie != caisse-du || citer(autre, "contrats soldés") != 1 {
		t.Errorf("transformé : %+v, %v", autre.Achats, autre.Maisons[0].Tresorerie)
	}
	revente := m.PrixDeRevente(vendeurs, *batiment(&m, "poterie"))
	vendu := reussir(t)(Revendre(vendeurs, m, "poterie"))
	if len(vendu.Achats) != 0 || vendu.Maisons[0].Tresorerie != caisse+revente-du {
		t.Errorf("vendu : %+v, %v", vendu.Achats, vendu.Maisons[0].Tresorerie)
	}
	m.Maisons[0].Tresorerie = du - 1
	if n, err := ChangerProduit(vendeurs, m, "poterie", "pain"); !errors.Is(err, ErrArgent) || !reflect.DeepEqual(n, m) {
		t.Errorf("sans de quoi solder : %v", err)
	}
}

func TestLeCoutDeRevientSuitCeQuiEstPaye(t *testing.T) {
	m := sansGaz()
	offre := m.Offre(vendeurs, "poterie", "gaz")
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Contrat, offre))
	m = vivreAvec(m, 40) // le temps de vendre ce qui avait coûté moins
	surcout := m.Achats[0].Prix - vendeurs.Cout("gaz")
	attendu := vendeurs.Cout("vaisselle") + surcout
	rayon := batiment(&m, "boutique").Rayons[0].Stock
	if sortie := batiment(&m, "poterie").Sortie; surcout <= 0 || sortie.CoutDeRevient(vendeurs) != attendu || rayon.CoutDeRevient(vendeurs) != attendu {
		t.Errorf("à l'atelier %v, en rayon %v, attendu %v", sortie.CoutDeRevient(vendeurs), rayon.CoutDeRevient(vendeurs), attendu)
	}
	if estime := m.CoutAvec(vendeurs, *batiment(&m, "poterie"), "gaz", m.Achats[0].Prix, offre); estime != attendu {
		t.Errorf("estimé à %v, attendu %v", estime, attendu)
	}
	// Sans rien acheter, c'est celui du catalogue, au centime.
	seul := vivreAvec(NouveauMonde(vendeurs, bassin(0), 1), 50)
	if c := batiment(&seul, "boutique").Rayons[0].CoutDeRevient(vendeurs); c != vendeurs.Cout("vaisselle") {
		t.Errorf("sans achat : %v", c)
	}
	// Une réserve vide et jamais servie aussi.
	if c := (Stock{Produit: "gaz"}).CoutDeRevient(vendeurs); c != vendeurs.Cout("gaz") {
		t.Errorf("sans stock : %v", c)
	}
}

func TestUnePanneNArretePasLesAchats(t *testing.T) {
	m := NouveauMonde(vendeurs, deuxBassins(), 1)
	id := "est-poterie"
	m = reussir(t)(Fournir(vendeurs, m, id, "gaz", Contrat, 40))
	m = reussir(t)(Fournir(vendeurs, m, id, "gaz", Importation, 30))
	entree(&m, id, "gaz").Quantite = 0
	batiment(&m, "est-gaz").Sortie.Quantite = 0
	m.Aleas = []Alea{{Sorte: EnPanne, Ville: "est", Genre: Extraction, Effet: 0, Debut: 2, Fin: 30}}
	m = vivreAvec(m, 12)
	if batiment(&m, "est-gaz").Etat != Panne {
		t.Fatal("le puits devrait être en panne")
	}
	if c, i := m.Achats[0], m.Achats[1]; c.Recu != 40 || i.Recu != 30 || i.Attendu() == 0 {
		t.Errorf("%+v", m.Achats)
	}
}

func TestLesPrixDImportationNeDependentQueDeLaGraine(t *testing.T) {
	a := NouveauMonde(vendeurs, bassin(0), 7)
	b := a.Copie()
	fermer(&b, "gaz")
	b = reussir(t)(Fournir(vendeurs, b, "poterie", "gaz", Importation, 50))
	base, prix := 2*vendeurs.Cout("gaz"), map[Centimes]bool{}
	var veille Centimes
	for range 140 {
		x := a.PrixImport(vendeurs, "gaz")
		if y := b.PrixImport(vendeurs, "gaz"); x != y {
			t.Fatalf("jour %d : %v et %v", a.Jour, x, y)
		}
		if x < base*85/100 || x > base*115/100 {
			t.Fatalf("jour %d : %v s'écarte trop de %v", a.Jour, x, base)
		}
		if veille != 0 && x != veille && a.Jour%7 != 0 {
			t.Fatalf("jour %d : le prix change en cours de semaine", a.Jour)
		}
		prix[x], veille = true, x
		a, b = vivreAvec(a, 1), vivreAvec(b, 1)
	}
	if len(prix) < 8 {
		t.Errorf("%d prix en vingt semaines", len(prix))
	}
	// Acheter ne change pas le temps qu'il fait.
	if a.Hasard != b.Hasard || a.Sort != b.Sort {
		t.Error("acheter a changé le hasard")
	}
}

func TestUnContratEnCoursNeSeSignePasDeNouveau(t *testing.T) {
	m := reussir(t)(Fournir(vendeurs, sansGaz(), "poterie", "gaz", Contrat, 40))
	for _, jours := range []int{0, 55} { // même dans ses derniers jours
		m = vivreAvec(m, jours)
		for quantite, attendu := range map[int]error{40: ErrContrat, 1: ErrContrat, 0: ErrEngage} {
			if _, err := Fournir(vendeurs, m, "poterie", "gaz", Contrat, quantite); !errors.Is(err, attendu) {
				t.Errorf("jour %d, %d : %v", m.Jour, quantite, err)
			}
		}
	}
}

// sousContrat signe 40 gaz par jour, et donne son dernier jour. Le joueur a de quoi payer.
func sousContrat(t *testing.T) (Monde, int) {
	t.Helper()
	m := reussir(t)(Fournir(vendeurs, sansGaz(), "poterie", "gaz", Contrat, 40))
	return m, m.Achats[0].Fin
}

func TestUnContratSeReconduitSansUnJourSansLivraison(t *testing.T) {
	m, fin := sousContrat(t)
	prix := m.Achats[0].Prix
	for range 150 {
		if m = vivreAvec(m, 1); len(m.Achats) != 1 || m.Achats[0].Recu != 40 || batiment(&m, "poterie").Achats != 40*prix {
			t.Fatalf("jour %d : %+v", m.Jour, m.Achats)
		}
		if m.Jour == fin {
			if du, _ := m.ResteDu("poterie"); m.Achats[0].Fin != fin+60 || du != 60*40*prix {
				t.Errorf("le jour %d : %+v, %v dus", fin, m.Achats[0], du)
			}
		}
		// Rien n'a changé, et rien ne se perd : rien à lire.
		if n := citer(m, "le contrat"); n != 0 {
			t.Fatalf("jour %d : %+v", m.Jour, m.Journal)
		}
	}
	if m.Achats[0].Fin != fin+120 {
		t.Errorf("%+v", m.Achats[0])
	}
}

func TestUnContratQueLeJoueurArreteFinitLeJourDit(t *testing.T) {
	m, fin := sousContrat(t)
	m = reussir(t)(Reconduire(vivreAvec(m, 20), "poterie", "gaz", false))
	avant := m.Copie()
	m = vivreAvec(m, fin-m.Jour)
	if batiment(&m, "poterie").Achats == 0 || len(m.Achats) != 0 || citer(m, "le contrat finit dans 7 jours (gaz)") != 1 || citer(m, "le contrat est fini (gaz)") != 1 {
		t.Errorf("le dernier jour se livre et se paie : %+v, journal : %+v", m.Achats, m.Journal)
	}
	if m = vivreAvec(m, 1); batiment(&m, "poterie").Achats != 0 {
		t.Errorf("payé après la fin : %v", batiment(&m, "poterie").Achats)
	}
	// Il change d'avis la veille : rien ne s'arrête.
	m = vivreAvec(avant, fin-1-avant.Jour)
	m = vivreAvec(reussir(t)(Reconduire(m, "poterie", "gaz", true)), 2)
	if len(m.Achats) != 1 || m.Achats[0].Fin != fin+60 || m.Achats[0].Recu != 40 || citer(m, "est fini") != 0 {
		t.Errorf("%+v, journal : %+v", m.Achats, m.Journal)
	}
	for _, x := range [][2]string{{"poterie", "argile"}, {"boutique", "gaz"}} {
		if n, err := Reconduire(m, x[0], x[1], true); !errors.Is(err, ErrSansContrat) || !reflect.DeepEqual(n, m) {
			t.Errorf("%v : %v", x, err)
		}
	}
}

func TestUnContratReconduitPrendLeNouveauPrix(t *testing.T) {
	m, fin := sousContrat(t)
	ancien := m.Achats[0].Prix
	m = vivreAvec(m, 5)
	cher := vendeurs
	cher.Fournisseurs.PrixContrat = 190
	for m.Jour < fin {
		m = Journee(cher, m)
		if n := batiment(&m, "poterie").Achats; n != 40*ancien {
			t.Fatalf("jour %d : la période en cours change de prix, %v", m.Jour, n)
		}
	}
	nouveau := cher.PrixContrat("gaz")
	if texte := fmt.Sprintf("le contrat est reconduit jusqu'au jour %d, à %v au lieu de %v (gaz).", fin+60, nouveau, ancien); nouveau == ancien || m.Achats[0].Prix != nouveau || citer(m, texte) != 1 {
		t.Errorf("« %s » attendu : %+v, journal : %+v", texte, m.Achats, m.Journal)
	}
	if m = Journee(cher, m); batiment(&m, "poterie").Achats != 40*nouveau {
		t.Errorf("le lendemain : %v", batiment(&m, "poterie").Achats)
	}
}

// C'est la caisse du soir qui compte, celle que le joueur voit : à zéro, le contrat repart ; un centime de moins, il s'arrête.
func TestUneCaisseNegativeArreteLeContrat(t *testing.T) {
	m, fin := sousContrat(t)
	m = vivreAvec(m, fin-1-m.Jour)
	temoin := vivreAvec(m, 1)
	journee := temoin.Maisons[0].Tresorerie - m.Maisons[0].Tresorerie
	for _, x := range []struct {
		soir    Centimes
		contrat int
	}{{0, 1}, {-1, 0}} {
		n := m.Copie()
		n.Maisons[0].Tresorerie = x.soir - journee
		n = vivreAvec(n, 1)
		if n.Maisons[0].Tresorerie != x.soir {
			t.Fatalf("l'essai ne prouve rien : %v en caisse", n.Maisons[0].Tresorerie)
		}
		if len(n.Achats) != x.contrat || citer(n, "la caisse est négative, le contrat s'arrête (gaz)") != 1-x.contrat {
			t.Errorf("%v le soir : %+v, journal : %+v", x.soir, n.Achats, n.Journal)
		}
	}
}

// Critère : vendre l'atelier ne paie que la période en cours, le premier jour d'une reconduction comme le dernier.
func TestVendreUnAtelierNePaieQueLaPeriodeEnCours(t *testing.T) {
	m, fin := sousContrat(t)
	prix := m.Achats[0].Prix
	for jour, jours := range map[int]int{fin - 1: 1, fin: 60, fin + 20: 40} {
		n := vivreAvec(m, jour-m.Jour)
		caisse, revente := n.Maisons[0].Tresorerie, n.PrixDeRevente(vendeurs, *batiment(&n, "poterie"))
		n = reussir(t)(Revendre(vendeurs, n, "poterie"))
		if paye := caisse + revente - n.Maisons[0].Tresorerie; paye != Centimes(jours*40)*prix || len(n.Achats) != 0 {
			t.Errorf("le jour %d : %v payés, attendu %d jours ; %+v", jour, paye, jours, n.Achats)
		}
	}
}

func TestLeJournalPrevientDUnContratQuiCoutePourRien(t *testing.T) {
	m := NouveauMonde(vendeurs, bassin(0), 1)
	m = vivreAvec(m, 10) // le puits suffit : la réserve est pleine
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Contrat, 50))
	m = vivreAvec(m, m.Achats[0].Fin-7-m.Jour)
	if m.Achats[0].Perdu != 50 || citer(m, "le contrat se reconduit dans 7 jours (gaz), et 50 payés se sont perdus aujourd'hui, faute de place.") != 1 {
		t.Errorf("%+v, journal : %+v", m.Achats, m.Journal)
	}
}

func TestOnNAcheteQueDesMatieresPremieres(t *testing.T) {
	m := sansGaz()
	for _, x := range []struct {
		atelier, produit string
		voie             Voie
		quantite         int
		attendu          error
	}{
		{"poterie", "ble", Importation, 10, ErrMatiere},
		{"poterie", "vaisselle", Importation, 10, ErrMatiere},
		{"boutique", "vaisselle", Importation, 10, ErrMatiere},
		{"gaz", "gaz", Importation, 10, ErrMatiere},
		{"poterie", "gaz", "troc", 10, ErrVendeur},
		{"poterie", "gaz", Importation, 0, ErrQuantite},
		{"poterie", "gaz", Importation, -1, ErrQuantite},
		{"poterie", "gaz", Importation, quantiteMaxi + 1, ErrQuantite},
		{"ailleurs", "gaz", Importation, 10, ErrBatiment},
	} {
		if n, err := Fournir(vendeurs, m, x.atelier, x.produit, x.voie, x.quantite); !errors.Is(err, x.attendu) || len(n.Achats) != 0 {
			t.Errorf("%+v : %v", x, err)
		}
	}
	if _, err := Fournir(fouille, m, "poterie", "gaz", Contrat, 1); !errors.Is(err, ErrVendeur) {
		t.Errorf("sans vendeur : %v", err)
	}
}

func TestLesComptesMontrentLesAchatsAPart(t *testing.T) {
	m := sansGaz()
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Contrat, 40))
	avant := m.Copie()
	n := vivreAvec(m, 1)
	if !reflect.DeepEqual(avant, m) {
		t.Error("le monde reçu a changé")
	}
	j := n.Maisons[0].Historique[0]
	if attendu := 40 * n.Achats[0].Prix; j.Achats != attendu || j.Villes[0].Achats != attendu || j.Depenses <= attendu {
		t.Errorf("%+v, attendu %v", j, attendu)
	}
}

func TestUnePartieDAvantLesAchatsEstEstimeeAuCatalogue(t *testing.T) {
	m := vivreAvec(NouveauMonde(vendeurs, bassin(0), 1), 5)
	ancienne := m.Copie()
	for i := range ancienne.Maisons[0].Batiments {
		b := &ancienne.Maisons[0].Batiments[i]
		b.Sortie.Valeur, b.Sortie.Cout = 0, 0
		for j := range b.Entrees {
			b.Entrees[j].Valeur, b.Entrees[j].Cout = 0, 0
		}
		for j := range b.Rayons {
			b.Rayons[j].Valeur, b.Rayons[j].Cout = 0, 0
		}
	}
	lue := vivreAvec(ancienne.Estimer(vendeurs), 10)
	m = vivreAvec(m, 10)
	if a, b := lue.Maisons[0], m.Maisons[0]; a.Tresorerie != b.Tresorerie || !reflect.DeepEqual(a.Batiments, b.Batiments) {
		t.Errorf("%+v\nattendu : %+v", a.Batiments, b.Batiments)
	}
	if !reflect.DeepEqual(m.Estimer(vendeurs), m) {
		t.Error("une partie récente n'a rien à estimer")
	}
}

func TestCeQuiManqueNeCompteNiLeJoueurNiSonContrat(t *testing.T) {
	m := sansGaz()
	batiment(&m, "gaz").Sortie.Quantite = 30
	m = vivreAvec(m, 1)
	poterie := func() Batiment { return *batiment(&m, "poterie") }
	if l, n := m.Livre("poterie", "gaz"), m.Manque(vendeurs, poterie(), "gaz"); l != 30 || n != plein(m)-30 {
		t.Errorf("%d livrés, %d manquent", l, n)
	}
	m = reussir(t)(Fournir(vendeurs, m, "poterie", "gaz", Contrat, 50))
	if n := m.Manque(vendeurs, poterie(), "gaz"); n != plein(m)-80 {
		t.Errorf("avec un contrat, %d manquent", n)
	}
	// La réserve pleine ne reçoit rien, et rien ne lui manque.
	entree(&m, "poterie", "gaz").Quantite = 3 * plein(m)
	m = vivreAvec(m, 1)
	if n := m.Manque(vendeurs, poterie(), "gaz"); m.Achats[0].Recu != 0 || n != 0 {
		t.Errorf("réserve pleine : %d manquent, %+v", n, m.Achats[0])
	}
}
