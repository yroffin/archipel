package domaine

import (
	"cmp"
	"math"
	"slices"
	"strings"
)

// placePrise est la plus grande part d'un marché que l'on compte comme prise : même là, un nouveau venu attire quelques clients.
const placePrise = 0.95

// projet est ce qu'un concurrent peut entreprendre : une chaîne à construire, un rayon à ouvrir, ou une route.
type projet struct {
	produit  string
	plateau  string
	terrains []Noeud // avec leur usage, de la matière à la boutique
	boutique string  // celle qui vendra, neuve ou non
	rayon    bool    // elle est déjà à lui, et gagne un rayon
	depart   string  // l'atelier d'une autre ville qui la livrera par la route, ou rien
	parJour  int     // par cette route
	places   []Place // celles que le projet choisit, sa boutique d'abord
	vendeur  string  // le bâtiment du joueur qui garnira ce rayon en gros, ou rien
	km       int     // jusqu'à lui
	distance int     // de sa boutique à ses clients, si elle est posée
	cout     Centimes
	gain     Centimes // par jour, une fois les frais payés
}

// valeur est ce que rapporte un projet pendant le temps que la maison lui laisse, une fois remboursé.
func (p projet) valeur(x Caractere) Centimes { return p.gain*Centimes(x.Retour) - p.cout }

// vitrine est ce que tout le monde voit d'un produit dans une ville.
type vitrine struct {
	prise, sienne float64  // la part des clients de toutes les maisons, et celle de qui regarde
	bas           Centimes // le prix le plus bas des autres, nul s'il n'y en a pas
}

// etude réunit ce qu'une maison regarde avant de décider : ses propres bâtiments, et ce qui est public, parts, prix et terrains. Elle n'a rien d'autre sur
// les autres maisons.
type etude struct {
	m         *Monde
	c         Catalogue
	a         *Maison
	x         Caractere
	ou        map[string]string // le plateau de chaque nœud
	plateaux  []string
	villes    map[string]*Ville
	mene      map[string][]Lien // des boutiques et des terrains vers les villes
	vitrines  map[lieu]vitrine  // par ville
	terrains  map[string][]Noeud
	ouverts   map[string]int // le nombre de terrains de chaque plateau que la map a mis en vente
	siens     map[string][]*Batiment
	ateliers  map[string][]*Batiment // par produit
	restes    map[string]int         // ce que chacun peut encore faire chaque jour
	commandes map[string]bool        // les plateaux où une ville attend une réponse
	remplir   map[lieu]Centimes      // ce que coûtent des réserves neuves, par genre et par produit
	couts     map[string]Centimes    // de revient, par produit
	places    map[string]*Place      // des villes
	sols      map[string]*sol        // là où l'on choisit sa place
	ids       []string               // des prochains bâtiments posés
	offres    []OffreEnGros          // du joueur
}

// sEtendre laisse chaque concurrent décider, à son rythme, une fois la journée finie pour tous. Comme un ordre du joueur, cela vaut dès le lendemain.
func (m *Monde) sEtendre(c Catalogue) {
	for i := range m.Maisons {
		a := &m.Maisons[i]
		if a.Joueur || a.HorsJeu() {
			continue
		}
		if x := m.caractere(c, a.Id); x.Rythme > 0 && m.Jour%x.Rythme == 0 {
			m.agrandirLesFreins(c, a, x)
			for _, p := range m.etudier(c, a, x).preferes() {
				if m.financer(c, a, x, p.cout) {
					m.entreprendre(c, a, p)
					break
				}
			}
		}
	}
}

func (m *Monde) etudier(c Catalogue, a *Maison, x Caractere) *etude {
	e := &etude{m: m, c: c, a: a, x: x, ou: m.Plateaux(), villes: map[string]*Ville{}, mene: map[string][]Lien{}, vitrines: map[lieu]vitrine{}, terrains: map[string][]Noeud{},
		ouverts: map[string]int{}, siens: map[string][]*Batiment{}, ateliers: map[string][]*Batiment{}, restes: map[string]int{}, commandes: map[string]bool{}, remplir: map[lieu]Centimes{}, couts: map[string]Centimes{}, places: map[string]*Place{}, ids: []string{}}
	e.sols = m.sols(c, e.ou)
	e.offres = m.offresDe(m.maison(m.Carte.joueur()))
	niveaux := m.Carte.DeuxNiveaux()
	comptoirs := map[cle]Centimes{} // les prix affichés par les autres
	miens := map[string]bool{}
	for i := range m.Maisons {
		autre := &m.Maisons[i]
		for j := range autre.Batiments {
			b := &autre.Batiments[j]
			if autre == a {
				miens[b.Id] = true
				e.siens[e.ou[b.Id]] = append(e.siens[e.ou[b.Id]], b)
				if b.Genre == Atelier {
					e.ateliers[b.Produit] = append(e.ateliers[b.Produit], b)
				}
			} else if !autre.Faillite {
				for _, r := range b.Rayons {
					comptoirs[cle{b.Id, r.Produit}] = r.Prix
				}
			}
		}
	}
	for i := range m.Villes {
		v := &m.Villes[i]
		e.villes[v.Id] = v
		if p := m.Carte.plateau(v.Id, niveaux); !slices.Contains(e.plateaux, p) {
			e.plateaux = append(e.plateaux, p)
		}
		for _, r := range v.Routes {
			ici := lieu{v.Id, r.Produit}
			x := e.vitrines[ici]
			if prix, autre := comptoirs[cle{r.Boutique, r.Produit}]; autre {
				x.prise += r.Part
				if x.bas == 0 || prix < x.bas {
					x.bas = prix
				}
			} else if miens[r.Boutique] {
				x.prise += r.Part
				x.sienne += r.Part
			}
			e.vitrines[ici] = x
		}
	}
	for _, l := range m.versLesVilles() {
		if e.villes[l.A] != nil {
			e.mene[l.De] = append(e.mene[l.De], l)
		}
	}
	for _, n := range m.Terrains(c) {
		e.terrains[n.Ville] = append(e.terrains[n.Ville], n)
	}
	for _, n := range m.Carte.Noeuds {
		if n.AVendre > 0 && n.Apparait <= m.Jour {
			e.ouverts[n.Ville]++
		}
		if n.Genre == CentreVille {
			e.places[n.Id] = n.Place
		}
	}
	for _, x := range m.Commandes {
		if x.Libre() {
			e.commandes[m.Carte.plateau(x.Ville, niveaux)] = true
		}
	}
	promis := map[string]int{} // à des routes trop récentes pour que l'atelier les sente déjà
	for _, x := range m.Trajets {
		if !x.Fermee && x.Maison == a.Id && m.Jour-m.batiment(x.A).Reprise < joursDeRemplissage {
			promis[x.De] += max(0, x.ParJour-x.Parti)
		}
	}
	// Une matière avant ce qui s'en sert : le catalogue est dans cet ordre.
	for _, p := range c.Produits {
		e.couts[p.Id] = c.Cout(p.Id)
		for i := range a.Batiments {
			if b := &a.Batiments[i]; b.Produit == p.Id {
				e.restes[b.Id] = max(0, e.marge(p, b)-promis[b.Id])
			}
		}
	}
	return e
}

// marge est ce qu'un bâtiment ferait de plus chaque jour si on le lui prenait. Seul celui dont la réserve est pleine en a, et un atelier demande que ceux qui
// le fournissent en aient aussi.
func (e *etude) marge(p Produit, b *Batiment) int {
	if b.Etat != Plein {
		return 0
	}
	n := b.Capacite(e.c) - b.Fait
	for _, i := range p.Recette {
		amont := 0
		for _, f := range e.siens[e.ou[b.Id]] {
			if f.Produit == i.Produit {
				amont += e.restes[f.Id]
			}
		}
		n = min(n, amont/i.Quantite)
	}
	return n
}

// etalage est une boutique où vendre un produit de plus : une des siennes, ou un terrain.
type etalage struct {
	id     string
	sienne *Batiment
	noeud  Noeud
	mene   []Lien       // vers ses clients
	pose   *Emplacement // nul si la map en a fait un terrain
}

// aGarnir donne ses boutiques d'un plateau qui ont la place d'un rayon de plus.
func (e *etude) aGarnir(plateau string) (boutiques []*Batiment) {
	for _, b := range e.siens[plateau] {
		if b.Genre == Boutique && len(b.Rayons) < RayonsMax && e.tientUnRayonDePlus(b) {
			boutiques = append(boutiques, b)
		}
	}
	return boutiques
}

// etalages donne les boutiques possibles d'un plateau : les siennes à garnir, puis un terrain prévu pour ce produit, puis un terrain libre. Là où l'on choisit sa
// place, c'est la plus proche du centre.
func (e *etude) etalages(siennes []*Batiment, plateau string, p Produit) []etalage {
	var tous []etalage
	for _, b := range siennes {
		if !b.Recoit(p.Id) {
			tous = append(tous, etalage{id: b.Id, sienne: b, mene: e.mene[b.Id]})
		}
	}
	fixe, libre := false, false
	for _, n := range e.terrains[plateau] {
		switch {
		case n.Genre == Boutique && !fixe && slices.Equal(n.EnRayon(), []string{p.Id}):
			fixe = true
			tous = append(tous, etalage{id: n.Id, noeud: n, mene: e.mene[n.Id]})
		case n.Genre == Libre && !libre:
			libre = true
			if choisi, err := n.Choisir(e.c, Boutique, []string{p.Id}); err == nil {
				tous = append(tous, etalage{id: n.Id, noeud: choisi, mene: e.mene[n.Id]})
			}
		}
	}
	if ici, n, existe := e.poser(plateau, Boutique, p, nil); existe {
		tous = append(tous, etalage{id: n.Id, noeud: n, mene: []Lien{{De: n.Id, A: plateau, Distance: ici.Distance}}, pose: &ici})
	}
	return tous
}

// poser choisit une place pour un bâtiment de plus, à côté de celles que le projet a déjà choisies. existe est faux s'il n'y en a pas, ou si la map n'a que des
// terrains.
func (e *etude) poser(plateau string, genre Genre, p Produit, deja []Place) (ici Emplacement, n Noeud, existe bool) {
	s := e.sols[plateau]
	if s == nil || !genre.peutFaire(p) {
		return ici, n, false
	}
	if ici, existe = s.trouver(genre, deja); existe {
		for len(e.ids) <= len(deja) {
			e.ids = append(e.ids, idPose(e.m.Posees+len(e.ids)+1))
		}
		n = ici.noeud(Noeud{Genre: genre, Produit: p.Id}, plateau, e.ids[len(deja)])
	}
	return ici, n, existe
}

// tientUnRayonDePlus dit si les rayons d'une boutique tiendraient encore une journée une fois la réserve partagée à un de plus.
func (e *etude) tientUnRayonDePlus(b *Batiment) bool {
	plus := *b
	plus.Rayons = append(slices.Clone(b.Rayons), Rayon{})
	return b.Etat != Sature && !slices.ContainsFunc(b.Rayons, func(r Rayon) bool { return r.Demande > plus.PlaceRayon(e.c, r.Produit) })
}

// clients estime ce qu'une boutique de plus vendrait chaque jour de ce produit, une fois retiré ce qu'elle prendrait aux siennes, et à quel prix. Les parts affichées
// disent ce que pèsent ceux qui sont déjà là : moins une ville est bien servie, plus il reste à prendre.
func (e *etude) clients(mene []Lien, p Produit, qualite float64) (parJour float64, prix Centimes) {
	return e.clientsAu(max(e.affichable(mene, p), e.couts[p.Id]*Centimes(e.x.Marge)/100), mene, p, qualite)
}

// affichable est le prix qu'il mettrait en rayon s'il ne regardait pas ses coûts : l'habituel, ou un peu moins que le moins cher des autres.
func (e *etude) affichable(mene []Lien, p Produit) Centimes {
	prix := p.PrixReference
	for _, l := range mene {
		if bas := e.vitrines[lieu{l.A, p.Id}].bas; bas > 0 {
			prix = min(prix, bas*pressionSurLesPrix/100)
		}
	}
	return prix
}

func (e *etude) clientsAu(prix Centimes, mene []Lien, p Produit, qualite float64) (float64, Centimes) {
	parJour := 0.0
	for _, l := range mene {
		v, x := e.villes[l.A], e.vitrines[lieu{l.A, p.Id}]
		attrait := p.attrait(qualite, e.a.Reputation, prix) + e.c.Publicite.Renommee(v.Notoriete(e.a.Id).Part, e.a.Reputation) - peineDistance*float64(l.Distance-1)
		poids, autres := math.Exp(attrait), 1/(1-min(placePrise, x.prise))
		parJour += v.Besoin(p) * ((x.sienne*autres+poids)/(autres+poids) - x.sienne)
	}
	return parJour, prix
}

// preferes donne ce que la maison entreprendrait, puis ce qu'elle ferait si elle ne pouvait pas le payer. Revendre ce que fait le joueur ne demande rien à
// construire : cela passe devant dès que le gain n'est pas trop loin de celui de son meilleur projet.
func (e *etude) preferes() (projets []projet) {
	meilleur, existe := e.meilleur()
	if existe {
		projets = append(projets, meilleur)
	}
	revente, trouve := e.acheterEnGros()
	switch {
	case !trouve:
	case existe && revente.valeur(e.x)*100 < meilleur.valeur(e.x)*Centimes(e.c.Gros.Seuil):
		projets = append(projets, revente)
	default:
		projets = slices.Insert(projets, 0, revente)
	}
	return projets
}

// meilleur compare tout ce que la maison peut entreprendre, et garde ce qui rapporte le plus. À égalité, le premier de la map.
func (e *etude) meilleur() (choix projet, existe bool) {
	for _, plateau := range e.plateaux {
		siennes := e.aGarnir(plateau)
		for _, p := range e.c.Produits {
			if p.Besoin == 0 {
				continue
			}
			for _, b := range e.etalages(siennes, plateau, p) {
				for _, q := range e.projets(plateau, p, b, max(0, choix.valeur(e.x))) {
					if v := q.valeur(e.x); v > 0 && (!existe || v > choix.valeur(e.x)) && e.permis(q) {
						choix, existe = q, true
					}
				}
			}
		}
	}
	return choix, existe
}

// permis refuse de vider une ville de ses terrains, ou de ses places libres là où l'on choisit la sienne, et de prendre ceux d'une ville qui attend une réponse à sa commande : le joueur doit garder de quoi la livrer.
func (e *etude) permis(p projet) bool {
	if len(p.terrains) == 0 {
		return true
	}
	ouverts, restent := e.ouverts[p.plateau], len(e.terrains[p.plateau])-len(p.terrains)
	if s := e.sols[p.plateau]; s != nil {
		ouverts, restent = s.depart, s.libres
		for _, n := range p.terrains {
			if n.Genre.compte() {
				restent--
			}
		}
	}
	return !e.commandes[p.plateau] && restent >= max(1, (ouverts*e.x.Laisse+99)/100)
}

// projets donne les façons de remplir ce rayon : avec ce qu'il fait déjà ici et ce qu'il y construit, ou par la route. Une route remplace une chaîne qu'il pourrait avoir
// sur place, quand elle livre pour moins cher : elle n'ouvre pas de marché à ce qui ne peut pas s'y faire.
func (e *etude) projets(plateau string, p Produit, b etalage, plancher Centimes) []projet {
	qualite := 0.5
	if siens := e.ateliers[p.Id]; len(siens) > 0 {
		qualite = siens[0].Sortie.Qualite
	}
	voulu, prix := e.clients(b.mene, p, qualite)
	marge := float64(prix - e.couts[p.Id])
	base := projet{produit: p.Id, plateau: plateau, boutique: b.id, rayon: b.sienne != nil}
	if b.sienne != nil {
		voulu = min(voulu, float64(b.sienne.Capacite(e.c)-b.sienne.Fait))
		base.cout = Centimes(min(float64(b.sienne.PlaceRayon(e.c, p.Id)), 3*voulu)) * e.couts[p.Id]
	} else {
		base.cout = b.noeud.AVendre + e.reserves(b.noeud, p.Id)
		base.gain = -e.c.Fiche(Boutique).Frais
		if b.pose != nil {
			base.places, base.distance = []Place{b.pose.Place}, b.pose.Distance
		}
	}
	if (base.gain+Centimes(math.Ceil(voulu*marge)))*Centimes(e.x.Retour)-base.cout <= plancher { // même sans rien payer d'autre, il ne vaudrait pas ce que l'on a déjà trouvé
		return nil
	}
	var tous []projet
	sur := base
	if n := min(voulu, float64(e.c.parAtelier(p.Id))); e.fournir(&sur, map[string]int{b.id: 1}, p.Id, entiers(n)) {
		if b.sienne == nil {
			sur.terrains = append(sur.terrains, b.noeud)
		}
		sur.gain += Centimes(n * marge)
		tous = append(tous, sur)
		if route, existe := e.parLaRoute(base, p, voulu, marge); existe {
			if b.sienne == nil {
				route.terrains = append(route.terrains, b.noeud)
			}
			tous = append(tous, route)
		}
	}
	return tous
}

// entiers compte ce qu'il faut faire chaque jour pour vendre une quantité qui n'est pas entière.
func entiers(n float64) int { return max(1, int(math.Ceil(n))) }

// reserves est ce que coûte, au plus, de remplir un bâtiment neuf.
func (e *etude) reserves(n Noeud, produit string) Centimes {
	ici := lieu{string(n.Genre), produit}
	cout, connu := e.remplir[ici]
	if !connu {
		cout = NouveauBatiment(e.c, n, false).Remplissage(e.c)
		e.remplir[ici] = cout
	}
	return cout
}

// fournir cherche de quoi faire tant d'un produit chaque jour : un de ses bâtiments qui a de la marge, sinon un terrain, et ainsi de suite jusqu'à la matière. Sans
// toute la chaîne, rien ne se construit : une boutique n'ouvre jamais sans ce qu'elle vend. pris compte ce que ce projet demande déjà à chacun.
func (e *etude) fournir(p *projet, pris map[string]int, produit string, parJour int) bool {
	for _, b := range e.siens[p.plateau] {
		if b.Produit == produit && e.restes[b.Id]-pris[b.Id] >= parJour {
			pris[b.Id] += parJour
			return true
		}
	}
	quoi, _ := e.c.Produit(produit)
	n, existe := e.terrainPour(p, quoi, pris)
	if !existe {
		return false
	}
	pris[n.Id] = 1
	for _, i := range quoi.Recette {
		if !e.fournir(p, pris, i.Produit, parJour*i.Quantite) {
			return false
		}
	}
	p.terrains = append(p.terrains, n)
	p.cout += n.AVendre + e.reserves(n, produit)
	p.gain -= e.c.Fiche(n.Genre).Frais
	return true
}

// terrainPour donne où faire un produit : un terrain prévu pour lui, sinon un terrain libre ou la place la moins chère. Un gisement qui finit ne l'intéresse pas : il ne saurait pas le remplacer.
func (e *etude) terrainPour(q *projet, p Produit, pris map[string]int) (Noeud, bool) {
	genre := Atelier
	if len(p.Recette) == 0 {
		genre = Ferme
	}
	var libre *Noeud
	for i := range e.terrains[q.plateau] {
		n := &e.terrains[q.plateau][i]
		switch {
		case pris[n.Id] > 0 || n.Gisement > 0:
		case n.Genre != Boutique && n.Genre != Libre && n.Produit == p.Id:
			return *n, true
		case n.Genre == Libre && libre == nil && e.c.PeutFaire(genre, p.Id):
			libre = n
		}
	}
	if libre == nil {
		ici, n, existe := e.poser(q.plateau, genre, p, q.places)
		if existe {
			q.places = append(q.places, ici.Place)
		}
		return n, existe
	}
	n, err := libre.Choisir(e.c, genre, []string{p.Id})
	return n, err == nil
}

// parLaRoute garnit un rayon depuis l'atelier d'une autre ville, quand le produit y gagne une fois le transport payé.
func (e *etude) parLaRoute(base projet, p Produit, voulu, marge float64) (choix projet, existe bool) {
	if e.c.Transport == (Transport{}) {
		return base, false
	}
	vers := e.places[base.plateau]
	for _, b := range e.ateliers[p.Id] {
		ville := e.ou[b.Id]
		if ville == base.plateau || e.restes[b.Id] == 0 {
			continue
		}
		km := e.m.Carte.separer(e.places[ville], vers)
		n := min(voulu, float64(e.restes[b.Id]))
		q := base
		q.depart, q.parJour = b.Id, entiers(n)
		if q.gain += Centimes(n * (marge - float64(e.c.Transport.Cout(p, km, 1)))); !existe || q.gain > choix.gain {
			choix, existe = q, true
		}
	}
	return choix, existe
}

// disponible est ce que la maison peut dépenser sans toucher à sa réserve, ni à ce qu'attendent ses bâtiments neufs.
func (m *Monde) disponible(c Catalogue, a *Maison, x Caractere) Centimes {
	return a.Tresorerie - Centimes(x.Reserve)*a.Depenses - m.ResteARemplir(c, *a)
}

// financer dit si la maison peut payer ce montant. Ce qui lui manque, elle l'emprunte, aux conditions du joueur, sans dépasser la dette que veut son caractère.
func (m *Monde) financer(c Catalogue, a *Maison, x Caractere, montant Centimes) bool {
	manque := montant - m.disponible(c, a, x)
	if manque <= 0 {
		return true
	}
	if x.Dette == 0 || len(c.Banque.Durees) == 0 {
		return false
	}
	somme := max(c.Banque.Minimum, (manque+Euros(100)-1)/Euros(100)*Euros(100))
	credit := m.Credit(c, *a)
	if credit.Dette+somme > credit.Plafond*Centimes(x.Dette)/100 {
		return false
	}
	// La plus courte durée qui laisse au projet le temps de se rembourser.
	ans := slices.Max(c.Banque.Durees)
	for _, d := range c.Banque.Durees {
		if d*joursDeLAnnee >= x.Retour {
			ans = min(ans, d)
		}
	}
	e, err := m.proposerA(c, *a, credit, somme, ans)
	if err != nil {
		return false
	}
	a.signer(e)
	return true
}

// entreprendre construit, met en rayon et ouvre la route d'un projet. Le journal ne le dit que dans une ville où le joueur est présent.
func (m *Monde) entreprendre(c Catalogue, a *Maison, p projet) {
	var noms, relies []string
	for _, n := range p.terrains {
		distance := 0
		if n.Id == p.boutique {
			distance = p.distance
		}
		m.batir(c, a, n, distance)
		noms, relies = append(noms, a.Batiments[len(a.Batiments)-1].Nom), append(relies, n.Id)
	}
	produit, _ := c.Produit(p.produit)
	if p.rayon {
		b := m.batiment(p.boutique)
		r := nouveauRayon(produit)
		r.Achete = p.vendeur != ""
		b.Rayons = append(b.Rayons, r)
		b.Reprise = max(b.Reprise, m.Jour)
		relies = append(relies, p.boutique)
	}
	m.ouvrirRoutes()
	m.relier(relies...)
	if p.depart != "" {
		m.tracer(a, p.depart, p.boutique, p.produit, p.parJour)
	}
	if p.vendeur != "" {
		m.Negoces = append(m.Negoces, Negoce{De: p.vendeur, A: p.boutique, Produit: p.produit, ParJour: p.parJour, Km: p.km})
		m.annoncerClient(c, a, m.Negoces[len(m.Negoces)-1])
		return
	}
	if !m.joueurPresent(p.plateau) {
		return
	}
	if p.rayon {
		m.noter("%s ouvre un rayon de plus : %s (%s).", a.Nom, m.situer(p.boutique), minuscule(produit.Nom))
	}
	if len(noms) > 0 {
		m.noter("%s ouvre : %s (%s).", a.Nom, m.localiser(m.Noeud(p.boutique), strings.Join(noms, ", ")), minuscule(produit.Nom))
	}
}

// joueurPresent dit si le joueur a un bâtiment sur ce plateau.
func (m *Monde) joueurPresent(plateau string) bool {
	return slices.ContainsFunc(m.maison(m.Carte.joueur()).Batiments, func(b Batiment) bool { return m.Noeud(b.Id).Ville == plateau })
}

// agrandirLesFreins agrandit d'un niveau ce que sa taille bride, du moins cher au plus cher, tant que la maison peut le payer.
func (m *Monde) agrandirLesFreins(c Catalogue, a *Maison, x Caractere) {
	type travaux struct {
		b          *Batiment
		prix, tout Centimes // avec les réserves à remplir
	}
	var voulus []travaux
	for i := range a.Batiments {
		b := &a.Batiments[i]
		if prix, possible := b.PrixAgrandir(c); possible && m.Frein(c, *b) == FreinPlace {
			voulus = append(voulus, travaux{b, prix, prix + b.RemplissageDesTravaux(c)})
		}
	}
	slices.SortStableFunc(voulus, func(x, y travaux) int { return cmp.Compare(x.tout, y.tout) })
	for _, t := range voulus {
		if !m.financer(c, a, x, t.tout) {
			return
		}
		a.payer(t.prix)
		t.b.Niveau++
		t.b.Reprise = m.Jour
		if m.joueurPresent(m.Noeud(t.b.Id).Ville) {
			m.noter("%s agrandit : %s, au niveau %d.", a.Nom, m.situer(t.b.Id), t.b.Niveau)
		}
	}
}
