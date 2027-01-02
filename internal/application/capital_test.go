package application

import (
	"errors"
	"math"
	"slices"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// coteeChezVous met aussi la maison du joueur en bourse, au jour 10.
func coteeChezVous(t *testing.T) *MondeVivant {
	t.Helper()
	v := avecBourse(t)
	if err := v.EntrerEnBourse(); err != nil {
		t.Fatal(err)
	}
	return v
}

// possede donne à une maison des actions d'une autre, prises au public.
func possede(v *MondeVivant, qui, de string, actions int) {
	x := v.cotation(de)
	x.Porteurs = append(slices.DeleteFunc(x.Porteurs, func(p domaine.Porteur) bool { return p.Maison == qui }), domaine.Porteur{Maison: qui, Actions: actions, Paye: x.ValeurDe(actions)})
}

func TestVotreMaisonSePresenteAvantDEntrerEnBourse(t *testing.T) {
	v := avecBourse(t)
	avant := v.VoirBourse(0)
	e := avant.Vous.Entree
	if e == nil || !avant.Vous.Abri || avant.Vous.Menace != nil || avant.Maisons[0].Vous {
		t.Fatalf("%+v", avant.Vous)
	}
	m := e.Morceaux
	if e.Actions != 100_000 || e.Jours != 10 || m.Valeur != e.Cours || m.Resultat+m.Caisse+m.Batiments+m.Titres+m.Leve+m.Dette != m.Valeur || e.Emission != 20_000 || math.Abs(e.Part-100/1.2) > 1e-9 {
		t.Errorf("%+v", e)
	}
	if err := v.EntrerEnBourse(); err != nil {
		t.Fatal(err)
	}
	// Elle entre en tête, au prix annoncé, et la première émission rapporte ce qui était dit.
	apres := v.VoirBourse(0)
	x := apres.Maisons[0]
	if len(apres.Maisons) != 2 || !x.Vous || x.Id != "joueur" || x.Teinte != "joueur" || x.Cours != e.Cours || x.Fondateur.Part != 100 || x.Public.Actions != 0 || x.Controle != nil || apres.Vous.Entree != nil {
		t.Errorf("%+v ; %+v", x, apres.Vous)
	}
	if p := apres.Vous.Partages; len(p) != 1 || p[0].Jour != 10 || p[0].Vous != 100 || p[0].Public != 0 {
		t.Errorf("%+v", p)
	}
	if o, err := v.ChiffrerActions("joueur", -e.Emission); err != nil || o.Total != e.Rapport || o.Part != e.Part {
		t.Errorf("%+v, %v, annoncé %v", o, err, e.Rapport)
	}
	// Le portefeuille ne parle que des autres.
	if apres.Portefeuille.Actions != 0 || *apres.Portefeuille.Prochaine != 20 {
		t.Errorf("%+v", apres.Portefeuille)
	}
}

func TestUneEmissionEtUnRachatSeLisentDansLaPage(t *testing.T) {
	v := coteeChezVous(t)
	avant := v.VoirBourse(0).Maisons[0]
	caisse := v.joueur().Tresorerie
	o, err := v.ChiffrerActions("joueur", -20_000)
	if err != nil || o.Expose || o.Apres >= o.Cours || o.Caisse != caisse+o.Total {
		t.Fatalf("%+v, %v", o, err)
	}
	if err := v.Echanger("joueur", -20_000); err != nil {
		t.Fatal(err)
	}
	b := v.VoirBourse(0)
	x := b.Maisons[0]
	if v.joueur().Tresorerie != o.Caisse || x.Cours != o.Apres || x.Actions != 120_000 || x.Fondateur.Part != o.Part || x.Public.Actions != 20_000 || b.Vous.Emission != 20 {
		t.Errorf("%+v ; %+v", x, b.Vous)
	}
	// L'argent levé entre tout de suite dans ce qu'elle possède et dans sa valeur, sans attendre une publication.
	dernier := x.Courbe[len(x.Courbe)-1]
	if possede := 100_000*avant.Courbe[0].Possede + o.Total; math.Abs(float64(dernier.Possede-possede/120_000)) > 1 || x.Morceaux.Leve <= 0 {
		t.Errorf("%+v, avant %+v ; %+v", dernier, avant.Courbe, x.Morceaux)
	}
	if n := b.Nouvelles[0]; n.Sorte != MouvementEmission || n.Par != "" || n.Actions != 20_000 || n.Montant != o.Total || *n.Effet >= 0 {
		t.Errorf("%+v", n)
	}
	if got := v.voir("").Maisons[0].Comptes.Bilan; got.Leve != o.Total || got.Place != 0 {
		t.Errorf("%+v", got)
	}
	// Émettre encore n'est pas possible avant un trimestre. Racheter l'est dès demain, et la part remonte.
	if x.Vente.AuPlus != 0 || x.Vente.Limite != domaine.LimiteTrimestre || x.Achat.AuPlus != 0 || x.Achat.Limite != domaine.LimiteJour {
		t.Errorf("%+v ; %+v", x.Achat, x.Vente)
	}
	vivre(v, 1)
	r, err := v.ChiffrerActions("joueur", 5000)
	if err != nil || math.Abs(r.Part-100*100_000/115_000.0) > 1e-9 {
		t.Fatalf("%+v, %v", r, err)
	}
	if err := v.Echanger("joueur", 5000); err != nil {
		t.Fatal(err)
	}
	b = v.VoirBourse(0)
	if p := b.Vous.Partages; len(p) != 2 || p[1].Jour != 11 || p[1].Vous != r.Part || math.Abs(p[1].Vous+p[1].Public-100) > 1e-9 || b.Nouvelles[0].Sorte != MouvementRachat || b.Maisons[0].Actions != 115_000 {
		t.Errorf("%+v ; %+v", p, b.Nouvelles)
	}
	// Les cours restent ceux d'une action : le nombre de ses actions ne fait pas bouger la courbe.
	if c := b.Maisons[0].Courbe; c[0].Indice != 100 || c[len(c)-1].Cours != b.Maisons[0].Cours || math.Abs(c[len(c)-1].Indice-100-b.Maisons[0].Periode) > 1e-9 || math.Abs(b.Maisons[0].Periode) > 40 {
		t.Errorf("%+v, %v", c, b.Maisons[0].Periode)
	}
}

func TestUneEmissionQuiExposeLeDit(t *testing.T) {
	v := coteeChezVous(t)
	x := v.cotation("joueur")
	x.Fondateur, x.Actions = 60_000, 100_000
	if o, err := v.ChiffrerActions("joueur", -20_000); err != nil || o.Expose || o.Part != 50 {
		t.Errorf("la moitié suffit : %+v, %v", o, err)
	}
	x.Fondateur = 59_999
	if o, err := v.ChiffrerActions("joueur", -20_000); err != nil || !o.Expose {
		t.Errorf("moins de la moitié : %+v, %v", o, err)
	}
	if o, err := v.ChiffrerActions("brumeval", 100); err != nil || o.Expose {
		t.Errorf("les actions d'un autre : %+v, %v", o, err)
	}
}

func TestUneMenaceDitQuiEtCeQuiLuiManque(t *testing.T) {
	v := coteeChezVous(t)
	x := v.cotation("joueur")
	x.Fondateur = 45_000
	if b := v.VoirBourse(0).Vous; b.Abri || b.Menace != nil {
		t.Errorf("personne n'en a : %+v", b)
	}
	possede(v, "brumeval", "joueur", 19_000)
	if b := v.VoirBourse(0).Vous; b.Menace == nil || b.Menace.Alerte != 0 || v.voir("").Menace != nil {
		t.Errorf("sous le premier avertissement : %+v", b.Menace)
	}
	possede(v, "brumeval", "joueur", 20_000)
	n := v.voir("").Menace
	if n == nil || n.Nom != "Régie" || n.Teinte != "rival" || n.Part != 20 || n.Alerte != 20 || math.Abs(n.Manque-30.001) > 1e-9 || n.Public != 35 || n.Cout != x.ValeurDe(30_001) || n.Avant != 0 {
		t.Fatalf("%+v", n)
	}
	// Sa caisse est celle qu'il a publiée, pas celle de ce soir.
	publiee := *n.Caisse
	v.monde.Maisons[1].Tresorerie += 1_000_000
	if got := v.voir("").Menace; *got.Caisse != publiee {
		t.Errorf("sa caisse de ce soir se voit : %v", *got.Caisse)
	}
	possede(v, "brumeval", "joueur", 35_000)
	if got := v.voir("").Menace; got == nil || got.Alerte != 35 {
		t.Errorf("%+v", got)
	}
	// Le public n'en a plus assez : la menace se lit encore en bourse, et l'alerte disparaît.
	x.Fondateur = 50_000
	if got := v.VoirBourse(0).Vous; v.voir("").Menace != nil || !got.Abri || got.Menace == nil || got.Menace.Public != 15 {
		t.Errorf("%+v", got)
	}
	// Une fois la maison prise, plus rien ne la menace : la partie est perdue.
	x.Fondateur = 45_000
	possede(v, "brumeval", "joueur", 50_001)
	if e := v.voir(""); e.Menace != nil || !e.Finie || e.Acquereur != "Régie" {
		t.Errorf("%+v, %v, %q", e.Menace, e.Finie, e.Acquereur)
	}
}

func TestLesPartagesNommentLesRivaux(t *testing.T) {
	v := coteeChezVous(t)
	x := v.cotation("joueur")
	x.Partages = []domaine.Partage{{Jour: 1, Actions: 100, Fondateur: 100}, {Jour: 3, Actions: 120, Fondateur: 100}, {Jour: 7, Actions: 120, Fondateur: 100, Parts: []domaine.Part{{Maison: "brumeval", Actions: 6}}}}
	vue := v.voirChezVous(4)
	if len(vue.Autres) != 1 || vue.Autres[0] != (VueNom{"Régie", "rival"}) || len(vue.Partages) != 2 {
		t.Fatalf("%+v", vue)
	}
	// Celui qui vaut encore au début de la courbe y commence.
	if a, b := vue.Partages[0], vue.Partages[1]; a.Jour != 4 || math.Abs(a.Public-100*20/120.0) > 1e-9 || a.Autres[0] != 0 || b.Jour != 7 || b.Autres[0] != 5 || math.Abs(b.Vous+b.Public+b.Autres[0]-100) > 1e-9 {
		t.Errorf("%+v", vue.Partages)
	}
}

func TestUneFilialeSePiloteEtSAbsorbe(t *testing.T) {
	v := avecBourse(t)
	x := v.cotation("brumeval")
	c := v.VoirBourse(0).Maisons[0].Controle
	if c.Filiale || c.Manque.Actions != 50_001 || c.Manque.Valeur != x.ValeurDe(50_001) || c.Fondateur.AuPlus != 0 || c.Refus == "" {
		t.Fatalf("%+v", c)
	}
	if _, err := v.ChiffrerFondateur("brumeval", 100); !errors.Is(err, domaine.ErrFondateur) {
		t.Errorf("sans la tête : %v", err)
	}
	possede(v, "joueur", "brumeval", 50_001)
	vue := v.VoirBourse(0).Maisons[0]
	if c = vue.Controle; !c.Filiale || c.Manque.Actions != 0 || c.Fondateur.AuPlus != 40_000 || c.Fondateur.Limite != domaine.LimiteFondateur || c.Refus == "" || c.Absorption <= 0 {
		t.Fatalf("%+v", c)
	}
	// Le fondateur vend 30 % au-dessus du cours, sans frais, et le cours ne bouge pas.
	o, err := v.ChiffrerFondateur("brumeval", 25_000)
	if err != nil || o.Frais != 0 || o.Apres != o.Cours || math.Abs(float64(o.Prix)/float64(o.Cours)-1.3) > 0.001 || math.Abs(o.Part-75.001) > 1e-9 || o.Caisse != v.joueur().Tresorerie-o.Total {
		t.Fatalf("%+v, %v", o, err)
	}
	if err := v.AcheterAuFondateur("brumeval", 25_000); err != nil {
		t.Fatal(err)
	}
	if err := v.FixerDividende("brumeval", 80); err != nil {
		t.Fatal(err)
	}
	vue = v.VoirBourse(0).Maisons[0]
	if c = vue.Controle; c.Refus != "" || vue.Versement != 80 || vue.Joueur.Actions != 75_001 {
		t.Fatalf("%+v ; %+v", vue, c)
	}
	caisse, siens := v.joueur().Tresorerie, len(v.monde.Maisons[1].Batiments)
	lui := v.monde.Maisons[1].Tresorerie
	if err := v.Absorber("brumeval"); err != nil {
		t.Fatal(err)
	}
	e, b := v.voir("v"), v.VoirBourse(0)
	if v.joueur().Tresorerie != caisse-c.Absorption+lui || len(e.Maisons[0].Batiments) != 3+siens || len(e.Maisons[1].Batiments) != 0 || len(b.Maisons) != 0 || e.Maisons[1].Teinte != "rival" ||
		!e.Maisons[1].Absorbee || e.Maisons[0].Absorbee {
		t.Errorf("%v puis %v ; %+v", caisse, v.joueur().Tresorerie, b)
	}
	for _, x := range e.Maisons[0].Batiments {
		if x.Details == nil {
			t.Errorf("%s garde ses secrets", x.Id)
		}
	}
}

func TestLaPageDitQuiAPrisLaMaison(t *testing.T) {
	v := coteeChezVous(t)
	v.cotation("joueur").Fondateur = 40_000
	possede(v, "brumeval", "joueur", 50_000)
	if e := v.voir(""); e.Finie || e.Acquereur != "" {
		t.Errorf("la moitié ne suffit pas : %v, %q", e.Finie, e.Acquereur)
	}
	possede(v, "brumeval", "joueur", 50_001)
	if e := v.voir(""); !e.Finie || e.Acquereur != "Régie" {
		t.Errorf("%v, %q", e.Finie, e.Acquereur)
	}
}

func TestUneMapSansBourseNAnnoncePersonne(t *testing.T) {
	v := avecBourse(t)
	v.monde.Carte.SansBourse, v.monde.Cotations = true, nil
	if b := v.VoirBourse(0); b.Ouverte || len(b.Maisons)+len(b.Avenir) != 0 || b.Vous.Entree != nil {
		t.Errorf("%+v", b)
	}
	if err := v.EntrerEnBourse(); !errors.Is(err, domaine.ErrSansBourse) {
		t.Errorf("%v", err)
	}
}
