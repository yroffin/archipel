package domaine

import (
	"cmp"
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

// NomDeZone dit où l'on est dans une ville, du centre vers les champs.
type NomDeZone string

const (
	Centre    NomDeZone = "centre"
	Faubourgs NomDeZone = "faubourgs"
	Campagne  NomDeZone = "campagne"
)

// NomsDesZones les donne toutes, du centre vers dehors.
var NomsDesZones = []NomDeZone{Centre, Faubourgs, Campagne}

// Zone est une couronne autour du centre d'une ville.
type Zone struct {
	Nom     NomDeZone
	Rayon   float64  // jusqu'où elle va, depuis le centre
	Terrain Centimes // ce que coûte une place, avec son bâtiment
	Genres  []Genre  // ce que l'on y ouvre
	// Distance est celle d'une boutique à ses clients, nulle si la zone n'en accepte pas.
	Distance int
}

// Placement dit où l'on construit dans une ville, sur une map à deux niveaux (décision 0035). Sans zone, on ne construit que sur les terrains de la map.
type Placement struct {
	// Une ville a Places places pour des boutiques et des ateliers, et une de plus tous les Habitants habitants.
	Places, Habitants int
	Zones             []Zone
	// Passé CentreDes habitants, le centre gagne une unité tous les CentrePar habitants, jusqu'à CentreMax.
	CentreMax            float64
	CentreDes, CentrePar int
	// Marge est ce que la campagne garde après le bâtiment ou le gisement le plus éloigné du début.
	Marge float64
	// Noms distingue les bâtiments posés : « Atelier des Tilleuls ».
	Noms []string
}

// Pose est un bâtiment que la map ne connaît pas : une maison a choisi sa place.
type Pose struct {
	Id, Nom  string
	Ville    string
	Place    Place
	Prix     Centimes // du terrain, payé ce jour-là
	Distance int      // d'une boutique à ses clients, nulle pour les autres
}

// prefixePose commence l'id d'un bâtiment posé. Verifier le refuse dans une map : deux nœuds n'ont jamais le même id.
const prefixePose = "pose:"

// Les refus d'une place.
var (
	ErrTerrains  = errors.New("sur cette map, on ne construit que sur un terrain à vendre")
	ErrVille     = errors.New("cette ville n'existe pas")
	ErrHorsVille = errors.New("c'est hors de la ville")
	ErrZone      = errors.New("cette zone n'accepte pas ce bâtiment")
	ErrTropPres  = errors.New("il n'y a pas la place")
	ErrPleine    = errors.New("la ville est pleine")
)

// refus précise un refus pour le joueur, sans cacher lequel c'est.
type refus struct {
	error
	texte string
}

func (r refus) Error() string { return r.texte }
func (r refus) Unwrap() error { return r.error }

func refuser(quoi error, format string, valeurs ...any) error {
	return refus{quoi, fmt.Sprintf(format, valeurs...)}
}

// Noeud donne celui d'un bâtiment, d'un terrain ou d'une ville : celui de la map, ou celui d'un bâtiment posé. Un id inconnu rend un nœud vide.
func (m Monde) Noeud(id string) Noeud {
	if !strings.HasPrefix(id, prefixePose) {
		return m.Carte.Noeud(id)
	}
	for _, p := range m.Poses {
		if p.Id == id {
			return p.noeud()
		}
	}
	return Noeud{}
}

func (p Pose) noeud() Noeud {
	return Noeud{Id: p.Id, Nom: p.Nom, Ville: p.Ville, AVendre: p.Prix, Place: &p.Place}
}

// Plateaux donne la ville de chaque nœud, ceux de la map et les bâtiments posés. Elle est vide sur une map à un niveau.
func (m Monde) Plateaux() map[string]string {
	ou := make(map[string]string, len(m.Carte.Noeuds)+len(m.Poses))
	for _, n := range m.Carte.Noeuds {
		ou[n.Id] = n.Ville
	}
	for _, p := range m.Poses {
		ou[p.Id] = p.Ville
	}
	return ou
}

// versLesVilles donne les liens par où une boutique trouve ses clients : ceux de la map, puis ceux des boutiques posées.
func (m *Monde) versLesVilles() []Lien {
	liens := m.Carte.Liens[:len(m.Carte.Liens):len(m.Carte.Liens)]
	for _, p := range m.Poses {
		if p.Distance > 0 {
			liens = append(liens, Lien{De: p.Id, A: p.Ville, Distance: p.Distance})
		}
	}
	return liens
}

// PlacesLibres dit si l'on choisit où construire : sur une map à deux niveaux, quand le catalogue a des zones.
func (m Monde) PlacesLibres(c Catalogue) bool {
	return len(c.Placement.Zones) > 0 && m.Carte.DeuxNiveaux()
}

// Zones donne celles d'une ville, du centre vers dehors. Elles ne dépendent que de la map : elles gardent la taille du premier jour.
func (m Monde) Zones(c Catalogue, ville string) []Zone {
	plusLoin := 0.0
	for _, n := range m.Carte.Noeuds {
		if n.Ville == ville && n.Place != nil && !n.libere() {
			plusLoin = max(plusLoin, math.Hypot(n.Place.X, n.Place.Z))
		}
	}
	return c.Placement.zones(m.Carte.Noeud(ville).Habitants, plusLoin)
}

func (r Placement) zones(habitants int, plusLoin float64) []Zone {
	zones := slices.Clone(r.Zones)
	for i := range zones {
		switch z := &zones[i]; z.Nom {
		case Centre:
			z.Rayon = max(z.Rayon, min(r.CentreMax, z.Rayon+float64(habitants-r.CentreDes)/float64(r.CentrePar)))
		case Campagne:
			z.Rayon = max(z.Rayon, plusLoin+r.Marge)
		}
	}
	return zones
}

// libere dit qu'un terrain de la map ne se vend plus là où l'on choisit sa place : seul un gisement tient au sol.
func (n Noeud) libere() bool { return n.AVendre > 0 && n.Genre != Extraction }

// compte dit si un genre prend une des places que les habitants donnent à leur ville.
func (g Genre) compte() bool { return g == Boutique || g == Atelier }

// Limite est le nombre de boutiques et d'ateliers que tant d'habitants permettent, toutes maisons comprises.
func (r Placement) Limite(habitants int) int { return r.Places + habitants/r.Habitants }

// Occupation compte les boutiques et les ateliers d'une ville, et ce qu'elle en accepte. Elle peut en avoir plus : rien ne ferme.
func (m Monde) Occupation(c Catalogue, ville string) (prises, limite int) {
	ou := m.Plateaux()
	for _, a := range m.Maisons {
		for _, b := range a.Batiments {
			if b.Genre.compte() && ou[b.Id] == ville {
				prises++
			}
		}
	}
	return prises, c.Placement.Limite(m.habitants(ville))
}

func (m Monde) habitants(ville string) int {
	for _, v := range m.Villes {
		if v.Id == ville {
			return v.Habitants
		}
	}
	return 0
}

// voisin est ce qui occupe déjà le sol d'une ville.
type voisin struct {
	Place
	nom string
}

// occupants donne, ville par ville, tout ce dont un bâtiment neuf doit s'écarter : les bâtiments, les gisements, et ceux que la map fera apparaître.
func (m Monde) occupants(c Catalogue) map[string][]voisin {
	tous := map[string][]voisin{}
	ouverts := map[string]*Batiment{}
	for i := range m.Maisons {
		for j := range m.Maisons[i].Batiments {
			b := &m.Maisons[i].Batiments[j]
			ouverts[b.Id] = b
		}
	}
	poser := func(n Noeud) {
		nom := n.Titre(c)
		if b := ouverts[n.Id]; b != nil {
			nom = b.Nom
		} else if n.Genre == Extraction {
			if m.epuise(n) {
				return
			}
		} else if n.libere() || n.Apparait <= m.Jour {
			return // un terrain de la map, ou un bâtiment vendu : le sol est libre
		}
		tous[n.Ville] = append(tous[n.Ville], voisin{*n.Place, nom})
	}
	for _, n := range m.Carte.Noeuds {
		if n.Genre != CentreVille && n.Place != nil {
			poser(n)
		}
	}
	for _, p := range m.Poses {
		if ouverts[p.Id] != nil {
			poser(p.noeud())
		}
	}
	return tous
}

// Emplacement est ce que vaut une place permise.
type Emplacement struct {
	Place    Place
	Zone     NomDeZone
	Prix     Centimes
	Distance int // d'une boutique à ses clients, nulle pour les autres
}

// Juger dit ce que coûte une place pour ce genre de bâtiment, ou pourquoi personne ne peut y construire.
func (m Monde) Juger(c Catalogue, ville string, genre Genre, ou Place) (Emplacement, error) {
	if !m.PlacesLibres(c) {
		return Emplacement{}, ErrTerrains
	}
	if m.habitants(ville) == 0 {
		return Emplacement{}, ErrVille
	}
	if genre == Extraction {
		return Emplacement{}, ErrSol
	}
	ou = ou.arrondir()
	ici, err := situerDans(m.Zones(c, ville), genre, ou)
	if err != nil {
		return ici, err
	}
	if math.Hypot(ou.X, ou.Z) < EcartMinimal {
		return ici, refuser(ErrTropPres, "trop près du centre-ville : il faut %d d'écart", EcartMinimal)
	}
	for _, v := range m.occupants(c)[ville] {
		if v.pres(ou) {
			return ici, refuser(ErrTropPres, "trop près : %s. Il faut %d d'écart", v.nom, EcartMinimal)
		}
	}
	if prises, limite := m.Occupation(c, ville); genre.compte() && prises >= limite {
		return ici, refuser(ErrPleine, "la ville est pleine : %d places prises sur %d", prises, limite)
	}
	return ici, nil
}

// situerDans donne la zone d'une place, et refuse un genre qu'elle n'accepte pas.
func situerDans(zones []Zone, genre Genre, ou Place) (Emplacement, error) {
	loin := math.Hypot(ou.X, ou.Z)
	for _, z := range zones {
		if !(loin <= z.Rayon) { // écrit ainsi, ce qui n'est pas un nombre est hors de la ville
			continue
		}
		ici := Emplacement{Place: ou, Zone: z.Nom, Prix: z.Terrain}
		if !slices.Contains(z.Genres, genre) {
			return ici, refuser(ErrZone, "%s, on n'ouvre qu'%s", titresDesZones[z.Nom], enumerer(z.Genres))
		}
		if genre == Boutique {
			ici.Distance = z.Distance
		}
		return ici, nil
	}
	return Emplacement{Place: ou}, ErrHorsVille
}

var (
	titresDesZones = map[NomDeZone]string{Centre: "Au centre", Faubourgs: "Dans les faubourgs", Campagne: "À la campagne"}
	unGenre        = map[Genre]string{Ferme: "une ferme", Atelier: "un atelier", Boutique: "une boutique", Extraction: "une extraction"}
)

func enumerer(genres []Genre) string {
	var noms []string
	for _, g := range genres {
		noms = append(noms, unGenre[g])
	}
	return strings.Join(noms, " ou ")
}

// arrondir garde une place au dixième : la même à l'écran, et courte à enregistrer.
func (p Place) arrondir() Place { return Place{X: math.Round(p.X*10) / 10, Z: math.Round(p.Z*10) / 10} }

// pres dit si deux bâtiments se toucheraient.
func (p Place) pres(q Place) bool {
	x, z := p.X-q.X, p.Z-q.Z
	return x*x+z*z < EcartMinimal*EcartMinimal
}

// Poser construit un bâtiment du joueur à la place qu'il a choisie dans une ville. Il ouvre aussitôt, sans stock.
func Poser(c Catalogue, avant Monde, ville string, genre Genre, produits []string, ou Place) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	n, err := (Noeud{Genre: Libre}).Choisir(c, genre, produits)
	if err != nil {
		return avant, err
	}
	ici, err := avant.Juger(c, ville, genre, ou)
	if err != nil {
		return avant, err
	}
	m := avant.Copie()
	a := m.maison(m.Carte.joueur())
	if a.Tresorerie < ici.Prix {
		return avant, ErrArgent
	}
	n = ici.noeud(n, ville, idPose(m.Posees+1))
	m.batir(c, a, n, ici.Distance)
	m.ouvrirRoutes()
	m.relier(n.Id)
	m.noter("Vous ouvrez : %s.", m.situer(n.Id))
	return m, nil
}

func idPose(rang int) string { return fmt.Sprintf("%s%d", prefixePose, rang) }

// noeud met à cette place ce que l'on a choisi d'y construire.
func (e Emplacement) noeud(n Noeud, ville, id string) Noeud {
	n.Id, n.Ville, n.AVendre, n.Place = id, ville, e.Prix, &e.Place
	return n
}

// baptiser donne un nom à un bâtiment posé : le premier de la liste qu'aucun bâtiment de ce genre ne porte dans la ville. La liste finie, elle se numérote.
func (m *Monde) baptiser(c Catalogue, n Noeud) string {
	noms := c.Placement.Noms
	if len(noms) == 0 {
		return titres[n.Genre]
	}
	ou, portes := m.Plateaux(), map[string]bool{}
	for _, a := range m.Maisons {
		for _, b := range a.Batiments {
			if ou[b.Id] == n.Ville {
				portes[b.Nom] = true
			}
		}
	}
	for tour := 1; ; tour++ {
		for i := range noms {
			nom := titres[n.Genre] + " " + noms[(m.Posees+i)%len(noms)] // deux villes ne commencent pas par le même
			if tour > 1 {
				nom += fmt.Sprintf(" %d", tour)
			}
			if !portes[nom] {
				return nom
			}
		}
	}
}

// oublierPoses efface les places rendues. Celle d'où une route finit d'arriver attend : elle dit encore d'où vient ce qui est en chemin.
func (m *Monde) oublierPoses() {
	m.Poses = slices.DeleteFunc(m.Poses, func(p Pose) bool {
		return m.batiment(p.Id) == nil && !slices.ContainsFunc(m.Trajets, func(x Trajet) bool { return x.De == p.Id })
	})
}

// sol est ce que l'on sait des places d'une ville pendant que l'on y cherche où construire.
type sol struct {
	zones  []Zone
	pris   []voisin
	essais *essais // les mêmes pour toutes les villes
	// libres est ce que la limite permet encore, et depart ce qu'elle permettait au premier jour.
	libres, depart int
	recherches     map[Genre]*recherche
}

// recherche suit les essais d'un genre : ses zones dans l'ordre où il les veut, et le premier essai permis. Ceux d'avant ne le deviendront pas.
type recherche struct {
	zones       []int
	zone, essai int
	premier     Emplacement
	existe      bool
}

// sols prépare la recherche dans toutes les villes de la partie. ou dit dans laquelle est chaque bâtiment. Rien n'en sort quand on ne construit que sur les terrains de la map.
func (m *Monde) sols(c Catalogue, ou map[string]string) map[string]*sol {
	if !m.PlacesLibres(c) {
		return nil
	}
	tous, plusLoin, villes := make(map[string]*sol, len(m.Villes)), map[string]float64{}, map[string]Noeud{}
	depart := map[string]int{}
	for _, n := range m.Carte.Noeuds {
		if n.Genre == CentreVille {
			villes[n.Id] = n
			continue
		}
		if n.Place != nil && !n.libere() {
			plusLoin[n.Ville] = max(plusLoin[n.Ville], math.Hypot(n.Place.X, n.Place.Z))
		}
		if n.Genre.compte() && n.AVendre == 0 && n.Apparait <= 1 {
			depart[n.Ville]++
		}
	}
	essais, occupants := &essais{}, m.occupants(c)
	for _, v := range m.Villes {
		habitants := villes[v.Id].Habitants
		tous[v.Id] = &sol{essais: essais, zones: c.Placement.zones(habitants, plusLoin[v.Id]), pris: occupants[v.Id], libres: c.Placement.Limite(v.Habitants),
			depart: c.Placement.Limite(habitants) - depart[v.Id], recherches: map[Genre]*recherche{}}
	}
	for _, a := range m.Maisons {
		for _, b := range a.Batiments {
			if s := tous[ou[b.Id]]; s != nil && b.Genre.compte() {
				s.libres--
			}
		}
	}
	return tous
}

// essais sont les places à essayer, du centre vers dehors : toujours les mêmes, dans le même ordre. Elles ne se calculent que jusqu'où on les cherche.
type essais struct {
	tous      []endroit
	couronnes int
}

type endroit struct {
	Place
	loin float64 // du centre
}

// pasDEssai est l'écart entre deux couronnes d'essais.
const pasDEssai = 0.5

// rang donne un essai, et le calcule s'il le faut. Sur une couronne, l'angle d'or sépare deux essais qui se suivent : les bâtiments se répartissent autour de la ville.
func (e *essais) rang(i int) endroit {
	angleDOr := math.Pi * (3 - math.Sqrt(5))
	for i >= len(e.tous) {
		r := EcartMinimal + pasDEssai*float64(e.couronnes)
		for j := range int(2 * math.Pi * r) {
			angle := math.Pi/2 + angleDOr*float64(j)
			ou := Place{X: r * math.Cos(angle), Z: r * math.Sin(angle)}.arrondir()
			e.tous = append(e.tous, endroit{ou, math.Hypot(ou.X, ou.Z)})
		}
		e.couronnes++
	}
	return e.tous[i]
}

// trouver donne la place qu'un concurrent prendrait pour ce genre : la plus proche du centre pour une boutique, la moins chère pour le reste. deja est ce que
// le même projet occupe. La limite de la ville se vérifie à part.
func (s *sol) trouver(genre Genre, deja []Place) (Emplacement, bool) {
	r := s.recherches[genre]
	if r == nil {
		r = s.chercher(genre)
		s.recherches[genre] = r
	}
	if !r.existe || !proche(deja, r.premier.Place) {
		return r.premier, r.existe
	}
	for rang, i := r.zone, r.essai+1; rang < len(r.zones); rang, i = rang+1, 0 {
		if ou, _, existe := s.essayer(r.zones[rang], i, deja); existe {
			ici, err := situerDans(s.zones, genre, ou)
			return ici, err == nil
		}
	}
	return Emplacement{}, false
}

// essayer donne la première place permise d'une zone à partir d'un essai, et son rang.
func (s *sol) essayer(zone, depuis int, deja []Place) (ou Place, rang int, existe bool) {
	dedans := 0.0
	if zone > 0 {
		dedans = s.zones[zone-1].Rayon
	}
	dehors := s.zones[zone].Rayon
	for i := depuis; ; i++ {
		x := s.essais.rang(i)
		if x.loin > dehors+pasDEssai { // arrondies, les places d'une couronne ne sont pas toutes aussi loin
			return ou, i, false
		}
		if x.loin > dedans && x.loin <= dehors && x.loin >= EcartMinimal && !proche(deja, x.Place) && !slices.ContainsFunc(s.pris, func(v voisin) bool { return v.pres(x.Place) }) {
			return x.Place, i, true
		}
	}
}

func proche(places []Place, ou Place) bool {
	return slices.ContainsFunc(places, func(p Place) bool { return p.pres(ou) })
}

func (s *sol) chercher(genre Genre) *recherche {
	r := &recherche{}
	for i, z := range s.zones {
		if slices.Contains(z.Genres, genre) {
			r.zones = append(r.zones, i)
		}
	}
	if genre != Boutique {
		slices.SortStableFunc(r.zones, func(i, j int) int { return cmp.Compare(s.zones[i].Terrain, s.zones[j].Terrain) })
	}
	for r.zone = range r.zones {
		ou, rang, existe := s.essayer(r.zones[r.zone], 0, nil)
		if existe {
			ici, err := situerDans(s.zones, genre, ou)
			r.essai, r.premier, r.existe = rang, ici, err == nil
			return r
		}
	}
	return r
}

func (r Placement) verifier() error {
	if len(r.Zones) == 0 {
		return nil
	}
	if r.Places < 1 || r.Habitants < 1 {
		return errors.New("placement : il faut au moins une place, et un nombre d'habitants par place de plus")
	}
	if !slices.EqualFunc(r.Zones, NomsDesZones, func(z Zone, nom NomDeZone) bool { return z.Nom == nom }) {
		return errors.New("placement : il faut trois zones, dans l'ordre : centre, faubourgs et campagne")
	}
	dedans := float64(EcartMinimal)
	for _, z := range r.Zones {
		if !(z.Rayon > dedans) {
			return fmt.Errorf("placement, %s : son rayon dépasse %g", z.Nom, dedans)
		}
		dedans = z.Rayon
		if z.Nom == Centre {
			dedans = r.CentreMax
			if r.CentreMax < z.Rayon || r.CentreDes < 0 || r.CentrePar < 1 {
				return errors.New("placement, centre : il grandit tous les tant d'habitants, jusqu'à un rayon plus grand que le sien")
			}
		}
		if z.Terrain <= 0 {
			return fmt.Errorf("placement, %s : il faut un prix de terrain", z.Nom)
		}
		for _, g := range z.Genres {
			if !slices.Contains([]Genre{Ferme, Atelier, Boutique}, g) {
				return fmt.Errorf("placement, %s : on n'y pose pas %q (ferme, atelier ou boutique)", z.Nom, g)
			}
		}
		if vend := slices.Contains(z.Genres, Boutique); len(z.Genres) == 0 || vend != (z.Distance > 0) {
			return fmt.Errorf("placement, %s : il faut des genres, et une distance si l'on y ouvre une boutique", z.Nom)
		}
	}
	for _, g := range []Genre{Ferme, Atelier, Boutique} {
		if !slices.ContainsFunc(r.Zones, func(z Zone) bool { return slices.Contains(z.Genres, g) }) {
			return fmt.Errorf("placement : aucune zone n'accepte %s", unGenre[g])
		}
	}
	if r.Marge < 0 || len(r.Noms) == 0 || slices.Contains(r.Noms, "") {
		return errors.New("placement : il faut une marge positive ou nulle, et des noms pour les bâtiments")
	}
	return nil
}
