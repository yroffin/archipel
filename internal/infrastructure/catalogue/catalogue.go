// Package catalogue lit les produits, les bâtiments, les événements, les fournisseurs, les commandes, la banque, le transport, la bourse, la publicité, les caractères, le placement, les gisements et les maps.
package catalogue

import (
	"bytes"
	"errors"
	"fmt"
	"math"

	"gopkg.in/yaml.v3"

	"github.com/yroffin/archipel/internal/domaine"
)

type fichierProduits struct {
	Produits []struct {
		Id      string  `yaml:"id"`
		Nom     string  `yaml:"nom"`
		Travail float64 `yaml:"travail"`
		Recette []struct {
			Produit  string `yaml:"produit"`
			Quantite int    `yaml:"quantite"`
		} `yaml:"recette"`
		PrixReference float64 `yaml:"prix_reference"`
		Besoin        float64 `yaml:"besoin"`
		Clients       string  `yaml:"clients"`
		Famille       string  `yaml:"famille"`
		Taille        int     `yaml:"taille"`
		Site          string  `yaml:"site"`
		Rare          bool    `yaml:"rare"`
	} `yaml:"produits"`
}

type fichierBatiments struct {
	Batiments []struct {
		Genre          string  `yaml:"genre"`
		Capacite       int     `yaml:"capacite"`
		Frais          float64 `yaml:"frais"`
		FraisParNiveau int     `yaml:"frais_par_niveau"`
		Travaux        float64 `yaml:"travaux"`
		NiveauMax      int     `yaml:"niveau_max"`
		Terrain        float64 `yaml:"terrain"`
	} `yaml:"batiments"`
}

type fichierEvenements struct {
	Intervalle int `yaml:"intervalle"`
	Evenements []struct {
		Sorte      string            `yaml:"sorte"`
		Annonce    int               `yaml:"annonce"`
		Duree      int               `yaml:"duree"`
		Familles   []domaine.Famille `yaml:"familles"`
		Demande    *int              `yaml:"demande"`
		Genre      string            `yaml:"genre"`
		Production *int              `yaml:"production"`
	} `yaml:"evenements"`
}

type fichierFournisseurs struct {
	Contrat struct {
		Prix  int `yaml:"prix"`
		Part  int `yaml:"part"`
		Duree int `yaml:"duree"`
		Avis  int `yaml:"avis"`
	} `yaml:"contrat"`
	Importation struct {
		Prix  int `yaml:"prix"`
		Ecart int `yaml:"ecart"`
		Delai int `yaml:"delai"`
	} `yaml:"importation"`
	Gros struct {
		Avis     int `yaml:"avis"`
		Prix     int `yaml:"prix"`
		Plafond  int `yaml:"plafond"`
		Distance int `yaml:"distance"`
		Seuil    int `yaml:"seuil"`
	} `yaml:"gros"`
}

type fichierCommandes struct {
	Intervalle int `yaml:"intervalle"`
	Offres     int `yaml:"offres"`
	Attente    int `yaml:"attente"`
	Duree      int `yaml:"duree"`
	Ouverture  int `yaml:"ouverture"`
	Avance     int `yaml:"avance"`
	Nouveaute  int `yaml:"nouveaute"`
	Prime      int `yaml:"prime"`
	Penalite   int `yaml:"penalite"`
	Taille     struct {
		Min int `yaml:"min"`
		Max int `yaml:"max"`
	} `yaml:"taille"`
	Rival struct {
		Jour   int `yaml:"jour"`
		Chance int `yaml:"chance"`
	} `yaml:"rival"`
}

type fichierBanque struct {
	Durees  []int   `yaml:"durees"`
	Minimum float64 `yaml:"minimum"`
	Plafond struct {
		Revente  int `yaml:"revente"`
		Resultat int `yaml:"resultat"`
	} `yaml:"plafond"`
	Taux struct {
		Min       float64 `yaml:"min"`
		Max       float64 `yaml:"max"`
		Decouvert float64 `yaml:"decouvert"`
	} `yaml:"taux"`
}

type fichierTransport struct {
	Prix    float64 `yaml:"prix"`
	Vitesse int     `yaml:"vitesse"`
}

type fichierBourse struct {
	Actions     int     `yaml:"actions"`
	Fondateur   int     `yaml:"fondateur"`
	Publication int     `yaml:"publication"`
	Demarrage   int     `yaml:"demarrage"`
	Annees      int     `yaml:"annees"`
	Approche    int     `yaml:"approche"`
	Hasard      float64 `yaml:"hasard"`
	ParJour     int     `yaml:"par_jour"`
	Frais       float64 `yaml:"frais"`
	Poussee     float64 `yaml:"poussee"`
	Dividende   int     `yaml:"dividende"`
	Emission    int     `yaml:"emission"`
	Absorption  int     `yaml:"absorption"`
	Prime       int     `yaml:"prime"`
	Alertes     [2]int  `yaml:"alertes"`
}

type fichierPublicite struct {
	Gain      float64 `yaml:"gain"`
	DemiEffet float64 `yaml:"demi_effet"`
	Maximum   float64 `yaml:"maximum"`
	Oubli     float64 `yaml:"oubli"`
	Effet     int     `yaml:"effet"`
}

type fichierCaracteres struct {
	Caracteres []struct {
		Caractere string `yaml:"caractere"`
		Rythme    int    `yaml:"rythme"`
		Marge     int    `yaml:"marge"`
		Reserve   int    `yaml:"reserve"`
		Retour    int    `yaml:"retour"`
		Laisse    int    `yaml:"laisse"`
		Dette     int    `yaml:"dette"`
		Publicite int    `yaml:"publicite"`
		Convoite  int    `yaml:"convoite"`
		Offre     int    `yaml:"offre"`
	} `yaml:"caracteres"`
}

type fichierGisements struct {
	Richesse int `yaml:"richesse"`
	Filon    int `yaml:"filon"`
}

type fichierPlacement struct {
	Places    int `yaml:"places"`
	Habitants int `yaml:"habitants"`
	Zones     []struct {
		Zone     string          `yaml:"zone"`
		Rayon    float64         `yaml:"rayon"`
		Terrain  float64         `yaml:"terrain"`
		Genres   []domaine.Genre `yaml:"genres"`
		Distance int             `yaml:"distance"`
	} `yaml:"zones"`
	Centre struct {
		Des      int     `yaml:"des"`
		Par      int     `yaml:"par"`
		RayonMax float64 `yaml:"rayon_max"`
	} `yaml:"centre"`
	Marge float64  `yaml:"marge"`
	Noms  []string `yaml:"noms"`
}

// Lire donne le contenu des fichiers de config/, ou dit ce qui ne va pas.
func Lire(produits, batiments, evenements, fournisseurs, commandes, banque, transport, bourse, publicite, caracteres, placement, gisements []byte) (domaine.Catalogue, error) {
	var p fichierProduits
	var b fichierBatiments
	var e fichierEvenements
	var f fichierFournisseurs
	var x fichierCommandes
	var k fichierBanque
	var t fichierTransport
	var a fichierBourse
	var r fichierPublicite
	var h fichierCaracteres
	var l fichierPlacement
	var g fichierGisements
	var c domaine.Catalogue
	errP, errB, errE, errF, errC, errK, errT, errA, errR, errH, errL, errG := decoder(produits, &p), decoder(batiments, &b), decoder(evenements, &e), decoder(fournisseurs, &f), decoder(commandes, &x), decoder(banque, &k), decoder(transport, &t), decoder(bourse, &a), decoder(publicite, &r), decoder(caracteres, &h), decoder(placement, &l), decoder(gisements, &g)
	if errP != nil {
		errP = fmt.Errorf("produits.yaml : %w", errP)
	}
	if errB != nil {
		errB = fmt.Errorf("batiments.yaml : %w", errB)
	}
	if errE != nil {
		errE = fmt.Errorf("evenements.yaml : %w", errE)
	}
	if errF != nil {
		errF = fmt.Errorf("fournisseurs.yaml : %w", errF)
	}
	if errC != nil {
		errC = fmt.Errorf("commandes.yaml : %w", errC)
	}
	if errK != nil {
		errK = fmt.Errorf("banque.yaml : %w", errK)
	}
	if errT != nil {
		errT = fmt.Errorf("transport.yaml : %w", errT)
	}
	if errA != nil {
		errA = fmt.Errorf("bourse.yaml : %w", errA)
	}
	if errR != nil {
		errR = fmt.Errorf("publicite.yaml : %w", errR)
	}
	if errH != nil {
		errH = fmt.Errorf("caracteres.yaml : %w", errH)
	}
	if errL != nil {
		errL = fmt.Errorf("placement.yaml : %w", errL)
	}
	if errG != nil {
		errG = fmt.Errorf("gisements.yaml : %w", errG)
	}
	if err := errors.Join(errP, errB, errE, errF, errC, errK, errT, errA, errR, errH, errL, errG); err != nil {
		return c, err
	}
	for _, p := range p.Produits {
		produit := domaine.Produit{Id: p.Id, Nom: p.Nom, Travail: centimes(p.Travail), PrixReference: centimes(p.PrixReference), Besoin: p.Besoin, Regard: domaine.Regard(p.Clients), Famille: domaine.Famille(p.Famille), Taille: p.Taille, Site: p.Site, Rare: p.Rare}
		for _, i := range p.Recette {
			produit.Recette = append(produit.Recette, domaine.Ingredient{Produit: i.Produit, Quantite: i.Quantite})
		}
		c.Produits = append(c.Produits, produit)
	}
	for _, f := range b.Batiments {
		c.Batiments = append(c.Batiments, domaine.Fiche{Genre: domaine.Genre(f.Genre), Capacite: f.Capacite, Frais: centimes(f.Frais), FraisParNiveau: f.FraisParNiveau, Travaux: centimes(f.Travaux), NiveauMax: f.NiveauMax, Terrain: centimes(f.Terrain)})
	}
	c.Intervalle = e.Intervalle
	c.Fournisseurs = domaine.Fournisseurs{PrixContrat: f.Contrat.Prix, Part: f.Contrat.Part, Duree: f.Contrat.Duree, Avis: f.Contrat.Avis,
		PrixImport: f.Importation.Prix, Ecart: f.Importation.Ecart, Delai: f.Importation.Delai}
	c.Gros = domaine.ReglesDuGros{Avis: f.Gros.Avis, Prix: f.Gros.Prix, Plafond: f.Gros.Plafond, Distance: f.Gros.Distance, Seuil: f.Gros.Seuil}
	c.Commandes = domaine.ReglesDesCommandes{Intervalle: x.Intervalle, Offres: x.Offres, Attente: x.Attente, Duree: x.Duree, Ouverture: x.Ouverture, Avance: x.Avance, Nouveaute: x.Nouveaute,
		Prime: x.Prime, Penalite: x.Penalite, TailleMin: x.Taille.Min, TailleMax: x.Taille.Max, JourRival: x.Rival.Jour, ChanceRival: x.Rival.Chance}
	c.Banque = domaine.Banque{Durees: k.Durees, Minimum: centimes(k.Minimum), Revente: k.Plafond.Revente, Resultat: k.Plafond.Resultat,
		TauxMin: centiemes(k.Taux.Min), TauxMax: centiemes(k.Taux.Max), TauxDecouvert: centiemes(k.Taux.Decouvert)}
	c.Bourse = domaine.Bourse{Actions: a.Actions, Fondateur: a.Fondateur, Publication: a.Publication, Demarrage: a.Demarrage, Annees: a.Annees, Approche: a.Approche, Hasard: centiemes(a.Hasard),
		ParJour: a.ParJour, Frais: centiemes(a.Frais), Poussee: centiemes(a.Poussee), Dividende: a.Dividende,
		Emission: a.Emission, Absorption: a.Absorption, Prime: a.Prime, Alertes: a.Alertes}
	c.Publicite = domaine.Publicite{Gain: centiemes(r.Gain), Oubli: centiemes(r.Oubli), DemiEffet: centimes(r.DemiEffet), Maximum: centimes(r.Maximum), Effet: r.Effet}
	c.Transport = domaine.Transport{Prix: centimes(t.Prix), Vitesse: t.Vitesse}
	c.Placement = domaine.Placement{Places: l.Places, Habitants: l.Habitants, CentreDes: l.Centre.Des, CentrePar: l.Centre.Par, CentreMax: l.Centre.RayonMax, Marge: l.Marge, Noms: l.Noms}
	for _, z := range l.Zones {
		c.Placement.Zones = append(c.Placement.Zones, domaine.Zone{Nom: domaine.NomDeZone(z.Zone), Rayon: z.Rayon, Terrain: centimes(z.Terrain), Genres: z.Genres, Distance: z.Distance})
	}
	if len(c.Placement.Zones) == 0 {
		return c, errors.New("placement.yaml : aucune zone")
	}
	c.Gisements = domaine.ReglesDesGisements{Richesse: g.Richesse, Filon: g.Filon}
	if c.Gisements == (domaine.ReglesDesGisements{}) {
		return c, errors.New("gisements.yaml : aucune richesse")
	}
	for _, x := range h.Caracteres {
		c.Caracteres = append(c.Caracteres, domaine.Caractere{Temperament: domaine.Temperament(x.Caractere), Rythme: x.Rythme, Marge: x.Marge, Reserve: x.Reserve, Retour: x.Retour, Laisse: x.Laisse, Dette: x.Dette, Publicite: x.Publicite,
			Convoite: x.Convoite, Offre: x.Offre})
	}
	if len(c.Caracteres) == 0 {
		return c, errors.New("caracteres.yaml : aucun caractère")
	}
	for _, x := range e.Evenements {
		r := domaine.Regle{Sorte: domaine.Sorte(x.Sorte), Annonce: x.Annonce, Duree: x.Duree, Familles: x.Familles, Genre: domaine.Genre(x.Genre)}
		if (x.Demande == nil) == (x.Production == nil) || (x.Demande == nil) != (x.Genre != "") {
			return c, fmt.Errorf("evenements.yaml : %s : il faut familles et demande, ou genre et production", x.Sorte)
		}
		if x.Demande != nil {
			r.Effet = *x.Demande
		} else {
			r.Effet = *x.Production
		}
		c.Regles = append(c.Regles, r)
	}
	return c, c.Verifier()
}

func centimes(euros float64) domaine.Centimes { return domaine.Centimes(math.Round(euros * 100)) }

// centiemes lit un pourcentage, à deux chiffres après la virgule.
func centiemes(pourcentage float64) int { return int(math.Round(pourcentage * 100)) }

func decoder(source []byte, vers any) error {
	lecteur := yaml.NewDecoder(bytes.NewReader(source))
	lecteur.KnownFields(true) // une faute de frappe est une erreur
	return lecteur.Decode(vers)
}
