package domaine

import "math"

// etal est un rayon ouvert, avec ce qu'il faut savoir de lui pendant une journée.
type etal struct {
	maison   *Maison
	boutique *Batiment
	rayon    *Rayon
	rang     int   // celui de son produit dans le catalogue
	villes   []int // le rang de celles où il mène
	// Ce qu'elles veulent ensemble, et ce qui lui en revient, avant d'en faire des clients entiers.
	besoin, sien float64
	// De quoi partager ses ventes entre elles.
	vus, servis int
}

// offre est un étal vu d'une ville.
type offre struct {
	*etal
	route *Route
}

// marche retrouve les étals de chaque ville, produit par produit, sans relire tous les bâtiments du pays. Il ne vaut que pour
// une journée, et seulement une fois que tout ce qui devait apparaître est là.
type marche struct {
	etals  map[cle]*etal
	offres [][][]offre // par ville, puis par produit, dans l'ordre du catalogue
	// besoins est ce que veut aujourd'hui chaque ville, dans le même ordre, de ce que quelqu'un y vend.
	besoins [][]float64
}

type cle struct{ boutique, produit string }

func (m *Monde) ouvrirMarche(c Catalogue) marche {
	rangs := make(map[string]int, len(c.Produits))
	for i, p := range c.Produits {
		rangs[p.Id] = i
	}
	h := marche{etals: map[cle]*etal{}, offres: make([][][]offre, len(m.Villes)), besoins: make([][]float64, len(m.Villes))}
	for i := range m.Maisons {
		a := &m.Maisons[i]
		for j := range a.Batiments {
			b := &a.Batiments[j]
			for k := range b.Rayons {
				r := &b.Rayons[k]
				h.etals[cle{b.Id, r.Produit}] = &etal{maison: a, boutique: b, rayon: r}
			}
		}
	}
	for i := range m.Villes {
		v := &m.Villes[i]
		h.offres[i], h.besoins[i] = make([][]offre, len(c.Produits)), make([]float64, len(c.Produits))
		for j := range v.Routes {
			r := &v.Routes[j]
			rang, connu := rangs[r.Produit]
			e := h.etals[cle{r.Boutique, r.Produit}]
			if e == nil || !connu {
				continue
			}
			e.rang = rang
			e.villes = append(e.villes, i)
			if len(h.offres[i][rang]) == 0 {
				h.besoins[i][rang] = m.Demande(*v, c.Produits[rang])
			}
			e.besoin += h.besoins[i][rang]
			h.offres[i][rang] = append(h.offres[i][rang], offre{e, r})
		}
	}
	return h
}

// attrait dit combien une offre plaît, selon sa qualité, la réputation de la maison et son prix. À qualité moyenne et au prix
// habituel, tous les produits plaisent autant.
func (p Produit) attrait(qualite, reputation float64, prix Centimes) float64 {
	cherte := float64(prix) / float64(p.PrixReference)
	if p.Regard == RegardQualite {
		return 1 + 4*qualite + reputation - 2*cherte
	}
	return 3 + 2*qualite + reputation - 3*cherte
}

// Parts partage les clients entre des offres, selon leur attrait. Le reste n'achète rien.
func Parts(attraits []float64) []float64 {
	total := 1.0 // ceux qui n'achètent pas
	for _, a := range attraits {
		total += math.Exp(a)
	}
	parts := make([]float64, len(attraits))
	for i, a := range attraits {
		parts[i] = math.Exp(a) / total
	}
	return parts
}

// vendre ouvre toutes les boutiques pour la journée : chaque ville choisit, puis chaque boutique sert ce qu'elle peut.
func (m *Monde) vendre(c Catalogue, h marche) {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			for k := range m.Maisons[i].Batiments[j].Rayons {
				r := &m.Maisons[i].Batiments[j].Rayons[k]
				r.Demande, r.Part = 0, 0
			}
		}
	}
	for i := range m.Villes {
		for rang, offres := range h.offres[i] {
			if len(offres) > 0 {
				m.Villes[i].choisir(c.Publicite, c.Produits[rang], h.besoins[i][rang], offres)
			}
		}
	}
	for i := range m.Maisons {
		a := &m.Maisons[i]
		for j := range a.Batiments {
			if b := &a.Batiments[j]; b.Genre == Boutique && !a.Faillite {
				for k := range b.Rayons {
					r := &b.Rayons[k]
					if e := h.etals[cle{b.Id, r.Produit}]; e.besoin > 0 {
						r.Part = e.sien / e.besoin
					}
				}
				a.servir(c, b)
			}
		}
	}
	h.repartir()
}

// choisir partage les clients d'une ville entre les boutiques qui lui vendent un produit.
func (v *Ville) choisir(x Publicite, p Produit, besoin float64, offres []offre) {
	ouvertes := make([]offre, 0, len(offres))
	attraits := make([]float64, 0, len(offres))
	for _, o := range offres {
		o.route.Clients, o.route.Ventes, o.route.Part = 0, 0, 0
		if o.maison.Faillite {
			continue
		}
		ouvertes = append(ouvertes, o)
		renommee := x.Renommee(v.Notoriete(o.maison.Id).Part, o.maison.Reputation)
		attraits = append(attraits, p.attrait(o.rayon.Qualite, o.maison.Reputation, o.rayon.Prix)+renommee-peineDistance*float64(o.route.Distance-1))
	}
	for i, part := range Parts(attraits) {
		o := ouvertes[i]
		o.route.attirer(part, besoin)
		o.sien += part * besoin
		o.rayon.Demande += o.route.Clients
	}
}

// servir vend ce que permettent les rayons et la taille de la boutique. Quand elle est trop petite, chaque rayon sert la même
// part de ce qu'il pouvait vendre.
func (a *Maison) servir(c Catalogue, b *Batiment) {
	capacite, possible, demande := b.Capacite(c), 0, 0
	for i := range b.Rayons {
		r := &b.Rayons[i]
		r.Fait = min(r.Demande, r.Quantite)
		possible += r.Fait
		demande += r.Demande
	}
	if possible > capacite {
		vus, servis := 0, 0
		for i := range b.Rayons {
			r := &b.Rayons[i]
			vus += r.Fait
			r.Fait = capacite*vus/possible - servis
			servis += r.Fait
		}
	}
	b.Fait = min(possible, capacite)
	switch {
	case b.Fait == demande:
		b.Etat = Marche
	case b.Fait == capacite:
		b.Etat = Sature
	default:
		b.Etat = Manque
	}
	recette, qualite, poids := Centimes(0), 0.0, 0.0
	for i := range b.Rayons {
		r := &b.Rayons[i]
		r.CoutVendu = r.retirer(r.Fait)
		recette += Centimes(r.Fait) * r.Prix
		p := float64(r.Fait)
		if b.Fait == 0 { // rien de vendu : ce qui est en rayon se voit quand même
			p = 1
		}
		qualite += p * r.Qualite
		poids += p
	}
	a.encaisser(b, recette)
	a.Reputation += pasReputation * (qualite/max(1, poids) - a.Reputation)
	if demande > 0 {
		a.Reputation -= peineRupture * float64(demande-b.Fait) / float64(demande)
	}
	a.Reputation = min(1, max(0, a.Reputation))
}

// repartir partage les ventes entre les villes, en proportion de leurs clients et sans rien perdre dans les arrondis.
func (h marche) repartir() {
	for _, produits := range h.offres {
		for _, offres := range produits {
			for _, o := range offres {
				if o.rayon.Demande > 0 && !o.maison.Faillite {
					o.vus += o.route.Clients
					o.route.Ventes = o.rayon.Fait*o.vus/o.rayon.Demande - o.servis
					o.servis += o.route.Ventes
				}
			}
		}
	}
}

// prixLePlusBas est celui des autres maisons, pour le même produit, dans les villes où mène cet étal. joueur dit si le joueur y
// vend aussi. Une filiale ne compte pas les prix du joueur.
func (h marche) prixLePlusBas(e *etal, filiale bool) (prix Centimes, existe, joueur bool) {
	for _, ville := range e.villes {
		for _, o := range h.offres[ville][e.rang] {
			if o.maison == e.maison || o.maison.Faillite || filiale && o.maison.Joueur {
				continue
			}
			joueur = joueur || o.maison.Joueur
			if !existe || o.rayon.Prix < prix {
				prix, existe = o.rayon.Prix, true
			}
		}
	}
	return prix, existe, joueur
}
