package domaine

import "slices"

// CompteDeProduit est ce qu'un produit vendu a rapporté en un jour dans une ville (décision 0021). Sans produit, il réunit ce qui ne
// revient à aucun : ce qui est entré en réserve, moins ce qui en est sorti, et les frais des bâtiments qui n'ont rien livré.
type CompteDeProduit struct {
	Produit string
	Vendus  int
	Ventes  Centimes
	Cout    Centimes // ce qu'a vraiment coûté ce qui est vendu
	Frais   Centimes // sa part de ceux des bâtiments, et la pénalité d'une commande manquée
}

// Resultat est ce qu'il a rapporté, tout compris.
func (c CompteDeProduit) Resultat() Centimes { return c.Ventes - c.Cout - c.Frais }

// ParProduit dit si la journée a été comptée par produit. Celles d'avant la décision 0021 ne l'ont pas été.
func (j JourDeCompte) ParProduit() bool {
	return !slices.ContainsFunc(j.Villes, func(v CompteDeVille) bool { return len(v.Produits) == 0 })
}

// produit donne le compte d'un produit dans une ville, et l'ouvre la première fois. Le premier est celui qui n'a pas de produit.
func (v *CompteDeVille) produit(id string) *CompteDeProduit {
	i := slices.IndexFunc(v.Produits, func(p CompteDeProduit) bool { return p.Produit == id })
	if i < 0 {
		i = len(v.Produits)
		v.Produits = append(v.Produits, CompteDeProduit{Produit: id})
	}
	return &v.Produits[i]
}

// vendre compte une vente. Ce qu'elle avait coûté quitte les réserves.
func (v *CompteDeVille) vendre(produit string, n int, ventes, cout Centimes) {
	v.produit("").Cout -= cout
	p := v.produit(produit)
	p.Vendus += n
	p.Ventes += ventes
	p.Cout += cout
}

// compterParProduit ajoute la journée d'un bâtiment aux produits de sa ville.
func (v *CompteDeVille) compterParProduit(c Catalogue, l livraisons, b *Batiment) {
	frais := b.fraisDuJour(c)
	v.produit("").Cout += b.Depenses - frais // le travail et les achats sont entrés en réserve, ou perdus
	for _, r := range b.Rayons {
		if r.Fait > 0 {
			v.vendre(r.Produit, r.Fait, Centimes(r.Fait)*r.Prix, r.CoutVendu)
		}
	}
	if g := b.Gros; g.Vendu > 0 {
		v.vendre(b.Produit, g.Vendu, g.Recette, g.Cout)
	}
	l.partager(b, frais, func(produit string, part Centimes) { v.produit(produit).Frais += part })
}

// fraisDuJour est ce qu'un bâtiment a payé la veille, hors du travail et des achats, qui sont dans le coût de ses stocks.
func (b Batiment) fraisDuJour(c Catalogue) Centimes {
	p, _ := c.Produit(b.Produit)
	return b.Depenses - b.Achats - Centimes(b.Fait)*p.Travail
}

// livraisons retrouve ce que chaque bâtiment d'une maison a livré dans la journée.
type livraisons struct {
	catalogue Catalogue
	batiments map[string]*Batiment
	departs   map[string][]Flux
}

func (a *Maison) livraisons(c Catalogue) livraisons {
	l := livraisons{catalogue: c, batiments: make(map[string]*Batiment, len(a.Batiments)), departs: make(map[string][]Flux, len(a.Batiments))}
	for i := range a.Batiments {
		l.batiments[a.Batiments[i].Id] = &a.Batiments[i]
	}
	for _, f := range a.Flux {
		if f.Quantite > 0 {
			l.departs[f.De] = append(l.departs[f.De], f)
		}
	}
	return l
}

// expedier y ajoute ce qui est parti par la route.
func (l livraisons) expedier(trajets []Trajet) {
	for _, x := range trajets {
		if x.Parti > 0 {
			l.departs[x.De] = append(l.departs[x.De], Flux{De: x.De, A: x.A, Produit: x.Produit, Quantite: x.Parti})
		}
	}
}

// partager donne les frais d'un bâtiment aux produits vendus qu'il a servis dans la journée, selon les quantités. Ce qui va à un ingrédient
// suit les livraisons de l'atelier qui le fait. Le reste d'une division va au dernier servi, et sans livraison, tout va à « aucun produit ».
func (l livraisons) partager(b *Batiment, frais Centimes, donner func(produit string, part Centimes)) {
	type servi struct {
		produit  string    // vide s'il faut suivre vers
		vers     *Batiment // un atelier qui fait un ingrédient
		quantite int
	}
	var servis []servi
	total := 0
	servir := func(s servi) {
		if s.quantite > 0 {
			servis = append(servis, s)
			total += s.quantite
		}
	}
	for _, r := range b.Rayons {
		servir(servi{produit: r.Produit, quantite: r.Fait})
	}
	servir(servi{produit: b.Produit, quantite: b.Honore})
	servir(servi{produit: b.Produit, quantite: b.Gros.Vendu})
	for _, f := range l.departs[b.Id] {
		vers := l.batiments[f.A]
		if vers.Genre == Boutique {
			servir(servi{produit: f.Produit, quantite: f.Quantite})
		} else if p, _ := l.catalogue.Produit(vers.Produit); p.Besoin > 0 {
			servir(servi{produit: p.Id, quantite: f.Quantite})
		} else {
			servir(servi{vers: vers, quantite: f.Quantite})
		}
	}
	if len(servis) == 0 {
		donner("", frais)
		return
	}
	reste := frais
	for i, s := range servis {
		part := frais * Centimes(s.quantite) / Centimes(total)
		if i == len(servis)-1 {
			part = reste
		}
		reste -= part
		if s.vers != nil {
			l.partager(s.vers, part, donner)
		} else {
			donner(s.produit, part)
		}
	}
}
