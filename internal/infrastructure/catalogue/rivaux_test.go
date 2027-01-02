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
		{"convoite: 60", "convoite: 101", "de 0 à 100"},
		{"offre: 120", "offre: 0", "offre au moins 1 %"},
		{"- caractere: batisseur", "- caractere: colérique", "il n'existe pas"},
		{"- caractere: batisseur", "- caractere: prudent", "deux fois"},
		{"rythme: 42", "rythmes: 42", "caracteres.yaml"},
		{bon, "caracteres: []\n", "aucun caractère"},
	} {
		source := strings.Replace(bon, x[0], x[1], 1)
		if _, err := Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, []byte(source), config.Placement, config.Gisements); source == bon || err == nil || !strings.Contains(err.Error(), x[2]) {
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

// Critères : la France, trois ans sans un ordre du joueur. En un an, la caisse de chacun des deux grands rivaux a baissé de moitié au moins face à ce qu'elle était quand ils ne
// s'étendaient pas, et le joueur a perdu des clients dans chacune de ses villes. En trois ans, chaque ville a encore une place libre, et personne n'a fait faillite.
func TestLesRivauxSEtendentSurLaFrance(t *testing.T) {
	c := catalogueDuJeu(t)
	k := carteDeFrance(t, c)
	if k.Maisons[1].Caractere != domaine.Batisseur || k.Maisons[2].Caractere != domaine.Casseur {
		t.Fatalf("%+v", k.Maisons)
	}
	// Mesuré le jour 365 avec la version 0.24, en euros, par graine et par grand rival.
	for graine, avant := range map[uint64][2]int{1: {3_080_000, 3_664_000}, 2: {3_191_000, 3_826_000}, 3: {3_993_000, 4_646_000}} {
		t.Run(strconv.FormatUint(graine, 10), func(t *testing.T) {
			t.Parallel()
			m := domaine.NouveauMonde(c, k, graine)
			libres := func() (total int, pleines []string) {
				for _, v := range m.Villes {
					prises, limite := m.Occupation(c, v.Id)
					if total += limite - prises; prises >= limite {
						pleines = append(pleines, v.Nom)
					}
				}
				return total, pleines
			}
			ouvertes, _ := libres()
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
					for i, caisse := range avant {
						if a := m.Maisons[1+i]; a.Tresorerie > domaine.Euros(caisse)/2 {
							t.Errorf("%s a %v après un an, et avait %v", a.Nom, a.Tresorerie, domaine.Euros(caisse))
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
			if restent, pleines := libres(); len(pleines) > 0 || restent >= ouvertes {
				t.Errorf("%d places libres sur %d, villes pleines : %v", restent, ouvertes, pleines)
			}
			if graine == 1 && (!routes || !emprunts) {
				t.Errorf("des routes : %v, des emprunts : %v", routes, emprunts)
			}
		})
	}
}

// Au bout de six mois, prendre plus de la moitié d'une petite maison de la France coûte moins de deux fois ce qu'a un joueur qui n'a donné aucun ordre. Un grand rival
// coûte plus de dix fois cette somme.
func TestLesPetitesMaisonsSontALaPorteeDuJoueur(t *testing.T) {
	c := catalogueDuJeu(t)
	k := carteDeFrance(t, c)
	if len(k.Maisons) != 5 {
		t.Fatalf("%+v", k.Maisons)
	}
	m := domaine.NouveauMonde(c, k, 1)
	for m.Jour < 180 {
		m = domaine.Journee(c, m)
	}
	caisse := m.Maisons[0].Tresorerie
	for i, cible := range k.Maisons[1:] {
		t.Run(cible.Id, func(t *testing.T) {
			t.Parallel()
			m := m.Copie()
			m.Maisons[0].Tresorerie = domaine.Euros(1_000_000_000)
			for !m.Filiale(cible.Id) && m.Jour < 210 {
				if n, _ := m.AuPlus(c, cible.Id, false); n > 0 {
					var err error
					if m, err = domaine.Echanger(c, m, cible.Id, n); err != nil {
						t.Fatal(err)
					}
				}
				m = domaine.Journee(c, m)
			}
			paye := domaine.Centimes(0)
			for _, x := range m.Cotations {
				if x.Maison == cible.Id {
					paye = x.Porteur("joueur").Paye
				}
			}
			if petite := i >= 2; !m.Filiale(cible.Id) || petite && paye > 2*caisse || !petite && paye < 10*caisse {
				t.Errorf("la moitié de %s coûte %v au jour 180, quand le joueur a %v", cible.Nom, paye, caisse)
			}
		})
	}
}

// Critères : sur la France, aucun concurrent n'est coté avant le jour 180, et son premier résultat ne compte rien d'avant le jour 91. Un joueur qui place toute sa caisse
// chez un des deux grands dès qu'il le peut, puis revend à partir du jour 340, sans rien gérer, n'a pas le million avant l'échéance.
func TestPlacerSaCaisseSansRienGererNeGagnePasLaFrance(t *testing.T) {
	c := catalogueDuJeu(t)
	k := carteDeFrance(t, c)
	if k.Objectif == nil || k.Objectif.But != domaine.ButCaisse || k.Objectif.Montant != domaine.Euros(1_000_000) || k.Objectif.Echeance != 365 {
		t.Fatalf("%+v", k.Objectif)
	}
	for graine := uint64(1); graine <= 4; graine++ {
		t.Run(strconv.FormatUint(graine, 10), func(t *testing.T) {
			t.Parallel()
			m := domaine.NouveauMonde(c, k, graine)
			for m.Jour < 180 {
				if slices.ContainsFunc(m.Cotations, domaine.Cotation.Cotee) {
					t.Fatalf("un concurrent est coté au jour %d", m.Jour)
				}
				m = domaine.Journee(c, m)
			}
			for _, x := range m.Cotations {
				if len(x.Publications) != 1 || x.Publications[0].Jours != 90 {
					t.Errorf("%s au jour 180 : %+v", x.Maison, x.Publications)
				}
			}
			for _, cible := range []string{"brumeval", "vantour"} {
				t.Run(cible, func(t *testing.T) {
					t.Parallel()
					m, achetees := m.Copie(), 0
					for m.Jour < k.Objectif.Echeance {
						vente := m.Jour >= 340
						if n, _ := m.AuPlus(c, cible, vente); n > 0 {
							if vente {
								n = -n
							} else {
								achetees += n
							}
							var err error
							if m, err = domaine.Echanger(c, m, cible, n); err != nil {
								t.Fatal(err)
							}
						}
						m = domaine.Journee(c, m)
					}
					reste := 0
					for _, x := range m.Cotations {
						if x.Maison == cible {
							reste = x.Porteur("joueur").Actions
						}
					}
					if m.Issue.Jour != k.Objectif.Echeance || m.Issue.Gagnee {
						t.Errorf("jour %d, gagnée : %v, avec %v", m.Issue.Jour, m.Issue.Gagnee, m.Maisons[0].Tresorerie)
					}
					if achetees == 0 || reste > 0 || m.Maisons[0].Faillite {
						t.Errorf("l'essai ne prouve rien : %d actions achetées, %d gardées", achetees, reste)
					}
					t.Logf("%v au jour %d", m.Maisons[0].Tresorerie, m.Jour)
				})
			}
		})
	}
}
