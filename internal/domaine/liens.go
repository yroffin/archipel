package domaine

import "slices"

// Liaison est un lien possible entre deux bâtiments du joueur : ils sont dans la même ville, et l'un a besoin de l'autre.
type Liaison struct {
	Lien
	Produit string
	Ouverte bool
}

// LiensOuverts donne les liens où l'on circule : ceux de la map et ceux qui se sont ouverts depuis, sans ceux que le joueur a coupés.
func (m Monde) LiensOuverts() []Lien {
	if len(m.Liens) == 0 && len(m.Coupes) == 0 {
		return m.Carte.Liens
	}
	coupes := make(map[Lien]bool, len(m.Coupes))
	for _, l := range m.Coupes {
		coupes[l] = true
	}
	return slices.DeleteFunc(slices.Concat(m.Carte.Liens, m.Liens), func(l Lien) bool { return coupes[l] })
}

// Liaisons donne tous les liens possibles entre les bâtiments du joueur dans une ville. Sur une map à un niveau, ville est vide.
func (m Monde) Liaisons(ville string) []Liaison {
	ici := map[string]bool{}
	for _, n := range m.Carte.Noeuds {
		if n.Ville == ville {
			ici[n.Id] = true
		}
	}
	ouverts := map[Lien]bool{}
	for _, l := range m.LiensOuverts() {
		ouverts[l] = true
	}
	var liaisons []Liaison
	batiments := m.maison(m.Carte.joueur()).Batiments
	for _, de := range batiments {
		if !ici[de.Id] || de.Sortie.Produit == "" {
			continue
		}
		for _, a := range batiments {
			if l := (Lien{De: de.Id, A: a.Id}); ici[a.Id] && a.Recoit(de.Sortie.Produit) {
				liaisons = append(liaisons, Liaison{Lien: l, Produit: de.Sortie.Produit, Ouverte: ouverts[l]})
			}
		}
	}
	return liaisons
}

// relier ouvre tous les liens possibles d'un bâtiment du joueur, sauf ceux qu'il a coupés.
func (m *Monde) relier(id string) {
	for _, l := range m.Liaisons(m.Carte.Noeud(id).Ville) {
		if (l.De == id || l.A == id) && !l.Ouverte && !slices.Contains(m.Coupes, l.Lien) {
			m.Liens = append(m.Liens, l.Lien)
		}
	}
}

// Choix donne les ateliers entre lesquels un bâtiment du joueur partage ce qu'il produit, et celui qui passe d'abord, s'il y en a un. Il
// faut au moins deux ateliers pour choisir.
func (m Monde) Choix(de string, liaisons []Liaison) (ateliers []string, premier string) {
	for _, l := range liaisons {
		if l.De == de && l.Ouverte && m.batiment(l.A).Genre == Atelier {
			ateliers = append(ateliers, l.A)
			if slices.Contains(m.Priorites, l.Lien) {
				premier = l.A
			}
		}
	}
	if len(ateliers) < 2 {
		return nil, ""
	}
	return ateliers, premier
}

// oublierPriorites efface celles que cette condition désigne.
func (m *Monde) oublierPriorites(lesquelles func(Lien) bool) {
	m.Priorites = slices.DeleteFunc(m.Priorites, lesquelles)
}

// oublierFlux efface ce qui a circulé la veille par un bâtiment qui change. La liste d'avant appartient encore au monde d'avant.
func (a *Maison) oublierFlux(id string) {
	a.Flux = slices.DeleteFunc(slices.Clone(a.Flux), func(f Flux) bool { return f.De == id || f.A == id })
}
