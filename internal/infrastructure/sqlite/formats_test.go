package sqlite

import (
	"encoding/json"
	"fmt"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"testing"
	"time"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
	"github.com/yroffin/archipel/internal/infrastructure/catalogue"
)

// mapTemoin est petite, et se sert de tout ce qu'une map peut contenir.
const mapTemoin = `
nom: Témoin
echelle: 50
objectif: { but: part_de_marche, produit: pain, part: 5, villes: 1, echeance: 30 }
maisons:
  - { id: moi, nom: Ma maison, joueur: true, tresorerie: 20000 }
  - { id: rival, nom: Les Frères Corbin, tresorerie: 40000, caractere: batisseur }
noeuds:
  - { id: port, genre: ville, nom: Le Port, habitants: 15000, position: [-10, 0] }
  - { id: ma-ferme, ville: port, genre: ferme, maison: moi, produit: ble }
  - { id: mon-atelier, ville: port, genre: atelier, maison: moi, produit: pain }
  - { id: ma-boutique, ville: port, genre: boutique, maison: moi, produit: pain, position: [0, 9] }
  - { id: mon-etable, ville: port, genre: ferme, maison: moi, produit: lait }
  - { id: ma-carriere, ville: port, genre: extraction, maison: moi, produit: argile, gisement: 30000 }
  - { id: puits, ville: port, genre: extraction, produit: gaz, a_vendre: 3200, gisement: 40000 }
  - { id: quai, ville: port, genre: libre, nom: Terrain du Quai, a_vendre: 2400 }
  - { id: bassin, ville: port, genre: libre, nom: Terrain du Bassin, a_vendre: 2400 }
  - { id: sa-ferme, ville: port, genre: ferme, maison: rival, produit: ble, niveau: 2 }
  - { id: son-atelier, ville: port, genre: atelier, maison: rival, produit: pain, niveau: 2 }
  - { id: sa-boutique, ville: port, genre: boutique, maison: rival, produits: [pain, fromage] }
  - { id: son-lait, ville: port, genre: ferme, maison: rival, produit: lait }
  - { id: sa-fromagerie, ville: port, genre: atelier, maison: rival, produit: fromage }
  - { id: phare, genre: ville, nom: Le Phare, habitants: 8000, apparait: 10, position: [10, 0], recoltes: { lait: 20 } }
  - { id: terrain, ville: phare, genre: boutique, produit: pain, apparait: 60, a_vendre: 2400 }
  - { id: jetee, ville: phare, genre: libre, nom: Terrain de la Jetée, apparait: 10, a_vendre: 2400 }
liens:
  - { de: ma-ferme, a: mon-atelier }
  - { de: mon-atelier, a: ma-boutique }
  - { de: ma-boutique, a: port, distance: 1 }
  - { de: quai, a: port, distance: 1 }
  - { de: bassin, a: port, distance: 1 }
  - { de: sa-ferme, a: son-atelier }
  - { de: son-atelier, a: sa-boutique }
  - { de: son-lait, a: sa-fromagerie }
  - { de: sa-fromagerie, a: sa-boutique }
  - { de: sa-boutique, a: port, distance: 2 }
  - { de: terrain, a: phare, distance: 1 }
  - { de: jetee, a: phare, distance: 1 }
fond:
  - [[-20, -10], [20, -10], [0, 20]]
relief: { altitudes: temoin-relief.png, image: temoin.jpg, cadre: [-20, -10, 20, 20], hauteur: 3 }
`

// Une partie de chaque format est gardée dans testdata/. Elles ne changent plus : ce sont celles des joueurs.
func TestLesPartiesDeChaqueFormatSontReprises(t *testing.T) {
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	actuelle := fmt.Sprintf("testdata/monde-format-%d.json", format)
	if _, err := os.Stat(actuelle); os.IsNotExist(err) {
		if os.Getenv("ECRIRE_FORMAT") == "" {
			t.Fatalf("il manque %s : lancer « make temoin »", actuelle)
		}
		ecrireTemoin(t, c, actuelle)
	}
	fichiers, err := filepath.Glob("testdata/monde-format-*.json")
	if err != nil || len(fichiers) < 2 {
		t.Fatalf("%v, %v", fichiers, err)
	}
	for _, fichier := range fichiers {
		t.Run(filepath.Base(fichier), func(t *testing.T) {
			var forme int
			if _, err := fmt.Sscanf(filepath.Base(fichier), "monde-format-%d.json", &forme); err != nil {
				t.Fatal(err)
			}
			texte, err := os.ReadFile(fichier)
			if err != nil {
				t.Fatal(err)
			}
			// Ce que toute partie doit retrouver, quel que soit son format.
			type bati struct {
				Id   string
				Prix domaine.Centimes
				// Avant les rayons, le stock d'une boutique était là.
				Genre   domaine.Genre
				Entrees []domaine.Stock
				Rayons  []domaine.Rayon
				Gros    domaine.EnGros
				Sortie  domaine.Stock
			}
			var avant struct {
				Jour    int
				Maisons []struct {
					Faillite   bool
					Tresorerie domaine.Centimes
					Emprunts   []domaine.Emprunt
					Batiments  []bati
				}
				Villes  []domaine.Ville
				Journal []domaine.Evenement
				Coupes  []domaine.Lien
				Carte   domaine.Carte
				// Ce qui est sorti du sol, sous un bâtiment ou sous un terrain revendu.
				Gisements []domaine.Gisement
				// L'atelier livré d'abord.
				Priorites []domaine.Lien
				// Ce qui est annoncé ou en cours.
				Aleas []domaine.Alea
				// Ce qui s'achète ailleurs.
				Achats []domaine.Achat
				// Les offres et les commandes acceptées.
				Commandes []domaine.Commande
				// Les routes et ce qu'elles portent.
				Trajets []domaine.Trajet
				// Ce qui se vend d'une maison à l'autre.
				Negoces []domaine.Negoce
				// Comment l'objectif a fini.
				Issue domaine.Issue
				// Ceux dont une maison a choisi la place.
				Poses []domaine.Pose
				// Les maisons en bourse, et à qui elles sont.
				Cotations []domaine.Cotation
			}
			if err := json.Unmarshal(texte, &avant); err != nil || avant.Jour < 2 || len(avant.Maisons) == 0 {
				t.Fatalf("témoin illisible : %+v, %v", avant, err)
			}
			d := ouvrir(t, filepath.Join(t.TempDir(), "partie.db"))
			defer d.Fermer()
			if _, err := d.base.Exec("INSERT INTO partie (id, format, monde) VALUES (1, ?, ?)", forme, string(texte)); err != nil {
				t.Fatal(err)
			}
			v, err := application.Reveiller(t.Context(), d, c, catalogue.Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}, func() uint64 { return 1 })
			if err != nil {
				t.Fatal(err)
			}
			etats, arreter := v.Suivre("port")
			defer arreter()
			e := <-etats
			if forme < 7 { // l'argent a changé d'échelle
				for i := range avant.Maisons {
					a := &avant.Maisons[i]
					reduire(&a.Tresorerie)
					for j := range a.Batiments {
						reduire(&a.Batiments[j].Prix)
					}
				}
			}
			auPhare := func(id string) bool {
				return avant.Carte.Noeud(id).Ville == "phare" || slices.ContainsFunc(avant.Poses, func(p domaine.Pose) bool { return p.Id == id && p.Ville == "phare" })
			}
			batis := map[string]bool{}
			for _, a := range avant.Maisons {
				for _, b := range a.Batiments {
					batis[b.Id] = true
				}
			}
			for i := range avant.Maisons { // la page ne regarde que le port
				avant.Maisons[i].Batiments = slices.DeleteFunc(avant.Maisons[i].Batiments, func(b bati) bool { return auPhare(b.Id) })
			}
			if moi := e.Maisons[0]; e.Jour != avant.Jour || moi.Comptes.Tresorerie != avant.Maisons[0].Tresorerie || len(moi.Batiments) != len(avant.Maisons[0].Batiments) {
				t.Errorf("jour %d, %+v ; attendu : %+v", e.Jour, moi, avant)
			}
			for i, maison := range avant.Maisons {
				for j, b := range maison.Batiments {
					attendus := b.Rayons
					if forme < 7 && b.Genre == domaine.Boutique {
						attendus = []domaine.Rayon{{Stock: b.Entrees[0], Prix: b.Prix}}
					}
					lu := e.Maisons[i].Batiments[j]
					if len(lu.Rayons) != len(attendus) {
						t.Fatalf("%s : %d rayons, attendu %d", b.Id, len(lu.Rayons), len(attendus))
					}
					for k, r := range attendus {
						if lu.Rayons[k].Id != r.Produit || lu.Rayons[k].Prix != r.Prix {
							t.Errorf("%s vend %s à %s ; attendu : %s à %s", b.Id, lu.Rayons[k].Id, lu.Rayons[k].Prix, r.Produit, r.Prix)
						}
						if lu.Details != nil && lu.Details.Stocks[k].Quantite != r.Quantite {
							t.Errorf("%s a %d en stock ; attendu : %d", b.Id, lu.Details.Stocks[k].Quantite, r.Quantite)
						}
					}
				}
			}
			// Chaque bâtiment garde sa place. Sur une map à deux niveaux, les terrains sans gisement ne se vendent plus, et leur sol est libre.
			for i, maison := range avant.Maisons {
				for j, b := range maison.Batiments {
					ou := avant.Carte.Noeud(b.Id).Place
					if k := slices.IndexFunc(avant.Poses, func(p domaine.Pose) bool { return p.Id == b.Id }); k >= 0 {
						ou = &avant.Poses[k].Place
					}
					if lu := e.Maisons[i].Batiments[j]; ou != nil && (lu.X != ou.X || lu.Z != ou.Z) {
						t.Errorf("%s a bougé : %v, %v ; attendu : %+v", b.Id, lu.X, lu.Z, *ou)
					}
				}
			}
			liberes := 0
			if avant.Carte.DeuxNiveaux() {
				if e.Placement == nil || slices.ContainsFunc(e.Terrains, func(x application.VueTerrain) bool { return x.Genre != domaine.Extraction }) {
					t.Errorf("format %d : %+v à vendre, placement %+v", forme, e.Terrains, e.Placement)
				}
				for _, n := range avant.Carte.Noeuds {
					if n.Genre == domaine.CentreVille || n.Genre == domaine.Extraction || n.AVendre == 0 || n.Place == nil || !slices.ContainsFunc(avant.Villes, func(v domaine.Ville) bool { return v.Id == n.Ville }) {
						continue
					}
					var refus []string
					for genre, produit := range map[domaine.Genre]string{domaine.Boutique: "pain", domaine.Atelier: "pain", domaine.Ferme: "ble"} {
						place, err := v.JugerPlace(n.Ville, genre, []string{produit}, *n.Place)
						if err != nil {
							t.Fatal(err)
						}
						if place.Refus == domaine.ErrArgent.Error() { // la place est bonne, la caisse ne l'est pas
							place.Refus = ""
						}
						refus = append(refus, place.Refus)
					}
					// Un terrain de ces petites villes peut être au-delà de la campagne : le sol n'y sert plus à personne.
					if libre, dehors := slices.Contains(refus, ""), slices.Contains(refus, domaine.ErrHorsVille.Error()); !dehors && libre == batis[n.Id] {
						t.Errorf("format %d : le sol de %s, bâti : %v : %q", forme, n.Id, batis[n.Id], refus)
					} else if libre {
						liberes++
					}
				}
			}
			if avant.Carte.DeuxNiveaux() && avant.Jour > 10 && liberes == 0 {
				t.Errorf("format %d : aucun terrain n'a rendu son sol", forme)
			}
			if (forme >= 25) != (len(avant.Poses) > 0) {
				t.Errorf("format %d : bâtiments posés : %+v", forme, avant.Poses)
			}
			for _, l := range avant.Coupes {
				if slices.ContainsFunc(e.Liens, func(x application.VueLien) bool { return x.De == l.De && x.A == l.A }) {
					t.Errorf("le lien coupé %v s'est rouvert", l)
				}
			}
			if forme >= 8 && len(avant.Coupes) == 0 {
				t.Error("le témoin n'a pas de lien coupé")
			}
			for _, g := range avant.Gisements {
				lu := -1
				for _, b := range e.Maisons[0].Batiments {
					if b.Id == g.Noeud {
						lu = *b.Details.Gisement.Reste
					}
				}
				for _, x := range e.Terrains {
					if x.Id == g.Noeud {
						lu = *x.Gisement.Reste
					}
				}
				if attendu := avant.Carte.Noeud(g.Noeud).Gisement*c.Gisements.Richesse/100 - g.Extrait; lu != attendu {
					t.Errorf("%s : il reste %d, attendu %d", g.Noeud, lu, attendu)
				}
			}
			for _, l := range avant.Priorites {
				if !slices.ContainsFunc(e.Maisons[0].Batiments, func(b application.VueBatiment) bool {
					return b.Id == l.De && slices.ContainsFunc(b.Details.Priorites, func(p application.VuePriorite) bool { return p.Atelier == l.A && p.Premier })
				}) {
					t.Errorf("la priorité %v est perdue", l)
				}
			}
			if forme >= 10 && len(avant.Priorites) == 0 {
				t.Error("le témoin n'a pas de priorité")
			}
			if forme >= 9 && len(avant.Gisements) < 2 {
				t.Error("le témoin n'a pas de gisement entamé")
			}
			if forme >= 11 && (len(avant.Aleas) == 0 || len(e.Evenements) != len(avant.Aleas)) {
				t.Errorf("%d événements repris sur %d", len(e.Evenements), len(avant.Aleas))
			}
			repris, enRoute := 0, 0
			for _, b := range e.Maisons[0].Batiments {
				for _, m := range b.Details.Matieres {
					repris += len(m.Achats)
					for _, a := range m.Achats {
						enRoute += a.EnRoute
						if a.Voie == domaine.Contrat && a.Reconduit != (forme >= 27) {
							t.Errorf("format %d : contrat reconduit : %v", forme, a.Reconduit)
						}
					}
				}
			}
			if attendu := len(avant.Achats); repris != attendu || (forme >= 12 && (attendu != 2 || enRoute == 0)) {
				t.Errorf("%d achats repris sur %d, %d en route", repris, attendu, enRoute)
			}
			reprises, entamees := 0, 0
			for _, x := range avant.Commandes {
				if slices.ContainsFunc(e.Commandes, func(y application.VueCommande) bool {
					return y.Numero == x.Parue && y.Livre == x.Livre && y.Acceptee == !x.Libre() && y.Montant == x.Montant && y.Vite == x.Vite
				}) {
					reprises++
				}
				if enCours(x) {
					entamees++
				}
			}
			if (forme >= 24) != slices.ContainsFunc(avant.Commandes, func(x domaine.Commande) bool { return x.Vite }) {
				t.Errorf("format %d : livrées au plus vite : %+v", forme, avant.Commandes)
			}
			if reprises != len(avant.Commandes) || (forme >= 13 && entamees == 0) {
				t.Errorf("%d commandes reprises, dont %d entamées ; attendu : %+v", reprises, entamees, avant.Commandes)
			}
			emprunts := e.Banque.Emprunts
			if attendus := avant.Maisons[0].Emprunts; len(emprunts) != len(attendus) || (forme >= 15 && (len(attendus) != 1 || attendus[0].Payees == 0 || emprunts[0].Reste != attendus[0].Reste ||
				emprunts[0].Payees != attendus[0].Payees || emprunts[0].Mensualite != attendus[0].Mensualite)) {
				t.Errorf("emprunts repris : %+v ; attendu : %+v", emprunts, attendus)
			}
			if attendues := avant.Trajets; len(e.Routes) != len(attendues) || (forme >= 16 && (len(attendues) != 1 || attendues[0].Attendu() == 0 || e.Routes[0].EnRoute != attendues[0].Attendu() ||
				e.Routes[0].ParJour != attendues[0].ParJour || e.Routes[0].Km != attendues[0].Km)) {
				t.Errorf("routes reprises : %+v ; attendu : %+v", e.Routes, attendues)
			}
			// Les routes d'avant le format 22 étaient toutes au joueur, et ses concurrents n'avaient pas de caractère.
			relue, _, err := d.Charger(t.Context())
			if err != nil {
				t.Fatal(err)
			}
			if n := len(relue.TrajetsDe(relue.Maisons[0].Id)); n != len(e.Routes) {
				t.Errorf("format %d : %d routes au joueur", forme, n)
			}
			if x := relue.Carte.Maisons; (forme >= 22) != (len(x) > 1 && x[1].Caractere == domaine.Batisseur) {
				t.Errorf("format %d : maisons %+v", forme, x)
			}
			// Le coût d'un atelier se détaille quel que soit son format. Avant le 18, ce qui était en réserve compte en une étape.
			detailles, ateliers := 0, 0
			for i, b := range e.Maisons[0].Batiments {
				if b.Genre != domaine.Atelier {
					continue
				}
				ateliers++
				total := domaine.Centimes(0)
				for _, x := range b.Details.Revient.Etapes {
					total += x.Cout
				}
				if total != b.Details.Revient.Total {
					t.Errorf("%s : les étapes font %v, le total %v", b.Id, total, b.Details.Revient.Total)
				}
				if len(avant.Maisons[0].Batiments[i].Sortie.Etapes) > 1 && len(b.Details.Revient.Etapes) > 1 {
					detailles++
				}
			}
			enAttente := slices.ContainsFunc(avant.Villes, func(v domaine.Ville) bool {
				return slices.ContainsFunc(v.Routes, func(r domaine.Route) bool { return r.Attente != 0 })
			})
			if ateliers == 0 || (forme >= 18) != (detailles > 0) || (forme >= 18) != enAttente {
				t.Errorf("%d ateliers sur %d détaillés, des clients en attente : %v", detailles, ateliers, enAttente)
			}
			fournisseurs, offerts := 0, 0
			for i, b := range e.Maisons[0].Batiments {
				for _, f := range b.Details.Fournisseurs {
					if slices.ContainsFunc(avant.Negoces, func(x domaine.Negoce) bool {
						return x.De == f.Offre.Batiment && x.A == b.Id && x.ParJour == f.ParJour && x.Recu == f.Recu
					}) {
						fournisseurs++
					}
				}
				if prix := avant.Maisons[0].Batiments[i].Gros.Prix; prix > 0 && b.Details.EnGros.Prix == prix {
					offerts++
				}
			}
			if forme >= 17 && (fournisseurs == 0 || offerts == 0) || forme < 17 && len(avant.Negoces) > 0 {
				t.Errorf("format %d : %d fournisseurs en gros, %d offres ; attendu : %+v", forme, fournisseurs, offerts, avant.Negoces)
			}
			// Une partie d'avant les objectifs reste libre. Le bilan que le joueur a fermé ne revient pas.
			if o := e.Objectif; (o != nil) != (forme >= 19) {
				t.Errorf("format %d : objectif %+v", forme, o)
			} else if o != nil && (o.Issue == nil || o.Issue.Bilan || !o.Issue.Gagnee || o.Issue.Jour != avant.Issue.Jour || o.Fait != avant.Issue.Fait || o.Voulu != 1) {
				t.Errorf("objectif repris : %+v, %+v ; attendu : %+v", o, o.Issue, avant.Issue)
			}
			// Une partie d'avant la bourse : les concurrents y arrivent à la reprise, et publieront une fois leur démarrage et une période passés.
			b := v.VoirBourse(0)
			cotees := slices.DeleteFunc(slices.Clone(b.Maisons), func(x application.VueCotee) bool { return x.Vous })
			if forme < 20 {
				attendues := 0
				for _, a := range avant.Maisons[1:] { // le joueur est le premier, et une maison en faillite ne sera jamais cotée
					if !a.Faillite {
						attendues++
					}
				}
				if len(cotees) != 0 || b.Portefeuille.Actions != 0 || len(b.Avenir) != attendues || (attendues > 0 && b.Avenir[0].Jour != avant.Jour+c.Bourse.Demarrage+c.Bourse.Publication) {
					t.Errorf("format %d : %+v", forme, b)
				}
			} else {
				if len(cotees) != 1 || len(avant.Cotations) != len(b.Maisons) {
					t.Fatalf("la bourse a changé : %+v ; attendu : %+v", b.Maisons, avant.Cotations)
				}
				x, lue := avant.Cotations[0], cotees[0]
				if p := x.Porteur("moi"); p.Actions != 50 || p.Dividendes == 0 || lue.Joueur.Actions != p.Actions || lue.Valeur != x.Valeur || len(lue.Courbe) != len(x.Cours) ||
					len(lue.Resultats) != len(x.Publications) || b.Portefeuille.Paye != p.Paye || b.Portefeuille.Dividendes != p.Dividendes {
					t.Errorf("la bourse a changé : %+v ; attendu : %+v", lue, x)
				}
				// Avant le format 23, le nombre d'actions ne se gardait pas avec chaque cours et chaque dividende.
				for i, y := range x.Cours {
					if lue.Courbe[i].Cours != x.ParAction(y.Valeur) {
						t.Errorf("le cours du jour %d a changé : %v ; attendu : %v", y.Jour, lue.Courbe[i].Cours, x.ParAction(y.Valeur))
					}
				}
				for i, y := range x.Publications {
					if lue.Resultats[i].Dividende != x.ParAction(y.Dividende) {
						t.Errorf("le dividende du jour %d a changé : %v ; attendu : %v", y.Jour, lue.Resultats[i].Dividende, x.ParAction(y.Dividende))
					}
				}
			}
			// Une partie d'avant l'entrée du joueur en bourse : il a toute sa maison, et rien n'est décidé pour lui.
			if forme < 23 {
				if p := b.Vous; p.Entree == nil || !p.Abri || p.Menace != nil || len(p.Partages) != 0 || e.Acquereur != "" {
					t.Errorf("format %d : %+v", forme, p)
				}
			} else {
				x, lue := avant.Cotations[1], b.Maisons[0]
				p := x.Partages[len(x.Partages)-1]
				if x.Maison != "moi" || x.Actions != 124_000 || x.Fondateur != 100_000 || x.Apport <= 0 || len(x.Porteurs) != 1 || len(x.Publications) != 2 || x.Dividende != 40 {
					t.Fatalf("le témoin ne se sert pas de sa bourse : %+v", x)
				}
				if !lue.Vous || lue.Actions != x.Actions || lue.Fondateur.Actions != x.Fondateur || lue.Autres[0].Part.Actions != x.Porteurs[0].Actions || lue.Versement != x.Dividende ||
					b.Vous.Emission != x.Emission+c.Bourse.Publication || len(b.Vous.Partages) != len(x.Partages) || p.Fondateur != x.Fondateur || b.Vous.Menace.Nom != "Les Frères Corbin" {
					t.Errorf("la maison du joueur a changé : %+v, %+v ; attendu : %+v", lue, b.Vous, x)
				}
			}
			// Une partie d'avant la publicité : chaque maison est connue là où elle vend, et nulle part ailleurs.
			vues := e.Villes[0].Notorietes
			if forme < 21 {
				for i, x := range avant.Maisons {
					vend := !x.Faillite && slices.ContainsFunc(x.Batiments, func(b bati) bool { return b.Genre == domaine.Boutique })
					connue := slices.ContainsFunc(vues, func(n application.VueNotoriete) bool { return n.Teinte == application.Teintes[i] && n.Part > 0 })
					if vend != connue {
						t.Errorf("format %d, maison %d : vend %v, connue %v (%+v)", forme, i, vend, connue, vues)
					}
				}
			} else if n, p := avant.Villes[0].Notoriete("moi"), e.Villes[0].Publicite; n.Budget != domaine.Euros(25) || p == nil || p.Budget != n.Budget || vues[0].Part != n.Part ||
				vues[1].Part != avant.Villes[0].Notoriete("rival").Part {
				t.Errorf("la notoriété a changé : %+v, %+v ; attendu : %+v", vues, p, avant.Villes[0].Notorietes)
			}
			slices.Reverse(avant.Journal) // la page lit le plus récent d'abord
			if !slices.Equal(e.Journal, avant.Journal) {
				t.Errorf("le journal a changé : %+v ; attendu : %+v", e.Journal, avant.Journal)
			}
			historique := len(e.Maisons[0].Comptes.Bilan.Caisses)
			if avant := forme < 6; avant != (historique == 0) {
				t.Errorf("format %d : %d jours d'historique", forme, historique)
			}
			// Les résultats par produit d'avant le format 14 ne s'inventent pas.
			bilan, compte := e.Maisons[0].Comptes.Bilan, forme >= 14
			if compte != (bilan.ParProduit.Jours > 0) || compte != (bilan.ParProduit.Jours == bilan.Jours && len(bilan.ParProduit.Produits) > 0) && historique > 0 {
				t.Errorf("format %d : %d jours par produit sur %d", forme, bilan.ParProduit.Jours, bilan.Jours)
			}
			// Et elle continue.
			if err := v.ChangerVitesse(1); err != nil {
				t.Fatal(err)
			}
			debut := time.Date(2027, 1, 1, 12, 0, 0, 0, time.UTC)
			v.Avancer(debut)
			v.Avancer(debut.Add(application.JourDure))
			if e = <-etats; e.Jour != avant.Jour+1 || e.Maisons[0].Comptes.Ventes == 0 || len(e.Maisons[0].Comptes.Bilan.Caisses) != historique+1 {
				t.Errorf("le lendemain : jour %d, %+v", e.Jour, e.Maisons[0].Comptes)
			}
			repriseDite := e.Maisons[0].Comptes.Bilan.ParProduit.Depuis
			if p := e.Maisons[0].Comptes.Bilan.ParProduit; len(p.Produits) == 0 || (repriseDite != nil) != (!compte && historique > 0) || (repriseDite != nil && (*repriseDite != e.Jour || p.Jours != 1)) {
				t.Errorf("le lendemain, par produit : %+v", p)
			}
			if forme >= 23 {
				return
			}
			if err := v.EntrerEnBourse(); err != nil {
				t.Fatal(err)
			}
			if x := v.VoirBourse(0).Maisons[0]; !x.Vous || x.Fondateur.Part != 100 || x.Fondateur.Actions != x.Actions || x.Cours <= 0 {
				t.Errorf("format %d : le joueur n'a pas toute sa maison : %+v", forme, x)
			}
		})
	}
}

func ecrireTemoin(t *testing.T, c domaine.Catalogue, fichier string) {
	t.Helper()
	k, err := catalogue.LireCarte([]byte(mapTemoin), "temoin", c)
	if err != nil {
		t.Fatal(err)
	}
	c.Intervalle = 5 // il y en a toujours un d'annoncé ou en cours
	c.Commandes.Intervalle, c.Commandes.ChanceRival = 2, 0
	c.Bourse.Demarrage, c.Bourse.Publication = 0, 16 // le concurrent est coté, puis verse un dividende, et le joueur après lui
	c.Caracteres = slices.Clone(c.Caracteres)
	for i := range c.Caracteres {
		c.Caracteres[i].Rythme = 41 // il publie un résultat avant de dépenser, et pose un bâtiment avant la fin
	}
	m := domaine.NouveauMonde(c, k, 7)
	// Le joueur se sert de tout ce qui change le graphe.
	posees := map[string]string{}
	poser := func(ville string, genre domaine.Genre, produit string, x, z float64) (domaine.Monde, error) {
		apres, err := domaine.Poser(c, m, ville, genre, []string{produit}, domaine.Place{X: x, Z: z})
		if err == nil {
			posees[produit] = apres.Poses[len(apres.Poses)-1].Id
		}
		return apres, err
	}
	for jour := range 42 {
		switch jour {
		case 5:
			m, err = poser("port", domaine.Atelier, "brioche", -18, 6)
		case 6:
			m, err = domaine.AjouterRayon(c, m, "ma-boutique", "brioche")
		case 3:
			m, err = domaine.Continuer(m)
		case 4:
			m, err = domaine.Emprunter(c, m, domaine.Euros(2_000), 1)
		case 21:
			m, err = domaine.Promouvoir(c, m, "port", domaine.Euros(25))
		case 10:
			m, err = domaine.Acheter(c, m, "puits")
		case 20:
			m, err = domaine.Revendre(c, m, "puits")
		case 25:
			m, err = domaine.Relier(m, "ma-ferme", posees["brioche"], false)
		case 26:
			m, err = poser("port", domaine.Atelier, "pain", -18, -6)
		case 27:
			m, err = domaine.Prioriser(m, "ma-ferme", posees["pain"])
		case 30:
			m, err = domaine.Revendre(c, m, "mon-etable")
		case 22:
			m, err = domaine.Echanger(c, m, "rival", 50)
		case 14:
			m, err = domaine.EntrerEnBourse(c, m)
		case 16:
			m, err = domaine.Echanger(c, m, "moi", -15_000) // avant le jour où le concurrent décide
		case 32:
			m, err = domaine.FixerDividende(c, m, "moi", 40)
		case 33:
			m, err = domaine.Echanger(c, m, "moi", -10_000)
		case 34:
			m, err = domaine.Echanger(c, m, "moi", 1_000)
		case 24:
			m, err = domaine.Fournir(c, m, "mon-atelier", "ble", domaine.Importation, 300)
		case 35:
			m, err = domaine.ChangerProduit(c, m, posees["brioche"], "fromage")
		case 36:
			m, err = domaine.Fournir(c, m, "mon-atelier", "ble", domaine.Contrat, 50)
		case 28:
			m, err = poser("phare", domaine.Atelier, "vaisselle", 15, 0)
		case 29:
			m, err = domaine.Expedier(c, m, "ma-carriere", posees["vaisselle"], 30)
		case 31:
			m, err = poser("port", domaine.Boutique, "pain", -9, 11)
		case 38:
			m, err = domaine.VendreEnGros(c, m, "ma-ferme", 60)
			for _, o := range m.OffresEnGros("port") {
				for _, b := range m.Maisons[0].Batiments {
					if x, refus := domaine.SeFournir(c, m, o.Batiment.Id, b.Id, 40); refus == nil {
						m = x
					}
				}
			}
		case 40, 41: // avant que le concurrent ne les prenne
			for _, x := range m.Commandes {
				if x.Maison == "" && err == nil {
					if m, err = domaine.Accepter(c, m, x.Parue); err == nil && jour == 40 {
						m, err = domaine.Presser(m, x.Parue, true)
					}
				}
			}
		}
		if err != nil {
			t.Fatal(err)
		}
		m = domaine.Journee(c, m)
	}
	texte, err := json.MarshalIndent(m, "", " ")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.WriteFile(fichier, append(texte, '\n'), 0o644); err != nil {
		t.Fatal(err)
	}
}
