package domaine

import "slices"

const (
	// joursDHistorique est le nombre de jours de comptes gardés.
	joursDHistorique = 365
	// JoursDuBilan est le nombre de jours où les comptes restent détaillés par ville et par produit.
	JoursDuBilan = 30
)

// JourDeCompte est une journée dans les comptes d'une maison. Sa caisse est celle de la veille, plus les ventes, moins les
// dépenses, ce qui a été investi et ce qui a été placé, plus ce qui a été emprunté et ce qui a été levé.
type JourDeCompte struct {
	Jour     int
	Caisse   Centimes // le soir
	Ventes   Centimes
	Depenses Centimes
	Achats   Centimes        // la part des dépenses payée à d'autres, pour des matières ou des marchandises
	Investi  Centimes        // terrains, travaux et contrats soldés depuis la veille au soir, moins les reventes, hors des dépenses
	Interets Centimes        // la part des dépenses payée à la banque, qui n'est à aucune ville
	Emprunte Centimes        // ce que la banque a prêté, moins ce qui lui a été rendu, hors du résultat
	Place    Centimes        // mis en actions, moins ce que les ventes et les dividendes ont rendu, hors du résultat. La caisse d'une maison absorbée le diminue
	Leve     Centimes        // reçu du public pour des actions neuves, moins les rachats et les dividendes versés, hors du résultat
	Villes   []CompteDeVille // vide au-delà de JoursDuBilan
}

// Resultat est ce que la journée a rapporté, hors investissements.
func (j JourDeCompte) Resultat() Centimes { return j.Ventes - j.Depenses }

// CompteDeVille est la part des bâtiments d'une ville dans une journée.
type CompteDeVille struct {
	Ville    string // vide sur une map à un niveau
	Ventes   Centimes
	Depenses Centimes
	Achats   Centimes
	// Transport est ce qu'a coûté ce qui est parti pour elle. Il est dans ses dépenses, avec la marchandise, qui sort de celles de la ville d'où elle vient.
	Transport Centimes
	// Publicite est la part des dépenses qui fait connaître la maison. Elle n'est à aucun bâtiment ni à aucun produit.
	Publicite Centimes
	Produits  []CompteDeProduit // vide pour un jour d'avant la décision 0021
}

// depenser paie ce que coûte la journée d'un bâtiment.
func (a *Maison) depenser(b *Batiment, montant Centimes) {
	a.Tresorerie -= montant
	a.Depenses += montant
	b.Depenses += montant
}

// acheter paie des matières ou des marchandises à d'autres. C'est une dépense de la journée, comptée aussi à part.
func (a *Maison) acheter(b *Batiment, montant Centimes) {
	a.depenser(b, montant)
	b.Achats += montant
}

// encaisser reçoit l'argent d'une boutique, ou d'une vente en gros.
func (a *Maison) encaisser(b *Batiment, montant Centimes) {
	a.Tresorerie += montant
	a.Ventes += montant
	b.Ventes += montant
}

// payer règle un terrain, des travaux ou un contrat à solder : un investissement, pas une dépense de la journée. Une revente est un montant négatif.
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

// compter clôt la journée. D'un concurrent, il ne garde que ce que lit la banque : personne d'autre ne regarde ses comptes.
func (m *Monde) compter(c Catalogue, a *Maison) {
	jour, gardes := JourDeCompte{Jour: m.Jour, Caisse: a.Tresorerie, Ventes: a.Ventes, Depenses: a.Depenses, Investi: a.Investi, Interets: a.Interets, Emprunte: a.Emprunte, Place: a.Place, Leve: a.Leve}, JoursDuCredit
	if a.Joueur {
		gardes, jour.Villes = joursDHistorique, m.compterParVille(c, a)
		for _, v := range jour.Villes {
			jour.Achats += v.Achats
		}
	}
	a.Historique = append(a.Historique, jour)
	if trop := len(a.Historique) - gardes; trop > 0 {
		a.Historique = a.Historique[trop:]
	}
	if a.Joueur {
		if vieux := len(a.Historique) - JoursDuBilan - 1; vieux >= 0 {
			a.Historique[vieux].Villes = nil
		}
	}
	a.Investi, a.Interets, a.Emprunte, a.Place, a.Leve = 0, 0, 0, 0, 0
}

func (m *Monde) compterParVille(c Catalogue, a *Maison) []CompteDeVille {
	ou, l := m.Carte.villes(), a.livraisons(c)
	trajets := m.TrajetsDe(a.Id)
	l.expedier(trajets)
	var comptes []CompteDeVille
	compte := func(ville string) *CompteDeVille {
		i := slices.IndexFunc(comptes, func(v CompteDeVille) bool { return v.Ville == ville })
		if i < 0 {
			i = len(comptes)
			comptes = append(comptes, CompteDeVille{Ville: ville})
		}
		return &comptes[i]
	}
	for i := range a.Batiments {
		b := &a.Batiments[i]
		v := compte(ou[b.Id])
		v.Ventes += b.Ventes
		v.Depenses += b.Depenses
		v.Achats += b.Achats
		v.compterParProduit(c, l, b)
	}
	// Ce qui part change de ville au prix qu'il a coûté : la ville qui vend porte le coût de ce qu'elle vend, et celui de la route.
	for _, x := range trajets {
		if x.Parti == 0 {
			continue
		}
		v := compte(ou[x.De])
		v.Depenses -= x.Valeur
		v.produit("").Cout -= x.Valeur
		v = compte(ou[x.A])
		v.Depenses += x.Valeur + x.Cout
		v.Transport += x.Cout
		v.produit("").Cout += x.Valeur + x.Cout
	}
	niveaux := m.Carte.DeuxNiveaux()
	for _, ville := range m.Villes {
		if paye := ville.Notoriete(a.Id).Paye; paye > 0 {
			v := compte(m.Carte.plateau(ville.Id, niveaux))
			v.Depenses += paye
			v.Publicite += paye
			v.produit("").Frais += paye
		}
	}
	// Une commande se compte dans la ville où elle est livrée, mais dans aucun bâtiment.
	for _, x := range m.Commandes {
		if x.Maison != a.Id || x.Reglee == 0 {
			continue
		}
		v := compte(m.Carte.plateau(x.Ville, niveaux))
		ventes, penalite := x.Reglement()
		v.Ventes += ventes
		v.Depenses += penalite
		v.vendre(x.Produit, x.Livre, ventes, x.Valeur)
		v.produit(x.Produit).Frais += penalite
	}
	return comptes
}
