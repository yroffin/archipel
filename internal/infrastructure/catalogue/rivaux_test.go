package catalogue

import (
	"slices"
	"strconv"
	"strings"
	"testing"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
)

func TestDesCaracteresImpossiblesSontRefuses(t *testing.T) {
	bon := string(config.Caracteres)
	if c := catalogueDuJeu(t); len(c.Caracteres) != len(domaine.Temperaments) {
		t.Fatalf("%+v", c.Caracteres)
	}
	for _, x := range [][3]string{
		{"rythme: 42", "rythme: 0", "au moins un jour"},
		{"retour: 180", "retour: 0", "au moins un jour"},
		{"marge: 120", "marge: 100", "plus de 100"},
		{"reserve: 8", "reserve: 0", "au moins un jour de dépenses"},
		{"laisse: 70", "laisse: 101", "de 0 à 100"},
		{"dette: 50", "dette: -1", "de 0 à 100"},
		{"- caractere: batisseur", "- caractere: colérique", "il n'existe pas"},
		{"- caractere: batisseur", "- caractere: prudent", "deux fois"},
		{"rythme: 42", "rythmes: 42", "caracteres.yaml"},
		{bon, "caracteres: []\n", "aucun caractère"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, []byte(source)); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
			t.Errorf("%.40s : %v", x[1], err)
		}
	}
}

func TestUnCaractereSeLitDansLaMap(t *testing.T) {
	lire := func(caractere string) (domaine.Carte, error) {
		return LireCarte([]byte(`
nom: Essai
maisons:
  - { id: joueur, nom: Votre maison, joueur: true, tresorerie: 1000 }
  - { id: rival, nom: Rival, tresorerie: 1000`+caractere+` }
noeuds:
  - { id: port, genre: ville, nom: Port, habitants: 9000 }
  - { id: ferme, ville: port, genre: ferme, maison: joueur, produit: ble }
  - { id: atelier, ville: port, genre: atelier, maison: joueur, produit: pain }
  - { id: boutique, ville: port, genre: boutique, maison: joueur, produit: pain }
liens:
  - { de: ferme, a: atelier }
  - { de: atelier, a: boutique }
  - { de: boutique, a: port, distance: 1 }
`), "essai", catalogueDuJeu(t))
	}
	for ecrit, attendu := range map[string]domaine.Temperament{"": "", ", caractere: batisseur": domaine.Batisseur, ", caractere: casseur_de_prix": domaine.Casseur} {
		if k, err := lire(ecrit); err != nil || k.Maisons[1].Caractere != attendu {
			t.Errorf("« %s » : %+v, %v", ecrit, k.Maisons, err)
		}
	}
	if _, err := lire(", caractere: colérique"); err == nil || !strings.Contains(err.Error(), "colérique") {
		t.Errorf("un caractère inconnu : %v", err)
	}
}

// partsDuJoueur donne sa part des clients dans chaque ville où il vend, tous ses produits ensemble.
func partsDuJoueur(c domaine.Catalogue, m domaine.Monde) map[string]float64 {
	parts := map[string]float64{}
	for _, v := range m.Villes {
		servis, besoins := 0.0, 0.0
		for _, r := range v.Routes {
			if slices.ContainsFunc(m.Maisons[0].Batiments, func(b domaine.Batiment) bool { return b.Id == r.Boutique }) {
				p, _ := c.Produit(r.Produit)
				servis, besoins = servis+r.Part*p.Besoin, besoins+p.Besoin
			}
		}
		if besoins > 0 {
			parts[v.Id] = servis / besoins
		}
	}
	return parts
}

// Critères : la France, trois ans sans un ordre du joueur. En un an, la caisse de chaque rival a baissé de moitié au moins face à ce qu'elle était quand ils ne
// s'étendaient pas, et le joueur a perdu des clients dans chacune de ses villes. En trois ans, chaque ville a encore un terrain à vendre, et personne n'a fait faillite.
func TestLesRivauxSEtendentSurLaFrance(t *testing.T) {
	c := catalogueDuJeu(t)
	k := carteDeFrance(t, c)
	if k.Maisons[1].Caractere != domaine.Batisseur || k.Maisons[2].Caractere != domaine.Casseur {
		t.Fatalf("%+v", k.Maisons)
	}
	// Mesuré le jour 365 avec la version 0.24, en euros, par graine et par rival.
	for graine, avant := range map[uint64][2]int{1: {3_080_000, 3_664_000}, 2: {3_191_000, 3_826_000}, 3: {3_993_000, 4_646_000}} {
		t.Run(strconv.FormatUint(graine, 10), func(t *testing.T) {
			t.Parallel()
			m := domaine.NouveauMonde(c, k, graine)
			ouverts, villes := len(m.Terrains(c)), map[string]bool{}
			for _, n := range m.Terrains(c) {
				villes[n.Ville] = true
			}
			debut, fin := map[string]float64{}, map[string]float64{}
			routes, emprunts := false, false
			jours := 365
			if graine == 1 { // trois ans prennent du temps : les autres graines vérifient la première année
				jours *= 3
			}
			for m.Jour < jours {
				m = domaine.Journee(c, m)
				routes = routes || len(m.Trajets) > 0
				emprunts = emprunts || slices.ContainsFunc(m.Maisons[1:], func(a domaine.Maison) bool { return len(a.Emprunts) > 0 })
				// Une semaine entière : les prix changent chaque semaine, et les parts avec eux.
				somme := map[bool]map[string]float64{m.Jour > 21 && m.Jour <= 28: debut, m.Jour > 358 && m.Jour <= 365: fin}[true]
				if somme != nil {
					for ville, part := range partsDuJoueur(c, m) {
						somme[ville] += part / 7
					}
				}
				if m.Jour == 365 {
					for i, a := range m.Maisons[1:] {
						if a.Tresorerie > domaine.Euros(avant[i])/2 {
							t.Errorf("%s a %v après un an, et avait %v", a.Nom, a.Tresorerie, domaine.Euros(avant[i]))
						}
					}
				}
			}
			if len(debut) == 0 {
				t.Error("le joueur ne vend nulle part")
			}
			for ville, part := range debut {
				if fin[ville] >= part {
					t.Errorf("%s : le joueur a %.3f des clients, puis %.3f", ville, part, fin[ville])
				}
			}
			for _, a := range m.Maisons {
				if a.Faillite {
					t.Errorf("%s a fait faillite", a.Nom)
				}
			}
			restent := map[string]bool{}
			for _, n := range m.Terrains(c) {
				restent[n.Ville] = true
			}
			if len(restent) != len(villes) || len(villes) == 0 || len(m.Terrains(c)) >= ouverts {
				t.Errorf("%d terrains sur %d, dans %d villes sur %d", len(m.Terrains(c)), ouverts, len(restent), len(villes))
			}
			if graine == 1 && (!routes || !emprunts) {
				t.Errorf("des routes : %v, des emprunts : %v", routes, emprunts)
			}
		})
	}
}
