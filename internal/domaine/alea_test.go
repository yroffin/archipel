package domaine

import (
	"reflect"
	"slices"
	"strings"
	"testing"
)

var regles = []Regle{
	{Sorte: Foire, Annonce: 7, Duree: 10, Familles: []Famille{Alimentation, Foyer}, Effet: 200},
	{Sorte: Mode, Duree: 30, Familles: []Famille{Alimentation}, Effet: 150},
	{Sorte: Canicule, Annonce: 3, Duree: 15, Genre: Ferme, Effet: 60},
	{Sorte: EnPanne, Duree: 5, Genre: Extraction, Effet: 0},
}

// agite donne un catalogue où il arrive quelque chose tous les tant de jours, parmi ces sortes ou toutes.
func agite(c Catalogue, intervalle int, sortes ...Sorte) Catalogue {
	c.Intervalle, c.Regles = intervalle, slices.Clone(regles)
	if len(sortes) > 0 {
		c.Regles = slices.DeleteFunc(c.Regles, func(r Regle) bool { return !slices.Contains(sortes, r.Sorte) })
	}
	return c
}

// deuxBassins met deux fois la même chaîne, chacune dans sa ville.
func deuxBassins() Carte {
	k := Carte{Id: "deux", Nom: "Deux", Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(900_000), ""}}}
	for _, v := range []string{"est", "ouest"} {
		k.Noeuds = append(k.Noeuds, Noeud{Id: v, Genre: CentreVille, Nom: strings.ToUpper(v), Habitants: 4000},
			Noeud{Id: v + "-argile", Ville: v, Genre: Extraction, Maison: "joueur", Produit: "argile", Gisement: 90_000},
			Noeud{Id: v + "-gaz", Ville: v, Genre: Extraction, Maison: "joueur", Produit: "gaz"},
			Noeud{Id: v + "-ble", Ville: v, Genre: Ferme, Maison: "joueur", Produit: "ble"},
			Noeud{Id: v + "-poterie", Ville: v, Genre: Atelier, Maison: "joueur", Produit: "vaisselle"},
			Noeud{Id: v + "-boutique", Ville: v, Genre: Boutique, Maison: "joueur", Produit: "vaisselle"})
		k.Liens = append(k.Liens, Lien{De: v + "-argile", A: v + "-poterie"}, Lien{De: v + "-gaz", A: v + "-poterie"}, Lien{De: v + "-poterie", A: v + "-boutique"}, Lien{v + "-boutique", v, 1})
	}
	return k.Disposer()
}

// ville retrouve un centre-ville.
func ville(m Monde, id string) Ville {
	return m.Villes[slices.IndexFunc(m.Villes, func(v Ville) bool { return v.Id == id })]
}

func TestUneFoireDoubleLaDemandeDUneFamilleDansUneVille(t *testing.T) {
	m := NouveauMonde(fouille, deuxBassins(), 3)
	p, _ := fouille.Produit("vaisselle")
	autre := p
	autre.Famille = Foyer
	temoin := creuser(m, 1)
	m.Aleas = []Alea{{Sorte: Foire, Ville: "est", Famille: Alimentation, Effet: 200, Debut: 2, Fin: 4}}
	if n := m.Demande(ville(m, "est"), p); n != 1000 {
		t.Errorf("la veille, la ville veut déjà %v", n)
	}
	m = creuser(m, 1)
	if est, ouest := m.Demande(ville(m, "est"), p), m.Demande(ville(m, "ouest"), p); est != 2000 || ouest != 1000 {
		t.Errorf("la ville de la foire veut %v, l'autre %v", est, ouest)
	}
	if n := m.Demande(ville(m, "est"), autre); n != 1000 {
		t.Errorf("une autre famille passe à %v", n)
	}
	demande := func(m Monde, id string) int { return batiment(&m, id).Rayons[0].Demande }
	if a, b := demande(m, "est-boutique"), demande(temoin, "est-boutique"); a < 2*b-1 || a > 2*b+1 {
		t.Errorf("%d clients pendant la foire, %d sans elle", a, b)
	}
	if a, b := demande(m, "ouest-boutique"), demande(temoin, "ouest-boutique"); a != b {
		t.Errorf("l'autre ville a %d clients au lieu de %d", a, b)
	}
	if a, b := batiment(&m, "est-boutique").Rayons[0].Part, batiment(&temoin, "est-boutique").Rayons[0].Part; a < b-0.001 || a > b+0.001 {
		t.Errorf("la part de la boutique passe de %.3f à %.3f", b, a)
	}
}

// Une mode touche toutes les villes, et s'ajoute à une foire.
func TestUneModeToucheToutesLesVilles(t *testing.T) {
	m := NouveauMonde(fouille, deuxBassins(), 3)
	p, _ := fouille.Produit("vaisselle")
	pain, _ := fouille.Produit("pain")
	m.Aleas = []Alea{{Sorte: Mode, Produit: "vaisselle", Effet: 150, Debut: 1, Fin: 9}, {Sorte: Foire, Ville: "est", Famille: Alimentation, Effet: 200, Debut: 1, Fin: 9}}
	if est, ouest, autre := m.Demande(ville(m, "est"), p), m.Demande(ville(m, "ouest"), p), m.Demande(ville(m, "ouest"), pain); est != 3000 || ouest != 1500 || autre != 1000 {
		t.Errorf("%v et %v vaisselles, %v pains", est, ouest, autre)
	}
}

func TestToutRevientCommeAvant(t *testing.T) {
	calme := NouveauMonde(fouille, deuxBassins(), 5)
	gene := calme.Copie()
	gene.Aleas = []Alea{{Sorte: Canicule, Ville: "est", Genre: Ferme, Effet: 60, Debut: 2, Fin: 6}, {Sorte: Mode, Produit: "vaisselle", Effet: 150, Debut: 2, Fin: 6}}
	p, _ := fouille.Produit("vaisselle")
	for range 10 {
		for _, m := range []*Monde{&calme, &gene} {
			for _, v := range []string{"est", "ouest"} {
				batiment(m, v+"-ble").Sortie.Quantite = 0 // personne n'achète ce blé : sans cela, les greniers se remplissent
			}
		}
		calme, gene = creuser(calme, 1), creuser(gene, 1)
		chaud := gene.Jour >= 2 && gene.Jour <= 6
		attendu, voulu := batiment(&calme, "est-ble").Fait, 1000.0
		if chaud {
			attendu, voulu = attendu*60/100, 1500
		}
		if fait := batiment(&gene, "est-ble").Fait; fait != attendu {
			t.Errorf("jour %d : %d récoltés au lieu de %d", gene.Jour, fait, attendu)
		}
		if a, b := batiment(&gene, "ouest-ble").Fait, batiment(&calme, "ouest-ble").Fait; a != b {
			t.Errorf("jour %d : l'autre ville récolte %d au lieu de %d", gene.Jour, a, b)
		}
		if n := gene.Demande(ville(gene, "est"), p); n != voulu {
			t.Errorf("jour %d : la ville veut %v au lieu de %v", gene.Jour, n, voulu)
		}
	}
	if len(gene.Aleas) != 0 || citer(gene, "EST : la canicule est finie.") != 1 || citer(gene, "La mode est passée : vaisselle.") != 1 {
		t.Errorf("il reste %+v ; journal : %+v", gene.Aleas, gene.Journal)
	}
}

func TestUneFoireCommenceLeJourDit(t *testing.T) {
	c := agite(fouille, 1, Foire)
	m := Journee(c, NouveauMonde(c, deuxBassins(), 1))
	if len(m.Aleas) != 1 {
		t.Fatalf("événements : %+v", m.Aleas)
	}
	a := m.Aleas[0]
	if a.Debut != 9 || a.Fin != 18 || a.EnCours(8) || !a.EnCours(9) || !a.EnCours(18) || a.EnCours(19) {
		t.Errorf("annoncée le jour 2 : %+v", a)
	}
	if citer(m, "foire du jour 9 au jour 18, demande +100 % (alimentation).") != 1 {
		t.Errorf("journal : %+v", m.Journal)
	}
	c.Intervalle = 0
	for m.Jour < 8 {
		m = Journee(c, m)
	}
	if citer(m, "la foire commence") != 0 {
		t.Error("elle commence en avance")
	}
	if m = Journee(c, m); citer(m, "la foire commence") != 1 {
		t.Errorf("le jour dit, le journal : %+v", m.Journal)
	}
}

func TestUnePanneArreteLePuitsSansToucherAuGisement(t *testing.T) {
	m := creuser(NouveauMonde(fouille, deuxBassins(), 2), 3)
	m.Aleas = []Alea{{Sorte: EnPanne, Ville: "est", Genre: Extraction, Effet: 0, Debut: m.Jour + 1, Fin: m.Jour + 5}}
	avant, retour := reste(m, "est-argile"), m.Jour+6
	for range 5 {
		m = creuser(m, 1)
		b := batiment(&m, "est-argile")
		if b.Etat != Panne || b.Fait != 0 || b.Depenses != Euros(300) || reste(m, "est-argile") != avant {
			t.Errorf("jour %d : %q, %d extraits, %v dépensés, il reste %d sur %d", m.Jour, b.Etat, b.Fait, b.Depenses, reste(m, "est-argile"), avant)
		}
		if n := m.Retour(*b); n != retour {
			t.Errorf("il reprendrait le jour %d au lieu de %d", n, retour)
		}
		if autre := batiment(&m, "ouest-argile"); autre.Etat == Panne {
			t.Error("l'autre ville est en panne aussi")
		}
	}
	batiment(&m, "est-argile").Sortie.Quantite = 0
	m = creuser(m, 1)
	if b := batiment(&m, "est-argile"); b.Etat != Marche || b.Fait == 0 || reste(m, "est-argile") >= avant || m.Retour(*b) != 0 {
		t.Errorf("le lendemain : %q, %d extraits", b.Etat, b.Fait)
	}
}

func TestUnSeulEvenementParVille(t *testing.T) {
	for _, k := range []Carte{deuxBassins(), bassin(0)} {
		c := agite(fouille, 1)
		m, vues := NouveauMonde(c, k, 11), map[Sorte]bool{}
		for range 1500 {
			m = Journee(c, m)
			villes, modes := map[string]int{}, 0
			for _, a := range m.Aleas {
				vues[a.Sorte] = true
				if a.Sorte == Mode {
					modes++
				} else {
					villes[a.Ville]++
				}
			}
			if modes > 1 || villes["est"] > 1 || villes["ouest"] > 1 || (villes[""] > 0 && len(villes) > 1) || villes[""] > 1 {
				t.Fatalf("%s, jour %d : %+v", k.Nom, m.Jour, m.Aleas)
			}
		}
		if len(vues) != len(Sortes) {
			t.Errorf("%s : en 1 500 jours, seulement %v", k.Nom, vues)
		}
	}
}

// Les événements reviennent à l'identique, et ne changent pas le temps qu'il fait.
func TestLesEvenementsOntLeurPropreHasard(t *testing.T) {
	c := agite(fouille, 5)
	vivre := func(c Catalogue, graine uint64) (Monde, []Alea) {
		m, tous := NouveauMonde(c, deuxBassins(), graine), []Alea{}
		for range 300 {
			m = Journee(c, m)
			tous = append(tous, m.Aleas...)
		}
		return m, tous
	}
	a, arrives := vivre(c, 4)
	b, encore := vivre(c, 4)
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(arrives, encore) || len(arrives) == 0 {
		t.Error("la même graine donne deux parties")
	}
	if _, autres := vivre(c, 5); reflect.DeepEqual(arrives, autres) {
		t.Error("la graine ne change pas les événements")
	}
	if calme, _ := vivre(fouille, 4); calme.Hasard != a.Hasard {
		t.Error("les événements changent la météo")
	}
}

// Un rival ne se sert pas de ce qui est annoncé : il fait la même chose que si rien ne l'était, jusqu'au premier jour.
func TestUnRivalNAnticipeRien(t *testing.T) {
	calme := NouveauMonde(essai, carte, 6)
	annonce := calme.Copie()
	annonce.Aleas = []Alea{{Sorte: Foire, Ville: "pres", Famille: Alimentation, Effet: 200, Debut: 40, Fin: 50}}
	calme, annonce = vivre(calme, 38), vivre(annonce, 38)
	if annonce.Jour != 39 || !reflect.DeepEqual(calme.Maisons, annonce.Maisons) {
		t.Error("l'annonce a changé quelque chose avant la foire")
	}
	if calme, annonce = vivre(calme, 1), vivre(annonce, 1); reflect.DeepEqual(calme.Maisons, annonce.Maisons) {
		t.Error("la foire ne change rien")
	}
}

func TestReglesRefusees(t *testing.T) {
	avec := func(changer func(*Regle), sorte Sorte) Catalogue {
		c := agite(essai, 15)
		for i := range c.Regles {
			if c.Regles[i].Sorte == sorte {
				changer(&c.Regles[i])
			}
		}
		return c
	}
	if err := agite(essai, 15).Verifier(); err != nil {
		t.Fatal(err)
	}
	double := agite(essai, 15)
	double.Regles = append(double.Regles, double.Regles[0])
	for attendu, c := range map[string]Catalogue{
		"au moins 1 jour":              agite(essai, 0),
		"la sorte \"fete\" n'existe":   avec(func(r *Regle) { r.Sorte = "fete" }, Foire),
		"déclarée deux fois":           double,
		"foire : il faut au moins":     avec(func(r *Regle) { r.Familles = nil }, Foire),
		"la famille \"jeux\" n'existe": avec(func(r *Regle) { r.Familles = []Famille{"jeux"} }, Mode),
		"le genre \"moulin\" est im":   avec(func(r *Regle) { r.Genre = "moulin" }, Canicule),
		"le genre \"boutique\" est i":  avec(func(r *Regle) { r.Genre = Boutique }, EnPanne),
		"genre ne sert qu'à":           avec(func(r *Regle) { r.Genre = Ferme }, Mode),
		"familles ne sert qu'à":        avec(func(r *Regle) { r.Familles = []Famille{Foyer} }, EnPanne),
		"une durée d'au moins":         avec(func(r *Regle) { r.Duree = 0 }, EnPanne),
		"une demande d'au moins":       avec(func(r *Regle) { r.Effet = 0 }, Foire),
		"ne peut pas être négative":    avec(func(r *Regle) { r.Effet = -5 }, EnPanne),
	} {
		if err := c.Verifier(); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
}
