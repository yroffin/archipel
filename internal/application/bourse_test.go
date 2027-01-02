package application

import (
	"encoding/json"
	"math"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// avecBourse joue jusqu'à l'entrée du concurrent, au jour 10, avec de quoi acheter.
func avecBourse(t *testing.T) *MondeVivant {
	v := ouvrir(t, &memoire{})
	v.catalogue.Bourse = domaine.Bourse{Actions: 100_000, Fondateur: 40, Publication: 10, Annees: 3, Approche: 5, ParJour: 5, Dividende: 50, Emission: 20, Absorption: 75, Prime: 30, Alertes: [2]int{20, 35},
		Hasard: 100, Frais: 100, Poussee: 150}
	v.monde.Maisons[0].Tresorerie, v.monde.Maisons[1].Tresorerie = 500_000_000, 20_000_000
	vivre(v, 9)
	return v
}

func echanger(t *testing.T, v *MondeVivant, actions int) {
	t.Helper()
	if err := v.Echanger("brumeval", actions); err != nil {
		t.Fatal(err)
	}
}

func TestLaBourseDitQuandElleOuvre(t *testing.T) {
	v := ouvrir(t, &memoire{})
	if b := v.VoirBourse(0); b.Ouverte || b.Maisons == nil || b.Avenir == nil || b.Nouvelles == nil || len(b.Avenir) != 0 || b.Vous.Entree != nil {
		t.Errorf("sans bourse : %+v", b)
	}
	v.catalogue.Bourse = avecBourse(t).catalogue.Bourse
	if b := v.VoirBourse(0); !b.Ouverte || len(b.Maisons) != 0 || len(b.Avenir) != 1 || b.Avenir[0] != (VueACoter{"Régie", "rival", 10}) || b.Portefeuille.Prochaine != nil || b.Regles.Frais != "1 %" {
		t.Errorf("avant l'ouverture : %+v", b)
	}
}

func TestUneMaisonCoteeMontreTout(t *testing.T) {
	v := avecBourse(t)
	echanger(t, v, 2000)
	vivre(v, 12)
	b := v.VoirBourse(0)
	if len(b.Maisons) != 1 || len(b.Avenir) != 0 {
		t.Fatalf("%+v", b)
	}
	x := b.Maisons[0]
	if x.Id != "brumeval" || x.Teinte != "rival" || x.Fondateur.Part != 40 || x.Joueur.Part != 2 || x.Public.Part != 58 || x.Fondateur.Actions+x.Joueur.Actions+x.Public.Actions != x.Actions {
		t.Errorf("les propriétaires : %+v", x)
	}
	m := x.Morceaux
	if ecart := m.Resultat + m.Caisse + m.Batiments + m.Titres + m.Leve + m.Dette - m.Valeur; ecart != 0 || m.Resultat <= 0 || m.Batiments <= 0 {
		t.Errorf("les morceaux : %+v", m)
	}
	dernier := x.Courbe[len(x.Courbe)-1]
	if len(x.Courbe) != 13 || x.Courbe[0].Jour != 10 || x.Courbe[0].Indice != 100 || dernier.Jour != 22 || dernier.Cours != x.Cours || math.Abs(dernier.Indice-100-x.Periode) > 1e-9 {
		t.Errorf("la courbe : %+v, %v", x.Courbe, x.Periode)
	}
	// Ce que la maison possède ne bouge qu'à une publication.
	if x.Courbe[0].Possede != x.Courbe[9].Possede || x.Courbe[9].Possede == x.Courbe[10].Possede {
		t.Errorf("ce qu'elle possède : %+v", x.Courbe)
	}
	// Le résultat du jour 20 est le même jour sur la courbe et dans les barres, et son dividende dans le portefeuille.
	if len(x.Resultats) != 2 || x.Resultats[1].Jour != 20 || len(x.Reperes) != 3 {
		t.Fatalf("%+v, %+v", x.Resultats, x.Reperes)
	}
	entree, achat, resultat := x.Reperes[0], x.Reperes[1], x.Reperes[2]
	if entree.Sorte != MouvementEntree || entree.Effet != nil || achat.Sorte != MouvementAchat || achat.Actions != 2000 || math.Abs(*achat.Effet-3.02) > 0.01 ||
		resultat.Sorte != MouvementResultat || resultat.Jour != 20 || resultat.Montant != x.Resultats[1].Resultat || resultat.Effet == nil {
		t.Errorf("les repères : %+v", x.Reperes)
	}
	if b.Nouvelles[0].Jour != 20 || len(b.Nouvelles) != 3 {
		t.Errorf("les nouvelles : %+v", b.Nouvelles)
	}
	pf := b.Portefeuille
	if pf.Actions != 2000 || pf.Valeur != x.Joueur.Valeur || pf.Hausse != pf.Valeur-pf.Paye || pf.Dividendes <= 0 || x.Dividende != x.Resultats[1].Dividende || *x.Gain != pf.Hausse+pf.Dividendes || *pf.Prochaine != 30 || *pf.Gain == 0 {
		t.Errorf("le portefeuille : %+v ; %+v", pf, x)
	}
	if x.Mois != nil || x.Trimestre != nil {
		t.Errorf("coté depuis 12 jours : %v, %v", x.Mois, x.Trimestre)
	}
	// Une période plus courte coupe la courbe, et repart de 100.
	if y := v.VoirBourse(5).Maisons[0]; len(y.Courbe) != 6 || y.Courbe[0].Jour != 17 || y.Courbe[0].Indice != 100 || len(y.Reperes) != 1 || len(y.Resultats) != 2 {
		t.Errorf("cinq jours : %+v", y)
	}
	vivre(v, 40)
	if y := v.VoirBourse(0).Maisons[0]; y.Mois == nil || y.Trimestre != nil {
		t.Errorf("après cinquante jours : %v, %v", y.Mois, y.Trimestre)
	}
}

// Ce que reçoit la page ne laisse rien voir des comptes d'un concurrent entre deux publications.
func TestLaBourseNeTrahitPasLesComptesSecrets(t *testing.T) {
	lire := func(secret domaine.Centimes) string {
		v := avecBourse(t)
		if err := v.EntrerEnBourse(); err != nil {
			t.Fatal(err)
		}
		echanger(t, v, 4000)
		v.monde.Cotations[1].Fondateur, v.monde.Cotations[1].Porteurs = 45_000, []domaine.Porteur{{Maison: "brumeval", Actions: 40_000}} // il menace
		vivre(v, 3)
		v.monde.Maisons[1].Tresorerie += secret
		v.monde.Cotations[0].Resultat += secret
		texte := ""
		for range 3 {
			vivre(v, 1)
			for _, x := range []any{v.VoirBourse(0), v.voir(""), v.voir("v")} {
				lu, err := json.Marshal(x)
				if err != nil {
					t.Fatal(err)
				}
				texte += string(lu)
			}
		}
		return texte
	}
	if lire(0) != lire(3_000_000) {
		t.Error("la page reçoit de quoi deviner les comptes du concurrent")
	}
}

func TestUnOrdreEnBourseSeChiffreSansRienChanger(t *testing.T) {
	v := avecBourse(t)
	avant, caisse := v.VoirBourse(0).Maisons[0], v.joueur().Tresorerie
	o, err := v.ChiffrerActions("brumeval", 1000)
	if err != nil || o.Cours != avant.Cours || o.Prix < o.Cours || o.Apres <= o.Cours || o.Part != 1 || o.Caisse != caisse-o.Total || o.Total <= o.Frais {
		t.Fatalf("%+v, %v", o, err)
	}
	if v.joueur().Tresorerie != caisse || v.VoirBourse(0).Maisons[0].Joueur.Actions != 0 {
		t.Error("chiffrer a acheté")
	}
	echanger(t, v, 1000)
	if v.joueur().Tresorerie != o.Caisse || v.VoirBourse(0).Maisons[0].Cours != o.Apres {
		t.Errorf("l'ordre ne suit pas son devis : %v, %+v", v.joueur().Tresorerie, o)
	}
	if o, err = v.ChiffrerActions("brumeval", -400); err != nil || o.Caisse != v.joueur().Tresorerie+o.Total || o.Part != 0.6 || o.Apres >= o.Cours {
		t.Errorf("une vente : %+v, %v", o, err)
	}
	if _, err = v.ChiffrerActions("brumeval", 60_000); err == nil {
		t.Error("plus que le public n'en a")
	}
	x := v.VoirBourse(0).Maisons[0]
	if x.Achat.AuPlus != 4000 || x.Achat.Limite != domaine.LimiteJour || x.Vente.AuPlus != 1000 || x.Vente.Limite != domaine.LimitePortefeuille {
		t.Errorf("%+v ; %+v", x.Achat, x.Vente)
	}
	a, b := x.Achat.Prix, x.Vente.Prix
	if len(a) != 21 || a[20].Actions != 5000 || a[20].Prix <= a[10].Prix || a[0].Prix != x.Cours || b[20].Prix >= b[10].Prix {
		t.Errorf("la courbe du prix : %+v ; %+v", a, b)
	}
}

func TestUneMaisonRuineeResteAfficheeSansValeur(t *testing.T) {
	v := avecBourse(t)
	echanger(t, v, 1000)
	v.monde.Maisons[1].Tresorerie = -500_000_000
	vivre(v, 50)
	b := v.VoirBourse(30)
	x := b.Maisons[0]
	if !x.Faillite || x.Cours != 0 || x.Joueur.Valeur != 0 || *x.Gain >= 0 || x.Achat.AuPlus != 0 || x.Vente.AuPlus != 0 || len(x.Courbe) != 1 || b.Portefeuille.Prochaine != nil || *b.Portefeuille.Gain != -100 {
		t.Errorf("%+v ; %+v", x, b.Portefeuille)
	}
	if n := b.Nouvelles[0]; n.Sorte != MouvementFaillite || *n.Effet != -100 {
		t.Errorf("%+v", n)
	}
}

func TestLeBilanMontreCeQuiEstPlace(t *testing.T) {
	v := avecBourse(t)
	caisse := v.joueur().Tresorerie
	echanger(t, v, 1000)
	paye := caisse - v.joueur().Tresorerie
	vivre(v, 1)
	if b := v.voir("").Maisons[0].Comptes.Bilan; b.Place != paye || b.Investi != 0 {
		t.Errorf("%v placés, attendu %v", b.Place, paye)
	}
}
