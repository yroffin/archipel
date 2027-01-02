package application

import (
	"errors"
	"reflect"
	"slices"
	"testing"

	"github.com/yroffin/archipel/internal/domaine"
)

// quartierAuLoin ajoute au quartier d'essai une boutique et une ferme du joueur, avec un terrain, dans la ville « w », à 300 km.
func quartierAuLoin(t *testing.T) *MondeVivant {
	t.Helper()
	k := essais[0].Carte
	k.Id = "loin"
	k.KmParUnite = 10
	k.Noeuds = []domaine.Noeud{
		{Id: "v", Genre: domaine.CentreVille, Nom: "V", Habitants: 1000, Place: &domaine.Place{}},
		{Id: "w", Genre: domaine.CentreVille, Nom: "W", Habitants: 1000, Place: &domaine.Place{X: 30}, Recoltes: []domaine.Recolte{{Produit: "ble", Bonus: 30}}},
		{Id: "ferme", Genre: domaine.Ferme, Maison: "joueur", Produit: "ble", Ville: "v"},
		{Id: "fournil", Genre: domaine.Atelier, Nom: "Fournil du Marché", Maison: "joueur", Produit: "pain", Ville: "v"},
		{Id: "marche", Genre: domaine.Boutique, Maison: "joueur", Produits: []string{"pain"}, Ville: "v"},
		{Id: "champ", Genre: domaine.Ferme, Maison: "joueur", Produit: "ble", Ville: "w"},
		{Id: "phare", Genre: domaine.Boutique, Nom: "Boutique du Phare", Maison: "joueur", Produits: []string{"pain"}, Ville: "w"},
		{Id: "friche", Genre: domaine.Ferme, Produit: "ble", Ville: "w", AVendre: 1000},
		{Id: "halles", Genre: domaine.Boutique, Maison: "brumeval", Produits: []string{"pain"}, Ville: "v"},
	}
	k.Liens = []domaine.Lien{{De: "ferme", A: "fournil"}, {De: "fournil", A: "marche"}, {De: "marche", A: "v", Distance: 1}, {De: "phare", A: "w", Distance: 1}, {De: "halles", A: "v", Distance: 1}}
	k = k.Disposer()
	c := patisserie
	c.Transport = domaine.Transport{Prix: 10, Vitesse: 200}
	if err := k.Verifier(c); err != nil {
		t.Fatal(err)
	}
	v, err := Reveiller(t.Context(), &memoire{monde: domaine.NouveauMonde(c, k, 1), plein: true}, c, essais, func() uint64 { return 1 })
	if err != nil {
		t.Fatal(err)
	}
	regler(v, "phare", func(b *domaine.Batiment) { b.Rayons[0].Quantite, b.Rayons[0].Valeur = 0, 0 })
	regler(v, "fournil", func(b *domaine.Batiment) { b.Sortie.Quantite, b.Sortie.Valeur = 1500, 1500*500 }) // plus que sa ville n'en prend
	return v
}

func TestUneRouteSeVoitSurLaCarteEtDansSesVilles(t *testing.T) {
	v := quartierAuLoin(t)
	if e := v.voir(""); len(e.Routes) != 0 || e.Routes == nil || len(e.Liens) != 0 {
		t.Fatalf("avant la première : %+v, %+v", e.Routes, e.Liens)
	}
	if err := v.Expedier("fournil", "phare", 30); err != nil {
		t.Fatal(err)
	}
	vivre(v, 1)
	carte := v.voir("")
	r := carte.Routes[0]
	attendue := VueRoute{De: "fournil", A: "phare", VilleDe: "v", VilleA: "w", NomDe: "Fournil du Marché", NomA: "Boutique du Phare", NomVilleDe: "V", NomVilleA: "W", Produit: "Pain",
		Km: 300, Jours: 2, ParJour: 30, ParUnite: 30, Revient: r.Revient, Parti: 30, Cout: 900, EnRoute: 30, Arrivee: v.monde.Jour + 2}
	if r != attendue || r.Revient <= r.ParUnite {
		t.Errorf("%+v\nattendue : %+v", r, attendue)
	}
	if len(carte.Liens) != 1 || carte.Liens[0].De != "v" || carte.Liens[0].A != "w" || carte.Liens[0].Teinte != "joueur" || *carte.Liens[0].Quantite != 30 {
		t.Errorf("sur la carte : %+v", carte.Liens)
	}
	if ici := v.voir("w"); !reflect.DeepEqual(ici.Routes, carte.Routes) || slices.ContainsFunc(ici.Liens, func(l VueLien) bool { return l.De == "v" }) {
		t.Errorf("dans la ville : %+v, %+v", ici.Routes, ici.Liens)
	}
	// Fermée, elle se voit encore tant que quelque chose est en route.
	if err := v.Expedier("fournil", "phare", 0); err != nil {
		t.Fatal(err)
	}
	if r := v.voir("").Routes; len(r) != 1 || !r[0].Fermee || r[0].EnRoute != 30 {
		t.Errorf("fermée : %+v", r)
	}
	if err := v.Revendre("fournil"); err != nil { // et même si son départ n'est plus là
		t.Fatal(err)
	}
	if r := v.voir("").Routes; len(r) != 1 || r[0].NomDe == "" || r[0].EnRoute != 30 {
		t.Errorf("départ vendu : %+v", r)
	}
	vivre(v, 2)
	if e := v.voir(""); len(e.Routes) != 0 || len(e.Liens) != 0 {
		t.Errorf("tout est arrivé : %+v, %+v", e.Routes, e.Liens)
	}
}

func TestUneRouteSeChiffreSansRienChanger(t *testing.T) {
	v := quartierAuLoin(t)
	avant := v.monde.Copie()
	d := v.VoirDestinations("fournil")
	if len(d) != 1 || d[0].Id != "phare" || d[0].Ville != "W" || d[0].Km != 300 || d[0].Jours != 2 || d[0].ParUnite != 30 {
		t.Errorf("%+v", d)
	}
	if d := v.VoirDestinations("marche"); d == nil || len(d) != 0 {
		t.Errorf("une boutique n'envoie rien : %+v", d)
	}
	if d := v.VoirDestinations("inconnu"); d == nil || len(d) != 0 {
		t.Errorf("%+v", d)
	}
	o, err := v.ChiffrerRoute("fournil", "phare", 50)
	if err != nil || o.Km != 300 || o.Jours != 2 || o.ParUnite != 30 || o.ParJour != 1500 || o.Marge == nil || *o.Marge != 800-o.Revient {
		t.Errorf("%+v, %v", o, err)
	}
	if o, err := v.ChiffrerRoute("champ", "fournil", 50); err != nil || o.Marge != nil {
		t.Errorf("vers un atelier : %+v, %v", o, err)
	}
	if _, err := v.ChiffrerRoute("fournil", "marche", 50); !errors.Is(err, domaine.ErrRoute) {
		t.Errorf("dans la même ville : %v", err)
	}
	if !reflect.DeepEqual(v.monde, avant) {
		t.Error("chiffrer a changé la partie")
	}
}

// Une ville servie par la route n'a pas d'atelier à ouvrir, et une rupture ne dit pas que personne n'y livre.
func TestUneChaineServieParLaRouteEstComplete(t *testing.T) {
	v := quartierAuLoin(t)
	chaine := func(ville string) []VueMaillon {
		for _, c := range v.voir(ville).Chaines {
			if c.Nom == "Pain" {
				return c.Maillons
			}
		}
		t.Fatalf("pas de chaîne du pain dans %s", ville)
		return nil
	}
	rupture := func() VueAlerte {
		for _, a := range v.voir("w").Alertes {
			if a.Souci == Rupture {
				return a
			}
		}
		return VueAlerte{}
	}
	regler(v, "phare", vider(80, 0))
	if a := rupture(); a.Batiment != "phare" || a.ParRoute || a.Fait != 0 {
		t.Errorf("sans route : %+v", a)
	}
	if m := chaine("w"); len(m) != 3 || len(m[1].Batiments) != 0 || m[1].ParRoute {
		t.Errorf("sans route : %+v", m)
	}
	if err := v.Expedier("fournil", "phare", 30); err != nil {
		t.Fatal(err)
	}
	if m := chaine("w"); len(m) != 2 || m[0].Nom != "Pain" || !m[0].ParRoute || len(m[0].Batiments) != 0 || m[1].ParRoute {
		t.Errorf("par la route : %+v", m)
	}
	if m := chaine("v"); len(m) != 3 || m[1].ParRoute || !m[2].ParRoute {
		t.Errorf("au départ : %+v", m)
	}
	vivre(v, 3)
	regler(v, "phare", vider(80, 30))
	if a := rupture(); !a.ParRoute || a.Fait != 30 || a.Fournisseurs != 0 {
		t.Errorf("par la route : %+v", a)
	}
}

func TestLeTransportEstDansLeBilanDeLaVilleQuiRecoit(t *testing.T) {
	v := quartierAuLoin(t)
	if err := v.Expedier("fournil", "phare", 30); err != nil {
		t.Fatal(err)
	}
	vivre(v, 4)
	b := v.voir("").Maisons[0].Comptes.Bilan
	if len(b.Villes) != 2 || b.Villes[0].Transport != 0 || b.Villes[1].Transport != 4*900 || b.Total.Transport != 4*900 {
		t.Errorf("%+v, %+v", b.Villes, b.Total)
	}
	if somme := b.Villes[0].Resultat + b.Villes[1].Resultat; somme != b.Total.Resultat {
		t.Errorf("les villes font %v, la maison %v", somme, b.Total.Resultat)
	}
}

func TestUneBonneTerreSeVoitAvantDeConstruire(t *testing.T) {
	v := quartierAuLoin(t)
	e := v.voir("w")
	if r := e.Villes[0].Recoltes; len(r) != 1 || r[0] != (VueRecolte{"Blé", 30}) {
		t.Errorf("la ville : %+v", r)
	}
	if u := e.Terrains[0].Usages[0]; u.Bonus != 30 || u.Capacite != 1300 {
		t.Errorf("le terrain : %+v", u)
	}
	if d := e.Maisons[0].Batiments[0].Details; d.Bonus != 30 || d.Capacite != 1300 {
		t.Errorf("la ferme : %+v", d)
	}
	if d := detailsDe(t, v, "ferme"); d.Bonus != 0 || d.Capacite != 1000 {
		t.Errorf("l'autre ferme : %+v", d)
	}
}
