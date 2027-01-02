package api

import (
	"bufio"
	"context"
	"encoding/json"
	"io"
	"io/fs"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"testing/fstest"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
	"github.com/yroffin/archipel/internal/infrastructure/catalogue"
)

type oubli struct{}

func (oubli) Charger(context.Context) (m domaine.Monde, trouve bool, err error) { return }
func (oubli) Sauver(context.Context, domaine.Monde) error                       { return nil }

func serveur(t *testing.T) *httptest.Server {
	t.Helper()
	c, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		t.Fatal(err)
	}
	maps := catalogue.Cartes{Produits: c, Dossiers: []fs.FS{cartes.Fichiers}}
	monde, err := application.Reveiller(t.Context(), oubli{}, c, maps, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	s := httptest.NewServer(Routes(monde, maps.Image, fstest.MapFS{"index.html": {Data: []byte("le jeu")}}))
	t.Cleanup(s.Close)
	return s
}

func envoyer(t *testing.T, s *httptest.Server, chemin, corps, origine string) int {
	t.Helper()
	r, _ := http.NewRequest("POST", s.URL+chemin, strings.NewReader(corps))
	if origine != "" {
		r.Header.Set("Origin", origine)
	}
	reponse, err := s.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	reponse.Body.Close()
	return reponse.StatusCode
}

func TestUnOrdreArriveParLeDirect(t *testing.T) {
	s := serveur(t)
	r, _ := http.NewRequestWithContext(t.Context(), "GET", s.URL+"/api/direct", nil)
	reponse, err := s.Client().Do(r)
	if err != nil {
		t.Fatal(err)
	}
	defer reponse.Body.Close()
	lignes := bufio.NewScanner(reponse.Body)
	lignes.Buffer(nil, 1<<20)
	prix := func() domaine.Centimes {
		for lignes.Scan() {
			if texte, oui := strings.CutPrefix(lignes.Text(), "data: "); oui {
				var e application.Etat
				if err := json.Unmarshal([]byte(texte), &e); err != nil {
					t.Fatal(err)
				}
				return e.Maisons[0].Batiments[2].Rayons[0].Prix
			}
		}
		t.Fatal("le direct s'est arrêté")
		return 0
	}
	if p := prix(); p != 160 {
		t.Errorf("prix de départ : %v", p)
	}
	if code := envoyer(t, s, "/api/prix", `{"batiment":"joueur-boutique","produit":"pain","prix":150}`, ""); code != http.StatusNoContent {
		t.Fatalf("code %d", code)
	}
	if p := prix(); p != 150 {
		t.Errorf("prix reçu : %v", p)
	}
}

func TestDemandesRefusees(t *testing.T) {
	s := serveur(t)
	for _, cas := range []struct {
		chemin, corps, origine string
		code                   int
	}{
		{"/api/prix", `{"batiment":"joueur-boutique","produit":"pain","prix":-1}`, "", http.StatusConflict},
		{"/api/prix", `{"batiment":"joueur-boutique","produit":"vin","prix":150}`, "", http.StatusConflict},
		{"/api/prix", `du bruit`, "", http.StatusBadRequest},
		{"/api/vitesse", `{"vitesse":3}`, "", http.StatusConflict},
		{"/api/travaux", `{"batiment":"brumeval-ferme"}`, "", http.StatusConflict},
		{"/api/recommencer", `{"carte":"lune"}`, "", http.StatusConflict},
		{"/api/suite", `{}`, "", http.StatusConflict}, // une partie libre n'a pas de bilan
		{"/api/achat", `{"noeud":"port-sauge"}`, "", http.StatusConflict},
		{"/api/construction", `{"noeud":"boutique-lanterne","genre":"ferme","produits":["pain"]}`, "", http.StatusConflict},
		{"/api/construction", `{"noeud":"terrain-quai","genre":"atelier","produits":["pain","fromage"]}`, "", http.StatusConflict},
		{"/api/construction", `{"noeud":"terrain-quai","genre":"boutique","produits":["pain","fromage"]}`, "", http.StatusNoContent},
		{"/api/lien", `{"de":"joueur-boutique","a":"joueur-ferme","ouvert":true}`, "", http.StatusConflict},
		{"/api/lien", `{"de":"joueur-ferme","a":"joueur-atelier","ouvert":false}`, "", http.StatusNoContent},
		{"/api/priorite", `{"de":"joueur-ferme","a":"brumeval-atelier"}`, "", http.StatusConflict},
		{"/api/priorite", `{"de":"joueur-ferme","a":""}`, "", http.StatusNoContent},
		{"/api/produit", `{"batiment":"joueur-ferme","produit":"pain"}`, "", http.StatusConflict},
		{"/api/produit", `{"batiment":"joueur-ferme","produit":"lait"}`, "", http.StatusNoContent},
		{"/api/rayon", `{"batiment":"joueur-boutique","produit":"pain","ouvert":false}`, "", http.StatusConflict},
		{"/api/rayon", `{"batiment":"joueur-boutique","produit":"vin","ouvert":true}`, "", http.StatusNoContent},
		{"/api/fourniture", `{"batiment":"joueur-ferme","produit":"ble","voie":"contrat","parJour":10}`, "", http.StatusConflict},
		{"/api/fourniture", `{"batiment":"joueur-atelier","produit":"ble","voie":"contrat","parJour":999999}`, "", http.StatusConflict},
		{"/api/fourniture", `{"batiment":"joueur-atelier","produit":"ble","voie":"contrat","parJour":10}`, "", http.StatusNoContent},
		{"/api/fourniture", `{"batiment":"joueur-atelier","produit":"ble","voie":"importation","parJour":10}`, "", http.StatusNoContent},
		{"/api/reconduction", `{"batiment":"joueur-atelier","produit":"ble","reconduit":false}`, "", http.StatusNoContent},
		{"/api/reconduction", `{"batiment":"joueur-atelier","produit":"ble","reconduit":true}`, "", http.StatusNoContent},
		{"/api/reconduction", `{"batiment":"joueur-atelier","produit":"lait","reconduit":true}`, "", http.StatusConflict},
		{"/api/commande", `{"numero":1}`, "", http.StatusConflict},
		{"/api/rythme", `{"numero":1,"vite":true}`, "", http.StatusConflict},
		{"/api/emprunt", `{"montant":99000000,"ans":1}`, "", http.StatusConflict},
		{"/api/emprunt", `{"montant":100000,"ans":3}`, "", http.StatusConflict},
		{"/api/emprunt", `{"montant":100000,"ans":1}`, "", http.StatusNoContent},
		{"/api/actions", `{"maison":"brumeval","actions":10}`, "", http.StatusConflict}, // pas avant sa première publication
		{"/api/actions", `{"maison":"brumeval"`, "", http.StatusBadRequest},
		{"/api/actions", `{"maison":"joueur","actions":-100}`, "", http.StatusConflict}, // pas avant d'y être
		{"/api/dividende", `{"maison":"joueur","pourcentage":10}`, "", http.StatusConflict},
		{"/api/entree", `{"cours":5}`, "", http.StatusBadRequest},
		{"/api/entree", `{}`, "", http.StatusNoContent},
		{"/api/entree", `{}`, "", http.StatusConflict}, // une seule fois
		{"/api/actions", `{"maison":"joueur","actions":-100}`, "", http.StatusNoContent},
		{"/api/dividende", `{"maison":"joueur","pourcentage":101}`, "", http.StatusConflict},
		{"/api/dividende", `{"maison":"joueur","pourcentage":10}`, "", http.StatusNoContent},
		{"/api/dividende", `{"maison":"brumeval","pourcentage":10}`, "", http.StatusConflict}, // ce n'est pas sa filiale
		{"/api/fondateur", `{"maison":"brumeval","actions":10}`, "", http.StatusConflict},
		{"/api/absorption", `{"maison":"brumeval"}`, "", http.StatusConflict},
		{"/api/publicite", `{"ville":"lune","budget":100}`, "", http.StatusConflict},
		{"/api/publicite", `{"ville":"port-sauge","budget":-1}`, "", http.StatusConflict},
		{"/api/publicite", `{"ville":"port-sauge","budget":1500}`, "", http.StatusNoContent},
		{"/api/remboursement", `{"numero":7}`, "", http.StatusConflict},
		{"/api/remboursement", `{"numero":1}`, "", http.StatusNoContent},
		{"/api/gros", `{"batiment":"brumeval-ferme","prix":60}`, "", http.StatusConflict},
		{"/api/gros", `{"batiment":"joueur-atelier","prix":120}`, "", http.StatusNoContent},
		{"/api/gros", `{"batiment":"joueur-atelier","prix":0}`, "", http.StatusNoContent},
		{"/api/exclusion", `{"ville":"port-sauge","exclue":true}`, "", http.StatusConflict}, // une map à un niveau n'en a pas
		{"/api/exclusion", `{"ville":"port-sauge","exclue":"oui"}`, "", http.StatusBadRequest},
		{"/api/negoce", `{"de":"brumeval-ferme","a":"joueur-atelier","parJour":10}`, "", http.StatusConflict},
		{"/api/rayon-en-gros", `{"de":"brumeval-ferme","a":"joueur-atelier","parJour":10}`, "", http.StatusConflict},
		{"/api/vente", `{"batiment":"brumeval-ferme"}`, "", http.StatusConflict},
		{"/api/vente", `{"batiment":"joueur-ferme"}`, "", http.StatusNoContent},
		{"/api/recommencer", `{"carte":"deux-rives"}`, "https://ailleurs.example", http.StatusForbidden},
	} {
		if code := envoyer(t, s, cas.chemin, cas.corps, cas.origine); code != cas.code {
			t.Errorf("%s %s : %d", cas.chemin, cas.corps, code)
		}
	}
}

// Trois villes a un terrain libre dès le premier jour. Deux rayons s'y partagent trois jours de ventes : 900 pains et 900 fromages.
func TestLeDevisSeDemandeAvantDeConstruire(t *testing.T) {
	s := serveur(t)
	for question, attendu := range map[string]string{
		"noeud=terrain-quai&genre=boutique&produit=pain&produit=fromage": `{"remplissage":270000,"attente":0,"risque":true}`,
		"noeud=terrain-quai&genre=ferme&produit=ble&produit=lait":        `{"message":"une ferme ou un atelier n'a qu'un produit"}`,
		"noeud=lune&genre=ferme&produit=ble":                             `{"message":"ce terrain n'est pas à vendre"}`,
	} {
		r, _ := http.NewRequestWithContext(t.Context(), "GET", s.URL+"/api/devis?"+question, nil)
		reponse, err := s.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		lu, _ := io.ReadAll(reponse.Body)
		reponse.Body.Close()
		if strings.TrimSpace(string(lu)) != attendu || (reponse.StatusCode == http.StatusOK) != strings.Contains(attendu, "remplissage") {
			t.Errorf("%s : %d %s", question, reponse.StatusCode, lu)
		}
	}
}

// Sur la France, on demande le verdict d'une place, puis on y construit. Sur une map à un niveau, il n'y a que des terrains.
func TestUnePlaceSeJugeAvantDeConstruire(t *testing.T) {
	s := serveur(t)
	if code := envoyer(t, s, "/api/placement", `{"ville":"port-sauge","genre":"atelier","produits":["pain"],"x":16,"z":0}`, ""); code != http.StatusConflict {
		t.Errorf("sur une map à un niveau : %d", code)
	}
	if code := envoyer(t, s, "/api/recommencer", `{"carte":"france"}`, ""); code != http.StatusNoContent {
		t.Fatalf("code %d", code)
	}
	juger := func(question string) (code int, lu struct {
		application.VuePlace
		Message string
	}) {
		r, _ := http.NewRequestWithContext(t.Context(), "GET", s.URL+"/api/placement?"+question, nil)
		reponse, err := s.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		defer reponse.Body.Close()
		if err := json.NewDecoder(reponse.Body).Decode(&lu); err != nil {
			t.Fatal(err)
		}
		return reponse.StatusCode, lu
	}
	if code, p := juger("ville=tours&genre=boutique&produit=pain&produit=fromage&x=16&z=8"); code != http.StatusOK || p.Refus != "" || p.Zone != domaine.Faubourgs || p.Prix != 240_000 || p.Distance != 2 {
		t.Errorf("%d, %+v", code, p)
	}
	if code, p := juger("ville=tours&genre=ferme&produit=ble&x=900&z=2"); code != http.StatusOK || p.Refus != "c'est hors de la ville" {
		t.Errorf("%d, %+v", code, p)
	}
	if code, p := juger("ville=tours&genre=ferme&produit=pain&x=25&z=2"); code != http.StatusConflict || p.Message == "" {
		t.Errorf("%d, %+v", code, p)
	}
	if code, _ := juger("ville=tours&genre=ferme&produit=ble&x=loin&z=2"); code != http.StatusBadRequest {
		t.Errorf("%d", code)
	}
	for corps, attendu := range map[string]int{
		`{"ville":"tours","genre":"boutique","produits":["pain","fromage"],"x":16,"z":8}`: http.StatusNoContent,
		`{"ville":"tours","genre":"ferme","produits":["ble"],"x":9,"z":2}`:                http.StatusConflict,
		`{"ville":"tours","genre":"ferme","produits":["ble"],"x":"9","z":2}`:              http.StatusBadRequest,
	} {
		if code := envoyer(t, s, "/api/placement", corps, ""); code != attendu {
			t.Errorf("%s : %d", corps, code)
		}
	}
}

func TestUnAchatSeChiffreAvantDeSeDemander(t *testing.T) {
	s := serveur(t)
	for question, code := range map[string]int{
		"batiment=joueur-atelier&produit=ble&voie=contrat&parJour=10":       http.StatusOK,
		"batiment=joueur-atelier&produit=ble&voie=contrat&parJour=beaucoup": http.StatusBadRequest,
		"batiment=joueur-atelier&produit=lait&voie=contrat&parJour=10":      http.StatusConflict,
	} {
		r, _ := http.NewRequestWithContext(t.Context(), "GET", s.URL+"/api/fourniture?"+question, nil)
		reponse, err := s.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		var lu struct {
			application.VueOffreAchat
			Message string
		}
		err = json.NewDecoder(reponse.Body).Decode(&lu)
		reponse.Body.Close()
		if err != nil || reponse.StatusCode != code || (code == http.StatusOK) != (lu.Prix > 0 && lu.Engagement == 600*lu.Prix) || (code == http.StatusOK) != (lu.Message == "") {
			t.Errorf("%s : %d, %v, %+v", question, reponse.StatusCode, err, lu)
		}
	}
}

func TestUnPrixDeGrosSeChiffreAvantDeSeFixer(t *testing.T) {
	s := serveur(t)
	if code := envoyer(t, s, "/api/recommencer", `{"carte":"france"}`, ""); code != http.StatusNoContent {
		t.Fatalf("nouvelle partie : %d", code)
	}
	for question, code := range map[string]int{
		"batiment=tours-pain-1&prix=120":      http.StatusOK,
		"batiment=tours-pain-1&prix=beaucoup": http.StatusBadRequest,
		"batiment=lune&prix=120":              http.StatusConflict,
	} {
		reponse, err := s.Client().Get(s.URL + "/api/gros?" + question)
		if err != nil {
			t.Fatal(err)
		}
		var lu struct {
			application.VuePrixDeGros
			Message string
		}
		err = json.NewDecoder(reponse.Body).Decode(&lu)
		reponse.Body.Close()
		if err != nil || reponse.StatusCode != code || (code == http.StatusOK) != lu.Vendable || (code == http.StatusOK) != (lu.Message == "") {
			t.Errorf("%s : %d, %v, %+v", question, reponse.StatusCode, err, lu)
		}
	}
	for _, exclue := range []string{"true", "false"} {
		if code := envoyer(t, s, "/api/exclusion", `{"ville":"tours","exclue":`+exclue+`}`, ""); code != http.StatusNoContent {
			t.Errorf("%s : %d", exclue, code)
		}
	}
}

func TestUnEmpruntSeChiffreAvantDeSeSigner(t *testing.T) {
	s := serveur(t)
	for question, code := range map[string]int{
		"montant=100000&ans=1":   http.StatusOK,
		"montant=beaucoup&ans=1": http.StatusBadRequest,
		"montant=100000":         http.StatusBadRequest,
		"montant=99000000&ans=1": http.StatusConflict,
	} {
		reponse, err := s.Client().Get(s.URL + "/api/emprunt?" + question)
		if err != nil {
			t.Fatal(err)
		}
		var lu struct {
			application.VueOffreEmprunt
			Message string
		}
		err = json.NewDecoder(reponse.Body).Decode(&lu)
		reponse.Body.Close()
		if err != nil || reponse.StatusCode != code || (code == http.StatusOK) != (lu.Mois == 12 && lu.Mensualite > 0 && lu.Taux != "") || (code == http.StatusOK) != (lu.Message == "") {
			t.Errorf("%s : %d, %v, %+v", question, reponse.StatusCode, err, lu)
		}
	}
}

func TestUnePubliciteSeChiffreAvantDeSePayer(t *testing.T) {
	s := serveur(t)
	for question, code := range map[string]int{
		"ville=port-sauge&budget=1500":  http.StatusOK,
		"ville=port-sauge&budget=-1":    http.StatusConflict,
		"ville=lune&budget=1500":        http.StatusConflict,
		"ville=port-sauge&budget=assez": http.StatusBadRequest,
	} {
		reponse, err := s.Client().Get(s.URL + "/api/publicite?" + question)
		if err != nil {
			t.Fatal(err)
		}
		var lu struct {
			application.VueOffrePublicite
			Message string
		}
		err = json.NewDecoder(reponse.Body).Decode(&lu)
		reponse.Body.Close()
		if err != nil || reponse.StatusCode != code || (code == http.StatusOK) != (lu.Jours == 30 && lu.Alors > lu.Part) || (code == http.StatusOK) != (lu.Message == "") {
			t.Errorf("%s : %d, %v, %+v", question, reponse.StatusCode, err, lu)
		}
	}
}

// En tout début de partie, personne n'est encore coté : la bourse dit quand elle ouvre, et aucun ordre ne se chiffre.
func TestLaBourseSeDemandeAPart(t *testing.T) {
	s := serveur(t)
	for chemin, code := range map[string]int{
		"bourse?jours=0":                      http.StatusOK,
		"bourse?jours=90":                     http.StatusOK,
		"bourse":                              http.StatusBadRequest,
		"bourse?jours=-3":                     http.StatusBadRequest,
		"actions?maison=brumeval&actions=5":   http.StatusConflict,
		"actions?maison=brumeval":             http.StatusBadRequest,
		"fondateur?maison=brumeval&actions=5": http.StatusConflict,
		"fondateur?maison=brumeval":           http.StatusBadRequest,
	} {
		reponse, err := s.Client().Get(s.URL + "/api/" + chemin)
		if err != nil {
			t.Fatal(err)
		}
		var lu struct {
			application.VueBourse
			Message string
		}
		err = json.NewDecoder(reponse.Body).Decode(&lu)
		reponse.Body.Close()
		if err != nil || reponse.StatusCode != code || (code == http.StatusOK) != (len(lu.Avenir) > 0 && lu.Avenir[0].Jour == 180) || (code == http.StatusOK) != (lu.Message == "") {
			t.Errorf("%s : %d, %v, %+v", chemin, reponse.StatusCode, err, lu)
		}
	}
}

func TestUneRouteSeChiffrePuisSOuvre(t *testing.T) {
	s := serveur(t)
	lire := func(chemin string, vers any) int {
		reponse, err := s.Client().Get(s.URL + chemin)
		if err != nil {
			t.Fatal(err)
		}
		defer reponse.Body.Close()
		if err := json.NewDecoder(reponse.Body).Decode(vers); err != nil {
			t.Fatal(err)
		}
		return reponse.StatusCode
	}
	// La partie d'essai est sur une map à un niveau : rien n'y mène.
	var destinations []application.VueDestination
	if code := lire("/api/destinations?batiment=joueur-atelier", &destinations); code != http.StatusOK || destinations == nil || len(destinations) != 0 {
		t.Errorf("%d, %+v", code, destinations)
	}
	if code := envoyer(t, s, "/api/recommencer", `{"carte":"france"}`, ""); code != http.StatusNoContent {
		t.Fatalf("nouvelle partie : %d", code)
	}
	if code := lire("/api/destinations?batiment=tours-pain-1", &destinations); code != http.StatusOK || len(destinations) != 4 || destinations[0].Ville != "Le Mans" {
		t.Fatalf("%d, %+v", code, destinations)
	}
	for question, code := range map[string]int{
		"de=tours-pain-1&a=" + destinations[0].Id + "&parJour=10":       http.StatusOK,
		"de=tours-pain-1&a=" + destinations[0].Id + "&parJour=beaucoup": http.StatusBadRequest,
		"de=tours-pain-1&a=tours-boutique-1&parJour=10":                 http.StatusConflict,
	} {
		var lu struct {
			application.VueOffreRoute
			Message string
		}
		if recu := lire("/api/route?"+question, &lu); recu != code || (code == http.StatusOK) != (lu.Km > 0 && lu.Jours == 1 && lu.Marge != nil) || (code == http.StatusOK) != (lu.Message == "") {
			t.Errorf("%s : %d, %+v", question, recu, lu)
		}
	}
	for corps, code := range map[string]int{
		`{"de":"tours-pain-1","a":"` + destinations[0].Id + `","parJour":10}`: http.StatusNoContent,
		`{"de":"tours-pain-1","a":"tours-boutique-1","parJour":10}`:           http.StatusConflict,
		`{"de":"tours-pain-1","vers":"ici"}`:                                  http.StatusBadRequest,
	} {
		if recu := envoyer(t, s, "/api/route", corps, ""); recu != code {
			t.Errorf("%s : %d", corps, recu)
		}
	}
}

func TestLeCatalogueSeDemandeUneFois(t *testing.T) {
	s := serveur(t)
	reponse, err := s.Client().Get(s.URL + "/api/produits")
	if err != nil {
		t.Fatal(err)
	}
	defer reponse.Body.Close()
	var fiches []application.VueFicheProduit
	if err := json.NewDecoder(reponse.Body).Decode(&fiches); err != nil || len(fiches) < 16 || fiches[0].Id != "ble" {
		t.Errorf("%v, %+v", err, fiches)
	}
}

func TestLesImagesDUneMap(t *testing.T) {
	s := serveur(t)
	demander := func(nom, connue string) *http.Response {
		r, _ := http.NewRequestWithContext(t.Context(), "GET", s.URL+"/api/images/"+nom, nil)
		r.Header.Set("If-None-Match", connue)
		reponse, err := s.Client().Do(r)
		if err != nil {
			t.Fatal(err)
		}
		reponse.Body.Close()
		return reponse
	}
	image := demander("france-altitudes.png", "")
	if image.StatusCode != http.StatusOK || image.Header.Get("Content-Type") != "image/png" {
		t.Errorf("code %d, %s", image.StatusCode, image.Header.Get("Content-Type"))
	}
	if r := demander("france-altitudes.png", image.Header.Get("ETag")); r.StatusCode != http.StatusNotModified {
		t.Errorf("image déjà reçue : code %d", r.StatusCode)
	}
	for _, nom := range []string{"france.yaml", "lune.png", "..%2Fmain.go"} {
		if r := demander(nom, ""); r.StatusCode != http.StatusNotFound {
			t.Errorf("%s : code %d", nom, r.StatusCode)
		}
	}
}
