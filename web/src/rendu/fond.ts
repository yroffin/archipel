import { ExtrudeGeometry, Group, Mesh, Shape } from 'three'
import type { VueContour } from '../api/contrat'
import { matiere } from './couleurs'

const EPAISSEUR = 0.6

/** Les terres, posées sous les villes. Elles ne se choisissent pas : elles ne sont là que pour se repérer. */
export class Fond {
  readonly groupe = new Group()

  constructor(contours: readonly VueContour[]) {
    for (const { points } of contours) {
      const forme = new Shape()
      points.forEach(({ x, z }, i) => { if (i) forme.lineTo(x, z); else forme.moveTo(x, z) })
      const geometrie = new ExtrudeGeometry(forme, { depth: EPAISSEUR, bevelEnabled: false }).rotateX(Math.PI / 2).translate(0, -0.02, 0)
      const terre = new Mesh(geometrie, [matiere('terre'), matiere('cote')])
      terre.receiveShadow = true
      this.groupe.add(terre)
    }
  }

  liberer(): void {
    for (const m of this.groupe.children) (m as Mesh).geometry.dispose()
  }
}
