package domaine

import (
	"cmp"
	"slices"
)

// Etape est ce qu'un stock doit à un produit de sa chaîne : son travail, ou ce qu'il a été payé à un autre. Sans produit, c'est le transport
// (décision 0026).
type Etape struct {
	Produit string
	Valeur  Centimes
}

// detail donne les étapes d'une valeur. Sans étapes, elle est toute à son propre produit : une matière, ou un achat.
func detail(produit string, valeur Centimes, etapes []Etape) []Etape {
	if len(etapes) > 0 || valeur == 0 {
		return etapes
	}
	return []Etape{{produit, valeur}}
}

// reunir additionne des étapes, produit par produit. Une liste d'étapes ne change jamais : elle peut être à deux mondes.
func reunir(a, b []Etape) []Etape {
	total := slices.Clone(a)
	for _, e := range b {
		if i := slices.IndexFunc(total, func(x Etape) bool { return x.Produit == e.Produit }); i >= 0 {
			total[i].Valeur += e.Valeur
		} else {
			total = append(total, e)
		}
	}
	return total
}

// repartir ramène des étapes à un autre total, en proportion. Leur somme est ce total, au centime près.
func repartir(etapes []Etape, total Centimes) []Etape {
	var somme, vu, donne Centimes
	for _, e := range etapes {
		somme += e.Valeur
	}
	if somme == 0 {
		return nil
	}
	parts := make([]Etape, len(etapes))
	for i, e := range etapes {
		vu += e.Valeur
		jusquIci := (vu*total + somme/2) / somme
		parts[i] = Etape{e.Produit, jusquIci - donne}
		donne = jusquIci
	}
	return parts
}

// enlever retire à des étapes celles que repartir en a tirées.
func enlever(etapes, parties []Etape) []Etape {
	reste := slices.Clone(etapes)
	for i := range parties {
		reste[i].Valeur -= parties[i].Valeur
	}
	return reste
}

// etapes détaille le coût d'une unité du catalogue : le travail de chaque produit de sa chaîne.
func (c Catalogue) etapes(id string) []Etape {
	p, _ := c.Produit(id)
	toutes := []Etape{{id, p.Travail}}
	for _, i := range p.Recette {
		for range i.Quantite {
			toutes = reunir(toutes, c.etapes(i.Produit))
		}
	}
	return toutes
}

// EtapesDuCout détaille le coût de revient d'une unité de ce stock, dans l'ordre du catalogue, le transport à la fin. Leur somme est
// CoutDeRevient, au centime près.
func (s Stock) EtapesDuCout(c Catalogue) []Etape {
	toutes := c.etapes(s.Produit)
	if s.Cout > 0 {
		toutes = slices.Clone(detail(s.Produit, s.Cout, s.Etapes))
	}
	rang := func(e Etape) int {
		if e.Produit == "" {
			return len(c.Produits)
		}
		return slices.IndexFunc(c.Produits, func(p Produit) bool { return p.Id == e.Produit })
	}
	slices.SortStableFunc(toutes, func(a, b Etape) int { return cmp.Compare(rang(a), rang(b)) })
	return slices.DeleteFunc(repartir(toutes, s.CoutDeRevient(c)), func(e Etape) bool { return e.Valeur == 0 })
}
