// Package api expose les cas d'usage à la page. Aucune règle du jeu ne vit ici.
package api

import (
	"bytes"
	"crypto/sha256"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/http"
	"strconv"
	"time"

	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
)

const (
	tailleMax = 4 << 10
	// ecrireEn coupe une page qui ne lit plus rien.
	ecrireEn = 20 * time.Second
)

// DemandePrix change le prix d'un produit dans une boutique.
type DemandePrix struct {
	Batiment string           `json:"batiment"`
	Produit  string           `json:"produit"`
	Prix     domaine.Centimes `json:"prix"`
}

// DemandeTravaux agrandit un bâtiment.
type DemandeTravaux struct {
	Batiment string `json:"batiment"`
}

// DemandeAchat construit sur un terrain dont la map fixe l'usage.
type DemandeAchat struct {
	Noeud string `json:"noeud"`
}

// DemandeConstruction construit ce que le joueur a choisi sur un terrain libre.
type DemandeConstruction struct {
	Noeud    string        `json:"noeud"`
	Genre    domaine.Genre `json:"genre"`
	Produits []string      `json:"produits"` // un seul, sauf pour une boutique
}

// DemandePlacement construit ce que le joueur a choisi, là où il l'a choisi.
type DemandePlacement struct {
	Ville    string        `json:"ville"`
	Genre    domaine.Genre `json:"genre"`
	Produits []string      `json:"produits"` // un seul, sauf pour une boutique
	X        float64       `json:"x"`        // depuis le centre de la ville
	Z        float64       `json:"z"`
}

// DemandeLien rétablit ou coupe un lien entre deux bâtiments.
type DemandeLien struct {
	De     string `json:"de"`
	A      string `json:"a"`
	Ouvert bool   `json:"ouvert"`
}

// DemandePriorite choisit l'atelier qu'un bâtiment livre d'abord.
type DemandePriorite struct {
	De string `json:"de"`
	A  string `json:"a"` // vide pour un partage égal
}

// DemandeProduit change ce que fait une ferme ou un atelier.
type DemandeProduit struct {
	Batiment string `json:"batiment"`
	Produit  string `json:"produit"`
}

// DemandeRayon ajoute ou retire un produit dans une boutique.
type DemandeRayon struct {
	Batiment string `json:"batiment"`
	Produit  string `json:"produit"`
	Ouvert   bool   `json:"ouvert"`
}

// DemandeVente revend un bâtiment.
type DemandeVente struct {
	Batiment string `json:"batiment"`
}

// DemandeFourniture achète une matière ailleurs, ou arrête une importation.
type DemandeFourniture struct {
	Batiment string       `json:"batiment"`
	Produit  string       `json:"produit"`
	Voie     domaine.Voie `json:"voie"`
	ParJour  int          `json:"parJour"` // 0 arrête une importation
}

// DemandeReconduction dit si un contrat repart tout seul à sa fin.
type DemandeReconduction struct {
	Batiment  string `json:"batiment"`
	Produit   string `json:"produit"`
	Reconduit bool   `json:"reconduit"`
}

// DemandeCommande accepte la commande d'une ville.
type DemandeCommande struct {
	Numero int `json:"numero"`
}

// DemandeRythme fait livrer une commande au plus vite, ou la rend à son rythme.
type DemandeRythme struct {
	Numero int  `json:"numero"`
	Vite   bool `json:"vite"`
}

// DemandeEmprunt signe un emprunt.
type DemandeEmprunt struct {
	Montant domaine.Centimes `json:"montant"`
	Ans     int              `json:"ans"`
}

// DemandeRemboursement solde un emprunt avant sa fin.
type DemandeRemboursement struct {
	Numero int `json:"numero"`
}

// DemandeRoute ouvre une route entre deux bâtiments, change sa quantité, ou la ferme avec 0.
type DemandeRoute struct {
	De      string `json:"de"`
	A       string `json:"a"`
	ParJour int    `json:"parJour"` // au plus
}

// DemandeGros met en vente l'excédent d'un bâtiment, ou le réserve à la maison avec 0.
type DemandeGros struct {
	Batiment string           `json:"batiment"`
	Prix     domaine.Centimes `json:"prix"`
}

// DemandeExclusion refuse de vendre en gros aux boutiques d'une ville, ou l'accepte de nouveau.
type DemandeExclusion struct {
	Ville  string `json:"ville"`
	Exclue bool   `json:"exclue"`
}

// DemandeNegoce achète en gros au bâtiment d'une autre maison, change la quantité, ou arrête avec 0.
type DemandeNegoce struct {
	De      string `json:"de"`
	A       string `json:"a"`
	ParJour int    `json:"parJour"` // au plus
}

// DemandeRayonEnGros ouvre un rayon dans une boutique, livré par le bâtiment d'une autre maison.
type DemandeRayonEnGros struct {
	De      string `json:"de"`
	A       string `json:"a"`
	ParJour int    `json:"parJour"` // au plus
}

// DemandeActions achète des actions d'une maison, ou en vend si le nombre est négatif. Sur celle du joueur, c'est un rachat ou une émission.
type DemandeActions struct {
	Maison  string `json:"maison"`
	Actions int    `json:"actions"`
}

// DemandeEntree met la maison du joueur en bourse.
type DemandeEntree struct{}

// DemandeDividende fixe la part de son résultat que verse la maison du joueur, ou une de ses filiales.
type DemandeDividende struct {
	Maison      string `json:"maison"`
	Pourcentage int    `json:"pourcentage"`
}

// DemandeAbsorption joint une filiale à la maison du joueur.
type DemandeAbsorption struct {
	Maison string `json:"maison"`
}

// DemandePublicite fixe ce que le joueur dépense chaque jour pour se faire connaître d'une ville, ou arrête avec 0.
type DemandePublicite struct {
	Ville  string           `json:"ville"`
	Budget domaine.Centimes `json:"budget"`
}

// DemandeSuite ferme le bilan de l'objectif, et continue la partie.
type DemandeSuite struct{}

// DemandePartie commence une partie sur une map.
type DemandePartie struct {
	Carte string `json:"carte"`
}

// DemandeVitesse règle le temps, 0 pour la pause.
type DemandeVitesse struct {
	Vitesse int `json:"vitesse"`
}

// Routes donne l'API, les images des maps et les pages.
func Routes(monde *application.MondeVivant, image func(nom string) ([]byte, error), pages fs.FS) http.Handler {
	mux := http.NewServeMux()
	mux.HandleFunc("GET /api/direct", func(w http.ResponseWriter, r *http.Request) { direct(w, r, monde) })
	mux.HandleFunc("POST /api/prix", recevoir(func(d DemandePrix) error { return monde.FixerPrix(d.Batiment, d.Produit, d.Prix) }))
	mux.HandleFunc("POST /api/travaux", recevoir(func(d DemandeTravaux) error { return monde.Agrandir(d.Batiment) }))
	mux.HandleFunc("POST /api/vitesse", recevoir(func(d DemandeVitesse) error { return monde.ChangerVitesse(d.Vitesse) }))
	mux.HandleFunc("POST /api/recommencer", recevoir(func(d DemandePartie) error { return monde.Recommencer(d.Carte) }))
	mux.HandleFunc("POST /api/suite", recevoir(func(DemandeSuite) error { return monde.Continuer() }))
	mux.HandleFunc("POST /api/achat", recevoir(func(d DemandeAchat) error { return monde.Acheter(d.Noeud) }))
	mux.HandleFunc("POST /api/construction", recevoir(func(d DemandeConstruction) error { return monde.Construire(d.Noeud, d.Genre, d.Produits) }))
	mux.HandleFunc("POST /api/placement", recevoir(func(d DemandePlacement) error {
		return monde.Poser(d.Ville, d.Genre, d.Produits, domaine.Place{X: d.X, Z: d.Z})
	}))
	mux.HandleFunc("POST /api/lien", recevoir(func(d DemandeLien) error { return monde.Relier(d.De, d.A, d.Ouvert) }))
	mux.HandleFunc("POST /api/priorite", recevoir(func(d DemandePriorite) error { return monde.Prioriser(d.De, d.A) }))
	mux.HandleFunc("POST /api/produit", recevoir(func(d DemandeProduit) error { return monde.ChangerProduit(d.Batiment, d.Produit) }))
	mux.HandleFunc("POST /api/rayon", recevoir(func(d DemandeRayon) error { return monde.ChangerRayon(d.Batiment, d.Produit, d.Ouvert) }))
	mux.HandleFunc("POST /api/vente", recevoir(func(d DemandeVente) error { return monde.Revendre(d.Batiment) }))
	mux.HandleFunc("POST /api/fourniture", recevoir(func(d DemandeFourniture) error { return monde.Fournir(d.Batiment, d.Produit, d.Voie, d.ParJour) }))
	mux.HandleFunc("POST /api/reconduction", recevoir(func(d DemandeReconduction) error { return monde.Reconduire(d.Batiment, d.Produit, d.Reconduit) }))
	mux.HandleFunc("POST /api/commande", recevoir(func(d DemandeCommande) error { return monde.Accepter(d.Numero) }))
	mux.HandleFunc("POST /api/rythme", recevoir(func(d DemandeRythme) error { return monde.Presser(d.Numero, d.Vite) }))
	mux.HandleFunc("POST /api/emprunt", recevoir(func(d DemandeEmprunt) error { return monde.Emprunter(d.Montant, d.Ans) }))
	mux.HandleFunc("POST /api/remboursement", recevoir(func(d DemandeRemboursement) error { return monde.Rembourser(d.Numero) }))
	mux.HandleFunc("POST /api/route", recevoir(func(d DemandeRoute) error { return monde.Expedier(d.De, d.A, d.ParJour) }))
	mux.HandleFunc("POST /api/gros", recevoir(func(d DemandeGros) error { return monde.VendreEnGros(d.Batiment, d.Prix) }))
	mux.HandleFunc("POST /api/exclusion", recevoir(func(d DemandeExclusion) error { return monde.ExclureDuGros(d.Ville, d.Exclue) }))
	mux.HandleFunc("POST /api/negoce", recevoir(func(d DemandeNegoce) error { return monde.SeFournir(d.De, d.A, d.ParJour) }))
	mux.HandleFunc("POST /api/rayon-en-gros", recevoir(func(d DemandeRayonEnGros) error { return monde.OuvrirRayonEnGros(d.De, d.A, d.ParJour) }))
	mux.HandleFunc("POST /api/actions", recevoir(func(d DemandeActions) error { return monde.Echanger(d.Maison, d.Actions) }))
	mux.HandleFunc("POST /api/fondateur", recevoir(func(d DemandeActions) error { return monde.AcheterAuFondateur(d.Maison, d.Actions) }))
	mux.HandleFunc("POST /api/entree", recevoir(func(DemandeEntree) error { return monde.EntrerEnBourse() }))
	mux.HandleFunc("POST /api/dividende", recevoir(func(d DemandeDividende) error { return monde.FixerDividende(d.Maison, d.Pourcentage) }))
	mux.HandleFunc("POST /api/absorption", recevoir(func(d DemandeAbsorption) error { return monde.Absorber(d.Maison) }))
	mux.HandleFunc("POST /api/publicite", recevoir(func(d DemandePublicite) error { return monde.Promouvoir(d.Ville, d.Budget) }))
	// « ?maison=&actions= » : ce que donnerait un ordre, avant de le passer. En bourse, une vente a un nombre négatif.
	ordre := func(chiffrer func(maison string, actions int) (application.VueOrdre, error)) http.HandlerFunc {
		return func(w http.ResponseWriter, r *http.Request) {
			q := r.URL.Query()
			actions, err := strconv.Atoi(q.Get("actions"))
			if err != nil {
				refuser(w, http.StatusBadRequest, "demande illisible")
				return
			}
			o, err := chiffrer(q.Get("maison"), actions)
			if err != nil {
				refuser(w, http.StatusConflict, err.Error())
				return
			}
			w.Header().Set("Content-Type", "application/json")
			w.Header().Set("Cache-Control", "no-store")
			_ = json.NewEncoder(w).Encode(o)
		}
	}
	mux.HandleFunc("GET /api/actions", ordre(monde.ChiffrerActions))
	mux.HandleFunc("GET /api/fondateur", ordre(monde.ChiffrerFondateur))
	// « ?jours= » : toute la bourse, avec des courbes sur ces derniers jours, ou sur toute la partie avec 0. Trop lourd pour chaque journée du direct.
	mux.HandleFunc("GET /api/bourse", func(w http.ResponseWriter, r *http.Request) {
		jours, err := strconv.Atoi(r.URL.Query().Get("jours"))
		if err != nil || jours < 0 {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(monde.VoirBourse(jours))
	})
	// « ?batiment=&prix= » : qui achèterait à ce prix de gros, en centimes, avant de le fixer.
	mux.HandleFunc("GET /api/gros", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		prix, err := strconv.ParseInt(q.Get("prix"), 10, 64)
		if err != nil {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		vue, err := monde.ChiffrerGros(q.Get("batiment"), domaine.Centimes(prix))
		if err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(vue)
	})
	// « ?de=&a=&parJour= » : ce que donnerait une route, avant de l'ouvrir.
	mux.HandleFunc("GET /api/route", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		parJour, err := strconv.Atoi(q.Get("parJour"))
		if err != nil {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		offre, err := monde.ChiffrerRoute(q.Get("de"), q.Get("a"), parJour)
		if err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(offre)
	})
	// « ?ville=&budget= » : ce que donnerait une publicité, avant de la payer.
	mux.HandleFunc("GET /api/publicite", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		budget, err := strconv.ParseInt(q.Get("budget"), 10, 64)
		if err != nil {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		offre, err := monde.ChiffrerPublicite(q.Get("ville"), domaine.Centimes(budget))
		if err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(offre)
	})
	// « ?batiment= » : où une route peut partir de ce bâtiment.
	mux.HandleFunc("GET /api/destinations", func(w http.ResponseWriter, r *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(monde.VoirDestinations(r.URL.Query().Get("batiment")))
	})
	// « ?montant=&ans= » : ce que donnerait un emprunt, avant de le signer.
	mux.HandleFunc("GET /api/emprunt", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		montant, errMontant := strconv.ParseInt(q.Get("montant"), 10, 64)
		ans, errAns := strconv.Atoi(q.Get("ans"))
		if errMontant != nil || errAns != nil {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		offre, err := monde.ChiffrerEmprunt(domaine.Centimes(montant), ans)
		if err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(offre)
	})
	// « ?batiment=&produit=&voie=&parJour= » : ce que donnerait un achat, avant de le demander.
	mux.HandleFunc("GET /api/fourniture", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		parJour, err := strconv.Atoi(q.Get("parJour"))
		if err != nil {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		offre, err := monde.Chiffrer(q.Get("batiment"), q.Get("produit"), domaine.Voie(q.Get("voie")), parJour)
		if err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(offre)
	})
	// « ?noeud=&genre=&produit=&produit= » : ce que coûtera un choix, avant de construire.
	mux.HandleFunc("GET /api/devis", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		devis, err := monde.Deviser(q.Get("noeud"), domaine.Genre(q.Get("genre")), q["produit"])
		if err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(devis)
	})
	// « ?ville=&genre=&produit=&produit=&x=&z= » : le verdict d'une place, avant d'y construire.
	mux.HandleFunc("GET /api/placement", func(w http.ResponseWriter, r *http.Request) {
		q := r.URL.Query()
		x, errX := strconv.ParseFloat(q.Get("x"), 64)
		z, errZ := strconv.ParseFloat(q.Get("z"), 64)
		if errX != nil || errZ != nil {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		place, err := monde.JugerPlace(q.Get("ville"), domaine.Genre(q.Get("genre")), q["produit"], domaine.Place{X: x, Z: z})
		if err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(place)
	})
	mux.HandleFunc("GET /api/cartes", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(monde.VoirCartes())
	})
	// Il ne change pas en cours de partie : la page le demande une fois, pas à chaque journée.
	mux.HandleFunc("GET /api/produits", func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		w.Header().Set("Cache-Control", "no-store")
		_ = json.NewEncoder(w).Encode(monde.VoirProduits())
	})
	mux.HandleFunc("GET /api/images/{nom}", func(w http.ResponseWriter, r *http.Request) {
		nom := r.PathValue("nom")
		contenu, err := image(nom)
		if err != nil {
			refuser(w, http.StatusNotFound, "cette image n'existe pas")
			return
		}
		// Le navigateur la garde, mais demande à chaque fois si elle a changé.
		w.Header().Set("Cache-Control", "no-cache")
		w.Header().Set("ETag", fmt.Sprintf(`"%x"`, sha256.Sum256(contenu)))
		http.ServeContent(w, r, nom, time.Time{}, bytes.NewReader(contenu))
	})
	mux.Handle("GET /", http.FileServerFS(pages))
	// Un autre site ouvert dans le même navigateur ne peut pas donner d'ordre.
	return http.NewCrossOriginProtection().Handler(mux)
}

// direct envoie l'état, puis chaque changement, en « server-sent events ». « ?ville= » dit dans quelle ville la page est entrée.
func direct(w http.ResponseWriter, r *http.Request, monde *application.MondeVivant) {
	etats, arreter := monde.Suivre(r.URL.Query().Get("ville"))
	defer arreter()
	w.Header().Set("Content-Type", "text/event-stream")
	w.Header().Set("Cache-Control", "no-store")
	controle := http.NewResponseController(w)
	for {
		select {
		case <-r.Context().Done():
			return
		case etat := <-etats:
			texte, err := json.Marshal(etat)
			if err != nil {
				return
			}
			if err := controle.SetWriteDeadline(time.Now().Add(ecrireEn)); err != nil && !errors.Is(err, http.ErrNotSupported) {
				return
			}
			if _, err := fmt.Fprintf(w, "data: %s\n\n", texte); err != nil {
				return
			}
			if controle.Flush() != nil {
				return
			}
		}
	}
}

func recevoir[T any](ordonner func(T) error) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		var demande T
		lecteur := json.NewDecoder(http.MaxBytesReader(w, r.Body, tailleMax))
		lecteur.DisallowUnknownFields()
		if lecteur.Decode(&demande) != nil {
			refuser(w, http.StatusBadRequest, "demande illisible")
			return
		}
		if err := ordonner(demande); err != nil {
			refuser(w, http.StatusConflict, err.Error())
			return
		}
		w.WriteHeader(http.StatusNoContent) // l'effet arrive par le direct
	}
}

func refuser(w http.ResponseWriter, code int, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(code)
	_ = json.NewEncoder(w).Encode(map[string]string{"message": message})
}
