package domaine

import (
	"errors"
	"slices"
	"strings"
	"unicode/utf8"
)

// Les refus, dits tels quels au joueur.
var (
	ErrFinie     = errors.New("la partie est finie")
	ErrBatiment  = errors.New("ce bâtiment n'est pas à vous")
	ErrPrix      = errors.New("ce prix n'est pas possible")
	ErrArgent    = errors.New("la caisse ne suffit pas")
	ErrTerrain   = errors.New("ce terrain n'est pas à vendre")
	ErrNiveauMax = errors.New("ce bâtiment est déjà à sa taille maximale")
	ErrUsage     = errors.New("ce bâtiment ne peut pas faire ce produit")
	ErrLibre     = errors.New("il faut choisir ce que l'on construit sur un terrain libre")
	ErrFixe      = errors.New("l'usage de ce terrain est fixé")
	ErrDeja      = errors.New("ce bâtiment a déjà ce produit")
	ErrRayonsMax = errors.New("une boutique a quatre rayons au plus")
	ErrRayonSeul = errors.New("une boutique garde au moins un rayon")
	ErrUnSeul    = errors.New("une ferme ou un atelier n'a qu'un produit")
	ErrRayon     = errors.New("ce produit n'est pas dans cette boutique")
	ErrLien      = errors.New("ces deux bâtiments ne peuvent pas être reliés")
	ErrPriorite  = errors.New("ce bâtiment ne partage pas sa production avec cet atelier")
	ErrSol       = errors.New("ce terrain n'a pas de gisement")
	ErrGisement  = errors.New("une extraction ne change pas de produit : son gisement est fixé")
)

// PrixMaximal est le plus haut prix permis, en nombre de fois le prix de référence.
const PrixMaximal = 3

// FixerPrix change le prix d'un produit dans une boutique du joueur.
func FixerPrix(c Catalogue, avant Monde, id, produit string, prix Centimes) (Monde, error) {
	return agir(avant, id, func(m *Monde, _ *Maison, b *Batiment) error {
		i := slices.IndexFunc(b.Rayons, func(r Rayon) bool { return r.Produit == produit })
		if i < 0 {
			return ErrPrix
		}
		p, _ := c.Produit(produit)
		if prix <= 0 || prix > PrixMaximal*p.PrixReference {
			return ErrPrix
		}
		if prix != b.Rayons[i].Prix {
			b.Rayons[i].Prix = prix
			m.noter("%s : vous vendez votre %s à %v.", m.situer(b.Id), minuscule(p.Nom), prix)
		}
		return nil
	})
}

// Agrandir monte d'un niveau un bâtiment du joueur.
func Agrandir(c Catalogue, avant Monde, id string) (Monde, error) {
	return agir(avant, id, func(m *Monde, a *Maison, b *Batiment) error {
		prix, possible := b.PrixAgrandir(c)
		if !possible {
			return ErrNiveauMax
		}
		if a.Tresorerie < prix {
			return ErrArgent
		}
		a.payer(prix)
		b.Niveau++
		b.Reprise = max(b.Reprise, m.Jour)
		m.noter("Travaux : %s passe au niveau %d.", m.situer(b.Id), b.Niveau)
		return nil
	})
}

// Acheter construit un bâtiment du joueur sur un terrain dont la map fixe l'usage. Il ouvre aussitôt, sans stock.
func Acheter(c Catalogue, avant Monde, id string) (Monde, error) {
	return construire(c, avant, id, func(n Noeud) (Noeud, error) {
		if n.Genre == Libre {
			return n, ErrLibre
		}
		return n, nil
	})
}

// Construire fait de même sur un terrain libre, pour le genre et les produits choisis.
func Construire(c Catalogue, avant Monde, id string, genre Genre, produits []string) (Monde, error) {
	return construire(c, avant, id, func(n Noeud) (Noeud, error) { return n.Choisir(c, genre, produits) })
}

// Choisir donne son usage à un terrain libre : un à quatre produits pour une boutique, un seul pour une ferme ou un atelier.
// « Terrain du Canal » devient « Atelier du Canal ».
func (n Noeud) Choisir(c Catalogue, genre Genre, produits []string) (Noeud, error) {
	switch {
	case n.Genre != Libre:
		return n, ErrFixe
	case genre == Extraction:
		return n, ErrSol
	case len(produits) == 0:
		return n, ErrUsage
	case genre != Boutique && len(produits) > 1:
		return n, ErrUnSeul
	case len(produits) > RayonsMax:
		return n, ErrRayonsMax
	}
	for i, p := range produits {
		if !c.PeutFaire(genre, p) {
			return n, ErrUsage
		}
		if slices.Contains(produits[:i], p) {
			return n, ErrDeja
		}
	}
	n.Genre = genre
	if len(produits) == 1 {
		n.Produit = produits[0]
	} else {
		n.Produits = slices.Clone(produits)
	}
	if suite, oui := strings.CutPrefix(n.Nom, "Terrain "); oui {
		n.Nom = titres[genre] + " " + suite
	} else if n.Nom != "" {
		n.Nom = titres[genre] + ", " + n.Nom
	}
	return n, nil
}

func construire(c Catalogue, avant Monde, id string, usage func(Noeud) (Noeud, error)) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	terrains := avant.Terrains(c)
	i := slices.IndexFunc(terrains, func(n Noeud) bool { return n.Id == id })
	if i < 0 {
		return avant, ErrTerrain
	}
	n, err := usage(terrains[i])
	if err != nil {
		return avant, err
	}
	m := avant.Copie()
	a := m.maison(m.Carte.joueur())
	if a.Tresorerie < n.AVendre {
		return avant, ErrArgent
	}
	m.batir(c, a, n, 0)
	m.ouvrirRoutes()
	m.relier(id)
	m.noter("Vous ouvrez : %s.", m.situer(id))
	return m, nil
}

// batir paie un terrain et y pose son bâtiment, pour le joueur comme pour un concurrent. Il reste à le relier. distance ne sert qu'à une boutique posée, qui n'a
// pas de lien sur la map.
func (m *Monde) batir(c Catalogue, a *Maison, n Noeud, distance int) {
	a.payer(n.AVendre)
	if strings.HasPrefix(n.Id, prefixePose) {
		n.Nom = m.baptiser(c, n)
		m.Posees++
		m.Poses = append(m.Poses, Pose{Id: n.Id, Nom: n.Nom, Ville: n.Ville, Place: *n.Place, Prix: n.AVendre, Distance: distance})
	}
	m.poser(c, n, a.Id)
	a.Batiments[len(a.Batiments)-1].Reprise = m.Jour
}

// PrixDeRevente est la moitié de ce qu'un bâtiment a coûté : son terrain, et les travaux faits depuis.
func (m Monde) PrixDeRevente(c Catalogue, b Batiment) Centimes {
	return b.revente(c, m.Noeud(b.Id))
}

func (b Batiment) revente(c Catalogue, n Noeud) Centimes {
	cout := prixDuTerrain(c, n)
	for niveau := max(1, n.Niveau); niveau < b.Niveau; niveau++ {
		travaux, _ := Batiment{Genre: b.Genre, Niveau: niveau}.PrixAgrandir(c)
		cout += travaux
	}
	return cout / 2
}

// Revendre ferme un bâtiment du joueur et perd son stock. Son terrain revient en vente, avec l'usage que lui donne la map. Là où l'on choisit sa place, elle
// redevient libre, et seul un gisement revient en vente.
func Revendre(c Catalogue, avant Monde, id string) (Monde, error) {
	return agir(avant, id, func(m *Monde, a *Maison, b *Batiment) error {
		if m.ClientsEnGros(id) > 0 {
			return ErrPreavis
		}
		prix := m.PrixDeRevente(c, *b)
		a.payer(-prix)
		if err := m.solder(a, id); err != nil {
			return err
		}
		m.noter("Vous vendez : %s, pour %v.", m.situer(id), prix)
		if n := m.Carte.noeud(id); n != nil && n.AVendre == 0 && !slices.Contains(m.Revendus, id) {
			m.Revendus = append(m.Revendus, id)
		}
		a.Batiments = slices.DeleteFunc(a.Batiments, func(x Batiment) bool { return x.Id == id })
		for i := range m.Villes {
			v := &m.Villes[i]
			v.Routes = slices.DeleteFunc(v.Routes, func(r Route) bool { return r.Boutique == id })
		}
		touche := func(l Lien) bool { return l.De == id || l.A == id }
		m.Liens, m.Coupes = slices.DeleteFunc(m.Liens, touche), slices.DeleteFunc(m.Coupes, touche)
		m.oublierPriorites(touche)
		a.oublierFlux(id)
		m.quitterLaRoute(id, "")
		m.quitterLeGros(id, "")
		m.oublierPoses()
		return nil
	})
}

// ChangerProduit transforme une ferme ou un atelier du joueur. Il perd son stock et s'arrête JoursDArret jours.
func ChangerProduit(c Catalogue, avant Monde, id, produit string) (Monde, error) {
	return agir(avant, id, func(m *Monde, a *Maison, b *Batiment) error {
		if b.Genre == Extraction {
			return ErrGisement
		}
		if b.Genre == Boutique || !c.PeutFaire(b.Genre, produit) {
			return ErrUsage
		}
		if b.Produit == produit {
			return ErrDeja
		}
		if m.ClientsEnGros(id) > 0 {
			return ErrPreavis
		}
		if err := m.solder(a, id); err != nil {
			return err
		}
		p, _ := c.Produit(produit)
		b.equiper(p)
		b.Etat, b.Fait, b.Reprise, b.Gros = Arret, 0, m.Jour+JoursDArret+1, EnGros{}
		m.quitterLeGros(id, "")
		a.oublierFlux(id)
		m.quitterLaRoute(id, "")
		m.oublierPriorites(func(l Lien) bool { return l.De == id || l.A == id })
		m.relier(id)
		m.noter("%s passe au produit « %s » et ferme %d jours.", m.situer(id), minuscule(p.Nom), JoursDArret)
		return nil
	})
}

// AjouterRayon met un produit de plus en vente dans une boutique du joueur, au prix habituel.
func AjouterRayon(c Catalogue, avant Monde, id, produit string) (Monde, error) {
	return agir(avant, id, func(m *Monde, _ *Maison, b *Batiment) error {
		if err := b.refuserRayon(c, produit); err != nil {
			return err
		}
		p, _ := c.Produit(produit)
		b.Rayons = append(b.Rayons, nouveauRayon(p))
		b.Reprise = max(b.Reprise, m.Jour)
		m.ouvrirRoutes()
		m.relier(id)
		m.noter("%s : un rayon de plus, %s.", m.situer(id), minuscule(p.Nom))
		return nil
	})
}

// refuserRayon dit pourquoi un bâtiment ne peut pas ouvrir ce rayon, ou rien.
func (b Batiment) refuserRayon(c Catalogue, produit string) error {
	switch {
	case b.Genre != Boutique || !c.PeutFaire(Boutique, produit):
		return ErrUsage
	case b.Recoit(produit):
		return ErrDeja
	case len(b.Rayons) >= RayonsMax:
		return ErrRayonsMax
	}
	return nil
}

// RetirerRayon enlève un produit d'une boutique du joueur. Son stock est perdu.
func RetirerRayon(c Catalogue, avant Monde, id, produit string) (Monde, error) {
	return agir(avant, id, func(m *Monde, _ *Maison, b *Batiment) error {
		i := slices.IndexFunc(b.Rayons, func(r Rayon) bool { return r.Produit == produit })
		if i < 0 {
			return ErrRayon
		}
		if len(b.Rayons) == 1 {
			return ErrRayonSeul
		}
		m.fermerRayon(b, i)
		m.quitterLaRoute(id, produit)
		m.quitterLeGros(id, produit)
		p, _ := c.Produit(produit)
		m.noter("%s : plus de rayon %s.", m.situer(id), minuscule(p.Nom))
		return nil
	})
}

// fermerRayon enlève un rayon d'une boutique, et ses clients.
func (m *Monde) fermerRayon(b *Batiment, rang int) {
	produit := b.Rayons[rang].Produit
	b.Rayons = slices.Delete(b.Rayons, rang, rang+1)
	for j := range m.Villes {
		v := &m.Villes[j]
		v.Routes = slices.DeleteFunc(v.Routes, func(r Route) bool { return r.Boutique == b.Id && r.Produit == produit })
	}
}

// Relier rétablit ou coupe un lien entre deux bâtiments du joueur.
func Relier(avant Monde, de, a string, ouvert bool) (Monde, error) {
	return agir(avant, de, func(m *Monde, _ *Maison, _ *Batiment) error {
		possibles := m.Liaisons(m.Noeud(de).Ville)
		i := slices.IndexFunc(possibles, func(l Liaison) bool { return l.De == de && l.A == a })
		if i < 0 {
			return ErrLien
		}
		l := possibles[i]
		if l.Ouverte == ouvert {
			return nil
		}
		if !ouvert {
			m.Coupes = append(m.Coupes, l.Lien)
			m.oublierPriorites(func(x Lien) bool { return x == l.Lien })
			m.noter("Lien coupé : de %s à %s.", m.situer(de), m.situer(a))
			return nil
		}
		m.Coupes = slices.DeleteFunc(m.Coupes, func(x Lien) bool { return x == l.Lien })
		if !slices.Contains(m.Carte.Liens, l.Lien) && !slices.Contains(m.Liens, l.Lien) {
			m.Liens = append(m.Liens, l.Lien)
		}
		m.noter("Lien ouvert : de %s à %s.", m.situer(de), m.situer(a))
		return nil
	})
}

// Prioriser choisit l'atelier qu'un bâtiment du joueur livre avant les autres. Sans atelier, le partage redevient égal.
func Prioriser(avant Monde, de, a string) (Monde, error) {
	return agir(avant, de, func(m *Monde, _ *Maison, _ *Batiment) error {
		ateliers, premier := m.Choix(de, m.Liaisons(m.Noeud(de).Ville))
		if a == premier {
			return nil
		}
		if a != "" && !slices.Contains(ateliers, a) {
			return ErrPriorite
		}
		m.oublierPriorites(func(l Lien) bool { return l.De == de })
		if a == "" {
			m.noter("%s partage de nouveau à égalité.", m.situer(de))
			return nil
		}
		m.Priorites = append(m.Priorites, Lien{De: de, A: a})
		m.noter("%s livre d'abord : %s.", m.situer(de), m.situer(a))
		return nil
	})
}

// agir rend le monde d'avant, intact, quand l'ordre est refusé.
func agir(avant Monde, id string, action func(*Monde, *Maison, *Batiment) error) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	m := avant.Copie()
	for i := range m.Maisons {
		a := &m.Maisons[i]
		for j := range a.Batiments {
			if b := &a.Batiments[j]; a.Joueur && b.Id == id {
				if err := action(&m, a, b); err != nil {
					return avant, err
				}
				return m, nil
			}
		}
	}
	return avant, ErrBatiment
}

func minuscule(nom string) string {
	_, taille := utf8.DecodeRuneInString(nom)
	return strings.ToLower(nom[:taille]) + nom[taille:]
}
