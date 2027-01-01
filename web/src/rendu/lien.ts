import { Group, InstancedMesh, Matrix4, Mesh, QuadraticBezierCurve3, SphereGeometry, TubeGeometry, Vector3 } from 'three'
import type { VueLien } from '../api/contrat'
import { matiere } from './couleurs'

/** Un endroit du plateau. */
export interface Lieu { readonly x: number; readonly z: number }

const MAX = 14
const GRAIN = new SphereGeometry(0.17, 8, 6)

/** Combien de grains montrer : un pour 45 unités, et au moins un dès que quelque chose passe. */
export const grains = (quantite: number): number => (quantite <= 0 ? 0 : Math.min(MAX, Math.max(1, Math.round(quantite / 45))))

/** Une arête du graphe : un arc entre deux nœuds, et des grains qui montrent ce qui circule. */
export class Lien {
  readonly groupe = new Group()
  readonly #courbe: QuadraticBezierCurve3
  readonly #tube: Mesh
  readonly #grains: InstancedMesh
  readonly #point = new Vector3()
  readonly #matrice = new Matrix4()
  #trace: number

  constructor({ teinte }: VueLien, de: Lieu, a: Lieu, neuf: boolean) {
    this.#trace = neuf ? 0 : 1
    const depart = new Vector3(de.x, 0.3, de.z), arrivee = new Vector3(a.x, 0.3, a.z)
    const sens = arrivee.clone().sub(depart).normalize().multiplyScalar(2.3)
    depart.add(sens) // du bord d'un socle au bord de l'autre
    arrivee.sub(sens)
    const milieu = depart.clone().add(arrivee).multiplyScalar(0.5).setY(0.8 + depart.distanceTo(arrivee) * 0.22)
    this.#courbe = new QuadraticBezierCurve3(depart, milieu, arrivee)
    this.#tube = new Mesh(new TubeGeometry(this.#courbe, 24, 0.06, 6), matiere(teinte))
    this.#tube.castShadow = true
    this.#grains = new InstancedMesh(GRAIN, matiere('grain'), MAX)
    this.#grains.frustumCulled = false
    this.groupe.add(this.#tube, this.#grains)
  }

  /** La quantité d'un rival est secrète : son lien se montre sans grains. */
  montrer({ quantite }: VueLien): void { this.#grains.count = grains(quantite ?? 0) }

  /** Un lien neuf se trace d'un nœud à l'autre. */
  grandir(ecoule: number): void {
    if (this.#trace > 1) return
    this.#trace += ecoule / 0.9
    const { geometry } = this.#tube
    geometry.setDrawRange(0, Math.ceil(Math.min(1, this.#trace) * 24) * 36)
    this.#grains.visible = this.#trace >= 1
  }

  /** Appelée à chaque image : n'alloue rien. */
  animer(t: number): void {
    const n = this.#trace < 1 ? 0 : this.#grains.count
    for (let i = 0; i < n; i++) {
      this.#courbe.getPoint((t * 0.16 + i / n) % 1, this.#point)
      this.#grains.setMatrixAt(i, this.#matrice.setPosition(this.#point))
    }
    this.#grains.instanceMatrix.needsUpdate = true
  }

  liberer(): void {
    this.#tube.geometry.dispose()
    this.#grains.dispose()
  }
}
