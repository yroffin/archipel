package domaine

import (
	"math"
	"testing"
)

func somme(etapes []Etape) (total Centimes) {
	for _, e := range etapes {
		total += e.Valeur
	}
	return total
}

// Critère : la somme des étapes est le coût de revient, au centime près, chaque jour et pour chaque stock du joueur. Ici l'argile vient d'une autre ville et le
// gaz de l'étranger : les prix changent, et rien ne se divise juste.
func TestLaSommeDesEtapesEstLeCoutDeRevient(t *testing.T) {
	ok := reussir(t)
	m := ok(Expedier(routier, sansArgile(t, 730), "est-argile", "ouest-poterie", 137))
	m = ok(Fournir(routier, m, "ouest-poterie", "gaz", Importation, 91))
	transport, detailles := false, 0
	for range 200 {
		m = rouler(m, 1)
		for _, b := range m.Maisons[0].Batiments {
			stocks := append([]Stock{b.Sortie}, b.Entrees...)
			for _, r := range b.Rayons {
				stocks = append(stocks, r.Stock)
			}
			for _, s := range stocks {
				if s.Produit == "" {
					continue
				}
				if len(s.Etapes) > 0 && s.Quantite > 0 && somme(s.Etapes) != s.Valeur {
					t.Fatalf("jour %d, %s : %+v", m.Jour, b.Id, s)
				}
				etapes := s.EtapesDuCout(routier)
				if somme(etapes) != s.CoutDeRevient(routier) {
					t.Fatalf("jour %d, %s : %v ne fait pas %v", m.Jour, b.Id, etapes, s.CoutDeRevient(routier))
				}
				if n := len(etapes); s.Produit == "vaisselle" && n == 4 {
					detailles++
					transport = transport || etapes[n-1].Produit == ""
				}
				for _, e := range etapes {
					if e.Valeur < 0 {
						t.Fatalf("jour %d, %s : une étape négative, %v", m.Jour, b.Id, etapes)
					}
				}
			}
		}
	}
	if detailles < 100 || !transport {
		t.Errorf("%d détails d'une vaisselle, transport vu : %v", detailles, transport)
	}
}

// Sans production, le détail est celui du catalogue. Ensuite, chaque étape garde ce qu'elle a vraiment coûté.
func TestChaqueEtapeGardeCeQuElleACoute(t *testing.T) {
	neuf := Stock{Produit: "pain"}.EtapesDuCout(essai)
	if len(neuf) != 2 || neuf[0] != (Etape{"ble", Euros(4)}) || neuf[1] != (Etape{"pain", Euros(1)}) {
		t.Errorf("au catalogue : %v", neuf)
	}
	m := NouveauMonde(essai, carte, 1)
	batiment(&m, "joueur-atelier").Entrees[0] = Stock{Produit: "ble"}
	batiment(&m, "joueur-atelier").Entrees[0].ajouter(1000, 0.5, 1000*Euros(3)) // payé plus cher qu'au catalogue
	m = vivre(m, 1)
	s := batiment(&m, "joueur-atelier").Sortie
	if e := s.EtapesDuCout(essai); len(e) != 2 || e[0] != (Etape{"ble", Euros(6)}) || e[1] != (Etape{"pain", Euros(1)}) {
		t.Errorf("payé : %v pour %+v", e, s)
	}
	// Vidé, le stock garde les dernières connues. Rempli, il ne garde rien des anciennes.
	s.retirer(s.Quantite)
	if e := s.EtapesDuCout(essai); len(e) != 2 || e[0].Valeur != Euros(6) {
		t.Errorf("vidé : %v", e)
	}
	s.ajouter(10, 0.5, 700)
	if e := s.EtapesDuCout(essai); len(e) != 1 || e[0] != (Etape{"pain", 70}) {
		t.Errorf("acheté tout fait : %v", e)
	}
	if b := batiment(&m, "brumeval-atelier"); len(b.Sortie.Etapes) > 0 {
		t.Errorf("le détail d'un concurrent ne sert à rien : %+v", b.Sortie)
	}
}

// Critère : une petite ville qui veut moins d'une unité par jour l'achète quand même, une fois de temps en temps.
func TestUneDemandeDeMoinsDUneUniteSAccumule(t *testing.T) {
	c := essai
	c.Produits = append([]Produit(nil), essai.Produits...)
	c.Produits[1].Besoin = 0.1 // 0,3 par jour à « Près », qui a 3 000 habitants, et 0,1 à « Loin »
	m := NouveauMonde(c, carte, 1)
	if n := m.Demande(m.Villes[0], c.Produits[1]); math.Abs(n-0.3) > 1e-9 {
		t.Fatalf("la ville veut %v", n)
	}
	for i := range m.Maisons {
		m.Maisons[i].Tresorerie = Euros(10_000_000) // si peu de ventes ruineraient tout le monde
	}
	attendu, clients, ventes := map[string]float64{}, map[string]int{}, 0
	for range 200 {
		m = Journee(c, m)
		for _, v := range m.Villes {
			for _, r := range v.Routes {
				cle := v.Id + " " + r.Boutique
				attendu[cle] += r.Part * v.Besoin(c.Produits[1])
				clients[cle] += r.Clients
				ventes += r.Ventes
				if r.Clients > 1 {
					t.Fatalf("jour %d : %d clients d'un coup, %s", m.Jour, r.Clients, cle)
				}
			}
		}
	}
	for cle, n := range attendu {
		if math.Abs(n-float64(clients[cle])) > 0.51 {
			t.Errorf("%s : %d clients, attendu %.2f", cle, clients[cle], n)
		}
	}
	if clients["pres joueur-boutique"] < 10 || ventes < 50 {
		t.Errorf("%v clients, %d ventes", clients, ventes)
	}
}
