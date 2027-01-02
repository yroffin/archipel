package application

import (
	"cmp"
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
}

// VueClientEnGros est un bâtiment d'une autre maison que livre le joueur.
type VueClientEnGros struct {
	Batiment string `json:"batiment"`
	Nom      string `json:"nom"`
	Maison   string `json:"maison"`
	Recu     int    `json:"recu"` // la veille
}

// VendreEnGros met en vente l'excédent d'un bâtiment du joueur, ou le réserve à sa maison avec un prix nul.
func (v *MondeVivant) VendreEnGros(batiment string, prix domaine.Centimes) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) {
		return domaine.VendreEnGros(v.catalogue, m, batiment, prix)
	})
}

// SeFournir achète en gros à une autre maison, ou arrête avec une quantité nulle.
func (v *MondeVivant) SeFournir(de, a string, parJour int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.SeFournir(v.catalogue, m, de, a, parJour) })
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
	vues := []VueOffreEnGros{}
	for _, o := range offres {
		vues = append(vues, v.voirOffreEnGros(o))
	}
	return vues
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
		Avis: v.catalogue.Gros.Avis, Fin: b.Gros.Fin, Vendu: b.Gros.Vendu, Recette: b.Gros.Recette, Clients: []VueClientEnGros{}}
	vue.Conseille = min(vue.PrixMaximal, cout*domaine.Centimes(v.catalogue.Gros.Prix)/100)
	for _, x := range v.monde.Negoces {
		if x.De != b.Id {
			continue
		}
		for _, m := range v.monde.Maisons {
			if client := batiment(m, x.A); client != nil {
				vue.Clients = append(vue.Clients, VueClientEnGros{Batiment: client.Id, Nom: client.Nom, Maison: m.Nom, Recu: x.Recu})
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
