package application

import (
	"context"
	"errors"
	"slices"
	"testing"
	"time"

	"github.com/yroffin/archipel/internal/domaine"
)

var essai = domaine.Catalogue{Produits: []domaine.Produit{
	{Id: "ble", Nom: "Blé", Travail: 200},
	{Id: "pain", Nom: "Pain", Travail: 100, Recette: []domaine.Ingredient{{Produit: "ble", Quantite: 2}}, PrixReference: 800, Besoin: 250, Regard: domaine.RegardPrix, Famille: domaine.Alimentation},
}, Batiments: []domaine.Fiche{
	{Genre: domaine.Ferme, Capacite: 1000, Frais: 10_000, FraisParNiveau: 60, Travaux: 1_200_000, NiveauMax: 5, Terrain: 400_000},
	{Genre: domaine.Extraction, Capacite: 1000, Frais: 30_000, FraisParNiveau: 60, Travaux: 2_000_000, NiveauMax: 5, Terrain: 800_000},
	{Genre: domaine.Atelier, Capacite: 500, Frais: 20_000, FraisParNiveau: 60, Travaux: 1_800_000, NiveauMax: 5, Terrain: 600_000},
	{Genre: domaine.Boutique, Capacite: 600, Frais: 15_000, FraisParNiveau: 60, Travaux: 1_500_000, NiveauMax: 5, Terrain: 500_000},
}}

type maps []CarteLue

func (c maps) Lister() []CarteLue { return c }

var essais = maps{
	{Carte: domaine.Carte{Id: "trois-villes", Nom: "Essai",
		Maisons: []domaine.MaisonDeCarte{{Id: "joueur", Nom: "Votre maison", Joueur: true, Tresorerie: 2_000_000}, {Id: "brumeval", Nom: "Régie", Tresorerie: 2_000_000}},
		Noeuds: []domaine.Noeud{
			{Id: "v", Genre: domaine.CentreVille, Nom: "V", Habitants: 4000},
			{Id: "joueur-ferme", Genre: domaine.Ferme, Maison: "joueur", Produit: "ble"},
			{Id: "joueur-atelier", Genre: domaine.Atelier, Maison: "joueur", Produit: "pain"},
			{Id: "joueur-boutique", Genre: domaine.Boutique, Maison: "joueur", Produit: "pain"},
			{Id: "brumeval-ferme", Genre: domaine.Ferme, Maison: "brumeval", Produit: "ble"},
			{Id: "brumeval-atelier", Genre: domaine.Atelier, Maison: "brumeval", Produit: "pain"},
			{Id: "brumeval-boutique", Genre: domaine.Boutique, Maison: "brumeval", Produit: "pain"},
			{Id: "terrain", Genre: domaine.Boutique, Produit: "pain", AVendre: 500_000},
		},
		Liens: []domaine.Lien{{De: "joueur-ferme", A: "joueur-atelier"}, {De: "joueur-atelier", A: "joueur-boutique"}, {De: "joueur-atelier", A: "terrain"},
			{De: "brumeval-ferme", A: "brumeval-atelier"}, {De: "brumeval-atelier", A: "brumeval-boutique"},
			{De: "joueur-boutique", A: "v", Distance: 1}, {De: "brumeval-boutique", A: "v", Distance: 2}, {De: "terrain", A: "v", Distance: 1}},
	}.Disposer()},
	{Carte: domaine.Carte{Id: "cassee", Nom: "cassee.yaml"}, Erreur: errors.New("ligne 3")},
}

type memoire struct {
	monde  domaine.Monde
	plein  bool
	panne  error
	nombre int
}

func (d *memoire) Charger(context.Context) (domaine.Monde, bool, error) { return d.monde, d.plein, nil }
func (d *memoire) Sauver(_ context.Context, m domaine.Monde) error {
	if d.panne != nil {
		return d.panne
	}
	d.monde, d.plein = m, true
	d.nombre++
	return nil
}

func ouvrir(t *testing.T, d *memoire) *MondeVivant {
	t.Helper()
	v, err := Reveiller(t.Context(), d, essai, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	return v
}

var midi = time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)

func TestLeTempsAttendUnePageEtLaFinDeLaPause(t *testing.T) {
	v := ouvrir(t, &memoire{})
	jour := func() int { return v.monde.Jour }
	passer := func(debut time.Time) { v.Avancer(debut); v.Avancer(debut.Add(JourDure)) }
	if err := v.ChangerVitesse(1); err != nil {
		t.Fatal(err)
	}
	if passer(midi); jour() != 1 {
		t.Error("le temps avance sans page")
	}
	etats, arreter := v.Suivre("")
	if passer(midi.Add(time.Hour)); jour() != 2 {
		t.Errorf("jour %d", jour())
	}
	if e := <-etats; e.Jour != 2 {
		t.Errorf("la page a reçu le jour %d", e.Jour)
	}
	if err := v.ChangerVitesse(0); err != nil {
		t.Fatal(err)
	}
	if passer(midi.Add(2 * time.Hour)); jour() != 2 {
		t.Error("le temps avance en pause")
	}
	_ = v.ChangerVitesse(1)
	arreter()
	if passer(midi.Add(3 * time.Hour)); jour() != 2 {
		t.Error("le temps avance après le départ de la page")
	}
	if err := v.ChangerVitesse(3); !errors.Is(err, ErrVitesse) {
		t.Errorf("vitesse 3 : %v", err)
	}
}

func TestUnOrdreEstObeiEnPauseEtEnregistre(t *testing.T) {
	d := &memoire{}
	v := ouvrir(t, d)
	if err := v.FixerPrix("joueur-boutique", "pain", 900); err != nil {
		t.Fatal(err)
	}
	d.panne = errors.New("disque plein")
	if err := v.Sauver(t.Context()); !errors.Is(err, d.panne) {
		t.Fatalf("panne cachée : %v", err)
	}
	d.panne = nil
	for range 2 {
		if err := v.Sauver(t.Context()); err != nil {
			t.Fatal(err)
		}
	}
	if d.nombre != 1 {
		t.Errorf("%d sauvegardes", d.nombre)
	}
	if e := ouvrir(t, d).voir(""); e.Maisons[0].Batiments[2].Rayons[0].Prix != 900 {
		t.Error("le prix est perdu")
	}
}

func TestLesComptesDuRivalRestentSecrets(t *testing.T) {
	rival := ouvrir(t, &memoire{}).voir("").Maisons[1]
	for _, l := range ouvrir(t, &memoire{}).voir("").Liens {
		if secret := l.Teinte != "joueur" && l.A != "v"; secret != (l.Quantite == nil) {
			t.Errorf("%+v", l)
		}
	}
	if rival.Comptes != nil || rival.Batiments[0].Details != nil || len(rival.Batiments[2].Rayons) != 1 {
		t.Errorf("%+v", rival)
	}
}

func TestRecommencer(t *testing.T) {
	v := ouvrir(t, &memoire{})
	v.monde.Jour = 50
	_ = v.ChangerVitesse(5)
	if err := v.Recommencer("trois-villes"); err != nil {
		t.Fatal(err)
	}
	if e := v.voir(""); e.Jour != 1 || e.Vitesse != 0 {
		t.Errorf("jour %d, vitesse %d", e.Jour, e.Vitesse)
	}
}

func TestUnePartieDAvantLesMapsEstReprise(t *testing.T) {
	ancienne := domaine.NouveauMonde(essai, essais[0].Carte, 1)
	ancienne.Jour, ancienne.Carte, ancienne.Villes = 12, domaine.Carte{}, nil
	ancienne.Maisons[0].Tresorerie = 123
	e := ouvrir(t, &memoire{monde: ancienne, plein: true}).voir("")
	if e.Jour != 12 || e.Maisons[0].Comptes.Tresorerie != 123 || len(e.Villes) != 1 || len(e.Liens) != 6 || e.Maisons[0].Batiments[0].Nom != "Ferme" {
		t.Errorf("%+v", e)
	}
}

func TestAcheterRemplaceLeTerrainParUnBatiment(t *testing.T) {
	v := ouvrir(t, &memoire{})
	if e := v.voir(""); len(e.Terrains) != 1 || !e.Terrains[0].PeutPayer {
		t.Fatalf("%+v", e.Terrains)
	}
	if err := v.Acheter("terrain"); err != nil {
		t.Fatal(err)
	}
	if e := v.voir(""); len(e.Terrains) != 0 || len(e.Maisons[0].Batiments) != 4 || len(e.Liens) != 8 {
		t.Errorf("%d terrains, %d bâtiments, %d liens", len(e.Terrains), len(e.Maisons[0].Batiments), len(e.Liens))
	}
}

func TestUneMapCasseeNArreteRien(t *testing.T) {
	v := ouvrir(t, &memoire{})
	if c := v.VoirCartes(); len(c) != 2 || c[0].Erreur != "" || c[1].Erreur != "ligne 3" {
		t.Errorf("%+v", c)
	}
	if err := v.Recommencer("cassee"); err == nil {
		t.Error("une map cassée est jouée")
	}
	if err := v.Recommencer("lune"); !errors.Is(err, ErrCarte) {
		t.Errorf("%v", err)
	}
}

func TestChaquePageNeVoitQueSonPlateau(t *testing.T) {
	k := essais[0].Carte
	k.Id, k.Noeuds = "pays", append([]domaine.Noeud{{Id: "w", Genre: domaine.CentreVille, Nom: "W", Habitants: 1000}}, k.Noeuds...)
	k.Fond = []domaine.Contour{{{X: -90, Z: 0}, {X: 90, Z: 0}, {X: 0, Z: 90}}}
	for i := range k.Noeuds {
		if k.Noeuds[i].Place = nil; k.Noeuds[i].Genre != domaine.CentreVille {
			k.Noeuds[i].Ville = "v"
		}
	}
	k.Relief = &domaine.Relief{Altitudes: "a.png", Image: "b.jpg", Ouest: -90, Nord: 0, Est: 90, Sud: 90, Hauteur: 3}
	v, err := Reveiller(t.Context(), &memoire{}, essai, append(maps{{Carte: k.Disposer()}}, essais...), func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	if e := v.voir(""); e.Niveaux != 1 || len(e.Maisons[0].Batiments) != 3 {
		t.Errorf("une map à un niveau montre tout : %+v", e)
	}
	if err := v.Recommencer("pays"); err != nil {
		t.Fatal(err)
	}
	v.monde = domaine.Journee(essai, v.monde)
	carte := v.voir("lune") // une ville inconnue ramène à la carte
	if carte.Niveaux != 2 || carte.Ville != "" || len(carte.Villes) != 2 || len(carte.Maisons[0].Batiments)+len(carte.Liens)+len(carte.Terrains) != 0 || len(carte.Fond) != 1 || carte.Relief == nil || carte.Relief.Image != "b.jpg" || carte.Cadre.Rayon < 90 {
		t.Errorf("la carte : %+v", carte)
	}
	if ville := carte.Villes[1]; ville.Boutiques != 1 || ville.Terrains != 1 || len(ville.Parts) != 2 || len(ville.Offres) != 0 {
		t.Errorf("le résumé d'une ville : %+v", ville)
	}
	etats, arreter := v.Suivre("v")
	defer arreter()
	if e := <-etats; e.Ville != "v" || len(e.Villes) != 1 || e.Villes[0].X != 0 || len(e.Maisons[0].Batiments) != 3 || len(e.Liens) != 6 || len(e.Terrains) != 1 || len(e.Fond) != 0 || e.Relief != nil {
		t.Errorf("la ville : %+v", e)
	}
	_ = v.ChangerVitesse(0)
	if e := <-etats; e.Ville != "v" {
		t.Errorf("la page est sortie de la ville : %q", e.Ville)
	}
}

func TestUnePartieCommenceeSansReliefPrendCeluiDeSaMap(t *testing.T) {
	avant := essais[0].Carte
	avant.Fond = []domaine.Contour{{{X: -90, Z: 0}, {X: 90, Z: 0}, {X: 0, Z: 90}}}
	maintenant := avant
	maintenant.Relief = &domaine.Relief{Image: "b.jpg"}
	ailleurs := maintenant
	ailleurs.Fond = []domaine.Contour{{{X: -80, Z: 0}, {X: 90, Z: 0}, {X: 0, Z: 90}}}
	for nom, cas := range map[string]struct {
		fichier domaine.Carte
		relief  bool
	}{"mêmes terres": {maintenant, true}, "autres terres": {ailleurs, false}, "toujours plate": {avant, false}} {
		d := &memoire{monde: domaine.Journee(essai, domaine.NouveauMonde(essai, avant, 1)), plein: true}
		v, err := Reveiller(t.Context(), d, essai, maps{{Carte: cas.fichier}}, func() uint64 { return 1 })
		if err != nil {
			t.Fatal(err)
		}
		if v.monde.Jour != 2 || (v.monde.Carte.Relief != nil) != cas.relief || v.change != cas.relief {
			t.Errorf("%s : jour %d, relief %v", nom, v.monde.Jour, v.monde.Carte.Relief)
		}
	}
}

func TestLeBilanDitOuSeGagneLArgent(t *testing.T) {
	k := essais[0].Carte
	k.Id, k.Noeuds = "pays", append([]domaine.Noeud{{Id: "w", Genre: domaine.CentreVille, Nom: "W", Habitants: 1000}}, k.Noeuds...)
	for i := range k.Noeuds {
		if k.Noeuds[i].Place = nil; k.Noeuds[i].Genre != domaine.CentreVille {
			k.Noeuds[i].Ville = "v"
		}
	}
	for _, cas := range []struct {
		carte   domaine.Carte
		id, nom string
	}{{k.Disposer(), "v", "V"}, {essais[0].Carte, "", "Essai"}} {
		depart := domaine.NouveauMonde(essai, cas.carte, 1)
		v := ouvrir(t, &memoire{monde: depart, plein: true})
		if b := v.voir("").Maisons[0].Comptes.Bilan; b.Jours != 0 || b.Villes == nil || b.Caisses == nil || b.Resultats == nil {
			t.Errorf("le premier jour : %+v", b)
		}
		for range 39 {
			v.monde = domaine.Journee(essai, v.monde)
		}
		v.monde.Maisons[0].Tresorerie = 2_000_000
		if err := v.Acheter("terrain"); err != nil {
			t.Fatal(err)
		}
		b := v.voir("").Maisons[0].Comptes.Bilan
		if b.Jours != 30 || b.PremierJour != 2 || len(b.Caisses) != 39 || len(b.Resultats) != 39 || b.Investi != 500_000 {
			t.Errorf("%d jours à partir du %d, %d points, %v investis", b.Jours, b.PremierJour, len(b.Caisses), b.Investi)
		}
		var mois domaine.Centimes
		for _, r := range b.Resultats[9:] {
			mois += r
		}
		if len(b.Villes) != 1 || b.Villes[0].Id != cas.id || b.Villes[0].Nom != cas.nom || b.Villes[0].Resultat != mois || b.Total.Resultat != mois || b.Total.Ventes-b.Total.Depenses != mois {
			t.Errorf("attendu %v : %+v", mois, b)
		}
		details := v.voir(cas.id).Maisons[0].Batiments
		if details[0].Details.Depenses == 0 || details[0].Details.Ventes != 0 || details[2].Details.Ventes == 0 {
			t.Errorf("les bâtiments : %+v, %+v", details[0].Details, details[2].Details)
		}
		if rival := v.voir("").Maisons[1]; rival.Comptes != nil {
			t.Errorf("les comptes du rival sont visibles : %+v", rival.Comptes)
		}
	}
}

func TestLeBilanParProduitFaitLeTotalDesVilles(t *testing.T) {
	v := enFouilleAvecVendeurs(t)
	v.monde.Maisons[0].Tresorerie = 9_000_000
	for _, err := range []error{v.Fournir("poterie", "gaz", domaine.Importation, 100), v.ChangerRayon("joueur-boutique", "pot", true)} {
		if err != nil {
			t.Fatal(err)
		}
	}
	if b := v.voir("").Maisons[0].Comptes.Bilan.ParProduit; b.Jours != 0 || b.Depuis != nil || b.Produits == nil {
		t.Errorf("le premier jour : %+v", b)
	}
	vivre(v, 45)
	b := v.voir("").Maisons[0].Comptes.Bilan
	p := b.ParProduit
	somme, vendus := p.NonAttribue.Resultat, 0
	for i, x := range p.Produits {
		somme += x.Resultat
		vendus += x.Vendus
		if x.Resultat != x.Ventes-x.Cout-x.Frais || (i > 0 && x.Resultat > p.Produits[i-1].Resultat) || *x.Famille != domaine.Alimentation {
			t.Errorf("rang %d : %+v", i, x)
		}
		if len(x.Villes) != 1 || x.Villes[0] != (VueProduitEnVille{Nom: "V", Vendus: x.Vendus, Resultat: x.Resultat}) {
			t.Errorf("%s, ville par ville : %+v", x.Nom, x.Villes)
		}
	}
	if len(p.Produits) != 2 || p.Jours != 30 || p.Depuis != nil || somme != b.Total.Resultat || p.Total.Resultat != b.Total.Resultat || p.Total.Ventes != b.Total.Ventes ||
		p.Total.Cout+p.Total.Frais != b.Total.Depenses || p.Total.Vendus != vendus {
		t.Errorf("les produits font %v ; %+v", somme, b)
	}
}

func TestUnProduitRetireResteTantQueSesVentesOntMoinsDeTrenteJours(t *testing.T) {
	v := enFouille(t)
	v.monde.Maisons[0].Tresorerie = 90_000_000
	if err := v.ChangerRayon("joueur-boutique", "pot", true); err != nil {
		t.Fatal(err)
	}
	vivre(v, 10)
	if err := v.ChangerRayon("joueur-boutique", "pain", false); err != nil {
		t.Fatal(err)
	}
	liste := func() (noms []string) {
		for _, p := range v.voir("").Maisons[0].Comptes.Bilan.ParProduit.Produits {
			noms = append(noms, p.Nom)
		}
		return noms
	}
	vivre(v, 29) // la dernière vente a 29 jours
	if !slices.Contains(liste(), "Pain") {
		t.Errorf("le pain a disparu trop tôt : %v", liste())
	}
	vivre(v, 1)
	if slices.Contains(liste(), "Pain") {
		t.Errorf("le pain est encore là : %v", liste())
	}
	// Ce qu'a coûté son atelier, encore servi par la ferme, reste dans le total.
	b := v.voir("").Maisons[0].Comptes.Bilan
	if p := b.ParProduit; len(p.Produits) != 0 || p.NonAttribue.Resultat != b.Total.Resultat || p.Total.Resultat != b.Total.Resultat {
		t.Errorf("%+v", p)
	}
}

func TestUnePartieDAvantLesResultatsParProduitLeDit(t *testing.T) {
	v := enFouille(t)
	vivre(v, 12)
	for i := range v.monde.Maisons[0].Historique {
		for j := range v.monde.Maisons[0].Historique[i].Villes {
			v.monde.Maisons[0].Historique[i].Villes[j].Produits = nil
		}
	}
	reprise := v.monde.Jour + 1
	if p := v.voir("").Maisons[0].Comptes.Bilan.ParProduit; p.Jours != 0 || len(p.Produits) != 0 || p.Total.Ventes != 0 {
		t.Errorf("avant le premier jour : %+v", p)
	}
	vivre(v, 3)
	b := v.voir("").Maisons[0].Comptes.Bilan
	if p := b.ParProduit; p.Jours != 3 || p.Depuis == nil || *p.Depuis != reprise || b.Jours != 15 {
		t.Errorf("%+v, sur %d jours par ville", p, b.Jours)
	}
	vivre(v, 27) // le mois est complet : il n'y a plus rien à en dire
	if p := v.voir("").Maisons[0].Comptes.Bilan.ParProduit; p.Jours != 30 || p.Depuis != nil {
		t.Errorf("un mois après : %+v", p)
	}
}

// enVille est l'essai à deux niveaux, avec un terrain libre.
func enVille() domaine.Carte {
	k := essais[0].Carte
	k.Id, k.Noeuds = "ville", append(slices.Clone(k.Noeuds), domaine.Noeud{Id: "quai", Genre: domaine.Libre, Nom: "Terrain du Quai", AVendre: 600_000})
	k.Liens = append(slices.Clone(k.Liens), domaine.Lien{De: "quai", A: "v", Distance: 1})
	for i := range k.Noeuds {
		if k.Noeuds[i].Place = nil; k.Noeuds[i].Genre != domaine.CentreVille {
			k.Noeuds[i].Ville = "v"
		}
	}
	return k.Disposer()
}

func TestUnTerrainLibreMontreTousSesUsages(t *testing.T) {
	if err := enVille().Verifier(essai); err != nil {
		t.Fatal(err)
	}
	v := ouvrir(t, &memoire{monde: domaine.NouveauMonde(essai, enVille(), 1), plein: true})
	terrains := v.voir("v").Terrains
	if len(terrains) != 2 || len(terrains[0].Usages) != 1 || terrains[0].Usages[0].Nom != "Pain" || terrains[1].Genre != domaine.Libre {
		t.Fatalf("%+v", terrains)
	}
	usages := terrains[1].Usages
	if len(usages) != 3 || usages[0].Genre != domaine.Ferme || usages[0].Produit != "ble" || usages[1].Genre != domaine.Atelier || usages[2].Genre != domaine.Boutique || usages[2].Nom != "Pain" {
		t.Fatalf("%+v", usages)
	}
	if err := v.Construire("quai", domaine.Atelier, []string{"pain"}); err != nil {
		t.Fatal(err)
	}
	e := v.voir("v")
	if b := e.Maisons[0].Batiments[3]; b.Nom != "Atelier du Quai" || len(b.Details.Liens) != 2 || !b.Details.Liens[0].Arrive || b.Details.Liens[0].Autre != "Ferme" || b.Details.Revente != 300_000 || len(e.Liens) != 8 {
		t.Errorf("%+v, %d liens", b.Details, len(e.Liens))
	}
	if err := v.Relier("quai", "joueur-boutique", false); err != nil {
		t.Fatal(err)
	}
	if e = v.voir("v"); len(e.Liens) != 7 || e.Maisons[0].Batiments[3].Details.Liens[1].Ouverte {
		t.Errorf("le lien coupé est encore là : %+v", e.Liens)
	}
}

func TestLeJoueurChoisitQuiEstLivreDAbord(t *testing.T) {
	v := ouvrir(t, &memoire{monde: domaine.NouveauMonde(essai, enVille(), 1), plein: true})
	ferme := func() *VueDetails { return v.voir("v").Maisons[0].Batiments[0].Details }
	if p := ferme().Priorites; p == nil || len(p) != 0 {
		t.Fatalf("un seul atelier, rien à choisir : %+v", p)
	}
	if err := v.Construire("quai", domaine.Atelier, []string{"pain"}); err != nil {
		t.Fatal(err)
	}
	if p := ferme().Priorites; len(p) != 2 || p[0].Premier || p[1].Premier || p[1].Atelier != "quai" || p[1].Nom != "Atelier du Quai" || p[1].Produit != "Pain" {
		t.Fatalf("sans choix, personne ne passe devant : %+v", p)
	}
	if err := v.Prioriser("joueur-ferme", "quai"); err != nil {
		t.Fatal(err)
	}
	if p := ferme().Priorites; p[0].Premier || !p[1].Premier {
		t.Errorf("%+v", p)
	}
	if err := v.Prioriser("joueur-ferme", ""); err != nil {
		t.Fatal(err)
	}
	if p := ferme().Priorites; p[0].Premier || p[1].Premier {
		t.Errorf("le partage redevient égal : %+v", p)
	}
}

func TestLaVueDonneLaFamilleDeCeQuiSeVend(t *testing.T) {
	v := ouvrir(t, &memoire{monde: domaine.NouveauMonde(essai, enVille(), 1), plein: true})
	e := v.voir("v")
	if b := e.Villes[0].Besoins; len(b) != 1 || b[0].Famille != domaine.Alimentation {
		t.Errorf("besoins : %+v", b)
	}
	if u := e.Terrains[1].Usages; u[0].Famille != nil || u[1].Famille == nil || *u[1].Famille != domaine.Alimentation {
		t.Errorf("le blé n'a pas de famille, le pain oui : %+v", u)
	}
}

func TestChaqueBatimentDonneLesIdsDeSesProduits(t *testing.T) {
	c := essai
	c.Produits = append(slices.Clone(essai.Produits), domaine.Produit{Id: "gateau", Nom: "Gâteau", Travail: 900, Recette: []domaine.Ingredient{{Produit: "ble", Quantite: 1}}, PrixReference: 2000, Besoin: 10, Regard: domaine.RegardPrix, Famille: domaine.Alimentation})
	v, err := Reveiller(t.Context(), &memoire{}, c, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	if err := v.ChangerRayon("joueur-boutique", "gateau", true); err != nil {
		t.Fatal(err)
	}
	if err := v.ChangerProduit("joueur-atelier", "gateau"); err != nil {
		t.Fatal(err)
	}
	attendus := map[string][]string{"joueur-ferme": {"ble"}, "joueur-atelier": {"gateau"}, "joueur-boutique": {"pain", "gateau"},
		"brumeval-ferme": {"ble"}, "brumeval-atelier": {"pain"}, "brumeval-boutique": {"pain"}} // ceux d'un concurrent aussi
	for _, m := range v.voir("").Maisons {
		for _, b := range m.Batiments {
			if !slices.Equal(b.Produits, attendus[b.Id]) {
				t.Errorf("%s : %v", b.Id, b.Produits)
			}
			delete(attendus, b.Id)
		}
	}
	if len(attendus) != 0 {
		t.Errorf("manquent : %v", attendus)
	}
}

func TestLeDevisPrevientSansInterdire(t *testing.T) {
	v := ouvrir(t, &memoire{monde: domaine.NouveauMonde(essai, enVille(), 1), plein: true})
	v.monde.Jour = 2 // le premier jour, un bâtiment a une journée d'avance
	caisse := func(c domaine.Centimes) { v.monde.Maisons[0].Tresorerie = c }
	usage := func() VueTerrain { return v.voir("v").Terrains[0] }
	const prix, remplissage = 500_000, 1800 * 500 // la boutique, et trois jours de pains
	caisse(prix + remplissage)
	if u := usage(); u.Usages[0].Devis != (VueDevis{Remplissage: remplissage}) {
		t.Errorf("la caisse suffit tout juste : %+v", u)
	}
	caisse(prix + remplissage - 1)
	if u := usage(); !u.Usages[0].Devis.Risque || !u.PeutPayer {
		t.Errorf("il manque un centime : %+v", u)
	}
	if d := v.voir("v").Maisons[0].Batiments[0].Details; d.Devis.Remplissage != 600_000 || !d.Devis.Risque {
		t.Errorf("les travaux de la ferme : %+v", d.Devis)
	}
	if err := v.Acheter("terrain"); err != nil {
		t.Fatalf("l'achat est interdit : %v", err)
	}
	// Ce qui reste à remplir compte pour l'achat suivant : trois petits achats peuvent ruiner comme un grand.
	caisse(600_000 + 600_000 + remplissage - 1)
	if d := usage().Usages[0].Devis; d.Remplissage != 600_000 || d.Attente != remplissage || !d.Risque {
		t.Errorf("une ferme de plus : %+v", d)
	}
}

func TestLeBandeauSaitCeQuiResteAvantLaFaillite(t *testing.T) {
	v := ouvrir(t, &memoire{})
	if c := v.voir("").Maisons[0].Comptes; c.AvantFaillite != nil {
		t.Errorf("%v", *c.AvantFaillite)
	}
	v.monde.Maisons[0].Tresorerie = -50_000
	if c := v.voir("").Maisons[0].Comptes; c.AvantFaillite == nil || *c.AvantFaillite != 150_000 {
		t.Errorf("%+v", c)
	}
}

func TestUnBatimentALArretDitQuandIlRouvre(t *testing.T) {
	c := essai
	c.Produits = append(slices.Clone(essai.Produits), domaine.Produit{Id: "lait", Nom: "Lait", Travail: 200})
	v, err := Reveiller(t.Context(), &memoire{}, c, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	if d := v.voir("").Maisons[0].Batiments[0].Details; d.Reprise != 0 || len(d.Produits) != 1 || d.Produits[0].Id != "lait" {
		t.Errorf("%+v", d)
	}
	if err := v.ChangerProduit("joueur-ferme", "lait"); err != nil {
		t.Fatal(err)
	}
	if e := v.voir(""); e.Maisons[0].Batiments[0].Details.Reprise != 12 || e.Maisons[0].Batiments[0].Details.Etat != domaine.Arret || len(e.Liens) != 5 {
		t.Errorf("%+v, %d liens", e.Maisons[0].Batiments[0].Details, len(e.Liens))
	}
}

func TestLeDevisDUneBoutiqueCompteTousSesRayons(t *testing.T) {
	c := essai
	c.Produits = append(slices.Clone(essai.Produits), domaine.Produit{Id: "gateau", Nom: "Gâteau", Travail: 900, Recette: []domaine.Ingredient{{Produit: "ble", Quantite: 1}}, PrixReference: 2000, Besoin: 10, Regard: domaine.RegardPrix, Famille: domaine.Alimentation})
	m := domaine.NouveauMonde(c, enVille(), 1)
	m.Jour = 2
	v, err := Reveiller(t.Context(), &memoire{monde: m, plein: true}, c, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	const prix, remplissage = 600_000, 900*500 + 900*1100 // la moitié de la réserve pour chacun
	for caisse, risque := range map[domaine.Centimes]bool{prix + remplissage: false, prix + remplissage - 1: true} {
		v.monde.Maisons[0].Tresorerie = caisse
		if d, err := v.Deviser("quai", domaine.Boutique, []string{"pain", "gateau"}); err != nil || d != (VueDevis{Remplissage: remplissage, Risque: risque}) {
			t.Errorf("caisse %v : %+v, %v", caisse, d, err)
		}
	}
	// Avec un seul produit, c'est le devis que la page a déjà reçu.
	terrain := v.voir("v").Terrains[1]
	if d, err := v.Deviser("quai", domaine.Ferme, []string{"ble"}); err != nil || d != terrain.Usages[0].Devis || terrain.RayonsMax != 4 {
		t.Errorf("%+v, %v ; reçu %+v", d, err, terrain)
	}
	for attendu, noeud := range map[error]string{domaine.ErrFixe: "terrain", domaine.ErrTerrain: "joueur-ferme"} {
		if _, err := v.Deviser(noeud, domaine.Boutique, []string{"pain"}); !errors.Is(err, attendu) {
			t.Errorf("%s : %v", noeud, err)
		}
	}
	if len(v.monde.Maisons[0].Batiments) != 3 {
		t.Error("un devis a construit quelque chose")
	}
}

// enFouille est l'essai à deux niveaux, avec une carrière sans fin, un puits à vendre et une poterie.
func enFouille(t *testing.T) *MondeVivant {
	t.Helper()
	c := essai
	c.Produits = append(slices.Clone(essai.Produits), domaine.Produit{Id: "argile", Nom: "Argile", Travail: 100, Site: "Carrière"}, domaine.Produit{Id: "gaz", Nom: "Gaz", Travail: 100, Site: "Puits"},
		domaine.Produit{Id: "pot", Nom: "Pot", Travail: 100, Recette: []domaine.Ingredient{{Produit: "argile", Quantite: 1}, {Produit: "gaz", Quantite: 1}}, PrixReference: 800, Besoin: 250, Regard: domaine.RegardPrix, Famille: domaine.Alimentation})
	c.Gisements = domaine.ReglesDesGisements{Richesse: 100, Filon: 25}
	k := enVille()
	for _, n := range []domaine.Noeud{
		{Id: "carriere", Genre: domaine.Extraction, Maison: "joueur", Produit: "argile"},
		{Id: "poterie", Genre: domaine.Atelier, Maison: "joueur", Produit: "pot"},
		{Id: "puits", Genre: domaine.Extraction, Produit: "gaz", AVendre: 100_000, Gisement: 9500},
		{Id: "chez-lui", Genre: domaine.Extraction, Maison: "brumeval", Produit: "gaz", Gisement: 9500},
	} {
		n.Ville = "v"
		k.Noeuds = append(k.Noeuds, n)
	}
	k.Liens = append(k.Liens, domaine.Lien{De: "carriere", A: "poterie"})
	if err := k.Verifier(c); err != nil {
		t.Fatal(err)
	}
	v, err := Reveiller(t.Context(), &memoire{monde: domaine.NouveauMonde(c, k.Disposer(), 1), plein: true}, c, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	return v
}

func TestLaFicheDitCeQuIlResteAuGisement(t *testing.T) {
	v := enFouille(t)
	fiche := func(id string) *VueDetails {
		for _, b := range v.voir("v").Maisons[0].Batiments {
			if b.Id == id {
				return b.Details
			}
		}
		t.Fatalf("%s manque", id)
		return nil
	}
	terrain := func() VueTerrain {
		terrains := v.voir("v").Terrains
		i := slices.IndexFunc(terrains, func(x VueTerrain) bool { return x.Id == "puits" })
		if i < 0 {
			t.Fatal("le puits n'est pas à vendre")
		}
		return terrains[i]
	}
	if x := terrain(); x.Nom != "Puits" || *x.Gisement.Reste != 9500 || *x.Gisement.Jours != 9 || x.Gisement.Filon != 250 {
		t.Errorf("%+v, %+v", x, x.Gisement)
	}
	for _, x := range v.voir("v").Terrains {
		if x.Id != "puits" && x.Gisement != nil {
			t.Errorf("%s a un gisement", x.Id)
		}
		for _, u := range x.Usages {
			if x.Genre == domaine.Libre && u.Genre == domaine.Extraction {
				t.Errorf("un terrain libre propose : %+v", u)
			}
		}
	}
	if err := v.Construire("quai", domaine.Extraction, []string{"gaz"}); !errors.Is(err, domaine.ErrSol) {
		t.Errorf("%v", err)
	}
	if g := fiche("carriere").Gisement; g == nil || g.Reste != nil || g.Jours != nil || g.Filon != 0 || fiche("joueur-ferme").Gisement != nil {
		t.Errorf("sans fin : %+v", g)
	}
	v.monde = domaine.Journee(v.catalogue, v.monde)
	v.monde = domaine.Journee(v.catalogue, v.monde)
	if m := fiche("poterie").Manques; !slices.Equal(m, []string{"Gaz"}) || fiche("carriere").Manques == nil {
		t.Errorf("il manque %v", m)
	}
	if err := v.Acheter("puits"); err != nil {
		t.Fatal(err)
	}
	if d := fiche("puits"); *d.Gisement.Reste != 9500 || d.Gisement.Jours != nil || len(d.Produits) != 0 {
		t.Errorf("rien n'est encore sorti : %+v, %+v", d, d.Gisement)
	}
	v.monde = domaine.Journee(v.catalogue, v.monde)
	if d := fiche("puits"); *d.Gisement.Reste != 8500 || *d.Gisement.Jours != 8 || d.Gisement.Filon != 250 {
		t.Errorf("%+v", d.Gisement)
	}
	if err := v.Revendre("puits"); err != nil {
		t.Fatal(err)
	}
	if x := terrain(); *x.Gisement.Reste != 8500 {
		t.Errorf("revendu, il reste %d", *x.Gisement.Reste)
	}
	// Épuisé, il se vend toujours, et dit ce que son filon donnera.
	for i := range v.monde.Gisements {
		v.monde.Gisements[i].Extrait = 9500
	}
	if x := terrain(); *x.Gisement.Reste != 0 || *x.Gisement.Jours != 0 || x.Gisement.Filon != 250 {
		t.Errorf("épuisé : %+v", x.Gisement)
	}
	for _, b := range v.voir("v").Maisons[1].Batiments {
		if b.Details != nil {
			t.Errorf("le gisement d'un concurrent est visible : %+v", b.Details)
		}
	}
}
