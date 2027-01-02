package domaine

import (
	"errors"
	"reflect"
	"slices"
	"strings"
	"testing"
)

var carnet = ReglesDesCommandes{Intervalle: 2, Offres: 3, Attente: 7, Duree: 12, Ouverture: 10, Avance: 2, Nouveaute: 33, Prime: 20, Penalite: 20, TailleMin: 30, TailleMax: 60, JourRival: 4, ChanceRival: 10}

// commander donne un catalogue où les villes commandent. Changer les règles se fait dans regler.
func commander(c Catalogue, regler func(*ReglesDesCommandes)) Catalogue {
	c.Commandes = carnet
	if regler != nil {
		regler(&c.Commandes)
	}
	return c
}

// engager donne au joueur une commande de pain pour « pres », à 8 € l'unité, à livrer avant ce jour.
func engager(m Monde, quantite, echeance int) Monde {
	m = m.Copie()
	montant := Centimes(quantite) * 960
	m.Commandes = append(m.Commandes, Commande{Parue: m.Jour, Ville: "pres", Produit: "pain", Quantite: quantite, Prix: Euros(8), Montant: montant, Penalite: montant / 5,
		Expire: m.Jour + 7, Echeance: echeance, Maison: "joueur"})
	return m
}

// reserver met tant de pains dans la réserve de l'atelier du joueur.
func reserver(m *Monde, n int) {
	s := &batiment(m, "joueur-atelier").Sortie
	s.Quantite, s.Valeur, s.Qualite = n, Centimes(n)*Euros(5), 0.5
}

func TestUneCommandeAuPlusViteVideLAtelier(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 3)
	reserver(&m, 400)
	batiment(&m, "joueur-boutique").Rayons[0].Quantite = 0
	presser := func(quantite int) Monde {
		m := engager(m, quantite, 30)
		return reussir(t)(Presser(m, m.Jour, true))
	}
	apres := vivre(presser(300), 1)
	if recu := apres.maison("joueur").Flux[1]; recu.A != "joueur-boutique" || recu.Quantite != 100 {
		t.Errorf("la boutique reçoit %+v, il restait 100 pains", recu)
	}
	if x := apres.Commandes[0]; x.Livre != 300 || x.Hier != 300 {
		t.Errorf("livré : %+v", x)
	}
	apres = vivre(presser(3000), 1)
	if x := apres.Commandes[0]; x.Livre != 400 || apres.maison("joueur").Flux[1].Quantite != 0 {
		t.Errorf("la commande prend tout ce qui sort : %+v", x)
	}
	if temoin := vivre(m, 1); temoin.maison("joueur").Flux[1].Quantite != 400 {
		t.Error("sans commande, la boutique aurait tout reçu")
	}
}

func TestUneCommandeLivreeEstPayeeUneSeuleFois(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 3)
	reserver(&m, 400)
	// Le témoin perd les mêmes pains, sans rien recevoir.
	temoin := m.Copie()
	batiment(&temoin, "joueur-atelier").Sortie.retirer(333)
	m = engager(m, 333, m.Jour+2) // livrée la veille de la date : c'est encore à temps
	for range 5 {
		m, temoin = vivre(m, 1), vivre(temoin, 1)
		if ecart := m.maison("joueur").Tresorerie - temoin.maison("joueur").Tresorerie; ecart != 333*960 {
			t.Errorf("jour %d : la caisse a reçu %v de plus au lieu de %v", m.Jour, ecart, Centimes(333*960))
		}
	}
	if len(m.Commandes) != 0 || citer(m, "Près : commande livrée, 333 unités (pain), pour 3\u202f197 €.") != 1 {
		t.Errorf("il reste %+v ; journal : %+v", m.Commandes, m.Journal)
	}
}

func TestUneDateManqueeCouteLaPenaliteAnnoncee(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 3)
	reserver(&m, 400)
	temoin := m.Copie()
	m = engager(m, 9000, m.Jour+2)
	annoncee := m.Commandes[0].Penalite
	batiment(&temoin, "joueur-atelier").Sortie.retirer(400)
	m, temoin = vivre(m, 1), vivre(temoin, 1)
	if m.maison("joueur").Tresorerie != temoin.maison("joueur").Tresorerie {
		t.Error("rien ne se paie avant la fin")
	}
	m, temoin = vivre(m, 1), vivre(temoin, 1)
	a, b := m.maison("joueur"), temoin.maison("joueur")
	if ecart := a.Tresorerie - b.Tresorerie; ecart != 400*Euros(8)-annoncee || a.Ventes-b.Ventes != 400*Euros(8) || a.Depenses-b.Depenses != annoncee {
		t.Errorf("écart de caisse %v, pour 400 pains à 8 € et %v de pénalité", ecart, annoncee)
	}
	if citer(m, "Près : commande manquée, il manquait 8600 unités (pain) sur 9000.") != 1 {
		t.Errorf("journal : %+v", m.Journal)
	}
	if !reflect.DeepEqual(a.Flux, b.Flux) {
		t.Error("le jour de la date, la boutique reçoit de nouveau tout")
	}
}

// calme donne un catalogue avec l'avance des commandes, mais où aucune ne paraît.
func calme(avance int) Catalogue {
	return commander(essai, func(r *ReglesDesCommandes) { r.Intervalle, r.ChanceRival, r.Avance = 1_000_000, 0, avance })
}

// suivre livre une commande avec un atelier qui fait chaque jour ce que dit fait, en plus de ce qui attend le premier matin, et un rayon vide chaque matin. Elle rend ce qui part chaque jour pour la commande et
// pour la boutique, et le nombre de jours qui restaient quand elle est livrée, ou -1.
func suivre(c Catalogue, m Monde, maison string, attend int, fait func(jour int) int) (pris, rayon []int, avance int) {
	atelier, boutique := maison+"-atelier", maison+"-boutique"
	m.maison(maison).Tresorerie = Euros(900_000)
	for jour := range m.Commandes[0].Echeance - m.Jour {
		b := batiment(&m, atelier)
		b.Fait, b.Sortie.Quantite, attend = fait(jour), fait(jour)+attend, 0
		b.Sortie.Valeur, b.Sortie.Qualite = Centimes(b.Sortie.Quantite)*Euros(5), 0.5
		batiment(&m, boutique).Rayons[0].Quantite = 0
		m = Journee(c, m)
		x, recu := m.Commandes[0], 0
		for _, f := range m.maison(maison).Flux {
			if f.A == boutique {
				recu += f.Quantite
			}
		}
		pris, rayon = append(pris, x.Hier), append(rayon, recu)
		if x.Reste() == 0 {
			return pris, rayon, x.Echeance - 1 - m.Jour
		}
	}
	return pris, rayon, -1
}

func chaqueJour(n int) func(int) int { return func(int) int { return n } }

// Critère : 340 pains en 14 jours, et un atelier qui en fait 125. La commande en demande 25 par jour, un peu plus avec ses deux jours d'avance, et la boutique a le reste. Un
// concurrent suit les mêmes règles.
func TestUneCommandeLaisseDuStockAuxBoutiques(t *testing.T) {
	c := calme(2)
	for _, maison := range []string{"joueur", "brumeval"} {
		m := engager(vivre(NouveauMonde(c, carte, 1), 3), 340, 0)
		m.Commandes[0].Echeance, m.Commandes[0].Maison = m.Jour+15, maison
		pris, rayon, avance := suivre(c, m, maison, 0, chaqueJour(125))
		for jour, n := range pris {
			if n < 28 || n > 29 || rayon[jour] != 125-n {
				t.Errorf("%s, jour %d : %d pour la commande et %d pour la boutique", maison, jour, n, rayon[jour])
			}
		}
		if len(pris) != 12 || avance != 2 {
			t.Errorf("%s : livrée en %d jours, avec %d d'avance", maison, len(pris), avance)
		}
	}
}

// Critère : un atelier qui fait tout juste ce qu'il faut donne tout à la commande, et elle est livrée à temps. Ce qui attend en réserve ne part pas aux boutiques quand
// l'atelier est trop lent pour le refaire.
func TestUneCommandeJustePrendTout(t *testing.T) {
	c := calme(2)
	m := vivre(NouveauMonde(c, carte, 1), 3)
	pris, rayon, avance := suivre(c, engager(m, 14*125, m.Jour+15), "joueur", 0, chaqueJour(125))
	if avance != 0 || slices.Max(rayon) != 0 || slices.Min(pris) != 125 {
		t.Errorf("%d jours d'avance ; commande : %v ; boutique : %v", avance, pris, rayon)
	}
	// 400 en réserve, puis 10 par jour.
	if pris, _, avance := suivre(c, engager(m, 400+14*10, m.Jour+15), "joueur", 400, chaqueJour(10)); avance != 0 || pris[0] != 410 {
		t.Errorf("un atelier lent : %d jours d'avance, %v", avance, pris)
	}
}

// Critère : deux jours d'arrêt, n'importe quand, ne font pas manquer une commande qui suit son rythme, même si elle a besoin de tout l'atelier.
func TestUneCommandeSupporteDeuxJoursDePanne(t *testing.T) {
	m := vivre(NouveauMonde(calme(2), carte, 1), 3)
	manquees := 0
	for _, quantite := range []int{340, 12 * 125} {
		for panne := range 14 {
			fait := func(jour int) int {
				if jour == panne || jour == panne+1 {
					return 0
				}
				return 125
			}
			m := engager(m, quantite, m.Jour+15)
			if pris, _, avance := suivre(calme(2), m, "joueur", 0, fait); avance < 0 {
				t.Errorf("%d pains, panne au jour %d : manquée, %v", quantite, panne, pris)
			}
			if _, _, avance := suivre(calme(0), m, "joueur", 0, fait); avance < 0 {
				manquees++
			}
		}
	}
	if manquees == 0 {
		t.Error("sans avance, rien n'est manqué : l'essai ne prouve rien")
	}
}

// Critère : au plus vite, elle prend tout jusqu'à la dernière unité. Le joueur peut changer d'avis, mais seulement pour ses commandes à livrer.
func TestLivrerAuPlusVite(t *testing.T) {
	c := calme(2)
	m := engager(vivre(NouveauMonde(c, carte, 1), 3), 340, 20)
	parue := m.Commandes[0].Parue
	vite := reussir(t)(Presser(m, parue, true))
	if m.Commandes[0].Vite || !vite.Commandes[0].Vite || reussir(t)(Presser(vite, parue, false)).Commandes[0].Vite {
		t.Errorf("%+v, puis %+v", m.Commandes, vite.Commandes)
	}
	if pris, rayon, _ := suivre(c, vite, "joueur", 0, chaqueJour(125)); !slices.Equal(pris, []int{125, 125, 90}) || !slices.Equal(rayon, []int{0, 0, 35}) {
		t.Errorf("commande : %v ; boutique : %v", pris, rayon)
	}
	offre, rivale, reglee := m.Copie(), m.Copie(), m.Copie()
	offre.Commandes[0].Maison, rivale.Commandes[0].Maison, reglee.Commandes[0].Reglee = "", "brumeval", m.Jour
	for nom, m := range map[string]Monde{"une offre": offre, "celle d'un rival": rivale, "une commande payée": reglee} {
		if _, err := Presser(m, parue, true); !errors.Is(err, ErrLivraison) {
			t.Errorf("%s : %v", nom, err)
		}
	}
}

// De deux ateliers, chacun donne selon ce qu'il a : aucune boutique n'attend plus que les autres.
func TestDeuxAteliersSePartagentUneCommande(t *testing.T) {
	m := engager(vivre(NouveauMonde(calme(2), carte, 1), 3), 400, 0)
	m.Commandes[0].Echeance = m.Jour + 12 // dix parts égales
	a := m.maison("joueur")
	premier := *batiment(&m, "joueur-atelier")
	premier.Fait, premier.Sortie.Quantite = 100, 100
	second := premier
	second.Fait, second.Sortie.Quantite = 300, 300
	a.Batiments = []Batiment{premier, second}
	if m.honorer(calme(2), a); a.Batiments[0].Honore != 10 || a.Batiments[1].Honore != 30 || m.Commandes[0].Livre != 40 {
		t.Errorf("%d et %d, pour %+v", a.Batiments[0].Honore, a.Batiments[1].Honore, m.Commandes[0])
	}
}

// Les comptes d'une ville comptent ses commandes, et leur somme reste celle de la maison.
func TestUneCommandeEstDansLesComptesDeSaVille(t *testing.T) {
	m := creuser(NouveauMonde(fouille, deuxBassins(), 1), 3)
	m.Commandes = []Commande{{Ville: "est", Produit: "vaisselle", Quantite: 50, Prix: 800, Montant: 48_000, Penalite: 9_600, Echeance: 20, Maison: "joueur", Vite: true},
		{Ville: "ouest", Produit: "vaisselle", Quantite: 50_000, Prix: 800, Montant: 48_000_000, Penalite: 700, Echeance: m.Jour + 1, Maison: "joueur"}}
	m = creuser(m, 1)
	h := m.maison("joueur").Historique
	jour := h[len(h)-1]
	var ventes, depenses Centimes
	for _, v := range jour.Villes {
		ventes += v.Ventes
		depenses += v.Depenses
		attendu, penalite := Centimes(48_000), Centimes(0)
		if v.Ville == "ouest" {
			attendu, penalite = 0, 700
		}
		boutique, autres := batiment(&m, v.Ville+"-boutique"), Centimes(0)
		for _, nom := range []string{"-argile", "-gaz", "-ble", "-poterie", "-boutique"} {
			autres += batiment(&m, v.Ville+nom).Depenses
		}
		if v.Ventes-boutique.Ventes != attendu || v.Depenses-autres != penalite {
			t.Errorf("%s : %+v, dont %v en boutique", v.Ville, v, boutique.Ventes)
		}
	}
	if len(jour.Villes) != 2 || ventes != jour.Ventes || depenses != jour.Depenses {
		t.Errorf("les villes font %v et %v, la maison %v et %v", ventes, depenses, jour.Ventes, jour.Depenses)
	}
}

func TestSeulsLesAteliersDeLaVilleLivrent(t *testing.T) {
	m := creuser(NouveauMonde(fouille, deuxBassins(), 1), 3)
	batiment(&m, "est-poterie").Sortie.Quantite, batiment(&m, "ouest-poterie").Sortie.Quantite = 0, 300
	m.Commandes = []Commande{{Ville: "est", Produit: "vaisselle", Quantite: 200, Echeance: 20, Maison: "joueur"}}
	if m = creuser(m, 1); m.Commandes[0].Livre != 0 {
		t.Errorf("l'autre ville a livré : %+v", m.Commandes)
	}
}

func TestLeRythmeDeLaVeilleDitSiLaDateTient(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 3)
	reserver(&m, 200)
	batiment(&m, "joueur-atelier").Fait = 200
	m.maison("joueur").Tresorerie = Euros(900_000)
	// Dix jours avant la date : neuf livraisons, soit 200 en réserve et huit journées de travail.
	for quantite, suffit := range map[int]bool{1800: true, 1801: false} {
		m := engager(m, quantite, m.Jour+10)
		if p := m.Prevoir(essai, m.Commandes[0], "joueur"); p.Suffit != suffit || p.ParJour != 200 || p.Pleins != 500 || p.Jours != 9 || p.Voulu != (quantite+8)/9 {
			t.Errorf("%d pains : %+v", quantite, p)
		}
	}
	// Et cela se vérifie : au même rythme, la première est livrée, l'autre non.
	for quantite, livree := range map[int]int{1800: 1, 1801: 0} {
		m := engager(m, quantite, m.Jour+10)
		for range 10 {
			m = vivre(m, 1)
			reserver(&m, 200)
		}
		if citer(m, "commande livrée") != livree || citer(m, "commande manquée") != 1-livree {
			t.Errorf("%d pains : %+v", quantite, m.Journal)
		}
	}
	m = engager(m, 10, m.Jour+1)
	if p := m.Prevoir(essai, m.Commandes[0], "joueur"); p.Suffit || p.Jours != 0 || p.Voulu != 10 {
		t.Errorf("la veille de la date, plus rien ne part : %+v", p)
	}
}

// Jamais plus de trois offres, chacune pendant sept jours, et une seule commande d'un produit par ville.
func TestLesOffresAttendentSeptJours(t *testing.T) {
	c := commander(fouille, func(r *ReglesDesCommandes) { r.Intervalle = 1 })
	c.Fournisseurs = vendeurs.Fournisseurs
	m, vues := NouveauMonde(c, avecTerrains(), 3), map[int]int{}
	plein := false
	for range 400 {
		m = Journee(c, m)
		libres, prises := 0, map[lieu]bool{}
		for _, x := range m.Commandes {
			if x.Libre() {
				libres++
				vues[x.Parue]++
			}
			ici := lieu{x.Ville, x.Produit}
			if prises[ici] {
				t.Fatalf("jour %d : deux commandes de %v", m.Jour, ici)
			}
			prises[ici] = true
		}
		plein = plein || libres == c.Commandes.Offres
		if libres > c.Commandes.Offres {
			t.Fatalf("jour %d : %d offres", m.Jour, libres)
		}
	}
	for parue, jours := range vues {
		if jours != 7 && parue < m.Jour-7 {
			t.Errorf("l'offre du jour %d a duré %d jours", parue, jours)
		}
	}
	if !plein {
		t.Error("il n'y en a jamais eu trois : l'essai ne prouve rien")
	}
}

// avecTerrains donne trois terrains libres à chaque ville : de quoi ouvrir une chaîne de plus.
func avecTerrains() Carte {
	k := deuxBassins()
	for _, v := range []string{"est", "ouest"} {
		for _, n := range []string{"-a", "-b", "-c"} {
			k.Noeuds = append(k.Noeuds, Noeud{Id: v + n, Ville: v, Genre: Libre, AVendre: Euros(6_000)})
			k.Liens = append(k.Liens, Lien{v + n, v, 1})
		}
	}
	return k.Disposer()
}

func TestUneOffreSurTroisPorteSurUnProduitNouveau(t *testing.T) {
	c := commander(fouille, nil)
	c.Fournisseurs = vendeurs.Fournisseurs
	neuves, total := 0, 0
	for graine := range uint64(10) {
		m := NouveauMonde(c, avecTerrains(), graine)
		for range 200 {
			m = Journee(c, m)
			for _, x := range m.Commandes {
				if x.Parue != m.Jour {
					continue
				}
				total++
				plein := c.parAtelier(x.Produit) * c.Commandes.Duree
				if x.Quantite*100 > plein*60 || x.Quantite*100 < plein*29 {
					t.Errorf("%+v ne tient pas dans ce que fait un atelier", x)
				}
				delai := 7 + 12
				if x.Produit != "vaisselle" {
					neuves++
					delai += 10
				}
				if x.Echeance != x.Parue+delai || x.Montant != Centimes(x.Quantite)*x.Prix*120/100 || x.Penalite != x.Montant/5 {
					t.Errorf("%+v", x)
				}
			}
		}
	}
	if part := neuves * 100 / total; total < 200 || part < 25 || part > 45 {
		t.Errorf("%d offres sur %d, soit %d %%", neuves, total, part)
	}
}

// Une offre ne demande rien d'impossible : il faut la place d'ouvrir ce qui manque, et d'où tirer les matières.
func TestUneOffreNouvelleEstPossibleAOuvrir(t *testing.T) {
	demande := func(c Catalogue, k Carte) bool {
		m := NouveauMonde(c, k, 1)
		return slices.ContainsFunc(m.clientsPossibles(c, true), func(x Commande) bool { return x.Produit == "vaisselle" })
	}
	avec := vendeurs
	if demande(avec, carte) {
		t.Error("il n'y a aucun terrain où ouvrir une poterie")
	}
	k := carte
	k.Noeuds = append(slices.Clone(k.Noeuds), Noeud{Id: "quai", Genre: Libre, AVendre: Euros(6_000)})
	k.Liens = append(slices.Clone(k.Liens), Lien{"quai", "pres", 1})
	if k = k.Disposer(); !demande(avec, k) {
		t.Error("un terrain libre suffit : l'argile et le gaz s'achètent")
	}
	if demande(fouille, k) {
		t.Error("sans fournisseur ni gisement, la vaisselle est impossible")
	}
	if clients := NouveauMonde(avec, k, 1).clientsPossiblesDe(avec, false); !slices.Equal(clients, []string{"pres pain", "loin pain"}) {
		t.Errorf("ce que le joueur fait déjà : %v", clients)
	}
}

func (m Monde) clientsPossiblesDe(c Catalogue, neuf bool) (noms []string) {
	for _, x := range m.clientsPossibles(c, neuf) {
		noms = append(noms, x.Ville+" "+x.Produit)
	}
	return noms
}

func TestAccepterUneOffre(t *testing.T) {
	m := engager(NouveauMonde(essai, carte, 1), 300, 20)
	m.Commandes[0].Maison = ""
	apres, err := Accepter(essai, m, 1)
	if err != nil || apres.Commandes[0].Maison != "joueur" || !m.Commandes[0].Libre() {
		t.Errorf("%v, %+v ; avant : %+v", err, apres.Commandes, m.Commandes)
	}
	if _, err := Accepter(essai, apres, 1); !errors.Is(err, ErrCommande) {
		t.Errorf("acceptée deux fois : %v", err)
	}
	if _, err := Accepter(essai, m, 2); !errors.Is(err, ErrCommande) {
		t.Errorf("une offre qui n'existe pas : %v", err)
	}
	// Sans réponse, elle part d'elle-même, et ne coûte rien.
	if m = vivre(m, 6); len(m.Commandes) != 1 {
		t.Error("partie avant sept jours")
	}
	if m = vivre(m, 1); len(m.Commandes) != 0 {
		t.Errorf("toujours là : %+v", m.Commandes)
	}
}

func TestUnRivalPrendUneOffreLeQuatriemeJour(t *testing.T) {
	c := commander(essai, func(r *ReglesDesCommandes) { r.Intervalle, r.ChanceRival = 1_000_000, 100 })
	m := engager(NouveauMonde(c, carte, 1), 600, 20)
	m.Commandes[0].Maison = ""
	sansAtelier, tropGrosse := m.Copie(), m.Copie()
	sansAtelier.Commandes[0].Produit = "ble"
	tropGrosse.Commandes[0].Quantite = 20_000
	for range 2 {
		m = Journee(c, m)
	}
	if !m.Commandes[0].Libre() {
		t.Fatalf("prise le jour %d", m.Jour)
	}
	avant := m
	m = Journee(c, m)
	if m.Jour != 4 || m.Commandes[0].Maison != "brumeval" || citer(m, "Près : Régie Brumeval prend la commande, 600 unités (pain).") != 1 {
		t.Errorf("jour %d : %+v, %+v", m.Jour, m.Commandes, m.Journal)
	}
	if _, err := Accepter(c, m, 1); !errors.Is(err, ErrCommande) {
		t.Errorf("le joueur peut encore l'accepter : %v", err)
	}
	if prise, _ := Accepter(c, avant, 1); Journee(c, prise).Commandes[0].Maison != "joueur" {
		t.Error("le rival prend une commande déjà acceptée")
	}
	// Il suit les mêmes règles : il la livre, et il est payé.
	paye := false
	for m.Jour < 20 {
		m = Journee(c, m)
		paye = paye || slices.ContainsFunc(m.Commandes, func(x Commande) bool { return x.Reglee == m.Jour && x.Reste() == 0 })
	}
	if !paye || citer(m, "commande livrée") != 0 {
		t.Errorf("payé : %v ; ses livraisons restent son secret : %+v", paye, m.Journal)
	}
	for nom, m := range map[string]Monde{"un produit qu'il ne fait pas": sansAtelier, "plus qu'il ne peut faire": tropGrosse} {
		for range 5 {
			m = Journee(c, m)
			if !m.Commandes[0].Libre() {
				t.Errorf("il prend %s", nom)
				break
			}
		}
	}
}

// Les mêmes commandes les mêmes jours, sans toucher à la météo ni aux événements.
func TestLesCommandesOntLeurPropreHasard(t *testing.T) {
	c := commander(agite(fouille, 5), nil)
	vivre := func(c Catalogue, graine uint64) (Monde, []Commande) {
		m, toutes := NouveauMonde(c, deuxBassins(), graine), []Commande{}
		for range 200 {
			m = Journee(c, m)
			toutes = append(toutes, m.Commandes...)
			if i := slices.IndexFunc(m.Commandes, Commande.Libre); i >= 0 && m.Jour%10 == 0 {
				m, _ = Accepter(c, m, m.Commandes[i].Parue)
			}
		}
		return m, toutes
	}
	a, parues := vivre(c, 4)
	b, encore := vivre(c, 4)
	if !reflect.DeepEqual(a, b) || !reflect.DeepEqual(parues, encore) || len(parues) == 0 {
		t.Error("la même graine et les mêmes ordres donnent deux parties")
	}
	if _, autres := vivre(c, 5); reflect.DeepEqual(parues, autres) {
		t.Error("la graine ne change pas les commandes")
	}
	if calme, _ := vivre(agite(fouille, 5), 4); calme.Hasard != a.Hasard || calme.Sort != a.Sort || !reflect.DeepEqual(calme.Aleas, a.Aleas) {
		t.Error("les commandes changent la météo ou les événements")
	}
	ancienne := NouveauMonde(c, deuxBassins(), 4)
	neuve := ancienne.Copie()
	ancienne.SortCommandes = 0
	if ancienne.DonnerUnCarnet(); !reflect.DeepEqual(ancienne, neuve) {
		t.Error("une partie plus ancienne ne reçoit pas le hasard d'une neuve")
	}
}

func TestReglesDesCommandesRefusees(t *testing.T) {
	if err := commander(essai, nil).Verifier(); err != nil {
		t.Fatal(err)
	}
	for attendu, regler := range map[string]func(*ReglesDesCommandes){
		"il faut un intervalle":  func(r *ReglesDesCommandes) { r.Intervalle = 0 },
		"une durée d'au moins 2": func(r *ReglesDesCommandes) { r.Duree = 1 },
		"vont de 0 à 100":        func(r *ReglesDesCommandes) { r.Penalite = 101 },
		"l'avance est positive":  func(r *ReglesDesCommandes) { r.Avance = -1 },
		"que la durée":           func(r *ReglesDesCommandes) { r.Avance = 12 },
		"commence à 1":           func(r *ReglesDesCommandes) { r.JourRival = 0 },
		"un min d'au moins 1":    func(r *ReglesDesCommandes) { r.TailleMin = 61 },
		"n'aurait pas le temps":  func(r *ReglesDesCommandes) { r.TailleMax = 95 },
	} {
		if err := commander(essai, regler).Verifier(); err == nil || !strings.Contains(err.Error(), attendu) {
			t.Errorf("« %s » attendu, reçu : %v", attendu, err)
		}
	}
	c := commander(essai, func(r *ReglesDesCommandes) { r.Ouverture = 9 })
	c.Fournisseurs = vendeurs.Fournisseurs
	if err := c.Verifier(); err == nil || !strings.Contains(err.Error(), "au moins 10 jours") {
		t.Errorf("une ouverture plus courte qu'une importation : %v", err)
	}
}
