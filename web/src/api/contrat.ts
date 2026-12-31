// Généré depuis les types Go par `make contrat`. Ne pas modifier.

export interface VueComptes {
  readonly tresorerie: number
  readonly ventes: number
  readonly depenses: number
  readonly reputation: number
}

export type Genre = 'ferme' | 'atelier' | 'boutique'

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
  readonly stocks: readonly VueStock[]
  readonly prixAgrandir: number | null
  readonly peutPayer: boolean
}

export interface VueEtal {
  readonly prix: number
  readonly prixReference: number
  readonly prixMaximal: number
  readonly cout: number
  readonly demande: number
  readonly part: number
}

export interface VueBatiment {
  readonly id: string
  readonly genre: Genre
  readonly produit: string
  readonly niveau: number
  readonly details: VueDetails | null
  readonly etal: VueEtal | null
}

export interface VueMaison {
  readonly id: string
  readonly nom: string
  readonly joueur: boolean
  readonly faillite: boolean
  readonly comptes: VueComptes | null
  readonly batiments: readonly VueBatiment[]
}

export interface Evenement {
  readonly jour: number
  readonly texte: string
}

export interface Etat {
  readonly jour: number
  readonly vitesse: number
  readonly vitesses: readonly number[]
  readonly finie: boolean
  readonly maisons: readonly VueMaison[]
  readonly journal: readonly Evenement[]
}

export interface DemandePrix {
  readonly batiment: string
  readonly prix: number
}

export interface DemandeTravaux {
  readonly batiment: string
}

export interface DemandeVitesse {
  readonly vitesse: number
}
