package application

import "github.com/yroffin/archipel/internal/domaine"

// VueBanque est ce que le joueur doit, et ce qu'il peut encore emprunter.
type VueBanque struct {
	Durees   []int            `json:"durees"` // en années
	Minimum  domaine.Centimes `json:"minimum"`
	Dette    domaine.Centimes `json:"dette"`
	Libre    domaine.Centimes `json:"libre"`    // ce qu'il peut encore emprunter
	Plafond  domaine.Centimes `json:"plafond"`  // ce qu'il peut devoir en tout
	Revente  domaine.Centimes `json:"revente"`  // ce que rendrait la vente de ses bâtiments
	Resultat domaine.Centimes `json:"resultat"` // celui des derniers jours
	// Jours est ce que la banque regarde des comptes. Les deux parts disent, en pourcentage, ce qu'elle retient de la revente et du résultat.
	Jours        int          `json:"jours"`
	PartRevente  int          `json:"partRevente"`
	PartResultat int          `json:"partResultat"`
	Decouvert    string       `json:"decouvert"` // le taux par an d'une caisse négative
	Emprunts     []VueEmprunt `json:"emprunts"`
}

// VueEmprunt est un emprunt en cours, avec toutes ses échéances.
type VueEmprunt struct {
	Numero     int              `json:"numero"`
	Montant    domaine.Centimes `json:"montant"`
	Taux       string           `json:"taux"`
	Mensualite domaine.Centimes `json:"mensualite"`
	Reste      domaine.Centimes `json:"reste"`
	Payees     int              `json:"payees"` // les premières de la liste
	Echeances  []VueEcheance    `json:"echeances"`
	// Solde est ce qu'il faut payer pour finir aujourd'hui, Epargne ce que l'on ne paiera pas alors, et PeutSolder dit si la caisse y suffit.
	Solde      domaine.Centimes `json:"solde"`
	Epargne    domaine.Centimes `json:"epargne"`
	PeutSolder bool             `json:"peutSolder"`
}

// VueEcheance est une ligne d'un échéancier.
type VueEcheance struct {
	Jour     int              `json:"jour"`
	Montant  domaine.Centimes `json:"montant"`
	Capital  domaine.Centimes `json:"capital"`
	Interets domaine.Centimes `json:"interets"`
	Reste    domaine.Centimes `json:"reste"`
}

// VueOffreEmprunt est ce que donnerait un emprunt, avant de le signer.
type VueOffreEmprunt struct {
	Taux       string           `json:"taux"`
	Mois       int              `json:"mois"`
	Mensualite domaine.Centimes `json:"mensualite"`
	Interets   domaine.Centimes `json:"interets"` // en tout, sans rembourser en avance
	Premiere   int              `json:"premiere"` // le jour de la première échéance
}

// Emprunter signe un emprunt du joueur.
func (v *MondeVivant) Emprunter(montant domaine.Centimes, ans int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Emprunter(v.catalogue, m, montant, ans) })
}

// Rembourser solde un emprunt avant sa fin.
func (v *MondeVivant) Rembourser(numero int) error {
	return v.ordonner(func(m domaine.Monde) (domaine.Monde, error) { return domaine.Rembourser(m, numero) })
}

// ChiffrerEmprunt dit ce que donnerait un emprunt, ou pourquoi il serait refusé. Rien ne change.
func (v *MondeVivant) ChiffrerEmprunt(montant domaine.Centimes, ans int) (VueOffreEmprunt, error) {
	v.mu.Lock()
	defer v.mu.Unlock()
	e, err := v.monde.Proposer(v.catalogue, montant, ans)
	if err != nil {
		return VueOffreEmprunt{}, err
	}
	o := VueOffreEmprunt{Taux: domaine.Pourcentage(e.Taux), Mois: e.Mois, Mensualite: e.Mensualite}
	echeances := e.Echeancier()
	o.Premiere = echeances[0].Jour
	for _, x := range echeances {
		o.Interets += x.Interets
	}
	return o, nil
}

func (v *MondeVivant) voirBanque() VueBanque {
	a, b := v.joueur(), v.catalogue.Banque
	x := v.monde.Credit(v.catalogue, a)
	vue := VueBanque{Durees: append([]int{}, b.Durees...), Minimum: b.Minimum, Dette: x.Dette, Libre: x.Libre, Plafond: x.Plafond, Revente: x.Revente, Resultat: x.Resultat,
		Jours: domaine.JoursDuCredit, PartRevente: b.Revente, PartResultat: b.Resultat, Decouvert: domaine.Pourcentage(b.TauxDecouvert), Emprunts: []VueEmprunt{}}
	for _, e := range a.Emprunts {
		capital, courus := e.Solde(v.monde.Jour)
		ve := VueEmprunt{Numero: e.Numero, Montant: e.Montant, Taux: domaine.Pourcentage(e.Taux), Mensualite: e.Mensualite, Reste: e.Reste, Payees: e.Payees,
			Solde: capital + courus, Epargne: -courus, PeutSolder: a.Tresorerie >= capital+courus}
		for i, x := range e.Echeancier() {
			ve.Echeances = append(ve.Echeances, VueEcheance{Jour: x.Jour, Montant: x.Montant(), Capital: x.Capital, Interets: x.Interets, Reste: x.Reste})
			if i >= e.Payees {
				ve.Epargne += x.Interets
			}
		}
		vue.Emprunts = append(vue.Emprunts, ve)
	}
	return vue
}
