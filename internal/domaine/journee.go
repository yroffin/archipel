package domaine

import "math"

const (
	// La récolte varie avec le temps qu'il fait.
	pireRecolte     = 0.8
	meilleurRecolte = 1.2
	// Part de la qualité des ingrédients dans celle du produit ; le reste vient de l'atelier.
	poidsIngredients = 0.6
	// La réputation rejoint lentement la qualité vendue, et baisse quand des clients repartent les mains vides.
	pasReputation = 0.01
	peineRupture  = 0.02
	// joursEntreAlertes évite de répéter le même incident.
	joursEntreAlertes = 30
)

// Journee fait vivre un jour au monde et rend le suivant, sans toucher à celui reçu.
func Journee(c Catalogue, avant Monde) Monde {
	m := avant.Copie()
	if m.Finie() {
		return m
	}
	m.Jour++
	for i := range m.Maisons {
		a := &m.Maisons[i]
		a.Ventes, a.Depenses = 0, 0
		if a.Faillite {
			continue
		}
		a.livrer(c)
		for j := range a.Batiments {
			b := &a.Batiments[j]
			a.depenser(b.Frais())
			switch b.Genre {
			case Ferme:
				var meteo float64
				meteo, m.Hasard = Tirer(m.Hasard)
				a.recolter(c, b, pireRecolte+(meilleurRecolte-pireRecolte)*meteo)
			case Atelier:
				a.fabriquer(c, b)
			}
		}
	}
	m.vendre(c)
	for i := range m.Maisons {
		a := &m.Maisons[i]
		if a.Faillite {
			continue
		}
		if a.Joueur {
			m.alerter(a)
		} else {
			m.decider(c, a)
		}
		if a.Tresorerie < -Ecus(decouvertPermis) {
			a.Faillite = true
			m.noter("%s : faillite.", a.Nom)
		}
	}
	return m
}

func (a *Maison) depenser(montant Centimes) {
	a.Tresorerie -= montant
	a.Depenses += montant
}

// livrer pousse chaque sortie vers les bâtiments de la maison qui en ont besoin, tant qu'il y a de la place.
func (a *Maison) livrer(c Catalogue) {
	for i := range a.Batiments {
		de := &a.Batiments[i].Sortie
		for j := range a.Batiments {
			vers := &a.Batiments[j]
			for k := range vers.Entrees {
				s := &vers.Entrees[k]
				if s.Produit != de.Produit {
					continue
				}
				n := max(0, min(de.Quantite, vers.PlaceEntree(c, s.Produit)-s.Quantite))
				s.ajouter(n, de.Qualite)
				de.Quantite -= n
			}
		}
	}
}

func (a *Maison) recolter(c Catalogue, b *Batiment, meteo float64) {
	voulu := int(float64(b.Capacite()) * meteo)
	place := b.PlaceSortie() - b.Sortie.Quantite
	b.Etat = Marche
	if place < voulu {
		b.Etat = Plein
	}
	a.produire(c, b, min(voulu, place), b.savoirFaire())
}

func (a *Maison) fabriquer(c Catalogue, b *Batiment) {
	p, _ := c.Produit(b.Produit)
	voulu := b.Capacite()
	b.Etat = Marche
	if place := b.PlaceSortie() - b.Sortie.Quantite; place < voulu {
		voulu, b.Etat = place, Plein
	}
	qualite, unites := 0.0, 0
	for i, besoin := range p.Recette {
		if possible := b.Entrees[i].Quantite / besoin.Quantite; possible < voulu {
			voulu, b.Etat = possible, Manque
		}
		qualite += b.Entrees[i].Qualite * float64(besoin.Quantite)
		unites += besoin.Quantite
	}
	for i, besoin := range p.Recette {
		b.Entrees[i].Quantite -= voulu * besoin.Quantite
	}
	a.produire(c, b, voulu, poidsIngredients*qualite/float64(unites)+(1-poidsIngredients)*b.savoirFaire())
}

func (a *Maison) produire(c Catalogue, b *Batiment, n int, qualite float64) {
	p, _ := c.Produit(b.Produit)
	b.Fait = max(0, n)
	b.Sortie.ajouter(b.Fait, qualite)
	a.depenser(Centimes(b.Fait) * p.Travail)
}

// attrait dit combien une offre plaît, selon sa qualité, la réputation de la maison et son prix.
func attrait(qualite, reputation float64, prix, reference Centimes) float64 {
	return 3 + 2*qualite + reputation - 3*float64(prix)/float64(reference)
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

// vendre ouvre toutes les boutiques pour la journée.
func (m *Monde) vendre(c Catalogue) {
	type offre struct {
		maison   *Maison
		boutique *Batiment
	}
	for _, p := range c {
		if p.Besoin == 0 {
			continue
		}
		var offres []offre
		var attraits []float64
		for i := range m.Maisons {
			a := &m.Maisons[i]
			for j := range a.Batiments {
				b := &a.Batiments[j]
				if a.Faillite || b.Genre != Boutique || b.Produit != p.Id {
					continue
				}
				offres = append(offres, offre{a, b})
				attraits = append(attraits, attrait(b.Entrees[0].Qualite, a.Reputation, b.Prix, p.PrixReference))
			}
		}
		for i, part := range Parts(attraits) {
			a, b := offres[i].maison, offres[i].boutique
			rayon := &b.Entrees[0]
			b.Part, b.Demande = part, int(math.Round(part*float64(p.Besoin)))
			b.Fait, b.Etat = b.Demande, Marche
			if b.Fait > b.Capacite() {
				b.Fait, b.Etat = b.Capacite(), Sature
			}
			if b.Fait > rayon.Quantite {
				b.Fait, b.Etat = rayon.Quantite, Manque
			}
			rayon.Quantite -= b.Fait
			recette := Centimes(b.Fait) * b.Prix
			a.Tresorerie += recette
			a.Ventes += recette
			a.Reputation += pasReputation * (rayon.Qualite - a.Reputation)
			if b.Demande > 0 {
				a.Reputation -= peineRupture * float64(b.Demande-b.Fait) / float64(b.Demande)
			}
			a.Reputation = min(1, max(0, a.Reputation))
		}
	}
}

// alerter raconte au joueur ce qui coince chez lui.
func (m *Monde) alerter(a *Maison) {
	for i := range a.Batiments {
		b := &a.Batiments[i]
		if b.Etat == Marche || b.Etat == Plein || (b.Alerte > 0 && m.Jour-b.Alerte < joursEntreAlertes) {
			continue
		}
		b.Alerte = m.Jour
		switch {
		case b.Genre == Atelier:
			m.noter("Votre atelier tourne au ralenti : il manque des matières.")
		case b.Etat == Sature:
			m.noter("Votre boutique ne peut pas servir tous ses clients.")
		default:
			m.noter("Votre boutique est en rupture : des clients repartent sans rien.")
		}
	}
}
