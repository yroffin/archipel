package catalogue

import (
	"context"
	"errors"
	"fmt"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
)

func catalogueDuJeu(t *testing.T) domaine.Catalogue {
	t.Helper()
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres)
	if err != nil {
		t.Fatal(err)
	}
	return c
}

// ordonner donne une suite d'ordres, et s'arrête au premier refus.
func ordonner(t *testing.T, m domaine.Monde, ordres ...func(domaine.Monde) (domaine.Monde, error)) domaine.Monde {
	t.Helper()
	for i, ordre := range ordres {
		var err error
		if m, err = ordre(m); err != nil {
			t.Fatalf("ordre %d : %v", i+1, err)
		}
	}
	return m
}

func leBatiment(t *testing.T, m domaine.Monde, id string) domaine.Batiment {
	t.Helper()
	for _, a := range m.Maisons {
		for _, b := range a.Batiments {
			if b.Id == id {
				return b
			}
		}
	}
	t.Fatalf("%s manque", id)
	return domaine.Batiment{}
}

// bassinMinier met les matières à l'ouest et les ateliers du joueur au port, à 100 km, qui n'a aucun gisement.
const bassinMinier = `
nom: Bassin minier
echelle: 10
maisons: [{ id: moi, nom: Moi, joueur: true, tresorerie: 900000 }]
noeuds:
  - { id: ouest, genre: ville, nom: Ouest, habitants: 20000, position: [0, 0] }
  - { id: port, genre: ville, nom: Port, habitants: 20000, position: [10, 0] }
  - { id: sable, ville: ouest, genre: extraction, maison: moi, produit: sable }
  - { id: gaz, ville: ouest, genre: extraction, maison: moi, produit: gaz, niveau: 2 }
  - { id: fer, ville: ouest, genre: extraction, maison: moi, produit: fer, niveau: 2 }
  - { id: lithium, ville: ouest, genre: extraction, maison: moi, produit: lithium }
  - { id: acierie, ville: ouest, genre: atelier, maison: moi, produit: acier }
  - { id: foret, ville: port, genre: ferme, maison: moi, produit: bois }
  - { id: scierie, ville: port, genre: atelier, maison: moi, produit: planche }
  - { id: outils, ville: port, genre: atelier, maison: moi, produit: outils }
  - { id: terrain-verre, ville: port, genre: libre, a_vendre: 2400 }
  - { id: terrain-acier, ville: port, genre: libre, a_vendre: 2400 }
  - { id: terrain-batterie, ville: port, genre: libre, a_vendre: 2400 }
  - { id: terrain-lampe, ville: port, genre: libre, a_vendre: 2400 }
  - { id: boutique, ville: port, genre: boutique, maison: moi, produit: outils }
liens:
  - { de: fer, a: acierie }
  - { de: gaz, a: acierie }
  - { de: foret, a: scierie }
  - { de: scierie, a: outils }
  - { de: outils, a: boutique }
  - { de: boutique, a: port, distance: 1 }
  - { de: terrain-verre, a: port, distance: 1 }
  - { de: terrain-acier, a: port, distance: 1 }
  - { de: terrain-batterie, a: port, distance: 1 }
  - { de: terrain-lampe, a: port, distance: 1 }
`

func auBassin(t *testing.T, c domaine.Catalogue) domaine.Monde {
	t.Helper()
	k, err := LireCarte([]byte(bassinMinier), "bassin", c)
	if err != nil {
		t.Fatal(err)
	}
	return domaine.NouveauMonde(c, k, 1)
}

// Critère : le catalogue contient 50 produits, dont 22 vendus, et aucune matière ne reste sans usage.
func TestLeJeuA50ProduitsDont22Vendus(t *testing.T) {
	c := catalogueDuJeu(t)
	vendus, rares, utiles := 0, []string{}, map[string]bool{}
	for _, p := range c.Produits {
		if p.Besoin > 0 {
			vendus++
			if marge := p.PrixReference - c.Cout(p.Id); marge <= 0 {
				t.Errorf("%s se vend à perte", p.Id)
			}
		}
		if p.Rare {
			rares = append(rares, p.Id)
		}
		for _, i := range p.Recette {
			utiles[i.Produit] = true
		}
	}
	for _, p := range c.Produits {
		if p.Besoin == 0 && !utiles[p.Id] {
			t.Errorf("%s ne sert à rien", p.Id)
		}
	}
	if len(c.Produits) != 50 || vendus != 22 || !slices.Equal(rares, []string{"petrole", "fer", "lithium", "cuivre"}) {
		t.Errorf("%d produits, %d vendus, rares : %v", len(c.Produits), vendus, rares)
	}
}

func TestSeuleUneMatiereDuSolEstRare(t *testing.T) {
	source := strings.Replace(string(config.Produits), "travail: 0.25", "travail: 0.25, rare: true", 1)
	if _, err := Lire([]byte(source), config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres); err == nil || !strings.Contains(err.Error(), "betterave : rare ne sert que") {
		t.Errorf("une culture rare : %v", err)
	}
}

// Critère : quand une partie commence sur la France, le lithium n'est présent que dans trois villes au plus.
func TestLeLithiumEstDansTroisVillesAuPlus(t *testing.T) {
	c := catalogueDuJeu(t)
	villes := map[string][]string{}
	for _, n := range domaine.NouveauMonde(c, carteDeFrance(t, c), 1).Carte.Noeuds {
		if p, _ := c.Produit(n.Produit); p.Rare && n.Genre == domaine.Extraction && !slices.Contains(villes[p.Id], n.Ville) {
			villes[p.Id] = append(villes[p.Id], n.Ville)
		}
	}
	for matiere, plafond := range map[string]int{"lithium": 3, "fer": 6, "petrole": 6, "cuivre": 4} {
		if n := len(villes[matiere]); n == 0 || n > plafond {
			t.Errorf("%s dans %v", matiere, villes[matiere])
		}
	}
}

// Critère : quand l'acier vient d'une autre ville, le coût de revient des outils compte son transport.
func TestLeCoutDesOutilsCompteLeTransportDeLAcier(t *testing.T) {
	c := catalogueDuJeu(t)
	m := ordonner(t, auBassin(t, c), func(m domaine.Monde) (domaine.Monde, error) { return domaine.Expedier(c, m, "acierie", "outils", 200) })
	for range 200 { // les réserves du départ, faites sans transport, sont alors vendues
		m = domaine.Journee(c, m)
	}
	acier, _ := c.Produit("acier")
	transport := 2 * c.Transport.Cout(acier, 100, 1)
	b := leBatiment(t, m, "outils")
	if cout := b.Sortie.CoutDeRevient(c); b.Sortie.Quantite == 0 || transport != 80 || cout != c.Cout("outils")+transport {
		t.Errorf("%d outils à %v, attendu %v et %v de transport", b.Sortie.Quantite, cout, c.Cout("outils"), transport)
	}
}

// Critère : dans une ville sans aucun gisement, on fabrique quand même des lampes, avec des matières livrées. Ici, toutes viennent par la route.
func TestUneVilleSansGisementFabriqueDesLampes(t *testing.T) {
	c := catalogueDuJeu(t)
	m := auBassin(t, c)
	construire := func(terrain, produit string) func(domaine.Monde) (domaine.Monde, error) {
		return func(m domaine.Monde) (domaine.Monde, error) {
			return domaine.Construire(c, m, terrain, domaine.Atelier, []string{produit})
		}
	}
	livrer := func(de, a string) func(domaine.Monde) (domaine.Monde, error) {
		return func(m domaine.Monde) (domaine.Monde, error) { return domaine.Expedier(c, m, de, a, 1000) }
	}
	m = ordonner(t, m, construire("terrain-verre", "verre"), construire("terrain-acier", "acier"), construire("terrain-batterie", "batterie"), construire("terrain-lampe", "lampe"),
		func(m domaine.Monde) (domaine.Monde, error) { return domaine.AjouterRayon(c, m, "boutique", "lampe") },
		livrer("sable", "terrain-verre"), livrer("gaz", "terrain-verre"), livrer("fer", "terrain-acier"), livrer("gaz", "terrain-acier"), livrer("lithium", "terrain-batterie"))
	lampes, vendues := 0, 0
	for range 30 {
		m = domaine.Journee(c, m)
		lampes += leBatiment(t, m, "terrain-lampe").Fait
		for _, r := range leBatiment(t, m, "boutique").Rayons {
			if r.Produit == "lampe" {
				vendues += r.Fait
			}
		}
	}
	if lampes == 0 || vendues == 0 || len(m.Achats) != 0 {
		t.Errorf("%d lampes faites, %d vendues", lampes, vendues)
	}
}

// Une matière rare ne se signe sous contrat que là où elle sort du sol. Elle s'importe partout, et les autres matières gardent leurs producteurs.
func TestUnContratDeMatiereRareDemandeUnGisementDansLaVille(t *testing.T) {
	c := catalogueDuJeu(t)
	m := ordonner(t, auBassin(t, c), func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.Construire(c, m, "terrain-acier", domaine.Atelier, []string{"acier"})
	})
	signer := func(atelier, matiere string, voie domaine.Voie) error {
		_, err := domaine.Fournir(c, m, atelier, matiere, voie, 10)
		return err
	}
	if err := signer("terrain-acier", "fer", domaine.Contrat); !errors.Is(err, domaine.ErrRare) || m.Offre(c, "terrain-acier", "fer") != 0 {
		t.Errorf("du fer sous contrat au port : %v", err)
	}
	for _, x := range []struct {
		atelier, matiere string
		voie             domaine.Voie
	}{{"terrain-acier", "fer", domaine.Importation}, {"terrain-acier", "gaz", domaine.Contrat}, {"acierie", "fer", domaine.Contrat}} {
		if err := signer(x.atelier, x.matiere, x.voie); err != nil {
			t.Errorf("%+v : %v", x, err)
		}
	}
}

// Critère : les concurrents tiennent les trois villes du lithium. Dans chacune, le joueur ouvre un atelier de batteries et s'y fournit en gros. Il laisse de côté
// les sites à vendre : tout vient des rivaux. Il leur faut trois mois pour remplir les réserves de leur plus longue chaîne, et avoir de l'acier en trop.
func TestLeJoueurSeFournitEnLithiumChezUnRival(t *testing.T) {
	c := catalogueDuJeu(t)
	m := domaine.NouveauMonde(c, carteDeFrance(t, c), 1)
	m.Maisons[0].Tresorerie = domaine.Euros(100_000)
	for range 90 {
		m = domaine.Journee(c, m)
	}
	var villes []string
	for _, n := range m.Carte.Noeuds {
		if n.Produit == "lithium" && n.Maison != "" && !slices.Contains(villes, n.Ville) {
			villes = append(villes, n.Ville)
		}
	}
	if len(villes) != 3 {
		t.Fatalf("des rivaux exploitent le lithium à %v", villes)
	}
	for _, ville := range villes {
		i := slices.IndexFunc(m.Terrains(c), func(n domaine.Noeud) bool { return n.Ville == ville && n.Genre == domaine.Libre })
		if i < 0 {
			t.Fatalf("%s : les rivaux ont pris tous les terrains libres", ville)
		}
		atelier := m.Terrains(c)[i].Id
		essai := ordonner(t, m, func(m domaine.Monde) (domaine.Monde, error) {
			return domaine.Construire(c, m, atelier, domaine.Atelier, []string{"batterie"})
		})
		for _, matiere := range []string{"lithium", "acier"} {
			offres := essai.OffresEnGros(ville)
			i := slices.IndexFunc(offres, func(o domaine.OffreEnGros) bool {
				return o.Batiment.Sortie.Produit == matiere && !o.Maison.Joueur && o.Quantite > 0
			})
			if i < 0 {
				t.Fatalf("%s : aucun rival ne vend en gros (%s)", ville, matiere)
			}
			essai = ordonner(t, essai, func(m domaine.Monde) (domaine.Monde, error) {
				return domaine.SeFournir(c, m, offres[i].Batiment.Id, atelier, 100)
			})
		}
		batteries := 0
		for range 5 {
			essai = domaine.Journee(c, essai)
			batteries += leBatiment(t, essai, atelier).Fait
		}
		if batteries == 0 || essai.RecuEnGros(atelier, "lithium") == 0 {
			t.Errorf("%s : %d batteries, %d de lithium reçus hier", ville, batteries, essai.RecuEnGros(atelier, "lithium"))
		}
	}
}

// Une ville peut commander un produit de la grande industrie que le joueur n'y fait pas encore. Même la plus grande commande, acceptée le dernier jour, se livre à
// temps avec des ateliers de niveau 1 et des matières importées : la radio et le réfrigérateur ont la plus longue chaîne qui tienne sur les terrains libres d'une ville.
func TestUneGrandeCommandeDeLaGrandeIndustrieSeLivreATemps(t *testing.T) {
	c := catalogueDuJeu(t)
	k := carteDeFrance(t, c)
	for produit, ville := range map[string]string{"jouet": "tours", "outils": "tours", "lampe": "tours", "radio": "bourges", "frigo": "bourges"} { // Bourges a cinq terrains libres
		m := domaine.NouveauMonde(c, k, 1)
		m.Maisons[0].Tresorerie = domaine.Euros(5_000_000)
		p, _ := c.Produit(produit)
		r := c.Commandes
		parJour := domaine.Batiment{Genre: domaine.Atelier, Produit: produit, Niveau: 1}.Capacite(c)
		x := domaine.Commande{Parue: m.Jour - r.Attente + 1, Ville: ville, Produit: produit, Quantite: parJour * r.Duree * r.TailleMax / 100, Prix: p.PrixReference, Montant: 1000, Penalite: 10,
			Expire: m.Jour + 1, Echeance: m.Jour + 1 + r.Duree + r.Ouverture}
		m.Commandes = append(m.Commandes, x)
		m = ordonner(t, m, func(m domaine.Monde) (domaine.Monde, error) { return domaine.Accepter(c, m, x.Parue) })
		m = ouvrirChaine(t, c, m, x)
		livree := 0
		for m.Jour < x.Echeance && livree == 0 {
			m = domaine.Journee(c, m)
			if slices.ContainsFunc(m.Commandes, func(y domaine.Commande) bool { return y.Parue == x.Parue && y.Reste() == 0 }) {
				livree = m.Jour
			}
		}
		if livree == 0 {
			t.Errorf("%s : commande de %d manquée", produit, x.Quantite)
		}
		t.Logf("%s : %d livrés le jour %d, pour le jour %d", produit, x.Quantite, livree, x.Echeance)
	}
}

// enMemoire garde une partie le temps d'un test.
type enMemoire struct{ monde domaine.Monde }

func (d *enMemoire) Charger(context.Context) (domaine.Monde, bool, error) { return d.monde, true, nil }
func (d *enMemoire) Sauver(_ context.Context, m domaine.Monde) error      { d.monde = m; return nil }

// laFiche donne le détail d'un bâtiment du joueur, tel que la page le reçoit.
func laFiche(t *testing.T, c domaine.Catalogue, m domaine.Monde, id string) application.VueDetails {
	t.Helper()
	v, err := application.Reveiller(t.Context(), &enMemoire{m}, c, Cartes{Produits: c}, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	etats, arreter := v.Suivre("")
	defer arreter()
	for _, b := range (<-etats).Maisons[0].Batiments {
		if b.Id == id {
			return *b.Details
		}
	}
	t.Fatalf("%s manque", id)
	return application.VueDetails{}
}

// toutPourLaVoiture met dans une petite ville toute la chaîne de la voiture, au joueur, chaque bâtiment nommé par son produit.
func toutPourLaVoiture(t *testing.T, c domaine.Catalogue) domaine.Monde {
	t.Helper()
	var noeuds, liens strings.Builder
	suivis := map[string]bool{"voiture": true}
	for _, p := range slices.Backward(c.Produits) { // un ingrédient vient avant ce qui l'utilise
		if !suivis[p.Id] {
			continue
		}
		genre := "extraction"
		if len(p.Recette) > 0 {
			genre = "atelier"
		}
		fmt.Fprintf(&noeuds, "  - { id: %s, genre: %s, maison: moi, produit: %s }\n", p.Id, genre, p.Id)
		for _, i := range p.Recette {
			suivis[i.Produit] = true
			fmt.Fprintf(&liens, "  - { de: %s, a: %s }\n", i.Produit, p.Id)
		}
	}
	source := "nom: Essai\nmaisons: [{ id: moi, nom: Moi, joueur: true, tresorerie: 900000 }]\nnoeuds:\n  - { id: port, genre: ville, nom: Port, habitants: 20000 }\n" +
		"  - { id: boutique, genre: boutique, maison: moi, produit: voiture }\n" + noeuds.String() +
		"liens:\n  - { de: voiture, a: boutique }\n  - { de: boutique, a: port, distance: 1 }\n" + liens.String()
	k, err := LireCarte([]byte(source), "essai", c)
	if err != nil {
		t.Fatal(err)
	}
	return domaine.NouveauMonde(c, k, 1)
}

// Critère : quand une matière manque au début de la chaîne de la voiture, la fiche de l'atelier final la nomme. Elle le fait dès que la câblerie s'arrête, avant que
// l'atelier final n'ait vidé ses réserves, et encore après.
func TestLaFicheDeLaVoitureNommeLaMatiereQuiManque(t *testing.T) {
	c := catalogueDuJeu(t)
	m := toutPourLaVoiture(t, c)
	for range 60 {
		m = domaine.Journee(c, m)
	}
	if d := laFiche(t, c, m, "voiture"); len(d.Amont) != 0 || d.Amont == nil {
		t.Fatalf("rien ne manque encore : %+v", d.Amont)
	}
	m = ordonner(t, m, func(m domaine.Monde) (domaine.Monde, error) { return domaine.Revendre(c, m, "cuivre") })
	avant, apres := false, false
	for range 400 {
		m = domaine.Journee(c, m)
		cable, d := leBatiment(t, m, "cable"), laFiche(t, c, m, "voiture")
		if cable.Etat != domaine.Manque {
			continue
		}
		if len(d.Amont) != 1 || d.Amont[0] != (application.VueAmont{Produit: "Minerai de cuivre", Batiment: "cable", Nom: "Atelier"}) {
			t.Fatalf("jour %d, voiture %s : %+v", m.Jour, d.Etat, d.Amont)
		}
		avant, apres = avant || d.Etat != domaine.Manque, apres || d.Etat == domaine.Manque
	}
	if !avant || !apres {
		t.Errorf("la câblerie manque de cuivre avant l'arrêt des voitures : %v, et après : %v", avant, apres)
	}
}

// Critère : le coût de la voiture, étape par étape, fait son coût de revient au centime près, et chaque étape de sa chaîne y est.
func TestLeCoutDUneVoitureSeLitEtapeParEtape(t *testing.T) {
	c := catalogueDuJeu(t)
	m := toutPourLaVoiture(t, c)
	m = ordonner(t, m, func(m domaine.Monde) (domaine.Monde, error) { return domaine.Revendre(c, m, "lithium") },
		func(m domaine.Monde) (domaine.Monde, error) {
			return domaine.Fournir(c, m, "batterie", "lithium", domaine.Importation, 100)
		})
	for range 200 {
		m = domaine.Journee(c, m)
		r, total := laFiche(t, c, m, "voiture").Revient, domaine.Centimes(0)
		for _, e := range r.Etapes {
			total += e.Cout
		}
		if total != r.Total || r.Total != leBatiment(t, m, "voiture").Sortie.CoutDeRevient(c) {
			t.Fatalf("jour %d : les étapes font %v, le total %v", m.Jour, total, r.Total)
		}
	}
	r := laFiche(t, c, m, "voiture").Revient
	var noms []string
	for _, e := range r.Etapes {
		noms = append(noms, e.Produit)
		// Dix batteries demandent dix lithiums, à 5 € : importés, ils coûtent à peu près le double.
		if e.Produit == "Lithium" && (e.Cout < domaine.Euros(85) || e.Cout > domaine.Euros(115)) {
			t.Errorf("le lithium d'une voiture a coûté %v", e.Cout)
		}
	}
	if !slices.Equal(noms, []string{"Sable", "Gaz", "Pétrole", "Minerai de fer", "Lithium", "Minerai de cuivre", "Verre", "Acier", "Plastique", "Batterie", "Câble", "Moteur", "Circuit", "Voiture électrique"}) || r.Estime {
		t.Errorf("%v, estimé : %v", noms, r.Estime)
	}
}

// Critère : une petite ville qui veut moins d'une voiture par jour en achète quand même, en proportion de ses habitants.
func TestUnePetiteVilleAcheteDesVoitures(t *testing.T) {
	c := catalogueDuJeu(t)
	m := toutPourLaVoiture(t, c)
	p, _ := c.Produit("voiture")
	if n := m.Demande(m.Villes[0], p); n <= 0 || n >= 1 {
		t.Fatalf("la ville veut %v voitures par jour : l'essai ne prouve rien", n)
	}
	vendues, attendues := 0, 0.0
	for range 300 {
		m = domaine.Journee(c, m)
		r := leBatiment(t, m, "boutique").Rayons[0]
		vendues += r.Fait
		attendues += r.Part * m.Demande(m.Villes[0], p)
	}
	if ecart := attendues - float64(vendues); vendues < 50 || ecart < -3 || ecart > 3 {
		t.Errorf("%d voitures vendues, attendu %.1f", vendues, attendues)
	}
}

// Aucun produit n'est trop gros pour le plus petit bâtiment : un atelier en fait au moins un par jour, et une boutique pleine de rayons en garde un de chaque.
func TestChaqueProduitTientDansLePlusPetitBatiment(t *testing.T) {
	c := catalogueDuJeu(t)
	for _, p := range c.Produits {
		boutique := domaine.Batiment{Genre: domaine.Boutique, Niveau: 1, Rayons: make([]domaine.Rayon, domaine.RayonsMax)}
		atelier := domaine.Batiment{Genre: domaine.Atelier, Produit: p.Id, Niveau: 1}
		if atelier.Capacite(c) < 1 || (p.Besoin > 0 && boutique.PlaceRayon(c, p.Id) < 1) {
			t.Errorf("%s : %d par jour, %d en rayon", p.Id, atelier.Capacite(c), boutique.PlaceRayon(c, p.Id))
		}
	}
}
