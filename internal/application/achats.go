package application

import (
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// VueMatiere est une matière première d'un atelier du joueur, et ce qu'il en achète ailleurs.
type VueMatiere struct {
	Id           string `json:"id"` // celui du produit
	Nom          string `json:"nom"`
	Consommation int    `json:"consommation"` // de quoi travailler un jour à plein
	Livre        int    `json:"livre"`        // ce que les bâtiments du joueur en ont livré la veille
	Manque       int    `json:"manque"`       // ce qu'il faudrait encore acheter par jour, son contrat compté ; si un gisement s'épuise, ce qu'il faudra alors
	Offre        int    `json:"offre"`        // ce que le producteur de la ville peut encore livrer par jour
	Produite     bool   `json:"produite"`     // un producteur de la ville peut en avoir ; faux pour une matière rare sans gisement ici
	Duree        int    `json:"duree"`        // les jours d'un contrat
	Delai        int    `json:"delai"`        // les jours d'attente d'une importation
	// Les prix d'une unité aujourd'hui.
	PrixContrat domaine.Centimes `json:"prixContrat"`
	PrixImport  domaine.Centimes `json:"prixImport"`
	Achats      []VueAchat       `json:"achats"` // en cours : un de chaque voie au plus
}

// VueAchat est un achat en cours.
type VueAchat struct {
	Voie      domaine.Voie     `json:"voie"`
	ParJour   int              `json:"parJour"`
	Prix      domaine.Centimes `json:"prix"`      // le prix signé, ou celui de la semaine
	Fin       int              `json:"fin"`       // le dernier jour d'un contrat, 0 pour une importation
	Jours     int              `json:"jours"`     // ceux qui restent à un contrat
	Reconduit bool             `json:"reconduit"` // un contrat qui repart tout seul après son dernier jour
	Arretee   bool             `json:"arretee"`   // plus rien ne part, mais ce qui est en route arrive
	Arrivee   int              `json:"arrivee"`   // le jour de la prochaine, 0 si rien n'est en route
	EnRoute   int              `json:"enRoute"`
	Bloquee   bool             `json:"bloquee"` // la caisse n'a pas suffi
	// La veille : ce qui est entré en réserve, et ce qui a été payé sans y tenir.
	Recu  int `json:"recu"`
	Perdu int `json:"perdu"`
}

// VueOffreAchat dit ce que donnerait un achat, avant de le demander.
type VueOffreAchat struct {
	Prix       domaine.Centimes `json:"prix"`       // d'une unité
	ParJour    domaine.Centimes `json:"parJour"`    // au plus
	Engagement domaine.Centimes `json:"engagement"` // tout ce qu'un contrat fera payer, 0 pour une importation
	Surplus    int              `json:"surplus"`    // ce qui dépasse ce qui lui manque : perdu avec un contrat, pas parti avec une importation
	Produit    string           `json:"produit"`    // ce que fait l'atelier
	Cout       domaine.Centimes `json:"cout"`       // ce qu'une unité coûterait
	CoutActuel domaine.Centimes `json:"coutActuel"`
	// La marge, au prix de la boutique la moins chère que livre cet atelier, ou au prix habituel. Nulles si les clients n'achètent pas ce produit.
	Marge         *domaine.Centimes `json:"marge"`
	MargeActuelle *domaine.Centimes `json:"margeActuelle"`
}

// VueCout est ce que coûte vraiment un produit, en moyenne sur tout ce que le joueur en a en stock.
type VueCout struct {
	Produit string            `json:"produit"` // son id
	Cout    domaine.Centimes  `json:"cout"`
	Marge   *domaine.Centimes `json:"marge"` // au prix habituel, nulle si les clients n'en achètent pas
}

// voirMatieres donne celles qu'un atelier peut acheter.
func (v *MondeVivant) voirMatieres(b domaine.Batiment) []VueMatiere {
	matieres, f := []VueMatiere{}, v.catalogue.Fournisseurs
	if f == (domaine.Fournisseurs{}) {
		return matieres
	}
	for _, e := range b.Entrees {
		if !b.Achetable(v.catalogue, e.Produit) {
			continue
		}
		m := VueMatiere{Id: e.Produit, Nom: v.nommer(e.Produit), Consommation: b.Consommation(v.catalogue, e.Produit), Offre: v.monde.Offre(v.catalogue, b.Id, e.Produit), Produite: v.monde.Produite(v.catalogue, b.Id, e.Produit),
			Livre: v.monde.Livre(b.Id, e.Produit), Manque: max(v.monde.Manque(v.catalogue, b, e.Produit), v.monde.Manquera(v.catalogue, b, e.Produit)),
			Duree: f.Duree, Delai: f.Delai, PrixContrat: v.catalogue.PrixContrat(e.Produit), PrixImport: v.monde.PrixImport(v.catalogue, e.Produit), Achats: []VueAchat{}}
		for _, a := range v.monde.Achats {
			if a.Atelier != b.Id || a.Produit != e.Produit {
				continue
			}
			vue := VueAchat{Voie: a.Voie, ParJour: a.ParJour, Prix: a.Prix, Fin: a.Fin, Reconduit: a.Reconduit, Arretee: a.Arretee,
				EnRoute: a.Attendu(), Bloquee: a.Bloquee, Recu: a.Recu, Perdu: a.Perdu}
			if a.Voie == domaine.Importation {
				vue.Prix = m.PrixImport
			} else {
				vue.Jours = a.Fin - v.monde.Jour
			}
			if len(a.EnRoute) > 0 { // ce qui attend de la place arrive au plus tôt demain
				vue.Arrivee = max(v.monde.Jour+1, a.EnRoute[0].Arrivee)
			}
			m.Achats = append(m.Achats, vue)
		}
		matieres = append(matieres, m)
	}
	return matieres
}

// Fournir achète une matière ailleurs pour un atelier du joueur, ou arrête une importation.
func (v *MondeVivant) Fournir(batiment, produit string, voie domaine.Voie, parJour int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.Fournir(v.catalogue, m, batiment, produit, voie, parJour)
	})
}

// Reconduire dit si un contrat repartira tout seul à sa fin.
func (v *MondeVivant) Reconduire(batiment, produit string, oui bool) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Reconduire(m, batiment, produit, oui) })
}

// Chiffrer dit ce que donnerait un achat, ou pourquoi il serait refusé. Rien ne change.
func (v *MondeVivant) Chiffrer(id, produit string, voie domaine.Voie, parJour int) (VueOffreAchat, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	c := v.catalogue
	if _, err := domaine.Fournir(c, v.monde, id, produit, voie, parJour); err != nil {
		return VueOffreAchat{}, err
	}
	b := *batiment(v.joueur(), id)
	p, _ := c.Produit(b.Produit)
	o := VueOffreAchat{Produit: p.Nom, Prix: v.monde.PrixImport(c, produit), CoutActuel: b.Sortie.CoutDeRevient(c), Surplus: max(0, parJour-v.monde.Manque(c, b, produit))}
	o.ParJour = domaine.Centimes(min(parJour, b.Consommation(c, produit))) * o.Prix
	if voie == domaine.Contrat {
		o.Prix = c.PrixContrat(produit)
		o.ParJour = domaine.Centimes(parJour) * o.Prix
		o.Engagement = domaine.Centimes(c.Fournisseurs.Duree) * o.ParJour
	}
	o.Cout = v.monde.CoutAvec(c, b, produit, o.Prix, parJour)
	if p.Besoin > 0 {
		prix := v.prixDeVente(b.Id, p)
		marge, actuelle := prix-o.Cout, prix-o.CoutActuel
		o.Marge, o.MargeActuelle = &marge, &actuelle
	}
	return o, nil
}

// prixDeVente est le plus bas des boutiques que livre un atelier du joueur, même par la route, ou le prix habituel s'il n'en livre aucune.
func (v *MondeVivant) prixDeVente(atelier string, p domaine.Produit) domaine.Centimes {
	joueur, bas := v.joueur(), domaine.Centimes(0)
	livrer := func(a string) {
		if b := batiment(joueur, a); b != nil {
			if r := rayon(b, p.Id); r != nil && (bas == 0 || r.Prix < bas) {
				bas = r.Prix
			}
		}
	}
	for _, x := range v.trajets() {
		if x.De == atelier && !x.Fermee {
			livrer(x.A)
		}
	}
	for _, l := range v.monde.LiensOuverts() {
		if l.De == atelier {
			livrer(l.A)
		}
	}
	if bas == 0 {
		return p.PrixReference
	}
	return bas
}

// voirCouts donne les produits qui n'ont pas coûté au joueur ce que dit le catalogue, dans toutes ses villes.
func (v *MondeVivant) voirCouts() []VueCout {
	couts, batiments := []VueCout{}, v.joueur().Batiments
	for _, p := range v.catalogue.Produits {
		var valeur domaine.Centimes
		quantite := 0
		for _, b := range batiments {
			for _, s := range slices.Concat(b.Entrees, []domaine.Stock{b.Sortie}) {
				if s.Produit == p.Id {
					valeur += s.Valeur
					quantite += s.Quantite
				}
			}
			if r := rayon(&b, p.Id); r != nil {
				valeur += r.Valeur
				quantite += r.Quantite
			}
		}
		if quantite == 0 {
			continue
		}
		cout := (valeur + domaine.Centimes(quantite/2)) / domaine.Centimes(quantite)
		if cout == v.catalogue.Cout(p.Id) {
			continue
		}
		vue := VueCout{Produit: p.Id, Cout: cout}
		if p.Besoin > 0 {
			marge := p.PrixReference - cout
			vue.Marge = &marge
		}
		couts = append(couts, vue)
	}
	return couts
}
