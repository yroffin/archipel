import { type BufferGeometry, CapsuleGeometry, ConeGeometry, CylinderGeometry, ExtrudeGeometry, type ExtrudeGeometryOptions, Group, InstancedMesh, LatheGeometry, type Material, Matrix4, Mesh, Object3D, Quaternion, Shape, SphereGeometry, TorusGeometry, TubeGeometry, CatmullRomCurve3, Vector2, Vector3 } from 'three'
import { RoundedBoxGeometry } from 'three/addons/geometries/RoundedBoxGeometry.js'

/** L'aspect d'une matière : mate, à facettes, qui brille, ou que l'on voit à travers. */
export type Aspect = 'mat' | 'facettes' | 'brillant' | 'verre'
/** Donne une matière de theme.css. Celui qui la donne la libère. */
export type Palette = (nom: string, aspect?: Aspect) => Material

type Triplet = readonly [number, number, number]
const HAUT = new Vector3(0, 1, 0)

/** De quoi modeler un produit : chaque outil pose une pièce dans la maquette. Le dessus du socle est à zéro, et son bord à 1,3. */
class Etabli {
  readonly groupe = new Group()
  readonly #palette: Palette

  constructor(palette: Palette) { this.#palette = palette }

  poser(geometrie: BufferGeometry, nom: string, [x, y, z]: Triplet = [0, 0, 0], aspect: Aspect = 'mat'): Mesh {
    const m = new Mesh(geometrie, this.#palette(nom, aspect))
    m.position.set(x, y, z)
    m.castShadow = aspect !== 'verre'
    m.receiveShadow = true
    this.groupe.add(m)
    return m
  }
  boule(r: number, nom: string, ou: Triplet, aspect?: Aspect): Mesh { return this.poser(new SphereGeometry(r, 24, 16), nom, ou, aspect) }
  bloc([l, h, p]: Triplet, nom: string, ou: Triplet, rond = 0.06, aspect?: Aspect): Mesh { return this.poser(new RoundedBoxGeometry(l, h, p, 3, rond), nom, ou, aspect) }
  rouleau(r: number, h: number, nom: string, ou: Triplet, aspect?: Aspect): Mesh { return this.poser(new CylinderGeometry(r, r, h, 28), nom, ou, aspect) }
  anneau(r: number, gros: number, nom: string, ou: Triplet, aspect?: Aspect): Mesh { return this.poser(new TorusGeometry(r, gros, 10, 32), nom, ou, aspect) }
  /** Ce qui se fait au tour : des points [rayon, hauteur], de bas en haut. */
  tourner(profil: readonly (readonly [number, number])[], nom: string, ou?: Triplet, aspect?: Aspect): Mesh {
    return this.poser(new LatheGeometry(profil.map(([r, y]) => new Vector2(r, y)), 36), nom, ou, aspect)
  }
  /** Un fil qui passe par ces points. */
  fil(points: readonly Triplet[], gros: number, nom: string, aspect?: Aspect): Mesh {
    return this.poser(new TubeGeometry(new CatmullRomCurve3(points.map((p) => new Vector3(...p))), 24, gros, 8), nom, undefined, aspect)
  }
  /** Une découpe épaisse, debout face au joueur. */
  decouper(forme: Shape, depth: number, nom: string, ou: Triplet, rond = 0.05): Mesh {
    const options: ExtrudeGeometryOptions = { depth, bevelEnabled: rond > 0, bevelSize: rond, bevelThickness: rond, bevelSegments: 3, curveSegments: 20 }
    return this.poser(new ExtrudeGeometry(forme, options).translate(0, 0, -depth / 2), nom, ou)
  }
  /** La même pièce, autant de fois qu'il y a de places : un seul maillage. */
  repeter(geometrie: BufferGeometry, nom: string, places: readonly Matrix4[], aspect: Aspect = 'mat'): InstancedMesh {
    const m = new InstancedMesh(geometrie, this.#palette(nom, aspect), places.length)
    places.forEach((place, i) => m.setMatrixAt(i, place))
    m.castShadow = m.receiveShadow = true
    this.groupe.add(m)
    return m
  }
}

/** Une place : où, vers quelle direction se dresse la pièce, et sa taille. */
function place(ou: Vector3, vers: Vector3 = HAUT, taille = 1): Matrix4 {
  return new Matrix4().compose(ou, new Quaternion().setFromUnitVectors(HAUT, vers.clone().normalize()), new Vector3().setScalar(taille))
}
const suite = (n: number) => Array.from({ length: n }, (_, i) => i)
/** L'angle d'or : n points bien répartis, sans hasard. */
const OR = Math.PI * (3 - Math.sqrt(5))

function planche(e: Etabli, l = 2, p = 1.4): void { e.bloc([l, 0.16, p], 'bois', [0, 0.08, 0], 0.07) }

/** Un polygone fermé, à découper. */
function forme(...points: (readonly [number, number])[]): Shape { return new Shape(points.map(([x, y]) => new Vector2(x, y))) }

const maquettes: Readonly<Record<string, (e: Etabli) => void>> = {
  ble(e) {
    const tiges: Matrix4[] = [], grains: Matrix4[] = [], lien = new Vector3(0, 0.75, 0)
    for (const i of suite(19)) {
      const loin = Math.sqrt(i / 19) * 0.52, angle = i * OR
      const sens = new Vector3(Math.cos(angle) * loin, 1, Math.sin(angle) * loin).normalize()
      tiges.push(place(lien.clone().addScaledVector(sens, 0.3), sens))
      for (const k of suite(15)) {
        const tour = (k % 3) * 2.1 + Math.floor(k / 3) * 1.05
        const ecart = new Vector3(Math.cos(tour), 0, Math.sin(tour)).multiplyScalar(k === 14 ? 0 : 0.075)
        grains.push(place(lien.clone().addScaledVector(sens, 1.05 + Math.floor(k / 3) * 0.15).add(ecart), sens.clone().addScaledVector(ecart, 4)))
      }
    }
    e.repeter(new CylinderGeometry(0.025, 0.025, 2.1, 5), 'paille', tiges)
    e.repeter(new SphereGeometry(0.07, 8, 6).scale(1, 1.7, 1), 'epi', grains)
    e.anneau(0.22, 0.07, 'ficelle', [0, 0.75, 0]).rotation.x = Math.PI / 2
  },
  lait(e) {
    e.tourner([[0, 0], [0.62, 0], [0.68, 0.06], [0.68, 1.05], [0.62, 1.2], [0.4, 1.45], [0.38, 1.62], [0.46, 1.68]], 'metal', [-0.15, 0, 0], 'brillant')
    e.tourner([[0.5, 1.66], [0.5, 1.74], [0.3, 1.84], [0.1, 1.86], [0.1, 1.98], [0, 2]], 'metal', [-0.15, 0, 0], 'brillant')
    for (const cote of [-1, 1]) e.anneau(0.2, 0.05, 'metal', [-0.15 + cote * 0.62, 1.32, 0], 'brillant')
    e.tourner([[0, 0.02], [0.2, 0.02], [0.24, 0.5], [0, 0.5]], 'lait', [0.85, 0, 0.55])
    e.tourner([[0.2, 0], [0.27, 0.62]], 'verre', [0.85, 0, 0.55], 'verre')
  },
  raisin(e) {
    planche(e)
    const grains = suite(46).map((i) => {
      const t = i / 45, y = 2 - t * 1.55, large = (t < 0.15 ? 0.35 + t * 1.6 : 0.62 * Math.sqrt(1 - ((t - 0.15) / 0.9) ** 2)) * (i % 2 ? 1 : 0.8)
      return place(new Vector3(Math.cos(i * OR) * large, y, Math.sin(i * OR) * large), HAUT, 0.9 + (i % 4) * 0.05)
    })
    e.repeter(new SphereGeometry(0.2, 14, 10), 'raisin', grains, 'brillant')
    e.fil([[0, 1.9, 0], [0.03, 2.2, 0], [-0.1, 2.5, 0]], 0.05, 'bois')
    const contour = suite(20).map((i) => {
      const angle = (i / 20) * Math.PI * 2, r = [0.52, 0.42, 0.3, 0.42][i % 4]!
      return [Math.cos(angle) * r, Math.sin(angle) * r] as const
    })
    e.decouper(forme(...contour), 0.04, 'vigne', [0.35, 2.15, 0.3], 0.02).rotation.set(-0.5, 0.3, 0.2)
  },
  laine(e) {
    e.boule(0.86, 'laine', [0, 0.86, 0])
    const tours = suite(20).map((i) => {
      const sens = new Vector3(Math.sin(i * 1.9), Math.cos(i * 1.3) * 0.9, Math.sin(i * 0.7 + 1)), ecart = ((i % 5) - 2) * 0.13
      return place(new Vector3(0, 0.86, 0).addScaledVector(sens.normalize(), ecart), sens, Math.sqrt(1 - (ecart / 0.87) ** 2))
    })
    e.repeter(new TorusGeometry(0.865, 0.035, 6, 40).rotateX(Math.PI / 2), 'laine-fil', tours)
    e.fil([[0.5, 0.05, 0.7], [0.9, 0.05, 0.95], [1.15, 0.05, 0.6], [0.85, 0.05, 0.45], [0.6, 0.05, 0.9]], 0.045, 'laine-fil')
  },
  sable(e) {
    e.tourner([[1.18, 0], [1.05, 0.1], [0.75, 0.45], [0.42, 0.88], [0.2, 1.08], [0, 1.14]], 'sable')
    const pelle = new Group()
    const posee = (m: Mesh) => { pelle.add(m) }
    posee(e.rouleau(0.05, 1.2, 'bois', [0, 0.95, 0]))
    posee(e.bloc([0.4, 0.09, 0.09], 'bois', [0, 1.55, 0], 0.04))
    posee(e.decouper(forme([-0.2, 0.4], [0.2, 0.4], [0.2, 0.05], [0, -0.14], [-0.2, 0.05]), 0.03, 'ardoise', [0, 0, 0], 0.02))
    pelle.position.set(0.62, 0.42, 0.45)
    pelle.rotation.set(0.15, -0.3, -0.42)
    e.groupe.add(pelle)
  },
  argile(e) {
    for (const [x, y, z, tour] of [[-0.48, 0.27, 0.05, 0.12], [0.5, 0.27, 0.1, -0.15], [0, 0.79, 0.05, 0.05]] as const) e.bloc([0.92, 0.5, 0.66], 'argile', [x, y, z], 0.1).rotation.y = tour
    e.boule(0.27, 'argile', [0.05, 1.28, 0.05]).scale.y = 0.85
    e.fil([[-0.7, 0.05, 0.85], [-0.2, 0.05, 0.95], [0.35, 0.05, 0.8]], 0.035, 'bois')
  },
  gaz(e) {
    e.tourner([[0, 0], [0.52, 0], [0.56, 0.08], [0.66, 0.16], [0.68, 0.25], [0.68, 1.2], [0.6, 1.48], [0.36, 1.66], [0, 1.7]], 'gaz', undefined, 'brillant')
    e.rouleau(0.13, 0.32, 'metal', [0, 1.8, 0], 'brillant')
    e.anneau(0.16, 0.05, 'ficelle', [0, 1.98, 0]).rotation.x = Math.PI / 2
    for (const i of suite(3)) e.rouleau(0.045, 0.5, 'gaz', [Math.cos(i * 2.1 + 0.5) * 0.4, 1.84, Math.sin(i * 2.1 + 0.5) * 0.4])
    e.anneau(0.4, 0.06, 'gaz', [0, 2.08, 0], 'brillant').rotation.x = Math.PI / 2
  },
  drap(e) {
    for (const [i, nom] of ['etoffe', 'creme', 'etoffe-rouge'].entries()) e.bloc([1.75, 0.3, 1.15], nom, [0, 0.16 + i * 0.3, 0], 0.13).rotation.y = (i - 1) * 0.04
    for (const [nom, gros, long] of [['etoffe', 0.3, 1.65], ['creme', 0.1, 1.8]] as const) e.rouleau(gros, long, nom, [0, 1.2, 0]).rotation.z = Math.PI / 2
  },
  verre(e) {
    planche(e, 1.7, 1)
    for (const i of suite(4)) e.bloc([1.35, 1.5, 0.06], i ? 'verre' : 'vitre', [i * 0.05, 0.92, -0.3 + i * 0.19], 0.02, 'verre').rotation.x = -0.08
    for (const x of [-0.7, 0.8]) e.bloc([0.08, 0.5, 0.85], 'bois', [x, 0.36, 0], 0.03)
  },
  pain(e) {
    planche(e, 2.1, 1.3)
    e.boule(1, 'croute', [0, 0.52, 0]).scale.set(0.95, 0.52, 0.6)
    for (const i of suite(4)) {
      const x = -0.48 + i * 0.32, haut = 0.5 + 0.52 * Math.sqrt(1 - (x / 0.95) ** 2)
      e.fil([[x - 0.1, haut - 0.09, 0.3], [x, haut + 0.01, 0.02], [x + 0.1, haut - 0.09, -0.28]], 0.05, 'creme')
    }
  },
  brioche(e) {
    const plis = suite(20).map((i) => place(new Vector3(Math.cos(i * Math.PI / 10) * 0.66, 0.34, Math.sin(i * Math.PI / 10) * 0.66), new Vector3(Math.cos(i * Math.PI / 10) * 0.35, 1, Math.sin(i * Math.PI / 10) * 0.35)))
    e.repeter(new CapsuleGeometry(0.11, 0.5, 4, 8), 'brioche-fond', plis)
    e.tourner([[0, 0.02], [0.55, 0.02], [0.78, 0.66]], 'brioche-fond')
    e.boule(0.9, 'croute', [0, 0.78, 0], 'brillant').scale.y = 0.62
    e.boule(0.42, 'croute', [0, 1.5, 0], 'brillant').scale.y = 0.88
    e.repeter(new SphereGeometry(0.05, 6, 5), 'creme', suite(26).map((i) => {
      const a = i * OR, t = 0.5 + (i / 26) * 0.75
      return place(new Vector3(Math.sin(t) * Math.cos(a) * 0.9, 0.78 + Math.cos(t) * 0.57, Math.sin(t) * Math.sin(a) * 0.9))
    }))
  },
  fromage(e) {
    e.rouleau(1.15, 0.14, 'bois', [0, 0.07, 0])
    const part = (rayon: number, debut: number, angle: number, ou: Triplet) => {
      const quartier = new Shape().moveTo(0, 0).absarc(0, 0, rayon, debut, debut + angle).lineTo(0, 0)
      e.decouper(quartier, 0.62, 'fromage', ou, 0.03).rotation.x = -Math.PI / 2
    }
    part(0.92, 0.35, Math.PI * 2 - 0.75, [-0.1, 0.5, 0])
    part(0.9, -0.3, 0.6, [0.27, 0.5, 0.12])
    for (const [x, z, r] of [[-0.5, 0.3, 0.1], [-0.2, -0.45, 0.08], [-0.65, -0.2, 0.07], [0.05, 0.5, 0.07]] as const) e.boule(r, 'fromage-trou', [x, 0.83, z]).scale.y = 0.25
  },
  vin(e) {
    const ou: Triplet = [-0.35, 0, 0]
    e.tourner([[0, 0], [0.36, 0], [0.38, 0.05], [0.38, 1.15], [0.3, 1.4], [0.13, 1.6], [0.12, 2], [0, 2]], 'bouteille', ou, 'brillant')
    e.tourner([[0.386, 0.35], [0.386, 0.95]], 'creme', ou)
    e.tourner([[0.392, 0.62], [0.392, 0.7]], 'ficelle', ou)
    e.tourner([[0.14, 1.72], [0.14, 2.14], [0, 2.15]], 'vin', ou, 'brillant')
    const pied: Triplet = [0.62, 0, 0.3]
    e.tourner([[0, 0.02], [0.28, 0.02], [0.04, 0.08], [0.035, 0.5], [0.2, 0.62], [0.3, 0.85], [0.24, 1.2]], 'verre', pied, 'verre')
    e.tourner([[0, 0.57], [0.17, 0.64], [0.265, 0.85], [0, 0.85]], 'vin', pied)
  },
  manteau(e) {
    e.tourner([[0, 0], [0.5, 0], [0.46, 0.1], [0.1, 0.18], [0.08, 0.5]], 'bois')
    const corps = new Shape().moveTo(-0.62, 0.35).quadraticCurveTo(0, 0.24, 0.62, 0.35).quadraticCurveTo(0.44, 1, 0.58, 1.72).quadraticCurveTo(0.4, 1.95, 0.16, 2).lineTo(-0.16, 2).quadraticCurveTo(-0.4, 1.95, -0.58, 1.72).quadraticCurveTo(-0.44, 1, -0.62, 0.35)
    e.decouper(corps, 0.34, 'etoffe', [0, 0, 0], 0.1)
    for (const c of [-1, 1]) {
      e.poser(new CapsuleGeometry(0.17, 0.85, 6, 14), 'etoffe', [c * 0.76, 1.26, 0]).rotation.z = c * 0.24
      e.decouper(forme([c * 0.05, 1.3], [c * 0.34, 1.72], [c * 0.2, 2.02], [c * 0.06, 2.02]), 0.03, 'creme', [0, 0, 0.3], 0.01)
      e.bloc([0.28, 0.06, 0.04], 'etoffe-rouge', [c * 0.36, 0.85, 0.29], 0.02)
    }
    for (const i of suite(3)) e.boule(0.055, 'epi', [0.07, 0.72 + i * 0.25, 0.29])
    e.bloc([0.025, 0.95, 0.03], 'ardoise', [-0.02, 0.8, 0.265], 0.01)
    e.boule(0.12, 'bois', [0, 2.2, 0])
  },
  vaisselle(e) {
    const pile: Triplet = [-0.3, 0, -0.05]
    for (const i of suite(4)) {
      e.tourner([[0, 0.02], [0.42, 0.02], [0.78, 0.13], [0.78, 0.17], [0.4, 0.09], [0, 0.09]], i % 2 ? 'faience' : 'creme', [pile[0], i * 0.12, pile[2]], 'brillant')
    }
    e.tourner([[0, 0.5], [0.22, 0.5], [0.42, 0.68], [0.5, 0.94], [0.46, 0.94], [0.36, 0.7], [0, 0.58]], 'faience', pile, 'brillant')
    e.tourner([[0, 0], [0.24, 0], [0.28, 0.48], [0.23, 0.48], [0.2, 0.06], [0, 0.06]], 'argile', [0.78, 0, 0.5], 'brillant')
    e.anneau(0.14, 0.045, 'argile', [1.1, 0.26, 0.5], 'brillant')
  },
  carafe(e) {
    e.tourner([[0, 0.05], [0.68, 0.05], [0.7, 0.3], [0.58, 0.62], [0, 0.62]], 'eau')
    e.tourner([[0, 0], [0.7, 0], [0.78, 0.1], [0.77, 0.34], [0.55, 0.8], [0.24, 1.22], [0.17, 1.5], [0.19, 1.72], [0.34, 1.86]], 'verre', undefined, 'verre')
    e.rouleau(0.13, 0.22, 'vitre', [0, 1.82, 0], 'brillant')
    e.boule(0.23, 'vitre', [0, 2.1, 0], 'brillant')
  },
}

/** Ce qui remplace un produit que l'on ne sait pas encore modeler. */
function caisse(e: Etabli): void {
  const planches = suite(12).map((i) => {
    const angle = Math.floor(i / 3) * Math.PI / 2, y = 0.24 + (i % 3) * 0.4
    return new Matrix4().makeRotationY(angle).multiply(new Matrix4().makeTranslation(0, y, 0.62))
  })
  e.repeter(new RoundedBoxGeometry(1.3, 0.34, 0.08, 2, 0.03), 'bois', planches)
  e.repeter(new RoundedBoxGeometry(0.16, 1.3, 0.16, 2, 0.03), 'porte', suite(4).map((i) => new Matrix4().makeTranslation(i % 2 ? 0.66 : -0.66, 0.65, i < 2 ? 0.66 : -0.66)))
  e.poser(new ConeGeometry(0.88, 0.3, 4, 1).rotateY(Math.PI / 4), 'paille', [0, 1.15, 0], 'facettes')
}

/** Ceux qui ont leur maquette. Les autres ont une caisse en bois. */
export const MODELES: ReadonlySet<string> = new Set(Object.keys(maquettes))

/** La maquette d'un produit, posée à zéro. Un id inconnu donne une caisse, jamais une erreur. */
export function maquette(id: string, palette: Palette): Object3D {
  const etabli = new Etabli(palette)
  ;(MODELES.has(id) ? maquettes[id]! : caisse)(etabli)
  return etabli.groupe
}
