// Généré depuis les types Go par `make contrat`. Ne pas modifier.

export interface VuePoint {
  readonly x: number
  readonly z: number
}

export interface VueContour {
  readonly points: readonly VuePoint[]
}

export interface VueRelief {
  readonly altitudes: string
  readonly image: string
  readonly ouest: number
  readonly nord: number
  readonly est: number
  readonly sud: number
  readonly hauteur: number
}

export interface VueCadre {
  readonly x: number
  readonly z: number
  readonly rayon: number
}

export type Genre = 'ferme' | 'extraction' | 'atelier' | 'boutique' | 'ville' | 'libre'

export type Famille = 'alimentation' | 'maison' | 'habillement' | 'loisirs' | 'equipement'

export interface VueDevis {
  readonly remplissage: number
  readonly attente: number
  readonly risque: boolean
}

export interface VueUsage {
  readonly genre: Genre
  readonly produit: string
  readonly nom: string
  readonly famille: Famille | null
  readonly capacite: number
  readonly bonus: number
  readonly frais: number
  readonly devis: VueDevis
}

export interface VueGisement {
  readonly reste: number | null
  readonly jours: number | null
  readonly filon: number
}

export interface VueTerrain {
  readonly id: string
  readonly nom: string
  readonly genre: Genre
  readonly x: number
  readonly z: number
  readonly prix: number
  readonly peutPayer: boolean
  readonly usages: readonly VueUsage[]
  readonly rayonsMax: number
  readonly gisement: VueGisement | null
}

export type NomDeZone = '' | 'centre' | 'faubourgs' | 'campagne'

export interface VueZone {
  readonly nom: NomDeZone
  readonly rayon: number
  readonly prix: number
  readonly genres: readonly Genre[]
  readonly distance: number
}

export interface VueChoix {
  readonly genre: Genre
  readonly produit: string
  readonly nom: string
  readonly famille: Famille | null
  readonly capacite: number
  readonly bonus: number
  readonly frais: number
}

export interface VuePlacement {
  readonly zones: readonly VueZone[]
  readonly choix: readonly VueChoix[]
  readonly rayonsMax: number
}

export type Teinte = 'joueur' | 'rival' | 'rival-2' | 'rival-3' | 'rival-4'

export interface VueCompteVille {
  readonly id: string
  readonly nom: string
  readonly ventes: number
  readonly depenses: number
  readonly achats: number
  readonly transport: number
  readonly publicite: number
  readonly resultat: number
}

export interface VueProduitEnVille {
  readonly nom: string
  readonly vendus: number
  readonly resultat: number
}

export interface VueCompteProduit {
  readonly id: string
  readonly nom: string
  readonly famille: Famille | null
  readonly vendus: number
  readonly ventes: number
  readonly cout: number
  readonly frais: number
  readonly resultat: number
  readonly villes: readonly VueProduitEnVille[]
}

export interface VueBilanProduits {
  readonly jours: number
  readonly depuis: number | null
  readonly produits: readonly VueCompteProduit[]
  readonly nonAttribue: VueCompteProduit
  readonly total: VueCompteProduit
}

export interface VueBilan {
  readonly jours: number
  readonly villes: readonly VueCompteVille[]
  readonly total: VueCompteVille
  readonly parProduit: VueBilanProduits
  readonly investi: number
  readonly interets: number
  readonly emprunte: number
  readonly place: number
  readonly leve: number
  readonly premierJour: number
  readonly caisses: readonly number[]
  readonly resultats: readonly number[]
}

export interface VueComptes {
  readonly tresorerie: number
  readonly ventes: number
  readonly depenses: number
  readonly reputation: number
  readonly avantFaillite: number | null
  readonly bilan: VueBilan
}

export type EtatBatiment = 'marche' | 'manque' | 'plein' | 'sature' | 'arret' | 'epuise' | 'panne'

export interface VueStock {
  readonly produit: string
  readonly quantite: number
  readonly place: number
  readonly qualite: number
}

export type Frein = 'place' | 'clients' | 'matieres' | 'arret' | 'inconnu'

export interface VueProduit {
  readonly id: string
  readonly nom: string
  readonly famille: Famille | null
  readonly bonus: number
}

export interface VueLiaison {
  readonly de: string
  readonly a: string
  readonly autre: string
  readonly arrive: boolean
  readonly produit: string
  readonly ouverte: boolean
}

export interface VuePriorite {
  readonly atelier: string
  readonly nom: string
  readonly produit: string
  readonly premier: boolean
}

export interface VueAmont {
  readonly produit: string
  readonly batiment: string
  readonly nom: string
  readonly nomVille: string
}

export interface VueEtape {
  readonly produit: string
  readonly cout: number
  readonly part: number
}

export interface VueRevient {
  readonly produit: string
  readonly total: number
  readonly etapes: readonly VueEtape[]
  readonly estime: boolean
}

export type Voie = 'contrat' | 'importation'

export interface VueAchat {
  readonly voie: Voie
  readonly parJour: number
  readonly prix: number
  readonly fin: number
  readonly jours: number
  readonly reconduit: boolean
  readonly arretee: boolean
  readonly arrivee: number
  readonly enRoute: number
  readonly bloquee: boolean
  readonly recu: number
  readonly perdu: number
}

export interface VueMatiere {
  readonly id: string
  readonly nom: string
  readonly consommation: number
  readonly livre: number
  readonly manque: number
  readonly offre: number
  readonly produite: boolean
  readonly duree: number
  readonly delai: number
  readonly prixContrat: number
  readonly prixImport: number
  readonly achats: readonly VueAchat[]
}

export interface VueRevendeur {
  readonly id: string
  readonly nom: string
  readonly refus: string
}

export interface VueRevente {
  readonly produit: string
  readonly habituel: number
  readonly marge: number
  readonly demande: number
  readonly boutiques: readonly VueRevendeur[]
}

export interface VueOffreEnGros {
  readonly batiment: string
  readonly nom: string
  readonly maison: string
  readonly teinte: Teinte
  readonly produit: string
  readonly prix: number
  readonly qualite: number
  readonly quantite: number
  readonly revente: VueRevente | null
}

export interface VueFournisseur {
  readonly offre: VueOffreEnGros
  readonly besoin: number
  readonly marge: number | null
  readonly parJour: number
  readonly recu: number
  readonly paye: number
  readonly bloque: boolean
  readonly fin: number
}

export interface VueClientEnGros {
  readonly batiment: string
  readonly nom: string
  readonly maison: string
  readonly ville: string
  readonly vendu: number
  readonly enRoute: number
  readonly fin: number
}

export interface VueVilleDeGros {
  readonly id: string
  readonly nom: string
  readonly exclue: boolean
}

export interface VueVenteEnGros {
  readonly prix: number
  readonly cout: number
  readonly conseille: number
  readonly prixMaximal: number
  readonly excedent: number
  readonly avis: number
  readonly fin: number
  readonly vendu: number
  readonly recette: number
  readonly clients: readonly VueClientEnGros[]
  readonly villes: readonly VueVilleDeGros[]
}

export interface VueDetails {
  readonly etat: EtatBatiment
  readonly fait: number
  readonly capacite: number
  readonly bonus: number
  readonly clients: number
  readonly perdus: number
  readonly frais: number
  readonly ventes: number
  readonly depenses: number
  readonly stocks: readonly VueStock[]
  readonly prixAgrandir: number | null
  readonly peutPayer: boolean
  readonly frein: Frein
  readonly devis: VueDevis | null
  readonly arret: number
  readonly reprise: number
  readonly revente: number
  readonly produits: readonly VueProduit[]
  readonly liens: readonly VueLiaison[]
  readonly priorites: readonly VuePriorite[]
  readonly manques: readonly string[]
  readonly amont: readonly VueAmont[]
  readonly revient: VueRevient | null
  readonly gisement: VueGisement | null
  readonly matieres: readonly VueMatiere[]
  readonly fournisseurs: readonly VueFournisseur[]
  readonly enGros: VueVenteEnGros | null
  readonly du: number
  readonly enRoute: number
}

export type Regard = 'prix' | 'qualite'

export interface VueRival {
  readonly maison: string
  readonly prix: number
}

export interface VueRayon {
  readonly id: string
  readonly produit: string
  readonly regard: Regard
  readonly famille: Famille
  readonly prix: number
  readonly prixReference: number
  readonly prixMaximal: number
  readonly pas: number
  readonly cout: number
  readonly demande: number
  readonly part: number
  readonly rival: VueRival | null
}

export interface VueBatiment {
  readonly id: string
  readonly nom: string
  readonly x: number
  readonly z: number
  readonly genre: Genre
  readonly produit: string
  readonly produits: readonly string[]
  readonly niveau: number
  readonly details: VueDetails | null
  readonly rayons: readonly VueRayon[]
}

export interface VueMaison {
  readonly id: string
  readonly nom: string
  readonly joueur: boolean
  readonly teinte: Teinte
  readonly faillite: boolean
  readonly absorbee: boolean
  readonly comptes: VueComptes | null
  readonly batiments: readonly VueBatiment[]
}

export interface VuePart {
  readonly teinte: Teinte
  readonly part: number
}

export interface VueBesoin {
  readonly produit: string
  readonly famille: Famille
  readonly quantite: number
  readonly habituel: number
  readonly parts: readonly VuePart[]
  readonly prix: number | null
  readonly rival: number | null
  readonly gros: number | null
}

export interface VueOffre {
  readonly boutique: string
  readonly nom: string
  readonly maison: string
  readonly teinte: Teinte
  readonly produit: string
  readonly distance: number
  readonly prix: number
  readonly part: number
}

export type Sorte = 'foire' | 'mode' | 'canicule' | 'panne'

export interface VueRecolte {
  readonly produit: string
  readonly bonus: number
}

export interface VueNotoriete {
  readonly maison: string
  readonly teinte: Teinte
  readonly part: number
}

export interface VuePublicite {
  readonly budget: number
  readonly maximum: number
  readonly bloquee: boolean
  readonly reputation: number
  readonly moyenne: number
  readonly nuit: boolean
}

export interface VueVille {
  readonly id: string
  readonly nom: string
  readonly habitants: number
  readonly x: number
  readonly z: number
  readonly besoins: readonly VueBesoin[]
  readonly parts: readonly VuePart[]
  readonly boutiques: number
  readonly alertes: number
  readonly terrains: number
  readonly prises: number
  readonly limite: number
  readonly offres: readonly VueOffre[]
  readonly gros: readonly VueOffreEnGros[]
  readonly evenement: Sorte | null
  readonly recoltes: readonly VueRecolte[]
  readonly notorietes: readonly VueNotoriete[]
  readonly publicite: VuePublicite | null
}

export interface VueLien {
  readonly de: string
  readonly a: string
  readonly teinte: Teinte
  readonly produit: string
  readonly quantite: number | null
}

export interface Evenement {
  readonly jour: number
  readonly texte: string
}

export interface VueCout {
  readonly produit: string
  readonly cout: number
  readonly marge: number | null
}

export type Souci = 'retard' | 'rupture' | 'matiere' | 'taille' | 'epuise' | 'trop'

export interface VueAlerte {
  readonly souci: Souci
  readonly produit: string
  readonly ville: string
  readonly nomVille: string
  readonly batiment: string
  readonly nom: string
  readonly fait: number
  readonly voulu: number
  readonly fournisseurs: number
  readonly parRoute: boolean
  readonly enGros: boolean
  readonly suffit: boolean
  readonly commande: number
  readonly filon: number
  readonly atelier: string
  readonly manquera: number
  readonly touches: readonly string[]
  readonly ailleurs: string
}

export interface VueMaillon {
  readonly nom: string
  readonly genre: Genre
  readonly batiments: readonly string[]
  readonly parRoute: boolean
  readonly enGros: boolean
  readonly etat: EtatBatiment
  readonly fait: number
  readonly vides: number
}

export interface VueChaine {
  readonly nom: string
  readonly maillons: readonly VueMaillon[]
}

export interface VueAlea {
  readonly sorte: Sorte
  readonly ville: string
  readonly nomVille: string
  readonly famille: Famille | null
  readonly produit: string
  readonly genre: Genre | null
  readonly effet: number
  readonly debut: number
  readonly fin: number
  readonly commence: boolean
  readonly jours: number
}

export interface VueCommande {
  readonly numero: number
  readonly ville: string
  readonly nomVille: string
  readonly produit: string
  readonly quantite: number
  readonly montant: number
  readonly prime: number
  readonly penalite: number
  readonly echeance: number
  readonly acceptee: boolean
  readonly expire: number
  readonly livre: number
  readonly ateliers: number
  readonly parJour: number
  readonly pleins: number
  readonly jours: number
  readonly voulu: number
  readonly suffit: boolean
  readonly part: number
  readonly vite: boolean
  readonly ou: string
  readonly aPoser: string
}

export interface VueEcheance {
  readonly jour: number
  readonly montant: number
  readonly capital: number
  readonly interets: number
  readonly reste: number
}

export interface VueEmprunt {
  readonly numero: number
  readonly montant: number
  readonly taux: string
  readonly mensualite: number
  readonly reste: number
  readonly payees: number
  readonly echeances: readonly VueEcheance[]
  readonly solde: number
  readonly epargne: number
  readonly peutSolder: boolean
}

export interface VueBanque {
  readonly durees: readonly number[]
  readonly minimum: number
  readonly dette: number
  readonly libre: number
  readonly plafond: number
  readonly revente: number
  readonly resultat: number
  readonly jours: number
  readonly partRevente: number
  readonly partResultat: number
  readonly decouvert: string
  readonly emprunts: readonly VueEmprunt[]
}

export interface VueRoute {
  readonly de: string
  readonly a: string
  readonly villeDe: string
  readonly villeA: string
  readonly nomDe: string
  readonly nomA: string
  readonly nomVilleDe: string
  readonly nomVilleA: string
  readonly produit: string
  readonly km: number
  readonly jours: number
  readonly parJour: number
  readonly parUnite: number
  readonly revient: number
  readonly parti: number
  readonly cout: number
  readonly recu: number
  readonly enRoute: number
  readonly arrivee: number
  readonly bloquee: boolean
  readonly fermee: boolean
}

export type But = 'caisse' | 'part_de_marche' | 'commandes' | 'dernier_debout'

export interface VueIssue {
  readonly jour: number
  readonly gagnee: boolean
  readonly bilan: boolean
}

export interface VueObjectif {
  readonly but: But
  readonly texte: string
  readonly fait: number
  readonly voulu: number
  readonly jours: number
  readonly apport: number
  readonly issue: VueIssue | null
}

export interface VueMenace {
  readonly maison: string
  readonly nom: string
  readonly teinte: Teinte
  readonly part: number
  readonly avant: number
  readonly achat: number
  readonly manque: number
  readonly public: number
  readonly cout: number
  readonly caisse: number | null
  readonly alerte: number
}

export interface Etat {
  readonly partie: string
  readonly carte: string
  readonly niveaux: number
  readonly ville: string
  readonly fond: readonly VueContour[]
  readonly relief: VueRelief | null
  readonly cadre: VueCadre
  readonly terrains: readonly VueTerrain[]
  readonly placement: VuePlacement | null
  readonly jour: number
  readonly vitesse: number
  readonly vitesses: readonly number[]
  readonly finie: boolean
  readonly acquereur: string
  readonly maisons: readonly VueMaison[]
  readonly villes: readonly VueVille[]
  readonly liens: readonly VueLien[]
  readonly journal: readonly Evenement[]
  readonly fabriques: readonly string[]
  readonly enRayon: readonly string[]
  readonly couts: readonly VueCout[]
  readonly alertes: readonly VueAlerte[]
  readonly chaines: readonly VueChaine[]
  readonly evenements: readonly VueAlea[]
  readonly commandes: readonly VueCommande[]
  readonly banque: VueBanque
  readonly routes: readonly VueRoute[]
  readonly objectif: VueObjectif | null
  readonly menace: VueMenace | null
}

export interface VueCarte {
  readonly id: string
  readonly nom: string
  readonly description: string
  readonly objectif: string
  readonly erreur: string
}

export interface VueIngredient {
  readonly produit: string
  readonly nom: string
  readonly quantite: number
  readonly cout: number
}

export interface VueVente {
  readonly prix: number
  readonly marge: number
  readonly besoin: number
  readonly regard: Regard
  readonly famille: Famille
}

export interface VueFicheProduit {
  readonly id: string
  readonly nom: string
  readonly batiment: string
  readonly recette: readonly VueIngredient[]
  readonly travail: number
  readonly cout: number
  readonly vente: VueVente | null
}

export interface VuePartDActions {
  readonly actions: number
  readonly part: number
  readonly valeur: number
}

export interface VuePorteur {
  readonly nom: string
  readonly teinte: Teinte
  readonly part: VuePartDActions
}

export type Limite = 'jour' | 'public' | 'fondateur' | 'caisse' | 'portefeuille' | 'emission' | 'trimestre' | 'rival'

export interface VuePrix {
  readonly actions: number
  readonly prix: number
}

export interface VueSens {
  readonly auPlus: number
  readonly limite: Limite
  readonly prix: readonly VuePrix[]
}

export interface VueControle {
  readonly filiale: boolean
  readonly manque: VuePartDActions
  readonly fondateur: VueSens
  readonly absorption: number
  readonly refus: string
}

export interface VueCours {
  readonly jour: number
  readonly cours: number
  readonly indice: number
  readonly possede: number
}

export type Mouvement = 'entree' | 'resultat' | 'achat' | 'vente' | 'emission' | 'rachat' | 'faillite'

export interface VueNouvelle {
  readonly jour: number
  readonly nom: string
  readonly teinte: Teinte
  readonly sorte: Mouvement
  readonly par: string
  readonly actions: number
  readonly montant: number
  readonly jours: number
  readonly effet: number | null
}

export interface VueResultat {
  readonly jour: number
  readonly jours: number
  readonly resultat: number
  readonly dividende: number
}

export interface VueMorceaux {
  readonly resultat: number
  readonly caisse: number
  readonly batiments: number
  readonly titres: number
  readonly leve: number
  readonly dette: number
  readonly valeur: number
}

export interface VueCotee {
  readonly id: string
  readonly nom: string
  readonly teinte: Teinte
  readonly vous: boolean
  readonly faillite: boolean
  readonly cours: number
  readonly valeur: number
  readonly mois: number | null
  readonly trimestre: number | null
  readonly periode: number
  readonly actions: number
  readonly fondateur: VuePartDActions
  readonly joueur: VuePartDActions
  readonly autres: readonly VuePorteur[]
  readonly public: VuePartDActions
  readonly controle: VueControle | null
  readonly versement: number
  readonly gain: number | null
  readonly dividende: number
  readonly prochaine: number
  readonly courbe: readonly VueCours[]
  readonly reperes: readonly VueNouvelle[]
  readonly resultats: readonly VueResultat[]
  readonly morceaux: VueMorceaux
  readonly achat: VueSens
  readonly vente: VueSens
}

export interface VueACoter {
  readonly nom: string
  readonly teinte: Teinte
  readonly jour: number
}

export interface VueReglement {
  readonly publication: number
  readonly annees: number
  readonly parJour: number
  readonly dividende: number
  readonly emission: number
  readonly absorption: number
  readonly prime: number
  readonly frais: string
}

export interface VueEntree {
  readonly actions: number
  readonly cours: number
  readonly valeur: number
  readonly jours: number
  readonly morceaux: VueMorceaux
  readonly emission: number
  readonly rapport: number
  readonly part: number
}

export interface VueNom {
  readonly nom: string
  readonly teinte: Teinte
}

export interface VuePartage {
  readonly jour: number
  readonly vous: number
  readonly public: number
  readonly autres: readonly number[]
}

export interface VueChezVous {
  readonly entree: VueEntree | null
  readonly emission: number
  readonly abri: boolean
  readonly menace: VueMenace | null
  readonly autres: readonly VueNom[]
  readonly partages: readonly VuePartage[]
}

export interface VuePortefeuille {
  readonly actions: number
  readonly valeur: number
  readonly paye: number
  readonly hausse: number
  readonly dividendes: number
  readonly gain: number | null
  readonly prochaine: number | null
}

export interface VueBourse {
  readonly jour: number
  readonly jours: number
  readonly ouverte: boolean
  readonly maisons: readonly VueCotee[]
  readonly avenir: readonly VueACoter[]
  readonly regles: VueReglement
  readonly vous: VueChezVous
  readonly portefeuille: VuePortefeuille
  readonly nouvelles: readonly VueNouvelle[]
}

export interface VueOrdre {
  readonly actions: number
  readonly cours: number
  readonly prix: number
  readonly frais: number
  readonly total: number
  readonly apres: number
  readonly caisse: number
  readonly part: number
  readonly expose: boolean
}

export interface VueOffreAchat {
  readonly prix: number
  readonly parJour: number
  readonly engagement: number
  readonly surplus: number
  readonly produit: string
  readonly cout: number
  readonly coutActuel: number
  readonly marge: number | null
  readonly margeActuelle: number | null
}

export interface VueOffreEmprunt {
  readonly taux: string
  readonly mois: number
  readonly mensualite: number
  readonly interets: number
  readonly premiere: number
}

export interface VueOffrePublicite {
  readonly part: number
  readonly jours: number
  readonly alors: number
  readonly aTerme: number
}

export interface VueOffreRoute {
  readonly km: number
  readonly jours: number
  readonly parUnite: number
  readonly parJour: number
  readonly revient: number
  readonly marge: number | null
}

export interface VueVilleAcheteuse {
  readonly nom: string
  readonly km: number
  readonly boutiques: number
}

export interface VueEpuisement {
  readonly nom: string
  readonly avant: number
  readonly apres: number
}

export interface VuePrixDeGros {
  readonly vendable: boolean
  readonly villes: readonly VueVilleAcheteuse[]
  readonly prixMax: number
  readonly gisements: readonly VueEpuisement[]
}

export interface VuePlace {
  readonly refus: string
  readonly zone: NomDeZone
  readonly prix: number
  readonly distance: number
  readonly devis: VueDevis
}

export interface VueDestination {
  readonly id: string
  readonly nom: string
  readonly ville: string
  readonly km: number
  readonly jours: number
  readonly parUnite: number
  readonly besoin: number
}

export interface DemandeAbsorption {
  readonly maison: string
}

export interface DemandeAchat {
  readonly noeud: string
}

export interface DemandeActions {
  readonly maison: string
  readonly actions: number
}

export interface DemandeCommande {
  readonly numero: number
}

export interface DemandeConstruction {
  readonly noeud: string
  readonly genre: Genre
  readonly produits: readonly string[]
}

export interface DemandeDividende {
  readonly maison: string
  readonly pourcentage: number
}

export interface DemandeEmprunt {
  readonly montant: number
  readonly ans: number
}

export interface DemandeFourniture {
  readonly batiment: string
  readonly produit: string
  readonly voie: Voie
  readonly parJour: number
}

export interface DemandeReconduction {
  readonly batiment: string
  readonly produit: string
  readonly reconduit: boolean
}

export interface DemandeGros {
  readonly batiment: string
  readonly prix: number
}

export interface DemandeExclusion {
  readonly ville: string
  readonly exclue: boolean
}

export interface DemandeLien {
  readonly de: string
  readonly a: string
  readonly ouvert: boolean
}

export interface DemandeNegoce {
  readonly de: string
  readonly a: string
  readonly parJour: number
}

export interface DemandeRayonEnGros {
  readonly de: string
  readonly a: string
  readonly parJour: number
}

export interface DemandePartie {
  readonly carte: string
}

export interface DemandePlacement {
  readonly ville: string
  readonly genre: Genre
  readonly produits: readonly string[]
  readonly x: number
  readonly z: number
}

export interface DemandePriorite {
  readonly de: string
  readonly a: string
}

export interface DemandePrix {
  readonly batiment: string
  readonly produit: string
  readonly prix: number
}

export interface DemandeProduit {
  readonly batiment: string
  readonly produit: string
}

export interface DemandePublicite {
  readonly ville: string
  readonly budget: number
}

export interface DemandeRayon {
  readonly batiment: string
  readonly produit: string
  readonly ouvert: boolean
}

export interface DemandeRemboursement {
  readonly numero: number
}

export interface DemandeRoute {
  readonly de: string
  readonly a: string
  readonly parJour: number
}

export interface DemandeRythme {
  readonly numero: number
  readonly vite: boolean
}

export interface DemandeTravaux {
  readonly batiment: string
}

export interface DemandeVente {
  readonly batiment: string
}

export interface DemandeVitesse {
  readonly vitesse: number
}
