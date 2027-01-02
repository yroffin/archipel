package domaine

import "testing"

// foule est une map où la boutique du joueur est seule, avec plus de clients qu'elle ne peut en servir. Son atelier et sa ferme suivent.
func foule(habitants int) Monde {
	k := Carte{Id: "foule", Nom: "Foule", Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(100_000), ""}},
		Noeuds: []Noeud{
			{Id: "ville", Genre: CentreVille, Nom: "Ville", Habitants: habitants},
			{Id: "ferme", Genre: Ferme, Maison: "joueur", Produit: "ble", Niveau: 4},
			{Id: "atelier", Genre: Atelier, Maison: "joueur", Produit: "pain", Niveau: 3},
			{Id: "boutique", Genre: Boutique, Maison: "joueur", Produit: "pain"},
		},
		Liens: []Lien{{De: "ferme", A: "atelier"}, {De: "atelier", A: "boutique"}, {"boutique", "ville", 1}},
	}.Disposer()
	return NouveauMonde(essai, k, 1)
}

// gagne additionne les résultats des derniers jours.
func gagne(m Monde, jours int) (total Centimes) {
	h := m.Maisons[0].Historique
	for _, j := range h[len(h)-jours:] {
		total += j.Resultat()
	}
	return total
}

// Critère : une boutique qui refuse des clients chaque jour faute de taille, et que son atelier suit, gagne plus une fois agrandie.
// Le remplissage de ses nouvelles réserves est compté.
func TestAgrandirUneBoutiqueTropPetiteRapporte(t *testing.T) {
	m := vivre(foule(5000), 10)
	for range 10 {
		m = vivre(m, 1)
		if b := batiment(&m, "boutique"); b.Etat != Sature || m.Frein(essai, *b) != FreinPlace {
			t.Fatalf("jour %d : la boutique est %q, bridée par %q", m.Jour, b.Etat, m.Frein(essai, *b))
		}
	}
	grand, err := Agrandir(essai, m, "boutique")
	if err != nil {
		t.Fatal(err)
	}
	m, grand = vivre(m, 30), vivre(grand, 30)
	if avant, apres := gagne(m, 30), gagne(grand, 30); apres <= avant {
		t.Errorf("%v en 30 jours sans agrandir, %v en agrandissant", avant, apres)
	}
}

// Critère : une boutique qui vend moins que sa capacité manque de clients, pas de place.
func TestUneBoutiqueQuiVendMoinsQueSaCapaciteManqueDeClients(t *testing.T) {
	m := vivre(foule(1000), 10)
	b := batiment(&m, "boutique")
	if b.Fait == 0 || b.Fait >= b.Capacite(essai) || m.Frein(essai, *b) != FreinClients {
		t.Errorf("%d ventes sur %d, bridée par %q", b.Fait, b.Capacite(essai), m.Frein(essai, *b))
	}
	// Son atelier et sa ferme font plus qu'on ne leur prend.
	for _, id := range []string{"atelier", "ferme"} {
		if f := m.Frein(essai, *batiment(&m, id)); f != FreinClients {
			t.Errorf("%s : bridé par %q", id, f)
		}
	}
}

// Ni au premier matin d'une partie, ni juste après des travaux, la veille ne dit ce qui bride un bâtiment.
func TestUnBatimentQuiNAPasTravailleNeDitRien(t *testing.T) {
	m := foule(5000)
	if f := m.Frein(essai, *batiment(&m, "boutique")); f != FreinInconnu {
		t.Errorf("au premier matin : %q", f)
	}
	m, err := Agrandir(essai, vivre(m, 10), "boutique")
	if err != nil {
		t.Fatal(err)
	}
	if f := m.Frein(essai, *batiment(&m, "boutique")); f != FreinInconnu {
		t.Errorf("juste après les travaux : %q", f)
	}
	if m = vivre(m, 1); m.Frein(essai, *batiment(&m, "boutique")) == FreinInconnu {
		t.Error("toujours inconnu le lendemain")
	}
}

func TestCeQuiBrideUnBatiment(t *testing.T) {
	rayon := func(quantite, demande, fait int) Rayon {
		return Rayon{Stock: Stock{Produit: "pain", Quantite: quantite}, Demande: demande, Fait: fait}
	}
	four := func(etat Etat, fait, reserve int) Batiment {
		return Batiment{Genre: Atelier, Produit: "pain", Niveau: 1, Etat: etat, Fait: fait, Sortie: Stock{Produit: "pain", Quantite: reserve}}
	}
	boutique := func(etat Etat, fait int, rayons ...Rayon) Batiment {
		return Batiment{Genre: Boutique, Niveau: 1, Etat: etat, Fait: fait, Rayons: rayons}
	}
	neuf, arrete := four(Marche, 500, 500), four(Arret, 0, 0)
	neuf.Reprise, arrete.Reprise = 20, 25
	for nom, cas := range map[string]struct {
		b       Batiment
		attendu Frein
	}{
		"un atelier à plein, dont tout part":          {four(Marche, 500, 500), FreinPlace},
		"un atelier à plein, dont il reste":           {four(Marche, 500, 600), FreinClients},
		"un atelier dont la réserve est pleine":       {four(Plein, 100, 1500), FreinClients},
		"un atelier sans matières":                    {four(Manque, 200, 200), FreinMatieres},
		"un atelier agrandi le jour même":             {neuf, FreinInconnu},
		"un atelier qui change de produit":            {arrete, FreinArret},
		"une extraction en panne":                     {Batiment{Genre: Extraction, Produit: "ble", Niveau: 1, Etat: Panne}, FreinArret},
		"une boutique débordée":                       {boutique(Sature, 600, rayon(900, 700, 600)), FreinPlace},
		"une boutique juste à sa taille":              {boutique(Marche, 600, rayon(900, 600, 600)), FreinPlace},
		"une boutique sans marchandise":               {boutique(Manque, 200, rayon(0, 400, 200)), FreinMatieres},
		"une boutique aux rayons trop petits":         {boutique(Manque, 450, rayon(0, 500, 450), rayon(9, 0, 0), rayon(9, 0, 0), rayon(9, 0, 0)), FreinPlace},
		"une boutique qui a de la place et du stock ": {boutique(Marche, 300, rayon(900, 300, 300)), FreinClients},
	} {
		if f := (Monde{Jour: 20}).Frein(essai, cas.b); f != cas.attendu {
			t.Errorf("%s : %q au lieu de %q", nom, f, cas.attendu)
		}
	}
}
