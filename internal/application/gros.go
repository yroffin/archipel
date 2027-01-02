package application

import (
	"cmp"
	"math"
	"slices"

	"github.com/yroffin/archipel/internal/domaine"
)

// VueOffreEnGros est ce qu'une maison vend en gros. Toutes les maisons la voient.
type VueOffreEnGros struct {
	Batiment string           `json:"batiment"` // l'id de celui qui vend
	Nom      string           `json:"nom"`
	Maison   string           `json:"maison"`
	Teinte   Teinte           `json:"teinte"`
	Produit  string           `json:"produit"` // son nom
	Prix     domaine.Centimes `json:"prix"`
	Qualite  float64          `json:"qualite"`
	Quantite int              `json:"quantite"` // ce qu'il devrait avoir en trop demain
	// Revente est nulle pour l'offre du joueur, pour ce que les clients n'achètent pas, et dans la liste des fournisseurs d'un bâtiment.
	Revente *VueRevente `json:"revente"`
}

// VueRevente dit ce que le joueur gagnerait à vendre en boutique ce qu'un concurrent lui cède en gros.
type VueRevente struct {
	Produit   string           `json:"produit"`   // son id
	Habituel  domaine.Centimes `json:"habituel"`  // le prix auquel le rayon ouvre
	Marge     domaine.Centimes `json:"marge"`     // par unité, à ce prix
	Demande   int              `json:"demande"`   // ce que les clients d'ici en veulent chaque jour, toutes boutiques réunies
	Boutiques []VueRevendeur   `json:"boutiques"` // celles du joueur dans cette ville
}

// VueRevendeur est une boutique du joueur qui pourrait ouvrir ce rayon.
type VueRevendeur struct {
	Id    string `json:"id"`
	Nom   string `json:"nom"`
	Refus string `json:"refus"` // ce qui l'en empêche, vide sinon
}

// VueFournisseur est une offre qu'un bâtiment du joueur peut prendre, ou qu'il a prise.
type VueFournisseur struct {
	Offre  VueOffreEnGros `json:"offre"`
	Besoin int            `json:"besoin"` // ses clients de la veille, ou ce qu'un atelier consomme à plein
	// Marge est ce que laisse une unité achetée à ce prix : dans ce rayon, ou sur ce que fait l'atelier. Nulle si les clients n'en achètent pas.
	Marge   *domaine.Centimes `json:"marge"`
	ParJour int               `json:"parJour"` // au plus, 0 si rien ne lui est acheté
	// La veille.
	Recu   int              `json:"recu"`
	Paye   domaine.Centimes `json:"paye"`
	Bloque bool             `json:"bloque"` // la caisse n'a pas suffi à tout
	Fin    int              `json:"fin"`    // le dernier jour d'un fournisseur qui arrête, 0 sinon
}

// VueVenteEnGros est ce qu'un bâtiment du joueur vend aux autres maisons, ou pourrait leur vendre.
type VueVenteEnGros struct {
	Prix        domaine.Centimes `json:"prix"` // 0 si tout est réservé à la maison
	Cout        domaine.Centimes `json:"cout"` // ce que coûte vraiment une unité
	Conseille   domaine.Centimes `json:"conseille"`
	PrixMaximal domaine.Centimes `json:"prixMaximal"`
	Excedent    int              `json:"excedent"` // ce qu'il devrait avoir en trop demain
	Avis        int              `json:"avis"`     // les jours où il livre encore ses clients une fois l'offre retirée
	Fin         int              `json:"fin"`      // le dernier de ces jours, 0 si l'offre n'est pas retirée
	// La veille.
	Vendu   int               `json:"vendu"`
	Recette domaine.Centimes  `json:"recette"`
	Clients []VueClientEnGros `json:"clients"`
	// Villes sont celles où le joueur a une boutique, et où il peut refuser de vendre en gros à celles des autres. Cela vaut pour toute sa maison.
	Villes []VueVilleDeGros `json:"villes"`
}

// VueVilleDeGros est une ville où les boutiques des concurrents peuvent acheter au joueur, ou non.
type VueVilleDeGros struct {
	Id     string `json:"id"`
	Nom    string `json:"nom"`
	Exclue bool   `json:"exclue"`
}

// VueClientEnGros est un bâtiment d'une autre maison que livre le joueur.
type VueClientEnGros struct {
	Batiment string `json:"batiment"`
	Nom      string `json:"nom"`
	Maison   string `json:"maison"`
	Ville    string `json:"ville"`   // son nom, vide si c'est celle du vendeur
	Vendu    int    `json:"vendu"`   // la veille
	EnRoute  int    `json:"enRoute"` // vers une autre ville
	Fin      int    `json:"fin"`     // le dernier jour où il est livré, si sa ville est exclue, 0 sinon
}

// VuePrixDeGros dit ce qu'un prix de gros peut amener, avant de le fixer.
type VuePrixDeGros struct {
	Vendable bool `json:"vendable"` // les clients d'une boutique l'achètent
	// Villes sont celles où des boutiques de concurrents gagneraient à en ouvrir un rayon à ce prix, la plus proche d'abord.
	Villes  []VueVilleAcheteuse `json:"villes"`
	PrixMax domaine.Centimes    `json:"prixMax"` // au-delà, aucune n'y gagne ; 0 si aucune ne peut en ouvrir
	// Gisements sont ceux du joueur que ces clients videraient plus tôt.
	Gisements []VueEpuisement `json:"gisements"`
}

// VueVilleAcheteuse compte les boutiques de concurrents à qui un prix convient.
type VueVilleAcheteuse struct {
	Nom       string `json:"nom"`
	Km        int    `json:"km"`
	Boutiques int    `json:"boutiques"`
}

// VueEpuisement donne deux jours de la partie : celui où un gisement sera vide, et celui où il le serait avec ces clients.
type VueEpuisement struct {
	Nom   string `json:"nom"`
	Avant int    `json:"avant"` // 0 si rien n'en sort aujourd'hui
	Apres int    `json:"apres"`
}

// VendreEnGros met en vente l'excédent d'un bâtiment du joueur, ou le réserve à sa maison avec un prix nul.
func (v *MondeVivant) VendreEnGros(batiment string, prix domaine.Centimes) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.VendreEnGros(v.catalogue, m, batiment, prix)
	})
}

// ExclureDuGros refuse de vendre en gros aux boutiques d'une ville, ou l'accepte de nouveau.
func (v *MondeVivant) ExclureDuGros(ville string, exclue bool) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.ExclureDuGros(v.catalogue, m, ville, exclue)
	})
}

// ChiffrerGros dit qui gagnerait à revendre ce que fait un bâtiment à ce prix, ou pourquoi ce prix serait refusé. Rien ne change.
func (v *MondeVivant) ChiffrerGros(id string, prix domaine.Centimes) (VuePrixDeGros, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	vue := VuePrixDeGros{Villes: []VueVilleAcheteuse{}, Gisements: []VueEpuisement{}}
	if _, err := domaine.VendreEnGros(v.catalogue, v.monde, id, prix); err != nil {
		return vue, err
	}
	vue.Vendable = v.catalogue.PeutFaire(domaine.Boutique, batiment(v.joueur(), id).Sortie.Produit)
	parVille, ordre := map[string]float64{}, []string{} // les boutiques d'une même ville se partageraient ses clients : la meilleure suffit à les compter
	for _, d := range v.monde.Debouches(v.catalogue, id) {
		vue.PrixMax = max(vue.PrixMax, d.PrixMax)
		if prix > d.PrixMax || prix == 0 {
			continue
		}
		i := slices.Index(ordre, d.Ville)
		if i < 0 {
			i = len(ordre)
			ordre = append(ordre, d.Ville)
			vue.Villes = append(vue.Villes, VueVilleAcheteuse{Nom: v.monde.Carte.Noeud(d.Ville).Nom, Km: d.Km})
		}
		vue.Villes[i].Boutiques++
		parVille[d.Ville] = max(parVille[d.Ville], d.ParJour)
	}
	plus := 0.0
	for _, ville := range ordre {
		plus += parVille[ville]
	}
	slices.SortStableFunc(vue.Villes, func(x, y VueVilleAcheteuse) int { return cmp.Compare(x.Km, y.Km) })
	for _, e := range v.monde.Epuisements(v.catalogue, id, int(math.Ceil(plus))) {
		g := VueEpuisement{Nom: batiment(v.joueur(), e.Site).Nom, Apres: v.monde.Jour + e.Apres}
		if e.Avant > 0 {
			g.Avant = v.monde.Jour + e.Avant
		}
		vue.Gisements = append(vue.Gisements, g)
	}
	return vue, nil
}

// SeFournir achète en gros à une autre maison, ou arrête avec une quantité nulle.
func (v *MondeVivant) SeFournir(de, a string, parJour int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.SeFournir(v.catalogue, m, de, a, parJour) })
}

// OuvrirRayonEnGros ouvre un rayon dans une boutique du joueur, et le fait livrer par une autre maison.
func (v *MondeVivant) OuvrirRayonEnGros(de, a string, parJour int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.OuvrirRayonEnGros(v.catalogue, m, de, a, parJour)
	})
}

// voirOffresEnGros donne celles d'une ville, ou d'une map à un niveau : dans l'ordre du catalogue, puis la moins chère d'abord.
func (v *MondeVivant) voirOffresEnGros(ville string) []VueOffreEnGros {
	rangs := map[string]int{}
	for i, p := range v.catalogue.Produits {
		rangs[p.Id] = i
	}
	offres := v.monde.OffresEnGros(ville)
	slices.SortStableFunc(offres, func(x, y domaine.OffreEnGros) int {
		return cmp.Or(cmp.Compare(rangs[x.Batiment.Produit], rangs[y.Batiment.Produit]), cmp.Compare(x.Batiment.Gros.Prix, y.Batiment.Gros.Prix))
	})
	vues, ou := []VueOffreEnGros{}, v.monde.Plateaux()
	for _, o := range offres {
		vue := v.voirOffreEnGros(o)
		vue.Revente = v.voirRevente(o, ou)
		vues = append(vues, vue)
	}
	return vues
}

func (v *MondeVivant) voirRevente(o domaine.OffreEnGros, ou map[string]string) *VueRevente {
	p, _ := v.catalogue.Produit(o.Batiment.Produit)
	if o.Maison.Joueur || !v.catalogue.PeutFaire(domaine.Boutique, p.Id) {
		return nil
	}
	vue, demande := &VueRevente{Produit: p.Id, Habituel: p.PrixReference, Marge: p.PrixReference - o.Batiment.Gros.Prix, Boutiques: []VueRevendeur{}}, 0.0
	for _, ville := range v.monde.Villes {
		if ici := ou[o.Batiment.Id]; ici == "" || ici == ville.Id { // sur une map à un niveau, les clients de toutes les villes
			demande += v.monde.Demande(ville, p)
		}
	}
	vue.Demande = int(math.Round(demande))
	for _, b := range v.joueur().Batiments {
		if b.Genre != domaine.Boutique || ou[b.Id] != ou[o.Batiment.Id] {
			continue
		}
		r := VueRevendeur{Id: b.Id, Nom: b.Nom}
		if err := b.RefusDeRayonEnGros(v.catalogue, p.Id); err != nil {
			r.Refus = err.Error()
		}
		vue.Boutiques = append(vue.Boutiques, r)
	}
	return vue
}

// prixDeGros est celui du concurrent le moins cher qui a ce produit, nul si personne n'en a.
func prixDeGros(offres []VueOffreEnGros, produit string) *domaine.Centimes {
	for _, o := range offres { // la moins chère d'abord
		if o.Produit == produit && o.Revente != nil && o.Quantite > 0 {
			return &o.Prix
		}
	}
	return nil
}

func (v *MondeVivant) voirOffreEnGros(o domaine.OffreEnGros) VueOffreEnGros {
	return VueOffreEnGros{Batiment: o.Batiment.Id, Nom: o.Batiment.Nom, Maison: o.Maison.Nom, Teinte: v.teinte(o.Maison.Id), Produit: v.nommer(o.Batiment.Produit),
		Prix: o.Batiment.Gros.Prix, Qualite: o.Batiment.Sortie.Qualite, Quantite: o.Quantite}
}

// voirFournisseurs donne ceux à qui un bâtiment du joueur achète, puis les autres offres dont il a besoin.
func (v *MondeVivant) voirFournisseurs(b domaine.Batiment, offres []domaine.OffreEnGros) []VueFournisseur {
	vues, pris := []VueFournisseur{}, map[string]bool{}
	for _, x := range v.monde.Negoces {
		if x.A != b.Id {
			continue
		}
		o := v.monde.Fournisseur(x.De)
		vue := v.voirFournisseur(b, o)
		vue.ParJour, vue.Recu, vue.Paye, vue.Bloque, vue.Fin = x.ParJour, x.Recu, x.Paye, x.Bloque, o.Batiment.Gros.Fin
		vues, pris[x.De] = append(vues, vue), true
	}
	libres := []VueFournisseur{}
	for _, o := range offres {
		if !o.Maison.Joueur && !pris[o.Batiment.Id] && b.Recoit(o.Batiment.Produit) {
			libres = append(libres, v.voirFournisseur(b, o))
		}
	}
	slices.SortStableFunc(libres, func(x, y VueFournisseur) int {
		return cmp.Or(cmp.Compare(x.Offre.Produit, y.Offre.Produit), cmp.Compare(x.Offre.Prix, y.Offre.Prix))
	})
	return append(vues, libres...)
}

func (v *MondeVivant) voirFournisseur(b domaine.Batiment, o domaine.OffreEnGros) VueFournisseur {
	produit, prix := o.Batiment.Produit, o.Batiment.Gros.Prix
	vue := VueFournisseur{Offre: v.voirOffreEnGros(o), Besoin: b.Consommation(v.catalogue, produit)}
	if r := rayon(&b, produit); r != nil {
		marge := r.Prix - prix
		vue.Besoin, vue.Marge = r.Demande, &marge
	} else if p, _ := v.catalogue.Produit(b.Produit); p.Besoin > 0 {
		marge := v.prixDeVente(b.Id, p) - v.monde.CoutAvec(v.catalogue, b, produit, prix, vue.Besoin)
		vue.Marge = &marge
	}
	return vue
}

// voirVenteEnGros est nulle pour une boutique, et quand rien ne se vend en gros.
func (v *MondeVivant) voirVenteEnGros(b domaine.Batiment) *VueVenteEnGros {
	if b.Sortie.Produit == "" || v.catalogue.Gros == (domaine.ReglesDuGros{}) {
		return nil
	}
	cout := b.Sortie.CoutDeRevient(v.catalogue)
	vue := &VueVenteEnGros{Prix: b.Gros.Prix, Cout: cout, PrixMaximal: v.catalogue.PrixEnGrosMaximal(b.Produit), Excedent: v.monde.Excedent(b.Id),
		Avis: v.catalogue.Gros.Avis, Fin: b.Gros.Fin, Vendu: b.Gros.Vendu, Recette: b.Gros.Recette, Clients: []VueClientEnGros{}, Villes: []VueVilleDeGros{}}
	for _, ville := range v.monde.Excluables() {
		vue.Villes = append(vue.Villes, VueVilleDeGros{Id: ville, Nom: v.monde.Carte.Noeud(ville).Nom, Exclue: v.monde.Exclue(ville)})
	}
	// Le prix que demanderait un concurrent, mais pas plus que ce qu'un autre accepte de payer, ni moins que le coût.
	plafond := v.catalogue.Cout(b.Produit) * domaine.Centimes(v.catalogue.Gros.Plafond) / 100
	vue.Conseille = min(vue.PrixMaximal, cout*domaine.Centimes(v.catalogue.Gros.Prix)/100, max(cout, plafond))
	for _, x := range v.monde.Negoces {
		if x.De != b.Id {
			continue
		}
		for _, m := range v.monde.Maisons {
			if client := batiment(m, x.A); client != nil {
				c := VueClientEnGros{Batiment: client.Id, Nom: client.Nom, Maison: m.Nom, Vendu: x.Parti, EnRoute: x.EnChemin(), Fin: x.Fin}
				if x.Km > 0 {
					c.Ville = v.monde.Carte.Noeud(v.monde.Noeud(x.A).Ville).Nom
				}
				vue.Clients = append(vue.Clients, c)
			}
		}
	}
	return vue
}

// relierEnGros donne les arêtes entre deux maisons, de la couleur de celle qui vend. Ce que deux concurrents s'échangent reste leur secret.
func (v *MondeVivant) relierEnGros(pl plateau) []VueLien {
	liens, joueur := []VueLien{}, v.joueur()
	for _, x := range v.monde.Negoces {
		if !pl.montre(x.De) || !pl.montre(x.A) {
			continue
		}
		l := VueLien{De: x.De, A: x.A, Teinte: v.teinte(v.monde.Fournisseur(x.De).Maison.Id), Produit: v.nommer(x.Produit)}
		if batiment(joueur, x.De) != nil || batiment(joueur, x.A) != nil {
			l.Quantite = &x.Recu
		}
		liens = append(liens, l)
	}
	return liens
}
