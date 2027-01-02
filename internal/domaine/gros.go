package domaine

import (
	"cmp"
	"errors"
	"slices"
)

// ReglesDuGros dit comment les maisons se vendent entre elles (décisions 0024 et 0036). Nulles, rien ne se vend en gros.
type ReglesDuGros struct {
	Avis    int // les jours où un fournisseur qui arrête livre encore ses clients
	Prix    int // ce que demande un concurrent, en pourcentage de son coût de revient
	Plafond int // ce qu'il accepte de payer, en pourcentage du coût de revient du catalogue
	// Distance est jusqu'où il fait venir ce qu'il achète au joueur, en kilomètres. Nulle, il n'achète que dans sa ville.
	Distance int
	// Seuil est ce qu'un rayon garni par le joueur doit valoir pour lui, en pourcentage de son meilleur projet, pour passer devant.
	Seuil int
}

// EnGros est l'offre d'une ferme, d'une extraction ou d'un atelier. Sans prix, son excédent est réservé à sa maison.
type EnGros struct {
	Prix Centimes
	Fin  int // le dernier jour où une offre retirée livre encore ses clients, 0 tant qu'elle court
	// La veille : ce qui est parti, ce que cela a rapporté, et ce que cela avait coûté.
	Vendu   int
	Recette Centimes
	Cout    Centimes
}

// EnVente dit si une autre maison peut encore la prendre.
func (e EnGros) EnVente() bool { return e.Prix > 0 && e.Fin == 0 }

// Negoce est ce qu'un bâtiment achète à celui d'une autre maison. L'acheteur arrête quand il veut, et paie le transport si l'autre est dans une autre ville.
type Negoce struct {
	De, A   string
	Produit string
	ParJour int     // au plus ; nul, il est fini, et n'attend plus que ce qui roule
	Km      int     // 0 dans une même ville
	Fin     int     // le dernier jour où il livre, quand le joueur a exclu la ville de l'acheteur, 0 sinon
	EnRoute []Envoi // le plus ancien d'abord
	// La veille.
	Parti  int // vendu, et payé
	Recu   int // entré en réserve
	Paye   Centimes
	Bloque bool // la caisse n'a pas suffi à tout
}

// EnChemin est ce qui roule encore vers l'acheteur.
func (x Negoce) EnChemin() int { return attendus(x.EnRoute) }

// OffreEnGros est une offre que toutes les maisons voient.
type OffreEnGros struct {
	Maison   *Maison
	Batiment *Batiment
	Quantite int // ce que sa maison devrait lui laisser demain
}

// Les refus du gros.
var (
	ErrSansGros = errors.New("rien ne se vend en gros ici")
	ErrReserve  = errors.New("cette offre de gros n'est pas à prendre")
	ErrInutile  = errors.New("ce bâtiment n'a pas besoin de ce produit")
	ErrPreavis  = errors.New("il livre encore un client en gros : retirez son offre, puis attendez la fin du préavis")
)

// PrixEnGrosMaximal borne ce qu'un joueur peut demander : autant de fois le coût du catalogue qu'en boutique le prix habituel.
func (c Catalogue) PrixEnGrosMaximal(produit string) Centimes { return PrixMaximal * c.Cout(produit) }

// VendreEnGros met en vente l'excédent d'un bâtiment du joueur, ou en change le prix. Sans prix, il le réserve à sa maison : s'il a des clients, il les
// livre encore pendant le préavis.
func VendreEnGros(c Catalogue, avant Monde, id string, prix Centimes) (Monde, error) {
	return agir(avant, id, func(m *Monde, _ *Maison, b *Batiment) error {
		p, _ := c.Produit(b.Sortie.Produit)
		switch {
		case c.Gros == ReglesDuGros{} || p.Id == "":
			return ErrSansGros
		case prix < 0 || prix > c.PrixEnGrosMaximal(p.Id):
			return ErrPrix
		case prix == 0 && b.Gros.EnVente():
			m.retirerDuGros(c, b)
			if b.Gros.Fin > 0 {
				m.noter("%s : votre offre de gros est retirée. Ses clients sont livrés jusqu'au jour %d.", m.situer(id), b.Gros.Fin)
			} else {
				m.noter("%s garde de nouveau tout pour vous.", m.situer(id))
			}
			return nil
		case prix == 0 || (b.Gros.EnVente() && b.Gros.Prix == prix):
			return nil
		}
		b.Gros.Prix, b.Gros.Fin = prix, 0
		m.noter("%s : votre excédent se vend en gros, à %v (%s).", m.situer(id), prix, minuscule(p.Nom))
		return nil
	})
}

// SeFournir achète en gros à une autre maison pour un bâtiment du joueur, en change la quantité, ou arrête avec une quantité nulle.
func SeFournir(c Catalogue, avant Monde, de, a string, parJour int) (Monde, error) {
	return agir(avant, a, func(m *Monde, acheteur *Maison, b *Batiment) error {
		rang := m.negoce(de, a)
		vendeur, source := m.chez(de)
		switch {
		case parJour < 0 || parJour > quantiteMaxi || (parJour == 0 && rang < 0):
			return ErrQuantite
		case parJour == 0:
			p, _ := c.Produit(m.Negoces[rang].Produit)
			m.Negoces = slices.Delete(m.Negoces, rang, rang+1)
			m.noter("%s n'achète plus en gros à %s (%s).", m.situer(a), vendeur.Nom, minuscule(p.Nom))
			return nil
		case rang >= 0:
			m.Negoces[rang].ParJour = parJour
			return nil
		// Une offre réservée, trop loin ou qui n'existe pas donne le même refus : il n'apprend rien sur les autres.
		case c.Gros == ReglesDuGros{} || source == nil || vendeur.Id == acheteur.Id || vendeur.Faillite || !source.Gros.EnVente() || m.Noeud(de).Ville != m.Noeud(a).Ville:
			return ErrReserve
		case !b.Recoit(source.Sortie.Produit):
			return ErrInutile
		case b.Etat == Arret:
			return ErrFerme
		}
		p, _ := c.Produit(source.Sortie.Produit)
		m.Negoces = append(m.Negoces, Negoce{De: de, A: a, Produit: p.Id, ParJour: parJour})
		m.noter("%s achète en gros à %s : jusqu'à %d par jour, à %v (%s).", m.situer(a), vendeur.Nom, parJour, source.Gros.Prix, minuscule(p.Nom))
		return nil
	})
}

// OuvrirRayonEnGros ouvre dans une boutique du joueur le rayon de ce que vend une autre maison, et la prend pour fournisseur. Si l'un des deux est refusé, rien
// n'est fait.
func OuvrirRayonEnGros(c Catalogue, avant Monde, de, a string, parJour int) (Monde, error) {
	_, source := avant.chez(de)
	if source == nil {
		return avant, ErrReserve
	}
	m, err := AjouterRayon(c, avant, a, source.Sortie.Produit)
	if err != nil {
		return avant, err
	}
	if m, err = SeFournir(c, m, de, a, parJour); err != nil {
		return avant, err
	}
	return m, nil
}

// RefusDeRayonEnGros dit pourquoi une boutique ne peut pas ouvrir un rayon garni en gros, ou rien. L'offre elle-même n'est pas regardée.
func (b Batiment) RefusDeRayonEnGros(c Catalogue, produit string) error {
	if err := b.refuserRayon(c, produit); err != nil {
		return err
	}
	if b.Etat == Arret {
		return ErrFerme
	}
	return nil
}

// rompre finit les achats que cette condition désigne. Ce qui roule arrive : ils ne disparaissent qu'ensuite.
func (m *Monde) rompre(lesquels func(Negoce) bool) {
	for i := range m.Negoces {
		if x := &m.Negoces[i]; lesquels(*x) {
			x.ParJour = 0
		}
	}
	m.rangerNegoces()
}

// rangerNegoces oublie les achats finis dont tout est arrivé.
func (m *Monde) rangerNegoces() {
	m.Negoces = slices.DeleteFunc(m.Negoces, func(x Negoce) bool { return x.ParJour == 0 && len(x.EnRoute) == 0 })
}

// negoce donne le rang de ce que l'un achète à l'autre, ou -1.
func (m Monde) negoce(de, a string) int {
	return slices.IndexFunc(m.Negoces, func(x Negoce) bool { return x.De == de && x.A == a })
}

// chez donne un bâtiment et la maison à qui il est.
func (m *Monde) chez(id string) (*Maison, *Batiment) {
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			if b := &m.Maisons[i].Batiments[j]; b.Id == id {
				return &m.Maisons[i], b
			}
		}
	}
	return nil, nil
}

// ClientsEnGros est le nombre de bâtiments d'autres maisons que celui-ci livre.
func (m Monde) ClientsEnGros(id string) (n int) {
	for _, x := range m.Negoces {
		if x.De == id {
			n++
		}
	}
	return n
}

// RecuEnGros est ce qu'un bâtiment a reçu la veille d'autres maisons.
func (m Monde) RecuEnGros(id, produit string) (n int) {
	for _, x := range m.Negoces {
		if x.A == id && x.Produit == produit {
			n += x.Recu
		}
	}
	return n
}

// OffresEnGros donne ce qui est en vente dans une ville, ou sur toute une map à un niveau. Ce qu'une maison se réserve n'y est pas.
func (m Monde) OffresEnGros(ville string) []OffreEnGros {
	ou := m.Plateaux()
	return slices.DeleteFunc(m.toutesLesOffres(), func(o OffreEnGros) bool { return ou[o.Batiment.Id] != ville })
}

// Fournisseur donne l'offre d'un bâtiment comme la voient ceux qu'il livre, même retirée.
func (m Monde) Fournisseur(id string) OffreEnGros {
	a, b := m.chez(id)
	return OffreEnGros{Maison: a, Batiment: b, Quantite: m.excedents(a)[id]}
}

func (m Monde) toutesLesOffres() []OffreEnGros {
	var offres []OffreEnGros
	for i := range m.Maisons {
		offres = append(offres, m.offresDe(&m.Maisons[i])...)
	}
	return offres
}

func (m Monde) offresDe(a *Maison) (offres []OffreEnGros) {
	if a.Faillite || !slices.ContainsFunc(a.Batiments, func(b Batiment) bool { return b.Gros.EnVente() }) {
		return nil
	}
	restes := m.excedents(a)
	for j := range a.Batiments {
		if b := &a.Batiments[j]; b.Gros.EnVente() {
			offres = append(offres, OffreEnGros{Maison: a, Batiment: b, Quantite: restes[b.Id]})
		}
	}
	return offres
}

// excedents estime ce que les bâtiments d'une maison auront demain en trop, si elle leur prend autant que la veille.
func (m Monde) excedents(a *Maison) map[string]int {
	restes := make(map[string]int, len(a.Batiments))
	for _, b := range a.Batiments {
		restes[b.Id] = b.Sortie.Quantite - b.Honore
	}
	for _, f := range a.Flux {
		restes[f.De] -= f.Quantite
	}
	for _, x := range m.Trajets {
		restes[x.De] -= x.Parti
	}
	for _, b := range a.Batiments {
		restes[b.Id] = max(0, restes[b.Id])
	}
	return restes
}

// Excedent est celui d'un bâtiment du joueur.
func (m Monde) Excedent(id string) int { return m.excedents(m.maison(m.Carte.joueur()))[id] }

// commercer vend aux autres maisons ce que chacune a laissé, une fois que toutes ont livré leurs propres bâtiments. Les vendeurs passent dans l'ordre de
// leurs id, et leurs clients se partagent l'excédent également : l'ordre des maisons ne compte pas.
func (m *Monde) commercer(c Catalogue) {
	if c.Gros == (ReglesDuGros{}) {
		return
	}
	m.finirLesOffres(c)
	m.rompre(func(x Negoce) bool { return x.Fin > 0 && m.Jour > x.Fin })
	var vendeurs []string
	for i := range m.Negoces {
		x := &m.Negoces[i]
		x.Parti, x.Recu, x.Paye, x.Bloque = 0, 0, 0, false
		if len(x.EnRoute) > 0 {
			_, b := m.chez(x.A)
			s, place := b.reserve(c, x.Produit)
			x.EnRoute, x.Recu = recevoir(x.EnRoute, m.Jour, s, place)
		}
		if x.ParJour > 0 && !slices.Contains(vendeurs, x.De) {
			vendeurs = append(vendeurs, x.De)
		}
	}
	slices.Sort(vendeurs)
	for _, id := range vendeurs {
		m.servirEnGros(c, id)
	}
	m.rangerNegoces()
}

func (m *Monde) servirEnGros(c Catalogue, id string) {
	type client struct {
		negoce *Negoce
		maison *Maison
		b      *Batiment
		jours  int // de route
	}
	vendeur, source := m.chez(id)
	p, _ := c.Produit(source.Sortie.Produit)
	prix := source.Gros.Prix
	var clients []client
	var voulus []int
	promis := map[string]Centimes{} // ce que chaque maison dépensera au plus chez ce vendeur
	for i := range m.Negoces {
		x := &m.Negoces[i]
		if x.De != id || x.ParJour == 0 {
			continue
		}
		a, b := m.chez(x.A)
		s, place := b.reserve(c, x.Produit)
		jours, libre, rendu := 0, max(0, place-s.Quantite), prix
		if x.Km > 0 {
			jours, rendu = c.Transport.Jours(x.Km), prix+c.Transport.auPlus(p, x.Km)
			libre = m.placeALArrivee(c, b, nil, x.Produit, jours, 0) // rien d'autre ne garnit ce rayon
		}
		voulu := min(x.ParJour, libre)
		if !a.Joueur && !m.accepte(c, a, b, x.Produit, prix, rendu) {
			voulu = 0
		}
		if fin := cmp.Or(source.Gros.Fin, x.Fin); jours > 0 && fin > 0 && m.Jour+jours > fin { // la dernière livraison arrive avant la fin du préavis
			voulu = 0
		}
		if payable := int(max(0, a.Tresorerie-promis[a.Id]) / rendu); payable < voulu {
			voulu, x.Bloque = payable, true
		}
		promis[a.Id] += Centimes(voulu) * rendu
		clients, voulus = append(clients, client{x, a, b, jours}), append(voulus, voulu)
	}
	for i, n := range partsEgales(source.Sortie.Quantite, voulus) {
		if n == 0 {
			continue
		}
		x, montant, qualite := clients[i], Centimes(n)*prix, source.Sortie.Qualite
		cout := source.Sortie.retirer(n)
		x.maison.acheter(x.b, montant)
		vendeur.encaisser(source, montant)
		x.negoce.Parti, x.negoce.Paye = n, montant
		if x.negoce.Km > 0 {
			transport := c.Transport.Cout(p, x.negoce.Km, n)
			x.maison.Tresorerie -= transport
			x.maison.Depenses += transport
			x.negoce.EnRoute = append(x.negoce.EnRoute, Envoi{Arrivee: m.Jour + x.jours, Quantite: n, Valeur: montant + transport, Qualite: qualite})
		} else {
			s, _ := x.b.reserve(c, x.negoce.Produit)
			s.ajouter(n, qualite, montant)
			x.negoce.Recu = n
		}
		source.Gros.Vendu += n
		source.Gros.Recette += montant
		source.Gros.Cout += cout
	}
}

// partsEgales partage une quantité sans donner à personne plus qu'il ne veut. Ce que l'un laisse va aux autres. Ce qui ne se divise pas n'est à personne :
// le donner au premier ferait compter l'ordre.
func partsEgales(n int, voulus []int) []int {
	parts := make([]int, len(voulus))
	for {
		attendent := 0
		for i, voulu := range voulus {
			if parts[i] < voulu {
				attendent++
			}
		}
		if attendent == 0 || n < attendent {
			return parts
		}
		part := n / attendent
		for i, voulu := range voulus {
			don := min(part, voulu-parts[i])
			parts[i] += don
			n -= don
		}
	}
}

// retirerDuGros arrête une offre : aussitôt sans client, après le préavis sinon.
func (m *Monde) retirerDuGros(c Catalogue, b *Batiment) {
	if m.ClientsEnGros(b.Id) == 0 {
		b.Gros = EnGros{}
		return
	}
	b.Gros.Fin = m.Jour + c.Gros.Avis
}

// finirLesOffres ferme celles dont le préavis est passé.
func (m *Monde) finirLesOffres(c Catalogue) {
	for i := range m.Maisons {
		a := &m.Maisons[i]
		for j := range a.Batiments {
			b := &a.Batiments[j]
			if b.Gros.Prix == 0 || b.Gros.Fin == 0 || m.Jour <= b.Gros.Fin {
				continue
			}
			p, _ := c.Produit(b.Sortie.Produit)
			for _, x := range m.Negoces {
				if client, _ := m.chez(x.A); x.De == b.Id && client.Joueur {
					m.noter("%s : %s ne livre plus en gros (%s).", m.situer(x.A), a.Nom, minuscule(p.Nom))
				}
			}
			if a.Joueur {
				m.noter("%s : votre offre de gros est finie (%s).", m.situer(b.Id), minuscule(p.Nom))
			}
			b.Gros = EnGros{}
			m.rompre(func(x Negoce) bool { return x.De == b.Id })
		}
	}
}

// fermerLeGros arrête d'un coup tout ce qu'une maison en faillite vend et achète. Le journal ne dit que ce qui touche le joueur.
func (m *Monde) fermerLeGros(c Catalogue, a *Maison) {
	m.Negoces = slices.DeleteFunc(m.Negoces, func(x Negoce) bool {
		vendeur, _ := m.chez(x.De)
		acheteur, _ := m.chez(x.A)
		p, _ := c.Produit(x.Produit)
		switch {
		case vendeur == a && acheteur.Joueur:
			m.noter("%s : les livraisons en gros s'arrêtent, %s a fait faillite (%s).", m.situer(x.A), a.Nom, minuscule(p.Nom))
		case acheteur == a && vendeur.Joueur:
			m.noter("%s perd un client en gros, %s a fait faillite (%s).", m.situer(x.De), a.Nom, minuscule(p.Nom))
		}
		return vendeur == a || acheteur == a
	})
	for i := range a.Batiments {
		a.Batiments[i].Gros = EnGros{}
	}
}

// quitterLeGros arrête ce qu'un bâtiment achète en gros, quand il se vend, se transforme ou perd un rayon. Un produit le limite à lui.
func (m *Monde) quitterLeGros(id, produit string) {
	m.Negoces = slices.DeleteFunc(m.Negoces, func(x Negoce) bool { return x.A == id && (produit == "" || x.Produit == produit) })
}

// deciderLeGros fait vendre puis acheter les concurrents. Toutes les offres sont fixées avant que quiconque choisisse : l'ordre des maisons ne compte pas.
func (m *Monde) deciderLeGros(c Catalogue) {
	if c.Gros == (ReglesDuGros{}) {
		return
	}
	semaine := m.Jour%joursEntrePrix == 0
	var liens map[string][]string // ceux que livre chaque bâtiment
	if semaine {
		liens = map[string][]string{}
		for _, l := range m.LiensOuverts() {
			liens[l.De] = append(liens[l.De], l.A)
		}
	}
	for i := range m.Maisons {
		if a := &m.Maisons[i]; !a.Joueur && !a.Faillite {
			m.offrirEnGros(c, a, liens, semaine)
		}
	}
	if semaine {
		m.choisirEnGros(c)
	}
}

// offrirEnGros met en vente, une fois par semaine, ce dont la maison a durablement trop : la réserve est pleine, et aucun des siens n'en manque. Son prix
// reste au-dessus de ce que cela lui coûte vraiment, même entre deux semaines.
func (m *Monde) offrirEnGros(c Catalogue, a *Maison, liens map[string][]string, semaine bool) {
	siens := map[string]*Batiment{}
	if semaine {
		for i := range a.Batiments {
			siens[a.Batiments[i].Id] = &a.Batiments[i]
		}
	}
	for i := range a.Batiments {
		b := &a.Batiments[i]
		if b.Sortie.Produit == "" || (!semaine && b.Gros.Prix == 0) {
			continue
		}
		cout := b.Sortie.CoutDeRevient(c)
		prix := max(cout+1, cout*Centimes(c.Gros.Prix)/100)
		if b.Gros.Prix > 0 && b.Gros.Prix != prix && (semaine || b.Gros.Prix <= cout) {
			m.prevenirEnGros(c, a, b, "%s passe son prix de gros de %v à %v (%s, pour %s).", b.Gros.Prix, prix)
			b.Gros.Prix = prix
		}
		if !semaine {
			continue
		}
		manque := slices.ContainsFunc(liens[b.Id], func(id string) bool { return siens[id] != nil && siens[id].aCourt(c, b.Sortie.Produit) })
		switch {
		case manque && b.Gros.EnVente():
			if m.retirerDuGros(c, b); b.Gros.Fin > 0 {
				m.prevenirEnGros(c, a, b, "%s garde sa production : dernière livraison en gros le jour %d (%s, pour %s).", b.Gros.Fin)
			}
		case !manque && b.Etat == Plein && !b.Gros.EnVente():
			if b.Gros.Fin > 0 {
				m.prevenirEnGros(c, a, b, "%s continue finalement de livrer en gros (%s, pour %s).")
			}
			b.Gros.Prix, b.Gros.Fin = prix, 0
		}
	}
}

// prevenirEnGros écrit au journal ce qui change pour chaque bâtiment du joueur qu'un concurrent livre.
func (m *Monde) prevenirEnGros(c Catalogue, a *Maison, b *Batiment, format string, valeurs ...any) {
	p, _ := c.Produit(b.Sortie.Produit)
	for _, x := range m.Negoces {
		if client, _ := m.chez(x.A); x.De == b.Id && client.Joueur {
			m.noter(format, slices.Concat([]any{a.Nom}, valeurs, []any{minuscule(p.Nom), m.situer(x.A)})...)
		}
	}
}

// choisirEnGros laisse chaque concurrent acheter ce qui lui manque, au moins cher des autres. Il lâche un fournisseur trop cher, ou dont il n'a plus rien
// reçu. Il ne lit que ses propres bâtiments et les offres que tout le monde voit.
func (m *Monde) choisirEnGros(c Catalogue) {
	ou, offres := m.Plateaux(), map[lieu][]OffreEnGros{}
	m.lacherLesFournisseurs(c, ou)
	toutes := m.toutesLesOffres()
	for i := range m.Maisons {
		if a := &m.Maisons[i]; !a.Joueur && !a.HorsJeu() {
			m.revoirLesRayonsAchetes(c, a, toutes, ou)
		}
	}
	for _, o := range toutes {
		if o.Quantite > 0 {
			ici := lieu{ou[o.Batiment.Id], o.Batiment.Sortie.Produit}
			offres[ici] = append(offres[ici], o)
		}
	}
	for i := range m.Maisons {
		a := &m.Maisons[i]
		if a.Joueur || a.Faillite {
			continue
		}
		for j := range a.Batiments {
			b := &a.Batiments[j]
			acheter := func(produit string, parJour int) {
				if m.achete(b.Id, produit) {
					return
				}
				possibles := slices.DeleteFunc(slices.Clone(offres[lieu{ou[b.Id], produit}]), func(o OffreEnGros) bool {
					prix := o.Batiment.Gros.Prix
					return o.Maison == a || !m.accepte(c, a, b, produit, prix, prix) || (o.Maison.Joueur && b.Genre == Boutique && m.Exclue(ou[b.Id]))
				})
				if len(possibles) == 0 {
					return
				}
				o := slices.MinFunc(possibles, func(x, y OffreEnGros) int {
					return cmp.Or(cmp.Compare(x.Batiment.Gros.Prix, y.Batiment.Gros.Prix), cmp.Compare(x.Batiment.Id, y.Batiment.Id))
				})
				m.Negoces = append(m.Negoces, Negoce{De: o.Batiment.Id, A: b.Id, Produit: produit, ParJour: parJour})
				if o.Maison.Joueur {
					p, _ := c.Produit(produit)
					m.noter("%s vous achète en gros : jusqu'à %d par jour, à %v (%s, %s).", a.Nom, parJour, o.Batiment.Gros.Prix, minuscule(p.Nom), m.situer(o.Batiment.Id))
				}
			}
			for _, r := range b.Rayons {
				if r.EnRupture() {
					acheter(r.Produit, r.Demande)
				}
			}
			for _, produit := range b.Manquants(c) {
				acheter(produit, b.Consommation(c, produit))
			}
		}
	}
}

// aCourt dit si un bâtiment a manqué d'un produit la veille.
func (b Batiment) aCourt(c Catalogue, produit string) bool {
	return slices.Contains(b.Manquants(c), produit) || slices.ContainsFunc(b.Rayons, func(r Rayon) bool { return r.Produit == produit && r.EnRupture() })
}

// accepte dit si un concurrent paierait ce prix : pas plus que son plafond, et assez peu pour garder sa marge en rayon, une fois la marchandise rendue chez lui.
func (m *Monde) accepte(c Catalogue, a *Maison, b *Batiment, produit string, prix, rendu Centimes) bool {
	if prix > c.plafondEnGros(produit) {
		return false
	}
	marge := Centimes(m.caractere(c, a.Id).Marge)
	return !slices.ContainsFunc(b.Rayons, func(r Rayon) bool {
		affiche := r.Prix
		if p, _ := c.Produit(produit); r.Achete { // ce rayon n'a que cela : son prix suit ce que coûte la marchandise, jusqu'au prix habituel
			affiche = max(affiche, p.PrixReference)
		}
		return r.Produit == produit && rendu*marge > affiche*100
	})
}

// plafondEnGros est ce qu'un concurrent paie au plus à un autre pour une unité.
func (c Catalogue) plafondEnGros(produit string) Centimes {
	return c.Cout(produit) * Centimes(c.Gros.Plafond) / 100
}

func (r ReglesDuGros) verifier() error {
	switch {
	case r == (ReglesDuGros{}):
		return nil
	case r.Avis < 1:
		return errors.New("gros : un préavis dure au moins 1 jour")
	case r.Prix <= 100:
		return errors.New("gros : un concurrent vend au-dessus de son coût de revient, il faut un prix de plus de 100")
	case r.Plafond < 100:
		return errors.New("gros : le plafond est d'au moins 100")
	case r.Seuil < 0 || r.Seuil > 100:
		return errors.New("gros : le seuil va de 0 à 100")
	case r.Distance < 0:
		return errors.New("gros : une distance n'est pas négative")
	}
	return nil
}
