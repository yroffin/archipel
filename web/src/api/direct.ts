import { useEffect, useState } from 'react'
import type { DemandeAbsorption, DemandeAchat, DemandeActions, DemandeCommande, DemandeConstruction, DemandeDividende, DemandeEmprunt, DemandeExclusion, DemandeFourniture, DemandeGros, DemandeLien, DemandeNegoce, DemandePartie, DemandePlacement, DemandePriorite, DemandePrix, DemandeProduit, DemandeReconduction, DemandePublicite, DemandeRayon, DemandeRayonEnGros, DemandeRemboursement, DemandeRoute, DemandeRythme, DemandeTravaux, DemandeVente, DemandeVitesse, Etat, VueBourse, VueCarte, VueDestination, VueDevis, VueFicheProduit, VueOffreAchat, VueOffreEmprunt, VueOffrePublicite, VueOffreRoute, VueOrdre, VuePlace, VuePrixDeGros } from './contrat'

/** Suit la partie, depuis une ville ou depuis la carte. L'ancien état reste affiché jusqu'au premier du nouveau. Le navigateur reprend lui-même le direct quand il est coupé. */
export function useDirect(ville: string): { etat: Etat | null; relie: boolean } {
  const [etat, setEtat] = useState<Etat | null>(null)
  const [relie, setRelie] = useState(false)
  useEffect(() => {
    const source = new EventSource(`/api/direct?ville=${encodeURIComponent(ville)}`)
    source.onopen = () => setRelie(true)
    source.onerror = () => setRelie(false)
    source.onmessage = (message: MessageEvent<string>) => setEtat(JSON.parse(message.data) as Etat)
    return () => source.close()
  }, [ville])
  return { etat, relie }
}

/** Envoie un ordre. Un refus lève une erreur, avec le message du serveur. */
async function envoyer(chemin: string, corps: object): Promise<void> {
  const reponse = await fetch(`/api/${chemin}`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(corps) })
  if (reponse.ok) return
  const refus = await reponse.json().catch(() => null) as { message?: string } | null
  throw new Error(refus?.message ?? 'le serveur ne répond pas')
}

export const ordres = {
  prix: (demande: DemandePrix) => envoyer('prix', demande),
  travaux: (demande: DemandeTravaux) => envoyer('travaux', demande),
  vitesse: (demande: DemandeVitesse) => envoyer('vitesse', demande),
  achat: (demande: DemandeAchat) => envoyer('achat', demande),
  construction: (demande: DemandeConstruction) => envoyer('construction', demande),
  placement: (demande: DemandePlacement) => envoyer('placement', demande),
  lien: (demande: DemandeLien) => envoyer('lien', demande),
  priorite: (demande: DemandePriorite) => envoyer('priorite', demande),
  produit: (demande: DemandeProduit) => envoyer('produit', demande),
  rayon: (demande: DemandeRayon) => envoyer('rayon', demande),
  fourniture: (demande: DemandeFourniture) => envoyer('fourniture', demande),
  reconduction: (demande: DemandeReconduction) => envoyer('reconduction', demande),
  gros: (demande: DemandeGros) => envoyer('gros', demande),
  negoce: (demande: DemandeNegoce) => envoyer('negoce', demande),
  exclusion: (demande: DemandeExclusion) => envoyer('exclusion', demande),
  rayonEnGros: (demande: DemandeRayonEnGros) => envoyer('rayon-en-gros', demande),
  vente: (demande: DemandeVente) => envoyer('vente', demande),
  commande: (demande: DemandeCommande) => envoyer('commande', demande),
  /** Livre une commande au plus vite, ou la rend à son rythme. */
  rythme: (demande: DemandeRythme) => envoyer('rythme', demande),
  emprunt: (demande: DemandeEmprunt) => envoyer('emprunt', demande),
  remboursement: (demande: DemandeRemboursement) => envoyer('remboursement', demande),
  route: (demande: DemandeRoute) => envoyer('route', demande),
  actions: (demande: DemandeActions) => envoyer('actions', demande),
  /** Achète au fondateur d'une filiale. */
  fondateur: (demande: DemandeActions) => envoyer('fondateur', demande),
  /** Met la maison du joueur en bourse. */
  entree: () => envoyer('entree', {}),
  dividende: (demande: DemandeDividende) => envoyer('dividende', demande),
  absorption: (demande: DemandeAbsorption) => envoyer('absorption', demande),
  publicite: (demande: DemandePublicite) => envoyer('publicite', demande),
  /** Ferme le bilan de l'objectif, et continue la partie. */
  suite: () => envoyer('suite', {}),
  recommencer: (demande: DemandePartie) => envoyer('recommencer', demande),
}

/** Ce que coûtera un choix sur un terrain libre. Le serveur le calcule : la page ne connaît que les devis d'un seul produit. */
export async function lireDevis({ noeud, genre, produits }: DemandeConstruction): Promise<VueDevis> {
  const question = new URLSearchParams([['noeud', noeud], ['genre', genre], ...produits.map((p) => ['produit', p])])
  const reponse = await fetch(`/api/devis?${question}`)
  if (!reponse.ok) throw new Error('le devis manque')
  return await reponse.json() as VueDevis
}

/** Ce que dit le serveur d'une place où construire : si elle est bonne, sinon pourquoi, et ce qu'elle coûte. */
export const lirePlace = ({ ville, genre, produits, x, z }: DemandePlacement) => chiffrer<VuePlace>('placement', [['ville', ville], ['genre', genre], ...produits.map((p) => ['produit', p]), ['x', String(x)], ['z', String(z)]])

/** Ce que donnerait un achat ailleurs. */
export const lireOffre = ({ batiment, produit, voie, parJour }: DemandeFourniture) => chiffrer<VueOffreAchat>('fourniture', { batiment, produit, voie, parJour: String(parJour) })

/** Ce que donnerait un emprunt, avant de le signer. */
export const lireEmprunt = ({ montant, ans }: DemandeEmprunt) => chiffrer<VueOffreEmprunt>('emprunt', { montant: String(montant), ans: String(ans) })

/** Ce que donnerait un ordre en bourse. Une vente a un nombre négatif. */
export const lireOrdre = ({ maison, actions }: DemandeActions) => chiffrer<VueOrdre>('actions', { maison, actions: String(actions) })

/** Ce que donnerait un achat au fondateur d'une filiale. */
export const lireFondateur = ({ maison, actions }: DemandeActions) => chiffrer<VueOrdre>('fondateur', { maison, actions: String(actions) })

/** Toute la bourse, avec des courbes sur ces derniers jours, ou toute la partie avec 0. */
export const lireBourse = (jours: number) => chiffrer<VueBourse>('bourse', { jours: String(jours) })

/** Ce que donnerait une publicité, avant de la payer. */
export const lirePublicite = ({ ville, budget }: DemandePublicite) => chiffrer<VueOffrePublicite>('publicite', { ville, budget: String(budget) })

/** Ce que donnerait une route, avant de l'ouvrir. */
export const lireRoute = ({ de, a, parJour }: DemandeRoute) => chiffrer<VueOffreRoute>('route', { de, a, parJour: String(parJour) })

/** Qui achèterait à ce prix de gros, avant de le fixer. */
export const lireGros = (batiment: string, prix: number) => chiffrer<VuePrixDeGros>('gros', { batiment, prix: String(prix) })

/** Où une route peut partir d'un bâtiment, le plus proche d'abord. */
export const lireDestinations = (batiment: string) => chiffrer<readonly VueDestination[]>('destinations', { batiment })

/** Demande ce que donnerait un ordre, sans le donner. Un refus lève une erreur, avec le message du serveur. */
async function chiffrer<Offre>(chemin: string, question: Record<string, string> | string[][]): Promise<Offre> {
  const reponse = await fetch(`/api/${chemin}?${new URLSearchParams(question)}`)
  if (reponse.ok) return await reponse.json() as Offre
  const refus = await reponse.json().catch(() => null) as { message?: string } | null
  throw new Error(refus?.message ?? 'le serveur ne répond pas')
}

/** Le catalogue, avec ses coûts : il ne change pas en cours de partie. Ce que vos stocks ont vraiment coûté vient avec l'état. */
export async function lireProduits(): Promise<readonly VueFicheProduit[]> {
  const reponse = await fetch('/api/produits')
  if (!reponse.ok) throw new Error('le serveur ne répond pas')
  return await reponse.json() as VueFicheProduit[]
}

/** Les maps, relues par le serveur à chaque appel. */
export async function lireCartes(): Promise<readonly VueCarte[]> {
  const reponse = await fetch('/api/cartes')
  if (!reponse.ok) throw new Error('le serveur ne répond pas')
  return await reponse.json() as VueCarte[]
}
