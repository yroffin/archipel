package domaine

import (
	"cmp"
	"errors"
	"slices"
)

// Debouche est une boutique d'un concurrent qui pourrait ouvrir un rayon pour vendre ce que le joueur cède en gros (décision 0036). Tout ce qu'il dit se
// déduit de ce qui est public : les rayons, les prix affichés, les distances et le caractère d'une maison.
type Debouche struct {
	Maison   string
	Boutique string
	Ville    string // son plateau, vide sur une map à un niveau
	Km       int
	PrixMax  Centimes // au-delà, elle n'y gagne plus sa marge
	ParJour  float64  // ce qu'elle en vendrait
	neuf     bool     // personne ne vend ce produit là où elle mène
	affiche  Centimes // ce qu'elle en demanderait
}

// Les refus d'une exclusion.
var ErrSansBoutique = errors.New("vous n'avez pas de boutique dans cette ville")

// Exclue dit si le joueur refuse de vendre en gros aux boutiques de cette ville.
func (m Monde) Exclue(ville string) bool { return ville != "" && slices.Contains(m.Exclues, ville) }

// Excluables donne les villes où le joueur a une boutique, et celles qu'il a déjà exclues, dans l'ordre de la map. Il n'y en a pas sur une map à un niveau.
func (m Monde) Excluables() (villes []string) {
	if !m.Carte.DeuxNiveaux() {
		return nil
	}
	ou, siennes := m.Plateaux(), map[string]bool{}
	for _, b := range m.maison(m.Carte.joueur()).Batiments {
		siennes[ou[b.Id]] = siennes[ou[b.Id]] || b.Genre == Boutique
	}
	for _, v := range m.Villes {
		if siennes[v.Id] || m.Exclue(v.Id) {
			villes = append(villes, v.Id)
		}
	}
	return villes
}

// ExclureDuGros refuse de vendre en gros aux boutiques d'une ville, ou l'accepte de nouveau. Celles qui achètent déjà sont livrées pendant le préavis.
func ExclureDuGros(c Catalogue, avant Monde, ville string, exclue bool) (Monde, error) {
	switch {
	case avant.Finie():
		return avant, ErrFinie
	case c.Gros == ReglesDuGros{}:
		return avant, ErrSansGros
	case !slices.Contains(avant.Excluables(), ville):
		return avant, ErrSansBoutique
	case avant.Exclue(ville) == exclue:
		return avant, nil
	}
	m := avant.Copie()
	ou, clients := m.Plateaux(), 0
	for i := range m.Negoces {
		x := &m.Negoces[i]
		vendeur, _ := m.chez(x.De)
		if _, b := m.chez(x.A); !vendeur.Joueur || b.Genre != Boutique || ou[x.A] != ville || x.ParJour == 0 {
			continue
		}
		clients++
		x.Fin = 0
		if exclue {
			x.Fin = m.Jour + c.Gros.Avis
		}
	}
	nom := m.Carte.Noeud(ville).Nom
	if !exclue {
		m.Exclues = slices.DeleteFunc(m.Exclues, func(v string) bool { return v == ville })
		m.noter("%s : vos produits s'y vendent de nouveau en gros.", nom)
		return m, nil
	}
	m.Exclues = append(m.Exclues, ville)
	if clients > 0 {
		m.noter("%s : vous n'y vendez plus en gros aux boutiques. Celles qui vous achètent sont livrées jusqu'au jour %d.", nom, m.Jour+c.Gros.Avis)
	} else {
		m.noter("%s : vous n'y vendez plus en gros aux boutiques.", nom)
	}
	return m, nil
}

// Debouches donne les boutiques des concurrents qui vendraient ce que fait un bâtiment du joueur, à un prix de gros assez bas.
func (m Monde) Debouches(c Catalogue, id string) (tous []Debouche) {
	_, b := m.chez(id)
	p, _ := c.Produit(b.Sortie.Produit)
	if c.Gros == (ReglesDuGros{}) || !c.PeutFaire(Boutique, p.Id) {
		return nil
	}
	for i := range m.Maisons {
		if a := &m.Maisons[i]; !a.Joueur && !a.HorsJeu() {
			if x := m.caractere(c, a.Id); x.Rythme > 0 { // sans lui, elle ne décide de rien
				tous = append(tous, m.etudier(c, a, x).debouches(m.Noeud(id).Ville, p, b.Sortie.Qualite)...)
			}
		}
	}
	return tous
}

// debouches donne les boutiques d'une maison où elle gagnerait à vendre un produit qui vient de cette ville. Ce qu'elle fabrique elle-même dans une ville ne
// s'y achète pas.
func (e *etude) debouches(depuis string, p Produit, qualite float64) (tous []Debouche) {
	for _, plateau := range e.plateaux {
		if e.m.Exclue(plateau) || slices.ContainsFunc(e.ateliers[p.Id], func(b *Batiment) bool { return e.ou[b.Id] == plateau }) {
			continue
		}
		km, transport := 0, Centimes(0)
		if plateau != depuis {
			km = e.m.Carte.separer(e.places[depuis], e.places[plateau])
			if e.c.Transport == (Transport{}) || km == 0 || km > e.c.Gros.Distance {
				continue
			}
			transport = e.c.Transport.auPlus(p, km)
		}
		for _, b := range e.siens[plateau] {
			mene := e.mene[b.Id]
			if b.Genre != Boutique || len(b.Rayons) >= RayonsMax || b.Recoit(p.Id) || len(mene) == 0 {
				continue
			}
			affiche := e.affichable(mene, p)
			d := Debouche{Maison: e.a.Id, Boutique: b.Id, Ville: plateau, Km: km, PrixMax: min(e.c.plafondEnGros(p.Id), affiche*100/Centimes(e.x.Marge)-transport), affiche: affiche}
			if d.PrixMax <= 0 {
				continue
			}
			d.ParJour, _ = e.clientsAu(affiche, mene, p, qualite)
			d.neuf = !slices.ContainsFunc(mene, func(l Lien) bool { return e.vitrines[lieu{l.A, p.Id}] != vitrine{} })
			tous = append(tous, d)
		}
	}
	return tous
}

// acheterEnGros donne le meilleur rayon à ouvrir avec ce que le joueur vend en gros : d'abord là où personne ne vend ce produit, puis celui qui rapporte le
// plus. L'excédent affiché se partage à égalité avec ceux qui achètent déjà.
func (e *etude) acheterEnGros() (choix projet, existe bool) {
	neuf := false
	for _, o := range e.offres {
		p, _ := e.c.Produit(o.Batiment.Sortie.Produit)
		part := o.Quantite / (e.m.clientsServis(o.Batiment.Id) + 1)
		if part == 0 || !e.c.PeutFaire(Boutique, p.Id) {
			continue
		}
		prix := o.Batiment.Gros.Prix
		for _, d := range e.debouches(e.ou[o.Batiment.Id], p, o.Batiment.Sortie.Qualite) {
			b := e.m.batiment(d.Boutique)
			n := min(d.ParJour, float64(b.Capacite(e.c)-b.Fait), float64(part))
			if prix > d.PrixMax || n <= 0 || !e.tientUnRayonDePlus(b) || (neuf && !d.neuf) {
				continue
			}
			rendu := prix
			if d.Km > 0 {
				rendu += e.c.Transport.auPlus(p, d.Km)
			}
			q := projet{produit: p.Id, plateau: d.Ville, boutique: d.Boutique, rayon: true, vendeur: o.Batiment.Id, km: d.Km, parJour: entiers(n),
				cout: Centimes(min(float64(b.PlaceRayon(e.c, p.Id)), 3*n)) * rendu, gain: Centimes(n * float64(d.affiche-rendu))}
			if q.valeur(e.x) > 0 && (!existe || (d.neuf && !neuf) || q.valeur(e.x) > choix.valeur(e.x)) {
				choix, existe, neuf = q, true, d.neuf
			}
		}
	}
	return choix, existe
}

// clientsServis compte ceux à qui un bâtiment vend encore.
func (m Monde) clientsServis(id string) (n int) {
	for _, x := range m.Negoces {
		if x.De == id && x.ParJour > 0 {
			n++
		}
	}
	return n
}

// achete dit si un bâtiment achète ce produit en gros, ou en attend encore.
func (m Monde) achete(id, produit string) bool {
	return slices.ContainsFunc(m.Negoces, func(x Negoce) bool { return x.A == id && x.Produit == produit })
}

// annoncerClient écrit au journal qu'un concurrent ouvre un rayon avec les produits du joueur.
func (m *Monde) annoncerClient(c Catalogue, a *Maison, x Negoce) {
	p, _ := c.Produit(x.Produit)
	_, source := m.chez(x.De)
	m.noter("Nouveau client en gros : %s vend vos produits (%s), %s. Il en prend jusqu'à %d par jour, à %v.", a.Nom, minuscule(p.Nom), m.situer(x.A), x.ParJour, source.Gros.Prix)
}

// faitLuiMeme dit si une maison livre elle-même ce produit à ce bâtiment, depuis la même ville ou par une route.
func (m *Monde) faitLuiMeme(a *Maison, ou map[string]string, id, produit string) bool {
	return slices.ContainsFunc(a.Batiments, func(b Batiment) bool { return b.Sortie.Produit == produit && ou[b.Id] == ou[id] }) ||
		slices.ContainsFunc(m.Trajets, func(x Trajet) bool { return x.A == id && x.Produit == produit && !x.Fermee })
}

// lacherLesFournisseurs laisse chaque concurrent quitter un fournisseur trop cher, qui n'a plus rien, ou dont il n'a plus besoin. Le joueur apprend pourquoi.
func (m *Monde) lacherLesFournisseurs(c Catalogue, ou map[string]string) {
	m.rompre(func(x Negoce) bool {
		a, b := m.chez(x.A)
		vendeur, source := m.chez(x.De)
		if a.Joueur || x.ParJour == 0 {
			return false
		}
		p, _ := c.Produit(x.Produit)
		prix, rayon, raison := source.Gros.Prix, b.rayon(x.Produit), ""
		rendu := prix
		if x.Km > 0 {
			rendu += c.Transport.auPlus(p, x.Km)
		}
		switch ouvert := rayon != nil && rayon.Achete; {
		case !m.accepte(c, a, b, x.Produit, prix, rendu):
			raison = "c'est trop cher"
		case ouvert && m.faitLuiMeme(a, ou, x.A, x.Produit):
			raison = "il en fabrique lui-même"
		case ouvert && (!rayon.EnRupture() || x.Recu > 0 || len(x.EnRoute) > 0), !ouvert && x.Recu > 0:
			return false
		case source.Sortie.Quantite == 0 || ouvert:
			raison = "vous n'en avez plus assez"
		default:
			raison = "il en fabrique assez lui-même"
		}
		if vendeur.Joueur {
			m.noter("Client en gros perdu : %s ne vous achète plus rien (%s, %s), %s.", a.Nom, minuscule(p.Nom), m.situer(x.De), raison)
		}
		return true
	})
}

// revoirLesRayonsAchetes garde garnis les rayons qu'un concurrent a ouverts pour revendre : il y fait venir ce qui suit la demande, change de fournisseur, ou
// ferme celui qui reste vide.
func (m *Monde) revoirLesRayonsAchetes(c Catalogue, a *Maison, toutes []OffreEnGros, ou map[string]string) {
	for i := range a.Batiments {
		b := &a.Batiments[i]
		for j := len(b.Rayons) - 1; j >= 0; j-- {
			r := &b.Rayons[j]
			if !r.Achete {
				continue
			}
			if m.faitLuiMeme(a, ou, b.Id, r.Produit) {
				r.Achete = false
				continue
			}
			if m.achete(b.Id, r.Produit) {
				for k := range m.Negoces {
					if x := &m.Negoces[k]; x.A == b.Id && x.Produit == r.Produit && x.ParJour > 0 {
						x.ParJour = max(x.ParJour, r.Demande)
					}
				}
				continue
			}
			if x, existe := m.autreFournisseur(c, a, b, *r, toutes, ou); existe {
				m.Negoces = append(m.Negoces, x)
				if vendeur, _ := m.chez(x.De); vendeur.Joueur {
					m.annoncerClient(c, a, x)
				}
				continue
			}
			if r.Quantite == 0 && len(b.Rayons) > 1 {
				p, _ := c.Produit(r.Produit)
				m.fermerRayon(b, j)
				if m.joueurPresent(ou[b.Id]) {
					m.noter("%s ferme un rayon : %s (%s).", a.Nom, m.situer(b.Id), minuscule(p.Nom))
				}
			}
		}
	}
}

// autreFournisseur cherche qui d'autre garnirait ce rayon pour le moins cher, transport compris : n'importe quelle maison de la ville, ou le joueur depuis une ville proche.
func (m *Monde) autreFournisseur(c Catalogue, a *Maison, b *Batiment, r Rayon, toutes []OffreEnGros, ou map[string]string) (choix Negoce, existe bool) {
	p, _ := c.Produit(r.Produit)
	bas := Centimes(0)
	for _, o := range toutes {
		if o.Maison == a || o.Quantite == 0 || o.Batiment.Sortie.Produit != p.Id || (o.Maison.Joueur && m.Exclue(ou[b.Id])) {
			continue
		}
		prix, km := o.Batiment.Gros.Prix, 0
		rendu := prix
		if de := ou[o.Batiment.Id]; de != ou[b.Id] {
			km = m.Carte.Distance(de, ou[b.Id])
			if !o.Maison.Joueur || c.Transport == (Transport{}) || km == 0 || km > c.Gros.Distance {
				continue
			}
			rendu += c.Transport.auPlus(p, km)
		}
		if !m.accepte(c, a, b, p.Id, prix, rendu) {
			continue
		}
		if !existe || cmp.Or(cmp.Compare(rendu, bas), cmp.Compare(o.Batiment.Id, choix.De)) < 0 {
			choix, existe, bas = Negoce{De: o.Batiment.Id, A: b.Id, Produit: p.Id, ParJour: max(1, r.Demande), Km: km}, true, rendu
		}
	}
	return choix, existe
}

// Epuisement dit quand un gisement du joueur sera vide, en jours : au rythme d'aujourd'hui, puis si un bâtiment qu'il nourrit en fait plus. Nul, il ne s'use pas.
type Epuisement struct {
	Site         string
	Avant, Apres int
}

// Epuisements suit la chaîne du joueur depuis un bâtiment jusqu'à ses gisements, s'il faisait tant de plus chaque jour. Il ne donne que ceux qui seraient vides
// plus tôt. Chaque fournisseur d'un même produit prend une part égale de ce qui manque.
func (m Monde) Epuisements(c Catalogue, id string, plus int) []Epuisement {
	a, parSite := m.maison(m.Carte.joueur()), map[string]int{}
	var sites []string
	var remonter func(b Batiment, plus int)
	remonter = func(b Batiment, plus int) {
		plus = min(plus, b.Capacite(c)-b.Fait)
		if plus <= 0 {
			return
		}
		if b.Genre == Extraction {
			if parSite[b.Id] == 0 {
				sites = append(sites, b.Id)
			}
			parSite[b.Id] += plus
			return
		}
		p, _ := c.Produit(b.Produit)
		for _, i := range p.Recette {
			var source []Batiment
			for _, x := range a.Batiments {
				if slices.Contains(m.clientsDe(x, i.Produit), b.Id) {
					source = append(source, x)
				}
			}
			for _, x := range source {
				remonter(x, (plus*i.Quantite+len(source)-1)/len(source))
			}
		}
	}
	if b := m.batiment(id); b != nil {
		remonter(*b, plus)
	}
	var tous []Epuisement
	for _, site := range sites {
		b := m.batiment(site)
		reste, fini := m.Reste(c, m.Carte.Noeud(site))
		if !fini || reste == 0 {
			continue
		}
		avant, _ := JoursRestants(reste, b.Fait)
		apres, connu := JoursRestants(reste, min(b.Capacite(c), b.Fait+parSite[site]))
		if connu && (avant == 0 || apres < avant) {
			tous = append(tous, Epuisement{Site: site, Avant: avant, Apres: apres})
		}
	}
	return tous
}
