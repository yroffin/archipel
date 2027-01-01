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
	m.apparaitre(c)
	for i := range m.Maisons {
		a := &m.Maisons[i]
		a.Ventes, a.Depenses = 0, 0
		if a.Faillite {
			continue
		}
		a.livrer(c, m.Carte.Liens)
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
		if a.Tresorerie < -Euros(decouvertPermis) {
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

// livrer fait suivre aux produits les liens de la map. Quand une sortie a plusieurs liens, chacun reçoit une part égale, puis
// ce que les autres n'ont pas pu prendre.
func (a *Maison) livrer(c Catalogue, liens []Lien) {
	a.Flux = nil // un nouveau : l'ancien appartient au monde de la veille
	for i := range a.Batiments {
		b := &a.Batiments[i]
		var places []*Stock
		var libres []int
		debut := len(a.Flux)
		for _, l := range liens {
			if l.De != b.Id {
				continue
			}
			for j := range a.Batiments {
				vers := &a.Batiments[j]
				for k := range vers.Entrees {
					if s := &vers.Entrees[k]; vers.Id == l.A && s.Produit == b.Sortie.Produit {
						places = append(places, s)
						libres = append(libres, max(0, vers.PlaceEntree(c, s.Produit)-s.Quantite))
						a.Flux = append(a.Flux, Flux{De: b.Id, A: vers.Id, Produit: s.Produit})
					}
				}
			}
		}
		for _, equitable := range []bool{true, false} {
			for n := range places {
				envoi := b.Sortie.Quantite
				if equitable {
					envoi /= len(places) - n
				}
				envoi = min(envoi, libres[n])
				places[n].ajouter(envoi, b.Sortie.Qualite)
				libres[n] -= envoi
				b.Sortie.Quantite -= envoi
				a.Flux[debut+n].Quantite += envoi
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

// vendre ouvre toutes les boutiques pour la journée : chaque ville choisit, puis chaque boutique sert ce qu'elle peut.
func (m *Monde) vendre(c Catalogue) {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			m.Maisons[i].Batiments[j].Demande = 0
		}
	}
	for i := range m.Villes {
		m.choisir(c, &m.Villes[i])
	}
	for i := range m.Maisons {
		a := &m.Maisons[i]
		for j := range a.Batiments {
			if b := &a.Batiments[j]; b.Genre == Boutique && !a.Faillite {
				p, _ := c.Produit(b.Produit)
				b.Part = float64(b.Demande) / float64(max(1, m.besoinServi(b.Id, p)))
				a.servir(b)
				m.repartir(b)
			}
		}
	}
}

// besoinServi est ce que veulent ensemble les villes où mène une boutique.
func (m *Monde) besoinServi(boutique string, p Produit) (total int) {
	for _, v := range m.Villes {
		if v.sert(boutique) {
			total += v.Besoin(p)
		}
	}
	return total
}

// choisir partage les clients d'une ville entre les boutiques qui lui sont reliées, produit par produit.
func (m *Monde) choisir(c Catalogue, v *Ville) {
	for _, p := range c {
		if p.Besoin == 0 {
			continue
		}
		var routes []*Route
		var boutiques []*Batiment
		var attraits []float64
		for i := range v.Routes {
			r := &v.Routes[i]
			a, b := m.boutique(r.Boutique)
			if b == nil || b.Produit != p.Id {
				continue
			}
			r.Clients, r.Ventes, r.Part = 0, 0, 0
			if a.Faillite {
				continue
			}
			routes, boutiques = append(routes, r), append(boutiques, b)
			attraits = append(attraits, attrait(b.Entrees[0].Qualite, a.Reputation, b.Prix, p.PrixReference)-peineDistance*float64(r.Distance-1))
		}
		for i, part := range Parts(attraits) {
			routes[i].Part = part
			routes[i].Clients = int(math.Round(part * float64(v.Besoin(p))))
			boutiques[i].Demande += routes[i].Clients
		}
	}
}

func (m *Monde) boutique(id string) (*Maison, *Batiment) {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			if b := &m.Maisons[i].Batiments[j]; b.Id == id && b.Genre == Boutique {
				return &m.Maisons[i], b
			}
		}
	}
	return nil, nil
}

// servir vend ce que permettent le rayon et la taille de la boutique.
func (a *Maison) servir(b *Batiment) {
	rayon := &b.Entrees[0]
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

// repartir partage les ventes entre les villes, en proportion de leurs clients et sans rien perdre dans les arrondis.
func (m *Monde) repartir(b *Batiment) {
	vus, servis := 0, 0
	for i := range m.Villes {
		for j := range m.Villes[i].Routes {
			if r := &m.Villes[i].Routes[j]; r.Boutique == b.Id && b.Demande > 0 {
				vus += r.Clients
				r.Ventes = b.Fait*vus/b.Demande - servis
				servis += r.Ventes
			}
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
			m.noter("%s : travail au ralenti, il manque des matières.", m.situer(b.Id))
		case b.Etat == Sature:
			m.noter("%s : trop de clients pour sa taille.", m.situer(b.Id))
		default:
			m.noter("%s : rupture, des clients repartent sans rien.", m.situer(b.Id))
		}
	}
}
