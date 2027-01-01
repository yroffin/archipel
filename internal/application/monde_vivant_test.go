package application

import (
	"context"
	"errors"
	"testing"
	"time"

	"github.com/yroffin/archipel/internal/domaine"
)

var essai = domaine.Catalogue{Produits: []domaine.Produit{
	{Id: "ble", Nom: "Blé", Travail: 200},
	{Id: "pain", Nom: "Pain", Travail: 100, Recette: []domaine.Ingredient{{Produit: "ble", Quantite: 2}}, PrixReference: 800, Besoin: 250, Regard: domaine.RegardPrix},
}, Batiments: []domaine.Fiche{
	{Genre: domaine.Ferme, Capacite: 1000, Frais: 10_000, Travaux: 1_200_000, NiveauMax: 5},
	{Genre: domaine.Atelier, Capacite: 500, Frais: 20_000, Travaux: 1_800_000, NiveauMax: 5},
	{Genre: domaine.Boutique, Capacite: 600, Frais: 15_000, Travaux: 1_500_000, NiveauMax: 5},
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
