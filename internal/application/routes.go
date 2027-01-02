package application

import (
	"cmp"
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// VueRecolte est un produit qui se récolte mieux dans une ville.
type VueRecolte struct {
	Produit string `json:"produit"` // son nom
	Bonus   int    `json:"bonus"`   // en pourcentage
}

// VueRoute est une route payante du joueur, entre deux de ses villes.
type VueRoute struct {
	De         string `json:"de"` // les id des bâtiments, et de leurs villes
	A          string `json:"a"`
	VilleDe    string `json:"villeDe"`
	VilleA     string `json:"villeA"`
	NomDe      string `json:"nomDe"`
	NomA       string `json:"nomA"`
	NomVilleDe string `json:"nomVilleDe"`
	NomVilleA  string `json:"nomVilleA"`
	Produit    string `json:"produit"` // son nom
	Km         int    `json:"km"`
	Jours      int    `json:"jours"`   // ce que dure une livraison
	ParJour    int    `json:"parJour"` // au plus
	// ParUnite est ce que coûte le transport d'une unité, et Revient tout ce qu'elle a coûté une fois arrivée, à son prix d'aujourd'hui au départ.
	ParUnite domaine.Centimes `json:"parUnite"`
	Revient  domaine.Centimes `json:"revient"`
	// La veille : ce qui est parti, ce que cela a coûté, et ce qui est arrivé.
	Parti   int              `json:"parti"`
	Cout    domaine.Centimes `json:"cout"`
	Recu    int              `json:"recu"`
	EnRoute int              `json:"enRoute"`
	Arrivee int              `json:"arrivee"` // le jour de la prochaine, 0 si rien n'est en route
	Bloquee bool             `json:"bloquee"` // la caisse n'a pas suffi
	Fermee  bool             `json:"fermee"`  // plus rien ne part, mais ce qui est en route arrive
}

// VueDestination est un bâtiment du joueur, dans une autre ville, où mener une route.
type VueDestination struct {
	Id       string           `json:"id"`
	Nom      string           `json:"nom"`
	Ville    string           `json:"ville"` // son nom
	Km       int              `json:"km"`
	Jours    int              `json:"jours"`
	ParUnite domaine.Centimes `json:"parUnite"`
	Besoin   int              `json:"besoin"` // ses clients de la veille, ou ce qu'un atelier consomme à plein
}

// VueOffreRoute dit ce que donnerait une route, avant de l'ouvrir.
type VueOffreRoute struct {
	Km       int              `json:"km"`
	Jours    int              `json:"jours"`
	ParUnite domaine.Centimes `json:"parUnite"`
	ParJour  domaine.Centimes `json:"parJour"` // au plus
	Revient  domaine.Centimes `json:"revient"` // tout ce qu'une unité aura coûté une fois arrivée
	// Marge est ce qu'elle laisse, au prix de la boutique où elle arrive. Nulle si elle arrive dans un atelier.
	Marge *domaine.Centimes `json:"marge"`
}

// Expedier ouvre une route du joueur, en change la quantité, ou la ferme.
func (v *MondeVivant) Expedier(de, a string, parJour int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Expedier(v.catalogue, m, de, a, parJour) })
}

// VoirDestinations donne où une route peut partir d'un bâtiment du joueur, le plus proche d'abord.
func (v *MondeVivant) VoirDestinations(de string) []VueDestination {
	v.mu.Lock()
	defer v.mu.Unlock()
	vues, carte, t := []VueDestination{}, v.monde.Carte, v.catalogue.Transport
	for _, b := range v.monde.Destinations(v.catalogue, de) {
		p, _ := v.catalogue.Produit(batiment(v.joueur(), de).Sortie.Produit)
		ville := carte.Noeud(b.Id).Ville
		vue := VueDestination{Id: b.Id, Nom: b.Nom, Ville: carte.Noeud(ville).Nom, Km: carte.Distance(carte.Noeud(de).Ville, ville), Besoin: b.Consommation(v.catalogue, p.Id)}
		if r := rayon(&b, p.Id); r != nil {
			vue.Besoin = r.Demande
		}
		vue.Jours, vue.ParUnite = t.Jours(vue.Km), t.Cout(p, vue.Km, 1)
		vues = append(vues, vue)
	}
	slices.SortStableFunc(vues, func(a, b VueDestination) int { return cmp.Compare(a.Km, b.Km) })
	return vues
}

// ChiffrerRoute dit ce que donnerait une route, ou pourquoi elle serait refusée. Rien ne change.
func (v *MondeVivant) ChiffrerRoute(de, a string, parJour int) (VueOffreRoute, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	apres, err := domaine.Expedier(v.catalogue, v.monde, de, a, parJour)
	if err != nil {
		return VueOffreRoute{}, err
	}
	depart := batiment(v.joueur(), de)
	i := slices.IndexFunc(apres.Trajets, func(x domaine.Trajet) bool { return x.De == de && x.A == a && x.Produit == depart.Sortie.Produit })
	if i < 0 { // fermée : il n'y a plus rien à chiffrer
		return VueOffreRoute{}, nil
	}
	p, _ := v.catalogue.Produit(depart.Sortie.Produit)
	t, km := v.catalogue.Transport, apres.Trajets[i].Km
	o := VueOffreRoute{Km: km, Jours: t.Jours(km), ParUnite: t.Cout(p, km, 1), ParJour: t.Cout(p, km, parJour)}
	o.Revient = depart.Sortie.CoutDeRevient(v.catalogue) + o.ParUnite
	if r := rayon(batiment(v.joueur(), a), p.Id); r != nil {
		marge := r.Prix - o.Revient
		o.Marge = &marge
	}
	return o, nil
}

// trajets donne les routes du joueur. Celles des concurrents restent leur secret.
func (v *MondeVivant) trajets() []domaine.Trajet { return v.monde.TrajetsDe(v.joueur().Id) }

func (v *MondeVivant) voirRoutes() []VueRoute {
	vues, carte, joueur, t := []VueRoute{}, v.monde.Carte, v.joueur(), v.catalogue.Transport
	for _, x := range v.trajets() {
		p, _ := v.catalogue.Produit(x.Produit)
		de, a := carte.Noeud(x.De), carte.Noeud(x.A)
		r := VueRoute{De: x.De, A: x.A, VilleDe: de.Ville, VilleA: a.Ville, NomDe: de.Nom, NomA: batiment(joueur, x.A).Nom, NomVilleDe: carte.Noeud(de.Ville).Nom, NomVilleA: carte.Noeud(a.Ville).Nom,
			Produit: p.Nom, Km: x.Km, Jours: t.Jours(x.Km), ParJour: x.ParJour, ParUnite: t.Cout(p, x.Km, 1), Parti: x.Parti, Cout: x.Cout, Recu: x.Recu, EnRoute: x.Attendu(),
			Bloquee: x.Bloquee, Fermee: x.Fermee}
		r.Revient = v.catalogue.Cout(p.Id) + r.ParUnite
		if b := batiment(joueur, x.De); b != nil { // vendu, il ne reste de lui que son nom sur la map
			r.NomDe = b.Nom
			if b.Sortie.Produit == p.Id {
				r.Revient = b.Sortie.CoutDeRevient(v.catalogue) + r.ParUnite
			}
		}
		if len(x.EnRoute) > 0 { // ce qui attend de la place entre au plus tôt demain
			r.Arrivee = max(v.monde.Jour+1, x.EnRoute[0].Arrivee)
		}
		vues = append(vues, r)
	}
	return vues
}

// relierLesVilles donne une arête par sens entre deux villes : toutes les routes y passent, et ses grains sont ce qui est en chemin.
func (v *MondeVivant) relierLesVilles() []VueLien {
	liens := []VueLien{}
	for _, x := range v.trajets() {
		de, a := v.monde.Carte.Noeud(x.De).Ville, v.monde.Carte.Noeud(x.A).Ville
		i := slices.IndexFunc(liens, func(l VueLien) bool { return l.De == de && l.A == a })
		if i < 0 {
			i = len(liens)
			liens = append(liens, VueLien{De: de, A: a, Teinte: Teintes[0], Produit: v.nommer(x.Produit), Quantite: new(int)})
		}
		*liens[i].Quantite += x.Attendu()
	}
	return liens
}

// voirRecoltes donne ce qui se récolte mieux dans une ville.
func (v *MondeVivant) voirRecoltes(ville string) []VueRecolte {
	vues := []VueRecolte{}
	for _, r := range v.monde.Carte.Noeud(ville).Recoltes {
		vues = append(vues, VueRecolte{Produit: v.nommer(r.Produit), Bonus: r.Bonus})
	}
	return vues
}

// bonus est ce que la terre ajoute à une ferme qui ferait ce produit ici, en pourcentage. Les autres bâtiments n'en ont pas.
func (v *MondeVivant) bonus(n domaine.Noeud, genre domaine.Genre, produit string) int {
	if genre != domaine.Ferme {
		return 0
	}
	return v.monde.Carte.Bonus(n, produit)
}
