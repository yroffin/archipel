import { DoubleSide, ExtrudeGeometry, Group, Mesh, Shape } from 'three'
import type { VueContour, VueRelief } from '../api/contrat'
import { matiere } from './couleurs'
import { type Altitudes, chargerRelief, terrain } from './relief'

const EPAISSEUR = 0.6

/** Les terres, posées sous les villes. Elles ne se choisissent pas : elles ne sont là que pour se repérer. */
export class Fond {
  readonly groupe = new Group()
  #altitudes: Altitudes | null = null
  #libere = false

  /** Les terres sont plates jusqu'à ce que le relief soit chargé, et le restent s'il manque. Alors change est appelée. */
  constructor(contours: readonly VueContour[], relief: VueRelief | null, change: () => void) {
    for (const { points } of contours) {
      const forme = new Shape()
      points.forEach(({ x, z }, i) => { if (i) forme.lineTo(x, z); else forme.moveTo(x, z) })
      const geometrie = new ExtrudeGeometry(forme, { depth: EPAISSEUR, bevelEnabled: false }).rotateX(Math.PI / 2).translate(0, -0.02, 0)
      const terre = new Mesh(geometrie, [matiere('terre'), matiere('cote')])
      terre.receiveShadow = true
      this.groupe.add(terre)
    }
    if (relief) {
      chargerRelief(relief).then(({ altitudes, image }) => {
        if (this.#libere) return
        this.#vider()
        this.#altitudes = altitudes
        const bords = new Mesh(altitudes.bords(contours), matiere('cote').clone())
        bords.material.side = DoubleSide // un contour peut tourner dans les deux sens
        this.groupe.add(terrain(altitudes, image, contours), bords)
        change()
      }).catch((e: unknown) => console.warn('le relief manque, la carte reste plate', e))
    }
  }

  /** La hauteur du sol à cet endroit. */
  hauteur(x: number, z: number): number { return this.#altitudes?.en(x, z) ?? 0 }

  #vider(): void {
    for (const m of this.groupe.children as Mesh[]) {
      m.geometry.dispose()
      if (!this.#altitudes || Array.isArray(m.material)) continue // les matières des terres plates servent ailleurs
      if ('map' in m.material) (m.material.map as { dispose(): void } | null)?.dispose()
      m.material.dispose()
    }
    this.groupe.clear()
  }

  liberer(): void {
    this.#libere = true
    this.#vider()
  }
}
