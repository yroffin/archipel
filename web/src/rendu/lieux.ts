import type { Genre } from '../api/contrat'

export interface Lieu { readonly x: number; readonly z: number }

/** Où est chaque bâtiment du joueur. Ceux du rival sont de l'autre côté du village. */
const lieux: Record<Genre, Lieu> = {
  ferme: { x: -10, z: -6 },
  atelier: { x: -10.5, z: 2.5 },
  boutique: { x: -4.5, z: 6 },
}

export const lieu = (genre: Genre, joueur: boolean): Lieu => ({ x: joueur ? lieux[genre].x : -lieux[genre].x, z: lieux[genre].z })

/** La place entre deux lieux, t allant de 0 à 1. */
export const entre = (a: Lieu, b: Lieu, t: number): Lieu => ({ x: a.x + (b.x - a.x) * t, z: a.z + (b.z - a.z) * t })
