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

export type Genre = 'ferme' | 'atelier' | 'boutique' | 'ville'

export interface VueTerrain {
  readonly id: string
  readonly nom: string
  readonly genre: Genre
  readonly produit: string
  readonly x: number
  readonly z: number
  readonly prix: number
  readonly peutPayer: boolean
  readonly capacite: number
  readonly frais: number
}

export type Teinte = 'joueur' | 'rival' | 'rival-2' | 'rival-3'

export interface VueCompteVille {
  readonly id: string
  readonly nom: string
  readonly ventes: number
  readonly depenses: number
  readonly resultat: number
}

export interface VueBilan {
  readonly jours: number
  readonly villes: readonly VueCompteVille[]
  readonly total: VueCompteVille
  readonly investi: number
  readonly premierJour: number
  readonly caisses: readonly number[]
  readonly resultats: readonly number[]
}

export interface VueComptes {
  readonly tresorerie: number
  readonly ventes: number
  readonly depenses: number
  readonly reputation: number
  readonly bilan: VueBilan
}

export type EtatBatiment = 'marche' | 'manque' | 'plein' | 'sature'

export interface VueStock {
  readonly produit: string
  readonly quantite: number
  readonly place: number
  readonly qualite: number
}

export interface VueDetails {
  readonly etat: EtatBatiment
  readonly fait: number
  readonly capacite: number
  readonly frais: number
  readonly ventes: number
  readonly depenses: number
  readonly stocks: readonly VueStock[]
  readonly prixAgrandir: number | null
  readonly peutPayer: boolean
}

export type Regard = 'prix' | 'qualite'

export interface VueRayon {
  readonly id: string
  readonly produit: string
  readonly regard: Regard
  readonly prix: number
  readonly prixReference: number
  readonly prixMaximal: number
  readonly pas: number
  readonly cout: number
  readonly demande: number
  readonly part: number
}

export interface VueBatiment {
  readonly id: string
  readonly nom: string
  readonly x: number
  readonly z: number
  readonly genre: Genre
  readonly produit: string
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
  readonly comptes: VueComptes | null
  readonly batiments: readonly VueBatiment[]
}

export interface VueBesoin {
  readonly produit: string
  readonly quantite: number
}

export interface VuePart {
  readonly teinte: Teinte
  readonly part: number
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
  readonly offres: readonly VueOffre[]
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

export interface Etat {
  readonly partie: string
  readonly carte: string
  readonly niveaux: number
  readonly ville: string
  readonly fond: readonly VueContour[]
  readonly relief: VueRelief | null
  readonly cadre: VueCadre
  readonly terrains: readonly VueTerrain[]
  readonly jour: number
  readonly vitesse: number
  readonly vitesses: readonly number[]
  readonly finie: boolean
  readonly maisons: readonly VueMaison[]
  readonly villes: readonly VueVille[]
  readonly liens: readonly VueLien[]
  readonly journal: readonly Evenement[]
}

export interface VueCarte {
  readonly id: string
  readonly nom: string
  readonly description: string
  readonly erreur: string
}

export interface DemandeAchat {
  readonly noeud: string
}

export interface DemandePartie {
  readonly carte: string
}

export interface DemandePrix {
  readonly batiment: string
  readonly produit: string
  readonly prix: number
}

export interface DemandeTravaux {
  readonly batiment: string
}

export interface DemandeVitesse {
  readonly vitesse: number
}
