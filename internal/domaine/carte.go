package domaine

import (
	"errors"
	"fmt"
	"math"
	"slices"
	"strings"
)

const (
	// EcartMinimal est la plus petite distance entre deux nœuds, pour qu'ils ne se touchent pas à l'écran.
	EcartMinimal = 5
	// maisonsMax est le nombre de couleurs prévues.
	maisonsMax = 5
	// CentreVille est le genre des nœuds où vivent les clients.
	CentreVille Genre = "ville"
	// Libre est le genre d'un terrain dont le joueur choisit l'usage.
	Libre Genre = "libre"
)

// Carte décrit une map : tout le graphe, avec ce qui n'y apparaîtra que plus tard. Elle ne change jamais en cours de partie.
type Carte struct {
	Id          string
	Nom         string
	Description string
	Maisons     []MaisonDeCarte
	Noeuds      []Noeud
	Liens       []Lien
	// Fond est le contour des terres, dessiné sous les villes. Il ne compte dans aucune règle.
	Fond []Contour
	// Relief est nul si les terres sont plates. Lui non plus ne compte dans aucune règle.
	Relief *Relief
	// KmParUnite est l'échelle des places des villes. Nulle, c'est celle de la France. Elle ne sert qu'aux routes.
	KmParUnite float64
	// Objectif est nul pour une partie libre.
	Objectif *Objectif
	// SansBourse ferme la bourse : aucune maison n'a d'actions.
	SansBourse bool
}

// Relief est un décor posé sur les terres : deux images qui couvrent le même rectangle du plateau.
type Relief struct {
	// Altitudes est en gris : noir au niveau de la mer, blanc à Hauteur. Image est ce que l'on voit du ciel. Ce sont des noms de
	// fichiers, à côté de celui de la map.
	Altitudes, Image      string
	Ouest, Nord, Est, Sud float64
	Hauteur               float64
}

// BonusMax est le plus grand bonus de récolte, en pourcentage.
const BonusMax = 100

// HauteurMax garde les montagnes sous la caméra.
const HauteurMax = 6

// Contour est le tour d'une terre, sans répéter le premier point à la fin.
type Contour []Place

// MaisonDeCarte est une entreprise au départ.
type MaisonDeCarte struct {
	Id         string
	Nom        string
	Joueur     bool
	Tresorerie Centimes
	// Caractere est celui d'un concurrent. Vide, il est prudent.
	Caractere Temperament
}

// Noeud est un point du graphe : un bâtiment ou un centre-ville.
type Noeud struct {
	Id      string
	Nom     string
	Genre   Genre
	Maison  string // vide pour une ville ou un terrain
	Produit string
	// Produits est ce que vend une boutique qui a plusieurs rayons. Avec un seul, Produit suffit.
	Produits []string
	// Ville est celle où se trouve un bâtiment, sur une map à deux niveaux. Sa place se compte alors depuis le centre de la ville.
	Ville     string
	Habitants int
	Niveau    int
	// Apparait est le jour où il entre dans la partie, 0 ou 1 pour le début.
	Apparait int
	// AVendre, s'il n'est pas nul, en fait d'abord un terrain que le joueur peut acheter.
	AVendre Centimes
	// Gisement est ce que le sol contient sous une extraction, au début de la partie. Nul, il est sans fin.
	Gisement int
	// Recoltes est ce que les fermes d'une ville récoltent mieux qu'ailleurs.
	Recoltes []Recolte
	Place    *Place // nulle tant que Disposer ne l'a pas choisie
}

// Recolte est un bonus, en pourcentage de ce que donne un champ ailleurs.
type Recolte struct {
	Produit string
	Bonus   int
}

// EnRayon donne les produits d'une boutique.
func (n Noeud) EnRayon() []string {
	if len(n.Produits) > 0 {
		return n.Produits
	}
	return []string{n.Produit}
}

// Place est un endroit du plateau.
type Place struct{ X, Z float64 }

// Lien va d'un nœud à un autre. Distance ne compte que vers une ville.
type Lien struct {
	De, A    string
	Distance int
}

func (k Carte) noeud(id string) *Noeud {
	for i := range k.Noeuds {
		if k.Noeuds[i].Id == id {
			return &k.Noeuds[i]
		}
	}
	return nil
}

// Noeud rend un nœud par son id. Un id inconnu rend un nœud vide.
func (k Carte) Noeud(id string) Noeud {
	if n := k.noeud(id); n != nil {
		return *n
	}
	return Noeud{}
}

// DeuxNiveaux dit si chaque ville a son propre plateau. C'est le cas dès qu'un bâtiment dit dans quelle ville il est.
func (k Carte) DeuxNiveaux() bool {
	return slices.ContainsFunc(k.Noeuds, func(n Noeud) bool { return n.Ville != "" })
}

func (k Carte) joueur() string {
	for _, a := range k.Maisons {
		if a.Joueur {
			return a.Id
		}
	}
	return ""
}

// proprietaire est la maison à qui le nœud est, ou sera une fois acheté.
func (k Carte) proprietaire(n Noeud) string {
	if n.AVendre > 0 {
		return k.joueur()
	}
	return n.Maison
}

// Verifier dit tout ce qui empêche de jouer sur cette map, une erreur par ligne.
func (k Carte) Verifier(c Catalogue) error {
	var fautes []error
	faute := func(format string, valeurs ...any) { fautes = append(fautes, fmt.Errorf(format, valeurs...)) }
	if k.Nom == "" {
		faute("il manque le nom de la map")
	}
	joueurs := 0
	for i, a := range k.Maisons {
		if a.Id == "" || a.Nom == "" {
			faute("maison %d : il faut un id et un nom", i+1)
		}
		if slices.ContainsFunc(k.Maisons[:i], func(b MaisonDeCarte) bool { return b.Id == a.Id }) {
			faute("maison %s : déclarée deux fois", a.Id)
		}
		if a.Tresorerie < 0 {
			faute("maison %s : la trésorerie ne peut pas être négative", a.Id)
		}
		if a.Joueur {
			joueurs++
		}
		if a.Joueur && a.Caractere != "" {
			faute("maison %s : le joueur n'a pas de caractère", a.Id)
		} else if a.Caractere != "" && !slices.Contains(Temperaments, a.Caractere) {
			faute("maison %s : le caractère %q n'existe pas (prudent, batisseur ou casseur_de_prix)", a.Id, a.Caractere)
		}
	}
	if joueurs != 1 {
		faute("il faut une maison avec « joueur: true », et une seule")
	}
	if len(k.Maisons) > maisonsMax {
		faute("%d maisons : le maximum est %d", len(k.Maisons), maisonsMax)
	}
	if k.KmParUnite < 0 {
		faute("échelle : il faut un nombre de kilomètres positif")
	}
	for i, c := range k.Fond {
		if len(c) < 3 {
			faute("fond %d : un contour a au moins trois points", i+1)
		}
	}
	if k.Relief != nil {
		k.verifierRelief(faute)
	}
	if k.Objectif != nil {
		k.verifierObjectif(c, faute)
	}
	villes, niveaux := 0, k.DeuxNiveaux()
	for i, n := range k.Noeuds {
		if n.Id == "" {
			faute("nœud %d : il faut un id", i+1)
			continue
		}
		if strings.HasPrefix(n.Id, prefixePose) {
			faute("nœud %s : « %s » commence l'id des bâtiments posés en cours de partie", n.Id, prefixePose)
		}
		if k.noeud(n.Id) != &k.Noeuds[i] {
			faute("nœud %s : déclaré deux fois", n.Id)
		}
		if n.Apparait < 0 {
			faute("nœud %s : le jour d'apparition ne peut pas être négatif", n.Id)
		}
		k.verifierRecoltes(c, n, niveaux, faute)
		if n.Genre == CentreVille {
			if n.Apparait <= 1 {
				villes++
			}
			if n.Nom == "" || n.Habitants <= 0 {
				faute("ville %s : il faut un nom et des habitants", n.Id)
			}
			if n.Maison != "" || n.Produit != "" || len(n.Produits) > 0 || n.AVendre != 0 || n.Niveau != 0 || n.Ville != "" || n.Gisement != 0 {
				faute("ville %s : ni maison, ni produit, ni niveau, ni a_vendre, ni ville, ni gisement pour une ville", n.Id)
			}
		} else {
			k.verifierBatiment(c, n, faute)
			if v := k.noeud(n.Ville); niveaux && (v == nil || v.Genre != CentreVille) {
				faute("nœud %s : la ville %q n'existe pas ; si un bâtiment a une ville, tous en ont une", n.Id, n.Ville)
			}
			if v := k.noeud(n.Ville); v != nil && max(1, n.Apparait) < v.Apparait {
				faute("nœud %s : il apparaît avant sa ville", n.Id)
			}
			if n.Ville != "" && n.Place != nil && math.Hypot(n.Place.X, n.Place.Z) < EcartMinimal {
				faute("nœud %s : trop près du centre de sa ville, il faut au moins %d d'écart", n.Id, EcartMinimal)
			}
		}
		for _, autre := range k.Noeuds[:i] {
			if n.Ville == autre.Ville && n.Place != nil && autre.Place != nil && math.Hypot(n.Place.X-autre.Place.X, n.Place.Z-autre.Place.Z) < EcartMinimal {
				faute("nœud %s : trop près de %s, il faut au moins %d d'écart", n.Id, autre.Id, EcartMinimal)
			}
		}
	}
	if villes == 0 {
		faute("il faut au moins une ville dès le début")
	}
	for i, l := range k.Liens {
		if slices.ContainsFunc(k.Liens[:i], func(b Lien) bool { return b.De == l.De && b.A == l.A }) {
			faute("lien %s → %s : déclaré deux fois", l.De, l.A)
		}
		if err := k.verifierLien(c, l); err != nil {
			faute("lien %s → %s : %w", l.De, l.A, err)
		}
	}
	return errors.Join(fautes...)
}

// verifierRecoltes : un bonus vaut pour les fermes d'une ville, qui a donc son plateau.
func (k Carte) verifierRecoltes(c Catalogue, n Noeud, niveaux bool, faute func(string, ...any)) {
	if len(n.Recoltes) == 0 {
		return
	}
	if n.Genre != CentreVille || !niveaux {
		faute("nœud %s : seule une ville a des recoltes, sur une map à deux niveaux", n.Id)
	}
	for _, r := range n.Recoltes {
		if !c.PeutFaire(Ferme, r.Produit) {
			faute("ville %s : %q ne se récolte pas", n.Id, r.Produit)
		}
		if r.Bonus < 1 || r.Bonus > BonusMax {
			faute("ville %s : un bonus de récolte va de 1 à %d %%", n.Id, BonusMax)
		}
	}
}

func (k Carte) verifierRelief(faute func(string, ...any)) {
	r := *k.Relief
	if len(k.Fond) == 0 || !k.DeuxNiveaux() {
		faute("relief : il lui faut un fond, et une map à deux niveaux")
	}
	for _, nom := range []string{r.Altitudes, r.Image} {
		if !EstUneImage(nom) {
			faute("relief : %q n'est pas un nom de fichier en .png ou .jpg", nom)
		}
	}
	if !(r.Ouest < r.Est && r.Nord < r.Sud) {
		faute("relief : le cadre s'écrit [ouest, nord, est, sud]")
	}
	if !(r.Hauteur > 0 && r.Hauteur <= HauteurMax) {
		faute("relief : la hauteur va jusqu'à %d, et n'est pas nulle", HauteurMax)
	}
}

// EstUneImage dit si ce nom est celui d'une image rangée à côté des maps, sans dossier.
func EstUneImage(nom string) bool {
	return !strings.ContainsAny(nom, `/\`) && len(nom) > 4 && (strings.HasSuffix(nom, ".png") || strings.HasSuffix(nom, ".jpg"))
}

// verifierLibre : un terrain libre ne dit que son prix, et la ville où vendrait une boutique construite là.
func (k Carte) verifierLibre(n Noeud, faute func(string, ...any)) {
	if n.AVendre <= 0 {
		faute("terrain libre %s : il faut un prix a_vendre", n.Id)
	}
	if n.Maison != "" || n.Produit != "" || len(n.Produits) > 0 || n.Niveau != 0 || n.Habitants != 0 || n.Gisement != 0 {
		faute("terrain libre %s : ni maison, ni produit, ni niveau, ni habitants, ni gisement", n.Id)
	}
	if !slices.ContainsFunc(k.Liens, func(l Lien) bool { return l.De == n.Id }) {
		faute("terrain libre %s : il faut un lien vers une ville, pour la boutique qu'on peut y construire", n.Id)
	}
}

func (k Carte) verifierBatiment(c Catalogue, n Noeud, faute func(string, ...any)) {
	if n.Genre == Libre {
		k.verifierLibre(n, faute)
		return
	}
	p, connu := c.Produit(n.Produit)
	switch {
	case n.Genre == Boutique:
		verifierRayons(c, n, faute)
	case len(n.Produits) > 0:
		faute("nœud %s : seule une boutique a des produits, au pluriel", n.Id)
	case !slices.Contains(Genres, n.Genre):
		faute("nœud %s : le genre %q n'existe pas (ferme, extraction, atelier, boutique, ville ou libre)", n.Id, n.Genre)
	case !connu:
		faute("nœud %s : le produit %q n'existe pas", n.Id, n.Produit)
	case n.Genre == Ferme && len(p.Recette) > 0:
		faute("nœud %s : une ferme ne peut pas produire %q, qui a une recette", n.Id, n.Produit)
	case n.Genre == Ferme && p.Site != "":
		faute("nœud %s : une ferme ne peut pas produire %q, qui s'extrait du sol : il faut le genre extraction", n.Id, n.Produit)
	case n.Genre == Extraction && p.Site == "":
		faute("nœud %s : une extraction ne peut pas produire %q, qui ne vient pas du sol", n.Id, n.Produit)
	case n.Genre == Atelier && len(p.Recette) == 0:
		faute("nœud %s : un atelier ne peut pas produire %q, qui n'a pas de recette", n.Id, n.Produit)
	}
	if niveaux := c.Fiche(n.Genre).NiveauMax; n.Niveau < 0 || n.Niveau > niveaux {
		faute("nœud %s : le niveau va de 1 à %d", n.Id, niveaux)
	}
	if n.Gisement < 0 || (n.Gisement > 0 && n.Genre != Extraction) {
		faute("nœud %s : un gisement est une quantité, et seule une extraction en a un", n.Id)
	}
	if n.Habitants != 0 {
		faute("nœud %s : seules les villes ont des habitants", n.Id)
	}
	switch {
	case n.AVendre < 0:
		faute("nœud %s : le prix a_vendre ne peut pas être négatif", n.Id)
	case n.AVendre > 0 && n.Maison != "":
		faute("nœud %s : un terrain à vendre n'a pas encore de maison", n.Id)
	case n.AVendre == 0 && !slices.ContainsFunc(k.Maisons, func(a MaisonDeCarte) bool { return a.Id == n.Maison }):
		faute("nœud %s : la maison %q n'existe pas", n.Id, n.Maison)
	}
}

func verifierRayons(c Catalogue, n Noeud, faute func(string, ...any)) {
	if n.Produit != "" && len(n.Produits) > 0 {
		faute("nœud %s : il faut produit ou produits, pas les deux", n.Id)
	}
	rayons := n.EnRayon()
	if len(rayons) > RayonsMax {
		faute("nœud %s : %d produits, le maximum est %d", n.Id, len(rayons), RayonsMax)
	}
	for i, id := range rayons {
		switch p, connu := c.Produit(id); {
		case !connu:
			faute("nœud %s : le produit %q n'existe pas", n.Id, id)
		case p.Besoin == 0:
			faute("nœud %s : personne n'achète %q", n.Id, id)
		case slices.Contains(rayons[:i], id):
			faute("nœud %s : %q est deux fois en rayon", n.Id, id)
		}
	}
}

func (k Carte) verifierLien(c Catalogue, l Lien) error {
	de, a := k.noeud(l.De), k.noeud(l.A)
	if de == nil || a == nil {
		return errors.New("un des deux nœuds n'existe pas")
	}
	if k.ville(*de) != k.ville(*a) {
		return errors.New("les deux nœuds ne sont pas dans la même ville")
	}
	if a.Genre == CentreVille {
		if de.Genre != Boutique && de.Genre != Libre {
			return errors.New("seule une boutique mène à une ville")
		}
		if l.Distance < 1 {
			return errors.New("il faut une distance, d'au moins 1")
		}
		return nil
	}
	if de.Genre == Libre || a.Genre == Libre {
		return errors.New("un terrain libre se relie seul aux autres bâtiments")
	}
	if l.Distance != 0 {
		return errors.New("la distance ne sert que vers une ville")
	}
	if de.Genre == CentreVille || de.Genre == Boutique {
		return errors.New("rien ne part d'ici, sauf d'une boutique vers une ville")
	}
	if k.proprietaire(*de) != k.proprietaire(*a) {
		return errors.New("les deux bâtiments n'ont pas la même maison")
	}
	if p, _ := c.Produit(a.Produit); !(a.Genre == Boutique && slices.Contains(a.EnRayon(), de.Produit)) &&
		!(a.Genre == Atelier && slices.ContainsFunc(p.Recette, func(i Ingredient) bool { return i.Produit == de.Produit })) {
		return fmt.Errorf("%s n'a pas besoin de %q", a.Id, de.Produit)
	}
	return nil
}

// ville est le plateau d'un nœud : sa ville, ou rien quand la map n'a qu'un niveau.
func (k Carte) ville(n Noeud) string {
	if n.Genre == CentreVille && k.DeuxNiveaux() {
		return n.Id
	}
	return n.Ville
}

// Disposer rend la même map, où chaque nœud a une place. Celles du fichier sont gardées ; les autres nœuds se rangent en
// colonnes autour des villes, ou en couronnes autour du centre quand la ville a son plateau. Ceux qui n'apparaîtront que plus
// tard comptent aussi : rien ne bouge en cours de partie.
func (k Carte) Disposer() Carte {
	k.Noeuds = slices.Clone(k.Noeuds)
	nbVilles := 0
	for _, n := range k.Noeuds {
		if n.Genre == CentreVille {
			nbVilles++
		}
	}
	ville := 0
	couronnes := k.compter()
	for i := range k.Noeuds {
		n := &k.Noeuds[i]
		if n.Ville != "" {
			k.ranger(n, couronnes)
			continue
		}
		var x, z, pas float64
		if n.Genre == CentreVille {
			x, pas = (float64(ville)-float64(nbVilles-1)/2)*7.4, 7.4
			ville++
		} else {
			x, z, pas = k.coin(*n)
		}
		if n.Place != nil {
			continue
		}
		for !k.libre("", x, z) {
			x += pas
		}
		n.Place = &Place{X: x, Z: z}
	}
	return k
}

// coin est l'endroit préféré d'un bâtiment, et la direction où chercher s'il est pris. La maison du joueur est devant les
// villes, les autres derrière, côte à côte.
func (k Carte) coin(n Noeud) (x, z, pas float64) {
	switch n.Genre {
	case Boutique:
		x, z, pas = 0, 7.6, 6
	case Atelier:
		x, z, pas = -6.2, 10.6, -6
	default:
		x, z, pas = 4.6, 13.4, 6
	}
	if a := k.proprietaire(n); a != k.joueur() {
		z = -z
		rang := 0
		for _, b := range k.Maisons {
			if b.Id == a {
				break
			}
			if !b.Joueur {
				rang++
			}
		}
		x += float64(rang) * 18
	}
	return x, z, pas
}

// couronne est la place d'un genre de bâtiment autour du centre d'une ville.
type couronne struct {
	ville string
	genre Genre
}

// rangs compte les bâtiments d'une couronne, et ceux qui y sont déjà passés.
type rangs struct{ total, vus int }

func (k Carte) compter() map[couronne]*rangs {
	tous := map[couronne]*rangs{}
	for _, n := range k.Noeuds {
		c := couronne{n.Ville, n.Genre}
		if tous[c] == nil {
			tous[c] = &rangs{}
		}
		tous[c].total++
	}
	return tous
}

// ranger place un bâtiment dans sa ville : les boutiques près du centre, puis les ateliers, les fermes, les extractions et les terrains
// libres. Des couronnes de même taille mettent chaque chaîne sur un rayon. Le premier bâtiment de chaque couronne est au plus près du joueur.
func (k Carte) ranger(n *Noeud, tous map[couronne]*rangs) {
	rayon := 0.0
	for _, g := range []Genre{Boutique, Atelier, Ferme, Extraction, Libre} {
		if r := tous[couronne{n.Ville, g}]; r != nil {
			// Deux voisins restent à un peu plus que l'écart minimal.
			rayon = max(rayon+7, 1.1*EcartMinimal/(2*math.Sin(math.Pi/float64(max(2, r.total)))))
		}
		if g == n.Genre {
			break
		}
	}
	r := tous[couronne{n.Ville, n.Genre}]
	angle := math.Pi/2 + 2*math.Pi*float64(r.vus)/float64(r.total)
	r.vus++
	if n.Place != nil {
		return
	}
	for !k.libre(n.Ville, rayon*math.Cos(angle), rayon*math.Sin(angle)) {
		rayon += EcartMinimal
	}
	n.Place = &Place{X: rayon * math.Cos(angle), Z: rayon * math.Sin(angle)}
}

func (k Carte) libre(ville string, x, z float64) bool {
	return !slices.ContainsFunc(k.Noeuds, func(n Noeud) bool {
		return n.Ville == ville && n.Place != nil && math.Hypot(n.Place.X-x, n.Place.Z-z) < EcartMinimal
	})
}
