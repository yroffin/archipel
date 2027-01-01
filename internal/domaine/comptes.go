package domaine

import "slices"

const (
	// joursDHistorique est le nombre de jours de comptes gardés.
	joursDHistorique = 365
	// JoursDuBilan est le nombre de jours où les comptes restent détaillés par ville.
	JoursDuBilan = 30
)

// JourDeCompte est une journée dans les comptes d'une maison. Sa caisse est celle de la veille, plus les ventes, moins les
// dépenses et ce qui a été investi.
type JourDeCompte struct {
	Jour     int
	Caisse   Centimes // le soir
	Ventes   Centimes
	Depenses Centimes
	Investi  Centimes        // terrains et travaux depuis la veille au soir, moins les reventes, hors des dépenses
	Villes   []CompteDeVille // vide au-delà de JoursDuBilan
}

// Resultat est ce que la journée a rapporté, hors investissements.
func (j JourDeCompte) Resultat() Centimes { return j.Ventes - j.Depenses }

// CompteDeVille est la part des bâtiments d'une ville dans une journée.
type CompteDeVille struct {
	Ville    string // vide sur une map à un niveau
	Ventes   Centimes
	Depenses Centimes
}

// depenser paie ce que coûte la journée d'un bâtiment.
func (a *Maison) depenser(b *Batiment, montant Centimes) {
	a.Tresorerie -= montant
	a.Depenses += montant
	b.Depenses += montant
}

// encaisser reçoit l'argent d'une boutique.
func (a *Maison) encaisser(b *Batiment, montant Centimes) {
	a.Tresorerie += montant
	a.Ventes += montant
	b.Ventes += montant
}

// payer règle un terrain ou des travaux : un investissement, pas une dépense de la journée. Une revente est un montant négatif.
func (a *Maison) payer(montant Centimes) {
	a.Tresorerie -= montant
	a.Investi += montant
}

// AvantFaillite est ce que la maison peut encore perdre. Elle ne compte que quand la caisse est négative.
func (a Maison) AvantFaillite() (reste Centimes, menacee bool) {
	return max(0, a.Tresorerie+Euros(decouvertPermis)), a.Tresorerie < 0
}

// Risque dit si la caisse ne suffit pas à payer tout ce montant. C'est un avertissement : il n'interdit rien.
func (a Maison) Risque(montant Centimes) bool { return montant > a.Tresorerie }

// ResteARemplir est ce que coûteront encore les réserves des bâtiments construits, agrandis ou transformés depuis peu.
func (m Monde) ResteARemplir(c Catalogue, a Maison) Centimes {
	var total Centimes
	for _, b := range a.Batiments {
		if b.Reprise > 0 && m.Jour-b.Reprise < joursDeRemplissage {
			total += b.Remplissage(c)
		}
	}
	return total
}

// compter clôt la journée. Seul le joueur garde un historique : personne ne lit celui des autres.
func (m *Monde) compter(a *Maison) {
	if a.Joueur {
		a.Historique = append(a.Historique, JourDeCompte{Jour: m.Jour, Caisse: a.Tresorerie, Ventes: a.Ventes, Depenses: a.Depenses,
			Investi: a.Investi, Villes: m.compterParVille(a)})
		if trop := len(a.Historique) - joursDHistorique; trop > 0 {
			a.Historique = a.Historique[trop:]
		}
		if vieux := len(a.Historique) - JoursDuBilan - 1; vieux >= 0 {
			a.Historique[vieux].Villes = nil
		}
	}
	a.Investi = 0
}

func (m *Monde) compterParVille(a *Maison) []CompteDeVille {
	ou := make(map[string]string, len(m.Carte.Noeuds))
	for _, n := range m.Carte.Noeuds {
		ou[n.Id] = n.Ville
	}
	var comptes []CompteDeVille
	for _, b := range a.Batiments {
		i := slices.IndexFunc(comptes, func(c CompteDeVille) bool { return c.Ville == ou[b.Id] })
		if i < 0 {
			i = len(comptes)
			comptes = append(comptes, CompteDeVille{Ville: ou[b.Id]})
		}
		comptes[i].Ventes += b.Ventes
		comptes[i].Depenses += b.Depenses
	}
	return comptes
}
