import { type BufferGeometry, Group, InstancedMesh, Matrix4, MeshLambertMaterial, type Object3D } from 'three'
import { couleur } from './couleurs'
import { fondre, PEINTE, VITREE } from './fondre'
import { maquette, type Palette } from './maquettes'

/** Un produit posé sur un toit ou sur un terrain. Il suit son support, qui grandit avec le niveau et à sa naissance. */
export interface Pose { readonly produit: string; readonly support: Object3D; readonly place: Matrix4 }
/** Le milieu d'un toit, et la taille d'une maquette quand elle y est seule. */
export interface Toit { readonly x: number; readonly y: number; readonly z: number; readonly taille: number }

/** Le haut de la plus grande maquette. */
export const SOMMET = 2.7
/** D'un milieu à l'autre, ce qu'il faut à deux maquettes pour ne pas se toucher. */
const ECART = 2.65
/** Vue d'aussi haut, une maquette n'a pas besoin de toutes ses facettes. */
const FINESSE = 0.45
/** La taille de chacune, et leurs places en écarts, selon leur nombre : une, deux côte à côte, trois en triangle, quatre en carré. */
const RANGEMENTS = [
  { taille: 1, places: [[0, 0]] },
  { taille: 0.7, places: [[-0.5, 0], [0.5, 0]] },
  { taille: 0.62, places: [[-0.5, -0.5], [0.5, -0.5], [0, 0.5]] },
  { taille: 0.62, places: [[-0.5, -0.5], [0.5, -0.5], [-0.5, 0.5], [0.5, 0.5]] },
] as const

/** Range un à quatre produits sur un toit. */
export function garnir(support: Object3D, { x, y, z, taille: seule }: Toit, produits: readonly string[]): Pose[] {
  const rangement = RANGEMENTS[produits.length - 1]
  if (!rangement) return []
  const taille = seule * rangement.taille, pas = ECART * taille
  return rangement.places.map(([dx, dz], i) => ({ produit: produits[i]!, support, place: new Matrix4().makeScale(taille, taille, taille).setPosition(x + dx * pas, y, z + dz * pas) }))
}

/** Ce que `fondre` lit d'une matière. Rien n'est dessiné avec : elles ne se libèrent pas. */
const peinture: Palette = (nom, aspect = 'mat') => new MeshLambertMaterial({ color: couleur(nom), flatShading: aspect === 'facettes', transparent: aspect === 'verre', opacity: aspect === 'verre' ? 0.45 : 1 })

interface Exemplaire extends Pose { readonly maillage: InstancedMesh; readonly rang: number }

/** Les produits d'une ville, sur les toits et au sol des gisements : un seul dessin par produit, quel que soit le nombre de bâtiments qui le font. */
export class Toits {
  readonly groupe = new Group()
  readonly #formes = new Map<string, BufferGeometry>()
  readonly #maillages = new Map<string, InstancedMesh>()
  readonly #matrice = new Matrix4()
  #exemplaires: readonly Exemplaire[] = []

  /** Ne refait que les produits dont le nombre a changé. */
  montrer(poses: readonly Pose[]): void {
    const nombres = new Map<string, number>()
    for (const { produit } of poses) nombres.set(produit, (nombres.get(produit) ?? 0) + 1)
    for (const [produit, maillage] of this.#maillages) {
      if (nombres.get(produit) === maillage.count) continue
      this.groupe.remove(maillage)
      maillage.dispose()
      this.#maillages.delete(produit)
    }
    const rangs = new Map<string, number>()
    this.#exemplaires = poses.map((pose) => {
      const rang = rangs.get(pose.produit) ?? 0
      rangs.set(pose.produit, rang + 1)
      return { ...pose, maillage: this.#maillages.get(pose.produit) ?? this.#creer(pose.produit, nombres.get(pose.produit)!), rang }
    })
    this.poser()
  }

  #creer(produit: string, combien: number): InstancedMesh {
    let forme = this.#formes.get(produit)
    if (!forme) this.#formes.set(produit, forme = fondre(maquette(produit, peinture, FINESSE)))
    const maillage = new InstancedMesh(forme, forme.userData.verre ? VITREE : PEINTE, combien)
    maillage.castShadow = maillage.receiveShadow = true
    this.#maillages.set(produit, maillage)
    this.groupe.add(maillage)
    return maillage
  }

  /** Remet chaque produit sur son support. Appelée à chaque image où l'un d'eux grandit : n'alloue rien. */
  poser(): void {
    for (const { support, place, maillage, rang } of this.#exemplaires) {
      support.updateWorldMatrix(true, false)
      maillage.setMatrixAt(rang, this.#matrice.multiplyMatrices(support.matrixWorld, place))
      maillage.instanceMatrix.needsUpdate = true
    }
    for (const maillage of this.#maillages.values()) maillage.computeBoundingSphere()
  }

  liberer(): void {
    this.montrer([])
    for (const forme of this.#formes.values()) forme.dispose()
    this.#formes.clear()
  }
}
