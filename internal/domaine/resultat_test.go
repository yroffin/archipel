package domaine

import (
	"reflect"
	"slices"
	"testing"
)

// verrier ajoute le verre, qui ne se vend pas, et la carafe.
var verrier = Catalogue{Produits: append(slices.Clone(fouille.Produits),
	Produit{Id: "verre", Nom: "Verre", Travail: Euros(1), Recette: []Ingredient{{"sable", 2}, {"gaz", 1}}},
	Produit{Id: "carafe", Nom: "Carafe", Travail: Euros(1), Recette: []Ingredient{{"verre", 1}}, PrixReference: Euros(8), Besoin: 250, Regard: RegardQualite, Famille: Foyer},
), Batiments: fouille.Batiments, Fournisseurs: vendeurs.Fournisseurs, Gisements: fouille.Gisements}

// verrerie a un puits qui sert la poterie et la verrerie, et une boutique qui vend la vaisselle et la carafe.
var verrerie = Carte{Id: "verrerie", Nom: "Verrerie",
	Maisons: []MaisonDeCarte{{"joueur", "Votre maison", true, Euros(900_000), ""}},
	Noeuds: []Noeud{
		{Id: "ville", Genre: CentreVille, Nom: "Ville", Habitants: 4000},
		{Id: "gaz", Genre: Extraction, Maison: "joueur", Produit: "gaz"},
		{Id: "argile", Genre: Extraction, Maison: "joueur", Produit: "argile"},
		{Id: "sable", Genre: Extraction, Maison: "joueur", Produit: "sable"},
		{Id: "poterie", Genre: Atelier, Maison: "joueur", Produit: "vaisselle"},
		{Id: "fonderie", Genre: Atelier, Maison: "joueur", Produit: "verre"},
		{Id: "carafes", Genre: Atelier, Maison: "joueur", Produit: "carafe"},
		{Id: "boutique", Genre: Boutique, Maison: "joueur", Produits: []string{"vaisselle", "carafe"}},
	},
	Liens: []Lien{{De: "gaz", A: "poterie"}, {De: "gaz", A: "fonderie"}, {De: "argile", A: "poterie"}, {De: "sable", A: "fonderie"}, {De: "fonderie", A: "carafes"},
		{De: "poterie", A: "boutique"}, {De: "carafes", A: "boutique"}, {"boutique", "ville", 1}},
}.Disposer()

// dernier donne la dernière journée de comptes du joueur.
func dernier(m Monde) JourDeCompte {
	h := m.maison("joueur").Historique
	return h[len(h)-1]
}

// duProduit réunit le compte d'un produit dans toutes les villes, ou ce qui ne revient à aucun.
func duProduit(j JourDeCompte, produit string) (total CompteDeProduit) {
	total.Produit = produit
	for _, v := range j.Villes {
		for _, p := range v.Produits {
			if p.Produit == produit {
				total.Vendus += p.Vendus
				total.Ventes += p.Ventes
				total.Cout += p.Cout
				total.Frais += p.Frais
			}
		}
	}
	return total
}

// enReserve est ce qu'a coûté tout ce que le joueur a en stock, en route, ou déjà livré à une commande qui n'est pas payée.
func enReserve(m Monde) (total Centimes) {
	for _, b := range m.maison("joueur").Batiments {
		total += b.Sortie.Valeur
		for _, s := range b.Entrees {
			total += s.Valeur
		}
		for _, r := range b.Rayons {
			total += r.Valeur
		}
	}
	for _, a := range m.Achats {
		for _, e := range a.EnRoute {
			total += e.Valeur
		}
	}
	for _, x := range m.Trajets {
		for _, e := range x.EnRoute {
			total += e.Valeur
		}
	}
	for _, x := range m.Commandes {
		if x.Maison == "joueur" && x.Reglee == 0 {
			total += x.Valeur
		}
	}
	return total
}

// partages donne à chaque produit sa part des frais d'un bâtiment.
func partages(c Catalogue, m *Monde, id string, frais Centimes) map[string]Centimes {
	parts := map[string]Centimes{}
	m.maison("joueur").livraisons(c).partager(batiment(m, id), frais, func(produit string, part Centimes) { parts[produit] += part })
	return parts
}

// Tous les ordres, des achats et des commandes : chaque jour et dans chaque ville, les produits et le reste font le résultat de la ville.
func TestLesProduitsEtLeResteFontLeResultatDeLaVille(t *testing.T) {
	ok := reussir(t)
	m := NouveauMonde(vendeurs, deuxBassins(), 3)
	vendus, regle := 0, false
	for jour := range 150 {
		switch jour {
		case 10:
			m = ok(Fournir(vendeurs, m, "est-poterie", "gaz", Importation, 400))
			m = ok(Relier(m, "est-gaz", "est-poterie", false))
		case 20:
			m = ok(Fournir(vendeurs, m, "ouest-poterie", "argile", Contrat, 7))
		case 40, 70:
			m = m.Copie()
			m.Commandes = append(m.Commandes, Commande{Parue: m.Jour, Ville: "ouest", Produit: "vaisselle", Quantite: 9 * jour * jour, Prix: 800, Montant: 1_234_567, Penalite: 9_601, Echeance: m.Jour + 9, Maison: "joueur"})
		case 90:
			m = ok(ChangerProduit(vendeurs, m, "est-ble", "lait"))
		}
		avant := enReserve(m)
		n := Journee(vendeurs, m)
		perdu := Centimes(0)
		for _, x := range n.Achats {
			perdu += Centimes(x.Perdu) * x.Prix
		}
		m = n
		j := dernier(m)
		if !j.ParProduit() || len(j.Villes) != 2 {
			t.Fatalf("jour %d : %+v", m.Jour, j)
		}
		for _, v := range j.Villes {
			var ventes, resultat Centimes
			for _, p := range v.Produits {
				ventes += p.Ventes
				resultat += p.Resultat()
				vendus += p.Vendus
			}
			if ventes != v.Ventes || resultat != v.Ventes-v.Depenses {
				t.Fatalf("jour %d, %s : les produits font %v et %v ; la ville : %+v", m.Jour, v.Ville, ventes, resultat, v)
			}
		}
		// Ce qui ne revient à aucun produit est bien ce qui entre en réserve, et ce qui se perd.
		if entre := duProduit(j, "").Cout; entre != enReserve(m)-avant+perdu {
			t.Fatalf("jour %d : %v non attribués, les réserves changent de %v et %v sont perdus", m.Jour, entre, enReserve(m)-avant, perdu)
		}
		regle = regle || slices.ContainsFunc(m.Commandes, func(x Commande) bool { return x.Reglee > 0 })
	}
	if vendus == 0 || !regle {
		t.Errorf("%d vendus, commande réglée : %v", vendus, regle)
	}
}

func TestUneBoutiquePartageSesFraisSelonSesVentes(t *testing.T) {
	m := NouveauMonde(verrier, verrerie, 1)
	b := batiment(&m, "boutique")
	b.Rayons[0].Fait, b.Rayons[1].Fait = 2, 1
	if parts := partages(verrier, &m, "boutique", 1000); parts["vaisselle"] != 666 || parts["carafe"] != 334 {
		t.Errorf("10 € pour deux vaisselles et une carafe : %v", parts)
	}
	b.Rayons[1].Fait = 0 // ce qui ne se vend pas ne prend rien, même le reste
	if parts := partages(verrier, &m, "boutique", 1000); parts["vaisselle"] != 1000 || len(parts) != 1 {
		t.Errorf("une seule vente : %v", parts)
	}
	m = Journee(verrier, NouveauMonde(verrier, verrerie, 1))
	j, b := dernier(m), batiment(&m, "boutique")
	for _, r := range b.Rayons {
		if p := duProduit(j, r.Produit); r.Fait == 0 || p.Vendus != r.Fait || p.Ventes != Centimes(r.Fait)*r.Prix || p.Cout != r.CoutVendu {
			t.Errorf("%+v, en rayon %+v", p, r)
		}
	}
}

func TestUneFermePartageSesFraisSelonCeQuElleLivre(t *testing.T) {
	m := NouveauMonde(varie, halles, 1)
	m.Maisons[0].Flux = []Flux{{"ble", "four", "ble", 300}, {"ble", "brioches", "ble", 100}}
	if parts := partages(varie, &m, "ble", 10_000); parts["pain"] != 7_500 || parts["brioche"] != 2_500 || len(parts) != 2 {
		t.Errorf("trois quarts du blé vont au pain : %v", parts)
	}
	// Et en jouant, le jour où tous les stocks sont là.
	m = Journee(varie, Journee(varie, NouveauMonde(varie, halles, 1)))
	pain, brioche := flux(m, "ble", "four"), flux(m, "ble", "brioches")
	frais := batiment(&m, "ble").Frais(varie)
	if parts := partages(varie, &m, "ble", frais); pain == 0 || brioche == 0 || parts["pain"] != frais*Centimes(pain)/Centimes(pain+brioche) || parts["pain"]+parts["brioche"] != frais {
		t.Errorf("%d et %d de blé livrés : %v", pain, brioche, parts)
	}
}

// Le puits sert la vaisselle, et la carafe à travers le verre.
func TestLesFraisSuiventUnIngredientJusquAuProduitVendu(t *testing.T) {
	m := NouveauMonde(verrier, verrerie, 1)
	m.Maisons[0].Flux = []Flux{{"gaz", "poterie", "gaz", 100}, {"gaz", "fonderie", "gaz", 200}, {"fonderie", "carafes", "verre", 50}}
	if parts := partages(verrier, &m, "gaz", 3_001); parts["vaisselle"] != 1_000 || parts["carafe"] != 2_001 {
		t.Errorf("un tiers du gaz va à la vaisselle : %v", parts)
	}
	m.Maisons[0].Flux = m.Maisons[0].Flux[:2] // le verre est resté en réserve
	if parts := partages(verrier, &m, "gaz", 3_001); parts["vaisselle"] != 1_000 || parts[""] != 2_001 {
		t.Errorf("le verre n'est allé à aucun produit : %v", parts)
	}
}

func TestUnBatimentQuiNeLivreRienNeCouteRienAuxProduits(t *testing.T) {
	m := Journee(varie, NouveauMonde(varie, halles, 1))
	reference := duProduit(dernier(Journee(varie, m)), "")
	m = reussir(t)(Relier(reussir(t)(Relier(m, "ble", "four", false)), "ble", "brioches", false))
	m = Journee(varie, m)
	frais := batiment(&m, "ble").Frais(varie)
	if seul := duProduit(dernier(m), ""); frais == 0 || seul.Frais-reference.Frais != frais || seul.Vendus != 0 || seul.Ventes != 0 {
		t.Errorf("non attribué : %+v, avant %+v ; la ferme coûte %v", seul, reference, frais)
	}
	// Un atelier à l'arrêt ne livre rien non plus.
	m = reussir(t)(ChangerProduit(varie, m, "four", "vin"))
	m = Journee(varie, m)
	frais = batiment(&m, "four").Frais(varie)
	if parts := partages(varie, &m, "four", frais); frais == 0 || parts[""] != frais || len(parts) != 1 || duProduit(dernier(m), "").Frais < frais {
		t.Errorf("l'atelier fermé coûte %v : %v", frais, parts)
	}
}

func TestUneImportationBaisseLeResultatDeCeQuElleCouteEnPlus(t *testing.T) {
	m := reussir(t)(Fournir(vendeurs, sansGaz(), "poterie", "gaz", Importation, 300))
	// enPlus est ce que les réserves ont coûté de plus que le catalogue.
	enPlus := func(m Monde) Centimes {
		total := enReserve(m)
		for _, b := range m.Maisons[0].Batiments {
			for _, s := range slices.Concat(b.Entrees, []Stock{b.Sortie}) {
				total -= Centimes(s.Quantite) * vendeurs.Cout(s.Produit)
			}
			for _, r := range b.Rayons {
				total -= Centimes(r.Quantite) * vendeurs.Cout(r.Produit)
			}
		}
		for _, a := range m.Achats {
			total -= Centimes(a.Attendu()) * vendeurs.Cout(a.Produit)
		}
		return total
	}
	var surcout, baisse Centimes
	depart, vendus := enPlus(m), 0
	for range 60 {
		attendaient := 0
		for _, a := range m.Achats {
			attendaient += a.Attendu()
		}
		m = vivreAvec(m, 1)
		partis := m.Achats[0].Attendu() + m.Achats[0].Recu - attendaient
		surcout += batiment(&m, "poterie").Achats - Centimes(partis)*vendeurs.Cout("gaz")
		p := duProduit(dernier(m), "vaisselle")
		vendus += p.Vendus
		baisse += p.Cout - Centimes(p.Vendus)*vendeurs.Cout("vaisselle")
	}
	if vendus == 0 || baisse <= 0 || baisse != surcout-(enPlus(m)-depart) {
		t.Errorf("%d vendus : le résultat baisse de %v, le gaz a coûté %v de plus, dont %v encore en réserve", vendus, baisse, surcout, enPlus(m)-depart)
	}
}

func TestUneCommandeCompteDansSonProduitQuandElleEstPayee(t *testing.T) {
	m := vivre(NouveauMonde(essai, carte, 1), 3)
	reserver(&m, 400)
	// Livrée en partie, elle n'a encore rien rapporté : son coût attend.
	m = vivre(engager(m, 9000, m.Jour+2), 1)
	j := dernier(m)
	if x := m.Commandes[0]; x.Valeur != 400*Euros(5) || duProduit(j, "pain").Vendus != batiment(&m, "joueur-boutique").Fait {
		t.Errorf("%+v, %+v", x, duProduit(j, "pain"))
	}
	if parts := partages(essai, &m, "joueur-atelier", 20_000); parts["pain"] != 20_000 {
		t.Errorf("l'atelier a servi le pain : %v", parts)
	}
	// Manquée, elle paie ce qui est livré, et sa pénalité compte dans les frais du pain.
	temoin := m.Copie()
	temoin.Commandes = nil
	m, temoin = vivre(m, 1), vivre(temoin, 1)
	avec, sans := duProduit(dernier(m), "pain"), duProduit(dernier(temoin), "pain")
	if avec.Vendus-sans.Vendus != 400 || avec.Ventes-sans.Ventes != 400*Euros(8) || avec.Cout-sans.Cout != 400*Euros(5) || avec.Frais-sans.Frais != 9000*960/5 {
		t.Errorf("avec la commande %+v, sans %+v", avec, sans)
	}
}

func TestCeQuiEtaitLivreAvantLesResultatsEstEstimeAuCatalogue(t *testing.T) {
	m := engager(NouveauMonde(essai, carte, 1), 100, 9)
	m.Commandes[0].Livre = 40
	if x := m.Estimer(essai).Commandes[0]; x.Valeur != 40*Euros(5) {
		t.Errorf("%+v", x)
	}
	m.Commandes[0].Valeur = 7 // connue, elle ne change plus
	if n := m.Estimer(essai); !reflect.DeepEqual(n.Commandes, m.Commandes) {
		t.Errorf("%+v", n.Commandes)
	}
}
