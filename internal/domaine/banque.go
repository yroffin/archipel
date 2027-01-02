package domaine

import (
	"errors"
	"fmt"
	"slices"
	"sort"
)

const (
	// joursDuMois et moisDeLAnnee sont le calendrier de la banque : il ne connaît ni février, ni années bissextiles.
	joursDuMois  = 30
	moisDeLAnnee = 12
	// JoursDuCredit est ce que la banque regarde des comptes d'une maison.
	JoursDuCredit = 90
	// tauxEntier est 100 %, en centièmes de pour cent.
	tauxEntier = 10_000
)

// Banque dit ce qui se prête, et à quel prix (décision 0022). Nulle, personne ne prête, et un découvert est gratuit.
type Banque struct {
	Durees  []int // en années
	Minimum Centimes
	// Le plafond de la dette : un pourcentage de la valeur de revente des bâtiments, et un du résultat récent.
	Revente, Resultat int
	// Les taux sont par an, en centièmes de pour cent : 650 veut dire 6,5 %.
	TauxMin, TauxMax, TauxDecouvert int
}

// Emprunt est une dette d'une maison. Rien n'y change après la signature, sauf ce qui a été payé.
type Emprunt struct {
	Numero     int
	Signe      int // le jour de la signature
	Montant    Centimes
	Taux       int // par an, en centièmes de pour cent
	Mois       int
	Mensualite Centimes // la dernière peut être plus petite
	Payees     int      // les échéances déjà payées
	Reste      Centimes // ce qui est encore dû, sans les intérêts à venir
}

// Echeance est ce qui se paie un mois. Reste est ce qui sera encore dû après.
type Echeance struct {
	Jour     int
	Capital  Centimes
	Interets Centimes
	Reste    Centimes
}

// Montant est ce qui sort de la caisse ce jour-là.
func (x Echeance) Montant() Centimes { return x.Capital + x.Interets }

// Credit est ce que la banque accorde à une maison, et pourquoi.
type Credit struct {
	Revente  Centimes // ce que rendrait la vente de ses bâtiments
	Resultat Centimes // des JoursDuCredit derniers jours
	Plafond  Centimes // ce qu'elle peut devoir en tout
	Dette    Centimes
	Libre    Centimes // ce qu'elle peut encore emprunter, à la centaine d'euros
}

// Les refus de la banque.
var (
	ErrDuree       = errors.New("la banque ne prête pas sur cette durée")
	ErrPetit       = errors.New("la banque ne prête pas si peu")
	ErrPlafond     = errors.New("la banque ne prête pas autant")
	ErrSansEmprunt = errors.New("cet emprunt n'est plus à rembourser")
)

// interets donne ceux d'une somme pendant des jours, au centime le plus proche.
func interets(somme Centimes, taux, jours int) Centimes {
	const an = tauxEntier * joursDuMois * moisDeLAnnee
	return (somme*Centimes(taux*jours) + an/2) / an
}

// Dette est ce qu'une maison doit à la banque, sans les intérêts à venir.
func (a Maison) Dette() (total Centimes) {
	for _, e := range a.Emprunts {
		total += e.Reste
	}
	return total
}

// Credit mesure ce qu'une maison peut emprunter. Une perte récente ne lui retire rien : ses bâtiments garantissent le reste.
func (m Monde) Credit(c Catalogue, a Maison) Credit {
	x := Credit{Dette: a.Dette()}
	rangs := make(map[string]int, len(m.Carte.Noeuds)) // une grande maison a des centaines de bâtiments
	for i, n := range m.Carte.Noeuds {
		rangs[n.Id] = i
	}
	for _, b := range a.Batiments {
		if i, connu := rangs[b.Id]; connu {
			x.Revente += b.revente(c, m.Carte.Noeuds[i])
		} else {
			x.Revente += b.revente(c, m.Noeud(b.Id))
		}
	}
	for _, j := range a.Historique[max(0, len(a.Historique)-JoursDuCredit):] {
		x.Resultat += j.Resultat()
	}
	x.Plafond = (x.Revente*Centimes(c.Banque.Revente) + max(0, x.Resultat)*Centimes(c.Banque.Resultat)) / 100
	x.Libre = max(0, x.Plafond-x.Dette)
	x.Libre -= x.Libre % Euros(100)
	return x
}

// taux monte avec la dette, celle de l'emprunt comprise.
func (b Banque) taux(x Credit, montant Centimes) int {
	return b.TauxMin + int(Centimes(b.TauxMax-b.TauxMin)*(x.Dette+montant)/max(1, x.Plafond))
}

// Proposer chiffre un emprunt du joueur sans le signer, ou dit pourquoi la banque le refuse.
func (m Monde) Proposer(c Catalogue, montant Centimes, ans int) (Emprunt, error) {
	a := *m.maison(m.Carte.joueur())
	return m.proposerA(c, a, m.Credit(c, a), montant, ans)
}

// proposerA fait de même pour n'importe quelle maison, d'après son crédit : les concurrents ont les mêmes conditions que le joueur.
func (m Monde) proposerA(c Catalogue, a Maison, x Credit, montant Centimes, ans int) (Emprunt, error) {
	b := c.Banque
	switch {
	case !slices.Contains(b.Durees, ans):
		return Emprunt{}, ErrDuree
	case montant < b.Minimum:
		return Emprunt{}, fmt.Errorf("%w : c'est %v au moins", ErrPetit, b.Minimum)
	case montant > x.Libre:
		return Emprunt{}, fmt.Errorf("%w : encore %v au plus, car vous devez déjà %v, sur un plafond de %v. Il vient de la revente de vos bâtiments et de votre résultat sur %d jours",
			ErrPlafond, x.Libre, x.Dette, x.Plafond, JoursDuCredit)
	}
	e := Emprunt{Numero: a.prochainEmprunt(), Signe: m.Jour, Montant: montant, Taux: b.taux(x, montant), Mois: ans * moisDeLAnnee, Reste: montant}
	// La plus petite mensualité entière qui suffit : tout se calcule en centimes, sans puissance ni virgule.
	e.Mensualite = Centimes(sort.Search(int(montant+interets(montant, e.Taux, joursDuMois)), func(n int) bool {
		e.Mensualite = Centimes(n)
		derniere := e.Echeancier()[e.Mois-1]
		return derniere.Montant() <= e.Mensualite
	}))
	return e, nil
}

// prochainEmprunt est le premier numéro après ceux des emprunts en cours.
func (a Maison) prochainEmprunt() int {
	numero := 1
	for _, e := range a.Emprunts {
		numero = max(numero, e.Numero+1)
	}
	return numero
}

// Echeancier donne toutes les échéances, payées ou non. La dernière solde le reste, au centime.
func (e Emprunt) Echeancier() []Echeance {
	lignes, reste := make([]Echeance, e.Mois), e.Montant
	for i := range lignes {
		x := Echeance{Jour: e.Signe + (i+1)*joursDuMois, Interets: interets(reste, e.Taux, joursDuMois)}
		x.Capital = min(reste, e.Mensualite-x.Interets)
		if i == e.Mois-1 {
			x.Capital = reste
		}
		reste -= x.Capital
		x.Reste = reste
		lignes[i] = x
	}
	return lignes
}

// Solde est ce qu'il faut payer pour finir aujourd'hui : ce qui reste dû, et les seuls intérêts des jours passés depuis la dernière échéance.
func (e Emprunt) Solde(jour int) (capital, courus Centimes) {
	return e.Reste, interets(e.Reste, e.Taux, jour-e.Signe-e.Payees*joursDuMois)
}

// Emprunter signe un emprunt : la caisse monte aussitôt, et la première échéance est dans un mois.
func Emprunter(c Catalogue, avant Monde, montant Centimes, ans int) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	e, err := avant.Proposer(c, montant, ans)
	if err != nil {
		return avant, err
	}
	m := avant.Copie()
	a := m.maison(m.Carte.joueur())
	a.signer(e)
	m.noter("Banque : vous empruntez %v à %s par an, à rembourser %v par mois pendant %d mois.", montant, Pourcentage(e.Taux), e.Mensualite, e.Mois)
	return m, nil
}

// signer fait monter la caisse aussitôt.
func (a *Maison) signer(e Emprunt) {
	a.Emprunts = append(a.Emprunts, e)
	a.Tresorerie += e.Montant
	a.Emprunte += e.Montant
}

// Rembourser solde un emprunt du joueur avant sa fin. Les intérêts des mois à venir ne sont pas dus.
func Rembourser(avant Monde, numero int) (Monde, error) {
	if avant.Finie() {
		return avant, ErrFinie
	}
	m := avant.Copie()
	a := m.maison(m.Carte.joueur())
	i := slices.IndexFunc(a.Emprunts, func(e Emprunt) bool { return e.Numero == numero })
	if i < 0 {
		return avant, ErrSansEmprunt
	}
	e := a.Emprunts[i]
	capital, courus := e.Solde(m.Jour)
	if a.Tresorerie < capital+courus {
		return avant, ErrArgent
	}
	a.rendre(capital)
	// La journée est finie : ces intérêts comptent dans la suivante, comme un terrain acheté ce soir.
	a.Tresorerie -= courus
	a.Interets += courus
	a.Emprunts = slices.Delete(a.Emprunts, i, i+1)
	m.noter("Banque : emprunt de %v remboursé en avance, pour %v.", e.Montant, capital+courus)
	return m, nil
}

// rendre paie une part du capital. Ce n'est pas une dépense : la dette baisse d'autant.
func (a *Maison) rendre(capital Centimes) {
	a.Tresorerie -= capital
	a.Emprunte -= capital
}

// payerInterets est une dépense de la journée, mais d'aucun bâtiment.
func (a *Maison) payerInterets(montant Centimes) {
	a.Tresorerie -= montant
	a.Depenses += montant
	a.Interets += montant
}

// prelever prend le soir les échéances du jour, même si la caisse n'y suffit pas, puis les intérêts d'un découvert.
func (m *Monde) prelever(c Catalogue, a *Maison) {
	for i := range a.Emprunts {
		e := &a.Emprunts[i]
		x := e.Echeancier()[e.Payees]
		if x.Jour != m.Jour {
			continue
		}
		avant := a.Tresorerie
		a.rendre(x.Capital)
		a.payerInterets(x.Interets)
		e.Payees++
		e.Reste = x.Reste
		if a.Joueur && avant >= 0 && a.Tresorerie < 0 {
			m.noter("Banque : une mensualité de %v met votre caisse à découvert.", x.Montant())
		}
		if a.Joueur && e.Reste == 0 {
			m.noter("Banque : votre emprunt de %v est remboursé.", e.Montant)
		}
	}
	a.Emprunts = slices.DeleteFunc(a.Emprunts, func(e Emprunt) bool { return e.Reste == 0 })
	if a.Tresorerie < 0 && c.Banque.TauxDecouvert > 0 {
		a.payerInterets(max(1, interets(-a.Tresorerie, c.Banque.TauxDecouvert, 1)))
	}
}

// Pourcentage écrit un taux comme le journal : « 6 % », « 6,5 % ».
func Pourcentage(taux int) string {
	switch {
	case taux%100 == 0:
		return fmt.Sprintf("%d %%", taux/100)
	case taux%10 == 0:
		return fmt.Sprintf("%d,%d %%", taux/100, taux%100/10)
	default:
		return fmt.Sprintf("%d,%02d %%", taux/100, taux%100)
	}
}

func (b Banque) verifier() error {
	if len(b.Durees) == 0 && b.Minimum == 0 && b.Revente == 0 && b.Resultat == 0 && b.TauxMin == 0 && b.TauxMax == 0 && b.TauxDecouvert == 0 {
		return nil
	}
	switch {
	case len(b.Durees) == 0 || slices.Min(b.Durees) < 1:
		return errors.New("banque : il faut des durées d'au moins 1 an")
	case b.Minimum < Euros(100):
		return errors.New("banque : le plus petit emprunt est d'au moins 100 euros")
	case b.Revente < 0 || b.Resultat < 0 || b.Revente+b.Resultat == 0:
		return errors.New("banque : le plafond dépend de la revente ou du résultat, sans pourcentage négatif")
	case b.TauxMin <= 0 || b.TauxMax < b.TauxMin || b.TauxMax > tauxEntier:
		return errors.New("banque : les taux vont d'un min positif à un max de 100 au plus")
	case b.TauxDecouvert < 0 || b.TauxDecouvert > tauxEntier:
		return errors.New("banque : le taux du découvert va de 0 à 100")
	}
	return nil
}
