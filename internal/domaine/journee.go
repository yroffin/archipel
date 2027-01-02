package domaine

import (
	"slices"
	"strings"
)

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
	m.changerLeSort(c)
	m.changerLesCommandes(c)
	liens, terres := m.LiensOuverts(), m.Carte.bonnesTerres()
	villes := m.villesUtiles(terres)
	for i := range m.Maisons {
		a := &m.Maisons[i]
		a.Ventes, a.Depenses = 0, a.Interets // ceux d'un remboursement de la veille au soir
		for j := range a.Batiments {
			b := &a.Batiments[j]
			b.Ventes, b.Depenses, b.Achats, b.Honore = 0, 0, 0, 0
			b.Gros.Vendu, b.Gros.Recette, b.Gros.Cout = 0, 0, 0
			if b.Etat == Arret && m.Jour >= b.Reprise {
				b.Etat = Marche
				m.noter("%s rouvre.", m.situer(b.Id))
			}
		}
		if a.HorsJeu() {
			continue
		}
		m.honorer(c, a)
		a.livrer(c, liens, m.Priorites)
		m.transporter(c, a)
		if a.Joueur {
			m.approvisionner(c, a)
		}
	}
	m.commercer(c)
	for i := range m.Maisons {
		a := &m.Maisons[i]
		if a.HorsJeu() {
			continue
		}
		for j := range a.Batiments {
			b := &a.Batiments[j]
			a.depenser(b, b.Frais(c))
			if b.Etat == Arret {
				b.Fait = 0
				continue
			}
			switch b.Genre {
			case Ferme:
				var meteo float64
				meteo, m.Hasard = Tirer(m.Hasard)
				if rendement := m.rendement(b, villes); rendement > 0 {
					a.recolter(c, b, pireRecolte+(meilleurRecolte-pireRecolte)*meteo, rendement*(100+bonus(terres, villes[b.Id], b.Produit))/100)
				} else {
					b.Etat, b.Fait = Panne, 0
				}
			case Extraction:
				if rendement := m.rendement(b, villes); rendement > 0 {
					m.extraire(c, a, b, rendement)
				} else {
					b.Etat, b.Fait = Panne, 0
				}
			case Atelier:
				a.fabriquer(c, b)
			}
		}
	}
	h := m.ouvrirMarche(c)
	m.vendre(c, h)
	m.promouvoir(c, h)
	for i := range m.Maisons {
		a := &m.Maisons[i]
		if a.HorsJeu() {
			continue
		}
		m.prelever(c, a)
		if a.Joueur {
			m.reconduireLesContrats(c, a)
			m.alerter(c, a)
		} else {
			m.decider(c, h, a)
		}
		m.compter(c, a)
		if a.Tresorerie < -Euros(decouvertPermis) {
			a.Faillite = true
			m.noter("%s : faillite.", a.Nom)
			m.fermerLeGros(c, a)
			m.liquider(a)
		}
	}
	m.deciderLeGros(c)
	m.sEtendre(c)
	m.coter(c)
	m.convoiter(c)
	m.juger(c)
	return m
}

// livrer fait suivre aux produits les liens ouverts. Un bâtiment à l'arrêt ne reçoit rien. Quand une sortie a plusieurs liens, l'atelier
// prioritaire se sert d'abord, s'il y en a un. Puis chacun des autres reçoit une part égale, et ce que ses voisins n'ont pas pu prendre.
func (a *Maison) livrer(c Catalogue, liens, priorites []Lien) {
	a.Flux = nil // un nouveau : l'ancien appartient au monde de la veille
	rangs := make(map[string]int, len(a.Batiments))
	for i, b := range a.Batiments {
		rangs[b.Id] = i
	}
	departs := make([][]int, len(a.Batiments))
	for _, l := range liens {
		de, existe := rangs[l.De]
		if vers, la := rangs[l.A]; existe && la {
			departs[de] = append(departs[de], vers)
		}
	}
	for i, arrivees := range departs {
		b := &a.Batiments[i]
		var places []*Stock
		var libres []int
		debut, premier := len(a.Flux), -1
		for _, j := range arrivees {
			vers := &a.Batiments[j]
			if s, place := vers.reserve(c, b.Sortie.Produit); s != nil && vers.Etat != Arret {
				if slices.ContainsFunc(priorites, func(l Lien) bool { return l.De == b.Id && l.A == vers.Id }) {
					premier = len(places)
				}
				places = append(places, s)
				libres = append(libres, max(0, place-s.Quantite))
				a.Flux = append(a.Flux, Flux{De: b.Id, A: vers.Id, Produit: s.Produit})
			}
		}
		envoyer := func(n, envoi int) {
			envoi = min(envoi, libres[n])
			valeur, etapes := b.Sortie.detacher(envoi)
			places[n].ajouter(envoi, b.Sortie.Qualite, valeur, etapes...)
			libres[n] -= envoi
			a.Flux[debut+n].Quantite += envoi
		}
		autres := len(places)
		if premier >= 0 {
			envoyer(premier, b.Sortie.Quantite)
			autres--
		}
		for _, equitable := range []bool{true, false} {
			attendent := autres
			for n := range places {
				if n == premier {
					continue
				}
				envoi := b.Sortie.Quantite
				if equitable {
					envoi /= attendent
					attendent--
				}
				envoyer(n, envoi)
			}
		}
	}
}

func (a *Maison) recolter(c Catalogue, b *Batiment, meteo float64, rendement int) {
	voulu := int(float64(b.Capacite(c))*meteo) * rendement / 100
	place := b.PlaceSortie(c) - b.Sortie.Quantite
	b.Etat = Marche
	if place < voulu {
		b.Etat = Plein
	}
	a.produire(c, b, min(voulu, place), b.savoirFaire(), 0)
}

func (a *Maison) fabriquer(c Catalogue, b *Batiment) {
	p, _ := c.Produit(b.Produit)
	voulu := b.Capacite(c)
	b.Etat = Marche
	if place := b.PlaceSortie(c) - b.Sortie.Quantite; place < voulu {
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
	matieres, etapes := Centimes(0), []Etape(nil)
	for i, besoin := range p.Recette {
		valeur, siennes := b.Entrees[i].detacher(voulu * besoin.Quantite)
		matieres += valeur
		if a.Joueur { // le détail des concurrents ne se montre pas
			etapes = reunir(etapes, detail(besoin.Produit, valeur, siennes))
		}
	}
	a.produire(c, b, voulu, poidsIngredients*qualite/float64(unites)+(1-poidsIngredients)*b.savoirFaire(), matieres, etapes...)
}

// produire ajoute ce qui sort d'un bâtiment. Une unité coûte ce qu'ont coûté ses matières, étape par étape, et son travail.
func (a *Maison) produire(c Catalogue, b *Batiment, n int, qualite float64, matieres Centimes, etapes ...Etape) {
	p, _ := c.Produit(b.Produit)
	b.Fait = max(0, n)
	travail := Centimes(b.Fait) * p.Travail
	if len(etapes) > 0 {
		etapes = append(etapes, Etape{p.Id, travail})
	}
	b.Sortie.ajouter(b.Fait, qualite, matieres+travail, etapes...)
	a.depenser(b, travail)
}

// alerter raconte au joueur ce qui coince chez lui.
func (m *Monde) alerter(c Catalogue, a *Maison) {
	for i := range a.Batiments {
		b := &a.Batiments[i]
		if b.Etat == Marche || b.Etat == Plein || b.Etat == Arret || b.Etat == Epuise || b.Etat == Panne || (b.Alerte > 0 && m.Jour-b.Alerte < joursEntreAlertes) {
			continue
		}
		b.Alerte = m.Jour
		switch {
		case b.Genre == Atelier:
			m.noter("%s : travail au ralenti, il manque des matières (%s).", m.situer(b.Id), strings.ToLower(strings.Join(b.Manques(c), ", ")))
		case b.Etat == Sature:
			m.noter("%s : trop de clients pour sa taille.", m.situer(b.Id))
		default:
			m.noter("%s : rupture (%s), des clients repartent sans rien.", m.situer(b.Id), b.ruptures(c))
		}
	}
}

// ruptures nomme les produits qui manquent en rayon.
func (b Batiment) ruptures(c Catalogue) string {
	var noms []string
	for _, r := range b.Rayons {
		if r.EnRupture() {
			p, _ := c.Produit(r.Produit)
			noms = append(noms, minuscule(p.Nom))
		}
	}
	return strings.Join(noms, ", ")
}
