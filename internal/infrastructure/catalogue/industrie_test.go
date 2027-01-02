package catalogue

import (
	"errors"
	"slices"
	"strings"
	"testing"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
)

func catalogueDuJeu(t *testing.T) domaine.Catalogue {
	t.Helper()
	c, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport)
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

func TestLeJeuA41ProduitsDont17Vendus(t *testing.T) {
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
	if len(c.Produits) != 41 || vendus != 17 || !slices.Equal(rares, []string{"petrole", "fer", "lithium"}) {
		t.Errorf("%d produits, %d vendus, rares : %v", len(c.Produits), vendus, rares)
	}
}

func TestSeuleUneMatiereDuSolEstRare(t *testing.T) {
	source := strings.Replace(string(config.Produits), "travail: 0.25", "travail: 0.25, rare: true", 1)
	if _, err := Lire([]byte(source), config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport); err == nil || !strings.Contains(err.Error(), "betterave : rare ne sert que") {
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
	for matiere, plafond := range map[string]int{"lithium": 3, "fer": 6, "petrole": 4} {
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
// les sites à vendre : tout vient des rivaux.
func TestLeJoueurSeFournitEnLithiumChezUnRival(t *testing.T) {
	c := catalogueDuJeu(t)
	m := domaine.NouveauMonde(c, carteDeFrance(t, c), 1)
	m.Maisons[0].Tresorerie = domaine.Euros(100_000)
	for range 60 {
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
		atelier := ville + "-libre-1"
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
// temps avec des ateliers de niveau 1 et des matières importées : la lampe a la plus longue chaîne du jeu.
func TestUneGrandeCommandeDeLaGrandeIndustrieSeLivreATemps(t *testing.T) {
	c := catalogueDuJeu(t)
	k := carteDeFrance(t, c)
	for _, produit := range []string{"jouet", "outils", "lampe"} {
		m := domaine.NouveauMonde(c, k, 1)
		m.Maisons[0].Tresorerie = domaine.Euros(5_000_000)
		p, _ := c.Produit(produit)
		r := c.Commandes
		parJour := domaine.Batiment{Genre: domaine.Atelier, Produit: produit, Niveau: 1}.Capacite(c)
		x := domaine.Commande{Parue: m.Jour - r.Attente + 1, Ville: "tours", Produit: produit, Quantite: parJour * r.Duree * r.TailleMax / 100, Prix: p.PrixReference, Montant: 1000, Penalite: 10,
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
