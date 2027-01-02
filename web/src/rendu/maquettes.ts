import { type BufferGeometry, CapsuleGeometry, ConeGeometry, CylinderGeometry, ExtrudeGeometry, type ExtrudeGeometryOptions, Group, IcosahedronGeometry, InstancedMesh, LatheGeometry, type Material, Matrix4, Mesh, Object3D, Quaternion, Shape, SphereGeometry, TorusGeometry, TubeGeometry, CatmullRomCurve3, Vector2, Vector3 } from 'three'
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
  readonly #finesse: number

  constructor(palette: Palette, finesse: number) {
    this.#palette = palette
    this.#finesse = finesse
  }

  /** Autant de facettes que le demande la finesse, sans perdre l'arrondi. */
  #facettes(n: number): number { return Math.max(1, Math.round(n * this.#finesse)) }

  poser(geometrie: BufferGeometry, nom: string, [x, y, z]: Triplet = [0, 0, 0], aspect: Aspect = 'mat'): Mesh {
    const m = new Mesh(geometrie, this.#palette(nom, aspect))
    m.position.set(x, y, z)
    m.castShadow = aspect !== 'verre'
    m.receiveShadow = true
    this.groupe.add(m)
    return m
  }
  boule(r: number, nom: string, ou: Triplet, aspect?: Aspect): Mesh { return this.poser(new SphereGeometry(r, this.#facettes(24), this.#facettes(16)), nom, ou, aspect) }
  bloc([l, h, p]: Triplet, nom: string, ou: Triplet, rond = 0.06, aspect?: Aspect): Mesh { return this.poser(new RoundedBoxGeometry(l, h, p, this.#facettes(2.9), rond), nom, ou, aspect) }
  rouleau(r: number, h: number, nom: string, ou: Triplet, aspect?: Aspect): Mesh { return this.poser(new CylinderGeometry(r, r, h, this.#facettes(28)), nom, ou, aspect) }
  anneau(r: number, gros: number, nom: string, ou: Triplet, aspect?: Aspect): Mesh { return this.poser(new TorusGeometry(r, gros, this.#facettes(10), this.#facettes(32)), nom, ou, aspect) }
  /** Ce qui se fait au tour : des points [rayon, hauteur], de bas en haut. */
  tourner(profil: readonly (readonly [number, number])[], nom: string, ou?: Triplet, aspect?: Aspect): Mesh {
    return this.poser(new LatheGeometry(profil.map(([r, y]) => new Vector2(r, y)), this.#facettes(36)), nom, ou, aspect)
  }
  /** Un fil qui passe par ces points. */
  fil(points: readonly Triplet[], gros: number, nom: string, aspect?: Aspect): Mesh {
    return this.poser(new TubeGeometry(new CatmullRomCurve3(points.map((p) => new Vector3(...p))), this.#facettes(24), gros, this.#facettes(8)), nom, undefined, aspect)
  }
  /** Une découpe épaisse, debout face au joueur. */
  decouper(forme: Shape, depth: number, nom: string, ou: Triplet, rond = 0.05): Mesh {
    const options: ExtrudeGeometryOptions = { depth, bevelEnabled: rond > 0, bevelSize: rond, bevelThickness: rond, bevelSegments: this.#facettes(2.9), curveSegments: this.#facettes(20) }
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

function plateau(e: Etabli, l = 2, p = 1.4): void { e.bloc([l, 0.16, p], 'bois', [0, 0.08, 0], 0.07) }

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
    plateau(e)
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
    plateau(e, 1.7, 1)
    for (const i of suite(4)) e.bloc([1.35, 1.5, 0.06], i ? 'verre' : 'vitre', [i * 0.05, 0.92, -0.3 + i * 0.19], 0.02, 'verre').rotation.x = -0.08
    for (const x of [-0.7, 0.8]) e.bloc([0.08, 0.5, 0.85], 'bois', [x, 0.36, 0], 0.03)
  },
  pain(e) {
    plateau(e, 2.1, 1.3)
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
  fruit(e) {
    for (const [x, z, r, nom] of [[-0.5, 0.2, 0.52, 'fruit'], [0.5, 0.3, 0.48, 'fruit'], [0.02, -0.45, 0.5, 'vigne']] as const) {
      e.tourner([[0, 0.1], [0.3, 0], [0.72, 0.25], [0.95, 0.85], [0.82, 1.4], [0.45, 1.66], [0.12, 1.58], [0, 1.45]].map(([a, b]) => [a! * r, b! * r] as const), nom, [x, 0, z], 'brillant')
      e.fil([[x, r * 1.45, z], [x + 0.03, r * 1.85, z], [x + 0.1, r * 2.15, z]], 0.035, 'bois')
      const feuille = e.boule(0.17, 'vigne', [x + 0.23, r * 1.95, z])
      feuille.scale.set(1, 0.18, 0.5)
      feuille.rotation.z = 0.4
    }
    e.fil([[0.02, 0.8, -0.45], [0.02, 1, -0.45]], 0.03, 'bois')
  },
  betterave(e) {
    for (const [x, z, t, tour] of [[-0.42, 0.1, 1, 0.1], [0.5, 0.25, 0.8, -0.2]] as const) {
      e.tourner([[0, 0], [0.05, 0.1], [0.3, 0.32], [0.56, 0.65], [0.55, 0.95], [0.3, 1.18], [0, 1.22]].map(([a, b]) => [a! * t, b! * t] as const), 'betterave', [x, 0, z])
      for (const y of [0.5, 0.72]) e.anneau(0.5 * t * (y === 0.5 ? 0.86 : 1.13), 0.022, 'vin', [x, y * t, z]).rotation.x = Math.PI / 2
      for (const i of suite(5)) {
        const angle = i * 1.26 + tour, c = Math.cos(angle) * 0.32 * t, s = Math.sin(angle) * 0.32 * t
        e.fil([[x, 1.15 * t, z], [x + c * 0.5, 1.5 * t, z + s * 0.5], [x + c, 1.75 * t, z + s]], 0.04, 'betterave')
        const feuille = e.boule(0.24 * t, 'vigne', [x + c * 1.25, 1.95 * t, z + s * 1.25])
        feuille.scale.set(0.75, 1.5, 0.4)
        feuille.rotation.y = -angle + Math.PI / 2
      }
    }
  },
  legume(e) {
    plateau(e, 2.2, 1.5)
    for (const i of suite(3)) {
      const z = 0.5 - i * 0.28, x = -0.15 + i * 0.1, y = 0.34 + (i === 1 ? 0.18 : 0)
      e.poser(new ConeGeometry(0.2, 1.25, 16), 'carotte', [x, y, z]).rotation.z = -Math.PI / 2 - 0.05
      for (const k of suite(3)) e.fil([[x - 0.6, y, z], [x - 0.8, y + 0.1 + k * 0.06, z + (k - 1) * 0.1], [x - 0.98, y + 0.06 + k * 0.1, z + (k - 1) * 0.18]], 0.04, 'vigne')
    }
    e.boule(0.5, 'vigne', [0.58, 0.64, -0.25])
    for (const i of suite(5)) {
      const angle = i * 1.256, feuille = e.boule(0.42, i % 2 ? 'vigne' : 'feuillage', [0.58 + Math.cos(angle) * 0.24, 0.56, -0.25 + Math.sin(angle) * 0.24])
      feuille.scale.set(0.45, 1, 1)
      feuille.rotation.y = -angle
    }
    e.boule(0.26, 'fruit', [0.95, 0.4, 0.5], 'brillant')
    e.poser(new ConeGeometry(0.1, 0.07, 5), 'vigne', [0.95, 0.66, 0.5])
  },
  bois(e) {
    for (const [x, y] of [[-0.55, 0.43], [0.55, 0.43], [0, 1.2]] as const) {
      e.rouleau(0.44, 1.9, 'porte', [x, y, 0]).rotation.x = Math.PI / 2
      e.rouleau(0.37, 1.94, 'creme', [x, y, 0]).rotation.x = Math.PI / 2
      for (const r of [0.12, 0.24]) e.anneau(r, 0.018, 'bois', [x, y, 0.97])
    }
    e.rouleau(0.1, 0.5, 'porte', [0.3, 1.55, 0.2]).rotation.z = -0.7
  },
  peau(e) {
    for (const c of [-1, 1]) e.rouleau(0.07, 2.2, 'bois', [c * 0.98, 1.1, 0])
    for (const y of [0.25, 2.05]) e.rouleau(0.06, 2.25, 'bois', [0, y, 0]).rotation.z = Math.PI / 2
    const tendue = new Shape().moveTo(-0.72, 0.42).quadraticCurveTo(-0.35, 0.62, 0, 0.45).quadraticCurveTo(0.35, 0.62, 0.72, 0.42).quadraticCurveTo(0.5, 1.15, 0.72, 1.85)
      .quadraticCurveTo(0.3, 1.66, 0.14, 1.92).lineTo(-0.14, 1.92).quadraticCurveTo(-0.3, 1.66, -0.72, 1.85).quadraticCurveTo(-0.5, 1.15, -0.72, 0.42)
    e.decouper(tendue, 0.04, 'peau', [0, 0, 0], 0.03)
    for (const [x, y, r] of [[-0.2, 1.3, 0.2], [0.25, 0.95, 0.15], [0.2, 1.5, 0.1]] as const) e.boule(r, 'cuir', [x, y, 0.04]).scale.z = 0.12
    for (const x of [-1, 1]) for (const [y, bas] of [[0.42, 0.25], [1.85, 2.05]] as const) e.fil([[x * 0.72, y, 0], [x * 0.85, (y + bas) / 2, 0.02], [x * 0.98, bas, 0]], 0.025, 'ficelle')
  },
  sucre(e) {
    e.tourner([[0, 0.05], [0.56, 0.05], [0.5, 0.5], [0.3, 1.45], [0.16, 1.85], [0, 1.95]], 'lait', [-0.35, 0, -0.15])
    e.tourner([[0.6, 0], [0.585, 0.3], [0.53, 0.72]], 'etoffe', [-0.35, 0, -0.15])
    e.anneau(0.54, 0.035, 'ficelle', [-0.35, 0.5, -0.15]).rotation.x = Math.PI / 2
    for (const [x, y, z, tour] of [[0.62, 0.17, 0.45, 0.2], [0.98, 0.17, 0.1, -0.3], [0.3, 0.17, 0.85, 0.6], [0.78, 0.5, 0.3, 0.5]] as const) e.bloc([0.33, 0.33, 0.33], 'lait', [x, y, z], 0.04).rotation.y = tour
  },
  planche(e) {
    for (const i of suite(4)) for (const k of suite(3)) {
      const long = i % 2 === 0, ecart = (k - 1) * 0.52
      e.bloc(long ? [2.1, 0.17, 0.44] : [0.44, 0.17, 1.6], (i + k) % 2 ? 'paille' : 'facade', long ? [0, 0.1 + i * 0.2, ecart] : [ecart * 1.3, 0.1 + i * 0.2, 0], 0.025)
    }
    const posee = e.bloc([0.42, 2, 0.12], 'facade', [0.62, 1.35, -0.25], 0.025)
    posee.rotation.set(-0.3, 0, -0.5)
  },
  papier(e) {
    for (const i of suite(7)) e.bloc([1.5, 0.07, 1.1], i % 3 === 2 ? 'creme' : 'lait', [-0.1, 0.05 + i * 0.085, -0.1], 0.015).rotation.y = ((i * 7) % 5 - 2) * 0.05
    for (const [x, y, z, tour] of [[0, 0.83, 0.1, 0.25], [-0.1, 0.83, -0.4, -0.1]] as const) {
      const axe = new Group()
      axe.add(e.rouleau(0.19, 1.5, 'lait', [0, 0, 0]), e.rouleau(0.1, 1.52, 'laine-fil', [0, 0, 0]), e.rouleau(0.2, 0.12, 'ficelle', [0, 0, 0]))
      axe.rotation.set(0, tour, Math.PI / 2)
      axe.position.set(x, y, z)
      e.groupe.add(axe)
    }
  },
  cuir(e) {
    for (const [i, nom] of (['cuir', 'peau', 'cuir'] as const).entries()) e.bloc([1.7, 0.12, 1.15], nom, [0, 0.07 + i * 0.13, 0], 0.05).rotation.y = (i - 1) * 0.07
    for (const [x, y, z] of [[0, 0.72, 0.28], [0, 0.72, -0.32], [0, 1.23, 0]] as const) {
      e.rouleau(0.3, 1.55, 'cuir', [x, y, z], 'brillant').rotation.z = Math.PI / 2
      e.rouleau(0.17, 1.57, 'peau', [x, y, z]).rotation.z = Math.PI / 2
      for (const c of [-0.45, 0.45]) e.anneau(0.31, 0.03, 'porte', [c, y, z]).rotation.y = Math.PI / 2
    }
  },
  confiture(e) {
    e.tourner([[0, 0.05], [0.66, 0.05], [0.72, 0.15], [0.72, 1.1], [0.6, 1.22], [0, 1.22]], 'confiture', undefined, 'brillant')
    e.tourner([[0, 0], [0.72, 0], [0.8, 0.1], [0.8, 1.15], [0.62, 1.4], [0.62, 1.55]], 'verre', undefined, 'verre')
    e.tourner([[0.74, 1.3], [0.66, 1.5], [0.67, 1.7], [0.5, 1.76], [0, 1.78]], 'etoffe-rouge')
    e.anneau(0.68, 0.045, 'creme', [0, 1.53, 0]).rotation.x = Math.PI / 2
    e.bloc([0.8, 0.5, 0.06], 'creme', [0, 0.65, 0.8], 0.05)
    e.boule(0.13, 'fruit', [0, 0.67, 0.84]).scale.z = 0.3
  },
  biscuit(e) {
    e.tourner([[0, 0.02], [0.7, 0.02], [1.15, 0.14], [1.15, 0.2], [0.7, 0.1], [0, 0.1]], 'faience', undefined, 'brillant')
    const pose = (x: number, y: number, z: number, debout = false) => {
      const rond = new Group()
      rond.add(e.rouleau(0.5, 0.15, 'brioche-fond', [0, 0, 0]))
      for (const i of suite(7)) rond.add(e.boule(0.065, 'porte', [Math.cos(i * OR) * Math.sqrt(i / 7) * 0.42, 0.08, Math.sin(i * OR) * Math.sqrt(i / 7) * 0.42]))
      rond.position.set(x, y, z)
      if (debout) rond.rotation.set(1.15, 0, -0.2)
      e.groupe.add(rond)
    }
    for (const i of suite(5)) pose(-0.35 + (i % 2) * 0.08, 0.2 + i * 0.17, -0.15 + (i % 3) * 0.04)
    pose(0.5, 0.52, 0.2, true)
    pose(0.05, 0.2, 0.55)
  },
  soupe(e) {
    e.tourner([[0, 0], [0.45, 0], [0.5, 0.12], [0.85, 0.45], [1.08, 1], [1, 1], [0.78, 0.5], [0, 0.3]], 'faience', undefined, 'brillant')
    e.tourner([[0.5, 0.005], [1.1, 0.005], [1.25, 0.07]], 'creme')
    e.rouleau(0.98, 0.05, 'soupe', [0, 0.86, 0], 'brillant')
    for (const i of suite(9)) e.bloc([0.16, 0.1, 0.16], i % 3 ? 'carotte' : 'vigne', [Math.cos(i * OR) * (0.2 + i * 0.07), 0.9, Math.sin(i * OR) * (0.2 + i * 0.07)], 0.03).rotation.y = i
    e.fil([[0.3, 0.95, 0.1], [0.75, 1.35, 0], [1.2, 1.8, -0.1]], 0.05, 'metal', 'brillant')
    for (const c of [-1, 1]) e.fil([[c * 0.3, 1.05, -0.2], [c * 0.3 + 0.12, 1.35, -0.2], [c * 0.3 - 0.08, 1.65, -0.2], [c * 0.3 + 0.05, 1.95, -0.2]], 0.045, 'fumee')
  },
  meuble(e) {
    for (const x of [-0.82, 0.82]) for (const z of [-0.38, 0.38]) e.rouleau(0.08, 0.3, 'porte', [x, 0.15, z])
    e.bloc([1.95, 1.5, 1], 'bois', [0, 1.02, 0], 0.05)
    e.bloc([2.15, 0.13, 1.15], 'porte', [0, 1.83, 0], 0.05)
    for (const i of suite(3)) {
      e.bloc([1.7, 0.4, 0.07], 'facade', [0, 0.54 + i * 0.47, 0.5], 0.03)
      for (const c of [-0.45, 0.45]) e.boule(0.065, 'epi', [c, 0.54 + i * 0.47, 0.57], 'brillant')
    }
    e.tourner([[0, 0], [0.16, 0], [0.22, 0.2], [0.1, 0.4], [0.13, 0.48]], 'faience', [0.55, 1.9, 0], 'brillant')
  },
  fauteuil(e) {
    for (const x of [-0.72, 0.72]) for (const z of [-0.55, 0.6]) e.rouleau(0.08, 0.28, 'porte', [x, 0.14, z])
    e.bloc([1.85, 0.4, 1.5], 'cuir', [0, 0.46, 0], 0.12, 'brillant')
    e.bloc([1.2, 0.3, 1.15], 'peau', [0, 0.78, 0.12], 0.13)
    e.bloc([1.75, 1.5, 0.4], 'cuir', [0, 1.3, -0.6], 0.18, 'brillant').rotation.x = -0.12
    for (const c of [-1, 1]) {
      e.bloc([0.36, 0.75, 1.4], 'cuir', [c * 0.82, 0.85, 0.05], 0.15, 'brillant')
      e.rouleau(0.2, 1.42, 'cuir', [c * 0.82, 1.22, 0.05], 'brillant').rotation.x = Math.PI / 2
    }
    for (const [x, y] of [[-0.4, 1.35], [0, 1.35], [0.4, 1.35], [-0.2, 1.68], [0.2, 1.68]] as const) e.boule(0.05, 'porte', [x, y, -0.41 - (y - 1.3) * 0.12])
  },
  chaussures(e) {
    const profil = new Shape().moveTo(-0.62, 0.16).lineTo(0.62, 0.16).quadraticCurveTo(0.85, 0.2, 0.78, 0.42).quadraticCurveTo(0.6, 0.62, 0.2, 0.68).quadraticCurveTo(0, 0.78, -0.04, 1.25).lineTo(-0.6, 1.3).quadraticCurveTo(-0.52, 0.7, -0.62, 0.16)
    for (const [z, x] of [[0.48, 0.1], [-0.42, -0.12]] as const) {
      e.decouper(profil, 0.38, 'cuir', [x, 0, z], 0.08)
      e.bloc([1.55, 0.13, 0.6], 'porte', [x + 0.06, 0.07, z], 0.05)
      e.bloc([0.4, 0.14, 0.58], 'porte', [x - 0.48, 0.13, z], 0.04)
      e.bloc([0.7, 0.13, 0.6], 'etoffe', [x - 0.32, 1.32, z], 0.06)
      for (const i of suite(3)) e.fil([[x + 0.04 + i * 0.13, 1.06 - i * 0.16, z - 0.2], [x + 0.12 + i * 0.13, 1.08 - i * 0.16, z], [x + 0.04 + i * 0.13, 1.06 - i * 0.16, z + 0.2]], 0.03, 'creme')
    }
  },
  livre(e) {
    const poser = (ou: Triplet, [l, h, p]: Triplet, nom: string, tour: Triplet) => {
      const livre = new Group()
      livre.add(e.bloc([l, h, p], 'creme', [0.05, 0, 0], 0.02), e.bloc([l + 0.12, 0.06, p + 0.12], nom, [0.02, h / 2, 0], 0.02), e.bloc([l + 0.12, 0.06, p + 0.12], nom, [0.02, -h / 2, 0], 0.02), e.bloc([0.08, h + 0.06, p + 0.12], nom, [-l / 2 - 0.02, 0, 0], 0.03))
      livre.add(e.bloc([l * 0.5, 0.02, 0.1], 'epi', [0.02, h / 2 + 0.035, -p * 0.22], 0.01))
      livre.position.set(...ou)
      livre.rotation.set(...tour)
      e.groupe.add(livre)
    }
    poser([-0.05, 0.2, 0.1], [1.25, 0.3, 1.5], 'etoffe', [0, Math.PI / 2 - 0.1, 0])
    poser([-0.05, 0.56, 0.08], [1.1, 0.28, 1.4], 'etoffe-rouge', [0, Math.PI / 2 + 0.15, 0])
    poser([0, 1.35, -0.1], [0.95, 0.24, 1.2], 'bouteille', [Math.PI / 2 - 0.25, 0, 0])
  },
  petrole(e) {
    const ou: Triplet = [-0.2, 0, -0.15]
    e.tourner([[0, 0], [0.68, 0], [0.7, 0.06], [0.66, 0.1], [0.66, 0.55], [0.71, 0.6], [0.66, 0.65], [0.66, 1.1], [0.71, 1.15], [0.66, 1.2], [0.66, 1.65], [0.7, 1.69], [0.68, 1.75], [0.62, 1.7], [0, 1.7]], 'ficelle', ou, 'brillant')
    e.rouleau(0.11, 0.08, 'metal', [0.1, 1.74, -0.1], 'brillant')
    e.bloc([0.5, 0.5, 0.03], 'creme', [-0.2, 0.88, 0.5], 0.02)
    e.tourner([[0, 0], [0.14, 0.05], [0.17, 0.16], [0.1, 0.3], [0, 0.42]], 'petrole', [-0.2, 0.68, 0.53], 'brillant').scale.z = 0.3
    for (const [x, z, r] of [[0.6, 0.55, 0.42], [0.25, 0.8, 0.28], [0.95, 0.3, 0.2]] as const) e.boule(r, 'petrole', [x, 0.02, z], 'brillant').scale.y = 0.12
  },
  fer(e) {
    const roches = suite(24).map((i) => {
      const loin = Math.sqrt(i / 24) * 0.95, angle = i * OR
      return place(new Vector3(Math.cos(angle) * loin, 0.2 + (1 - loin) * 0.75, Math.sin(angle) * loin), new Vector3(Math.cos(i * 2.3), 1, Math.sin(i * 1.7)), 0.85 + (i % 4) * 0.14)
    })
    e.repeter(new IcosahedronGeometry(0.3, 0), 'minerai', roches, 'facettes')
    e.repeter(new IcosahedronGeometry(0.17, 0), 'ardoise', suite(7).map((i) => place(new Vector3(Math.cos(i * 0.9) * 0.72, 0.52 + (i % 3) * 0.1, Math.sin(i * 0.9) * 0.72), new Vector3(1, i, 1))), 'facettes')
    const pioche = new Group()
    pioche.add(e.rouleau(0.055, 1.7, 'bois', [0, 0.85, 0]), e.fil([[-0.6, 1.42, 0], [-0.3, 1.62, 0], [0, 1.67, 0], [0.3, 1.62, 0], [0.6, 1.42, 0]], 0.08, 'acier', 'brillant'))
    pioche.position.set(0.1, 0.55, 0.05)
    pioche.rotation.set(0.12, 0.4, -0.3)
    e.groupe.add(pioche)
  },
  lithium(e) {
    e.repeter(new IcosahedronGeometry(0.42, 0), 'roche', suite(6).map((i) => place(new Vector3(Math.cos(i * 1.05) * 0.6, 0.18, Math.sin(i * 1.05) * 0.6), new Vector3(Math.cos(i), 1, Math.sin(i * 2)))), 'facettes')
    e.boule(0.6, 'roche', [0, 0.15, 0], 'facettes').scale.y = 0.6
    for (const [x, z, haut, r] of [[0, 0, 1.75, 0.26], [0.38, 0.18, 1.2, 0.2], [-0.36, 0.2, 1.3, 0.21], [0.12, -0.4, 1.15, 0.19], [-0.2, 0.5, 0.8, 0.15], [0.55, -0.25, 0.75, 0.14]] as const) {
      const cristal = new Group()
      cristal.add(e.poser(new CylinderGeometry(r, r * 0.9, haut, 6), 'lithium', [0, haut / 2, 0], 'facettes'), e.poser(new ConeGeometry(r, r * 1.3, 6), 'lithium', [0, haut + r * 0.65, 0], 'facettes'))
      cristal.position.set(x, 0.2, z)
      cristal.rotation.set(z * 0.55, x, -x * 0.55)
      e.groupe.add(cristal)
    }
  },
  acier(e) {
    const profil = forme([-0.28, 0], [0.28, 0], [0.28, 0.09], [0.06, 0.12], [0.06, 0.46], [0.28, 0.49], [0.28, 0.58], [-0.28, 0.58], [-0.28, 0.49], [-0.06, 0.46], [-0.06, 0.12], [-0.28, 0.09])
    for (const z of [-0.55, 0.55]) e.bloc([2, 0.14, 0.18], 'bois', [0, 0.07, z], 0.03)
    for (const [x, y] of [[-0.64, 0.17], [0, 0.17], [0.64, 0.17], [-0.32, 0.78], [0.32, 0.78], [0, 1.39]] as const) e.decouper(profil, 1.95, 'acier', [x, y, 0], 0.015)
  },
  plastique(e) {
    for (const [x, z, l, p] of [[0, 0.62, 1.9, 0.09], [0, -0.62, 1.9, 0.09], [0.91, 0, 0.09, 1.3], [-0.91, 0, 0.09, 1.3]] as const) e.bloc([l, 0.85, p], 'facade', [x, 0.44, z], 0.03)
    e.bloc([1.8, 0.6, 1.2], 'etoffe', [0, 0.35, 0], 0.03)
    for (const [k, nom] of (['fruit', 'epi', 'gaz'] as const).entries()) {
      e.repeter(new SphereGeometry(0.13, 10, 8), nom, suite(30).map((i) => {
        const n = i * 3 + k, loin = Math.sqrt(n / 90), angle = n * OR
        return place(new Vector3(Math.cos(angle) * loin * 0.78, 0.7 + (1 - loin * loin) * 0.5, Math.sin(angle) * loin * 0.5))
      }), 'brillant')
    }
    for (const [x, z, nom] of [[0.5, 0.95, 'fruit'], [0.15, 0.88, 'gaz'], [-0.45, 0.98, 'epi']] as const) e.boule(0.13, nom, [x, 0.13, z], 'brillant')
  },
  batterie(e) {
    e.bloc([1.8, 1.15, 1.15], 'ardoise', [0, 0.58, 0], 0.08)
    e.bloc([1.9, 0.24, 1.25], 'petrole', [0, 1.25, 0], 0.07)
    for (const [x, nom] of [[-0.58, 'ficelle'], [0.58, 'etoffe']] as const) {
      e.rouleau(0.2, 0.1, nom, [x, 1.41, 0.1])
      e.rouleau(0.13, 0.26, 'metal', [x, 1.52, 0.1], 'brillant')
    }
    e.bloc([1.45, 0.62, 0.04], 'epi', [0, 0.6, 0.58], 0.02)
    e.bloc([0.3, 0.07, 0.03], 'petrole', [-0.45, 0.6, 0.61], 0.01)
    e.bloc([0.07, 0.3, 0.03], 'petrole', [-0.45, 0.6, 0.61], 0.01)
    e.bloc([0.3, 0.07, 0.03], 'petrole', [0.45, 0.6, 0.61], 0.01)
    e.fil([[-0.6, 1.3, -0.35], [-0.45, 1.75, -0.35], [0, 1.88, -0.35], [0.45, 1.75, -0.35], [0.6, 1.3, -0.35]], 0.055, 'ardoise')
  },
  jouet(e) {
    for (const x of [-0.62, 0, 0.62]) for (const z of [-0.5, 0.5]) {
      e.rouleau(0.3, 0.16, 'etoffe', [x, 0.3, z], 'brillant').rotation.x = Math.PI / 2
      e.rouleau(0.12, 0.2, 'epi', [x, 0.3, z], 'brillant').rotation.x = Math.PI / 2
    }
    e.bloc([2, 0.24, 0.8], 'epi', [0, 0.45, 0], 0.08, 'brillant')
    e.rouleau(0.4, 1.15, 'fruit', [0.35, 0.95, 0], 'brillant').rotation.z = Math.PI / 2
    e.rouleau(0.42, 0.1, 'epi', [0.95, 0.95, 0], 'brillant').rotation.z = Math.PI / 2
    e.bloc([0.75, 1.15, 0.85], 'gaz', [-0.55, 1.1, 0], 0.08, 'brillant')
    for (const z of [-0.43, 0.43]) e.bloc([0.4, 0.4, 0.03], 'creme', [-0.55, 1.32, z], 0.04)
    e.bloc([0.95, 0.14, 1.05], 'fruit', [-0.55, 1.73, 0], 0.06, 'brillant')
    e.tourner([[0, 0], [0.13, 0], [0.13, 0.3], [0.24, 0.5], [0.2, 0.52], [0, 0.45]], 'etoffe', [0.65, 1.3, 0], 'brillant')
    e.boule(0.13, 'epi', [0.2, 1.38, 0], 'brillant')
  },
  outils(e) {
    e.bloc([2, 0.55, 0.85], 'etoffe-rouge', [0, 0.3, 0], 0.06, 'brillant')
    e.bloc([2.06, 0.1, 0.91], 'ardoise', [0, 0.56, 0], 0.04)
    for (const x of [-0.94, 0.94]) e.bloc([0.1, 0.75, 0.3], 'ardoise', [x, 0.9, 0], 0.03)
    e.rouleau(0.07, 1.95, 'bois', [0, 1.22, 0]).rotation.z = Math.PI / 2
    const marteau = new Group()
    marteau.add(e.rouleau(0.07, 1.35, 'facade', [0, 0.65, 0]), e.bloc([0.62, 0.24, 0.24], 'acier', [0.06, 1.38, 0], 0.04, 'brillant'), e.poser(new ConeGeometry(0.12, 0.34, 4).rotateZ(Math.PI / 2), 'acier', [-0.38, 1.38, 0], 'brillant'))
    marteau.position.set(-0.45, 0.55, 0.24)
    marteau.rotation.z = 0.14
    const cle = new Group()
    cle.add(e.bloc([0.16, 1.1, 0.08], 'metal', [0, 0.55, 0], 0.03, 'brillant'))
    const machoire = e.poser(new TorusGeometry(0.2, 0.08, 8, 20, Math.PI * 1.5), 'metal', [0, 1.28, 0], 'brillant')
    machoire.rotation.z = Math.PI * 0.75
    cle.add(machoire)
    cle.position.set(0.25, 0.5, -0.25)
    cle.rotation.z = -0.1
    const tournevis = new Group()
    tournevis.add(e.rouleau(0.04, 0.7, 'metal', [0, 0.35, 0], 'brillant'), e.rouleau(0.12, 0.5, 'epi', [0, 0.9, 0], 'brillant'), e.boule(0.12, 'epi', [0, 1.15, 0], 'brillant'))
    tournevis.position.set(0.62, 0.5, 0.25)
    tournevis.rotation.z = -0.2
    e.groupe.add(marteau, cle, tournevis)
  },
  lampe(e) {
    e.tourner([[0, 0], [0.6, 0], [0.62, 0.08], [0.5, 0.16], [0.12, 0.22], [0, 0.22]], 'acier', [-0.45, 0, 0], 'brillant')
    e.fil([[-0.45, 0.2, 0], [-0.62, 0.7, 0], [-0.75, 1.15, 0]], 0.055, 'metal', 'brillant')
    e.fil([[-0.75, 1.15, 0], [-0.3, 1.6, 0], [0.18, 2, 0]], 0.055, 'metal', 'brillant')
    e.boule(0.12, 'epi', [-0.75, 1.15, 0], 'brillant')
    const tete = new Group()
    tete.add(e.tourner([[0.1, 0.42], [0.16, 0.36], [0.2, 0.2], [0.56, -0.3], [0.52, -0.3], [0.16, 0.16], [0, 0.3]], 'vigne', [0, 0, 0], 'brillant'), e.boule(0.24, 'creme', [0, -0.14, 0], 'brillant'), e.rouleau(0.11, 0.22, 'metal', [0, 0.06, 0], 'brillant'))
    tete.position.set(0.32, 1.85, 0)
    tete.rotation.z = 0.45
    e.groupe.add(tete)
  },
  cuivre(e) {
    e.repeter(new IcosahedronGeometry(0.34, 0), 'roche', suite(16).map((i) => {
      const loin = Math.sqrt(i / 16) * 0.9, angle = i * OR
      return place(new Vector3(Math.cos(angle) * loin, 0.18 + (1 - loin) * 0.55, Math.sin(angle) * loin), new Vector3(Math.cos(i * 2.1), 1, Math.sin(i * 1.3)), 0.85 + (i % 3) * 0.15)
    }), 'facettes')
    e.repeter(new IcosahedronGeometry(0.2, 0), 'cuivre', suite(13).map((i) => {
      const loin = 0.35 + (i % 4) * 0.19, angle = i * OR + 1
      return place(new Vector3(Math.cos(angle) * loin, 0.36 + (1 - loin) * 0.75, Math.sin(angle) * loin), new Vector3(Math.sin(i), 1, Math.cos(i * 3)))
    }), 'brillant')
    for (const [x, y, z, r, tour] of [[0, 1.15, 0, 0.4, 0.3], [0.2, 1.55, 0.05, 0.28, 1.1], [-0.22, 1.5, -0.08, 0.24, 2]] as const) e.poser(new IcosahedronGeometry(r, 0), 'cuivre', [x, y, z], 'brillant').rotation.set(tour, tour * 2, 0.3)
  },
  cable(e) {
    const axe = new Group()
    for (const y of [-0.55, 0.55]) axe.add(e.rouleau(0.95, 0.12, 'facade', [0, y, 0]), e.rouleau(0.2, 0.16, 'bois', [0, y, 0]))
    axe.add(e.rouleau(0.5, 1, 'bois', [0, 0, 0]))
    axe.add(e.repeter(new TorusGeometry(0.66, 0.065, 8, 32).rotateX(Math.PI / 2), 'petrole', suite(8).map((i) => place(new Vector3(0, -0.44 + i * 0.125, 0))), 'brillant'))
    axe.position.set(-0.1, 0.95, -0.1)
    axe.rotation.set(Math.PI / 2, 0, 0.35)
    e.groupe.add(axe)
    e.fil([[-0.55, 0.5, 0.45], [-0.4, 0.08, 0.8], [0.1, 0.07, 1.05], [0.6, 0.07, 0.85], [0.85, 0.3, 0.7]], 0.065, 'petrole', 'brillant')
    for (const [x, z] of [[0.95, 0.62], [1.05, 0.72], [0.9, 0.78]] as const) e.fil([[0.83, 0.28, 0.7], [(0.83 + x) / 2, 0.42, (0.7 + z) / 2], [x, 0.62, z]], 0.03, 'cuivre', 'brillant')
  },
  moteur(e) {
    e.bloc([1.5, 0.14, 1.1], 'ardoise', [-0.1, 0.07, 0], 0.04)
    for (const x of [-0.55, 0.35]) e.bloc([0.2, 0.3, 0.9], 'ardoise', [x, 0.26, 0], 0.03)
    const corps = new Group()
    corps.add(e.rouleau(0.62, 1.15, 'gaz', [0, 0, 0], 'brillant'), e.rouleau(0.66, 0.12, 'acier', [0, 0.6, 0], 'brillant'), e.rouleau(0.66, 0.12, 'acier', [0, -0.6, 0], 'brillant'))
    corps.add(e.rouleau(0.42, 0.18, 'cuivre', [0, -0.72, 0], 'brillant'), e.rouleau(0.12, 0.6, 'metal', [0, -0.9, 0], 'brillant'))
    corps.add(e.repeter(new RoundedBoxGeometry(0.06, 1, 0.14, 1, 0.02), 'gaz', suite(14).map((i) => new Matrix4().makeRotationY(i * Math.PI / 7).multiply(new Matrix4().makeTranslation(0, 0, 0.64)))))
    corps.position.set(-0.1, 0.98, 0)
    corps.rotation.z = Math.PI / 2
    e.groupe.add(corps)
    e.bloc([0.5, 0.26, 0.5], 'ardoise', [-0.15, 1.72, 0], 0.04)
    for (const z of [-0.13, 0.13]) e.fil([[-0.15, 1.83, z], [-0.35, 2.05, z], [-0.75, 1.95, z * 2]], 0.04, z < 0 ? 'ficelle' : 'cuivre', 'brillant')
  },
  circuit(e) {
    const carte = new Group()
    carte.add(e.bloc([1.9, 0.08, 1.5], 'bouteille', [0, 0, 0], 0.03, 'brillant'))
    carte.add(e.bloc([0.56, 0.14, 0.56], 'petrole', [0, 0.1, 0], 0.03), e.bloc([0.24, 0.03, 0.24], 'metal', [0, 0.18, 0], 0.01, 'brillant'))
    for (const [x, z, l, p] of [[-0.62, -0.45, 0.4, 0.22], [0.62, 0.42, 0.42, 0.24], [0.6, -0.48, 0.24, 0.3]] as const) carte.add(e.bloc([l, 0.12, p], 'petrole', [x, 0.09, z], 0.02))
    for (const [x, z, nom] of [[-0.72, 0.15, 'etoffe'], [-0.45, 0.45, 'etoffe'], [0.3, -0.52, 'epi']] as const) carte.add(e.rouleau(0.11, 0.3, nom, [x, 0.18, z], 'brillant'))
    for (const c of [-1, 1]) for (const k of suite(3)) {
      const z = (k - 1) * 0.17
      carte.add(e.fil([[c * 0.3, 0.05, z], [c * 0.5, 0.05, z], [c * 0.62, 0.05, z * 1.8], [c * 0.9, 0.05, z * 1.8]], 0.022, 'cuivre', 'brillant'))
    }
    carte.add(e.repeter(new RoundedBoxGeometry(0.09, 0.1, 0.16, 1, 0.01), 'epi', suite(11).map((i) => place(new Vector3(-0.75 + i * 0.15, 0, 0.72))), 'brillant'))
    carte.position.set(0, 0.98, 0)
    carte.rotation.x = 0.95
    e.groupe.add(carte)
    e.bloc([1.5, 0.16, 0.7], 'bois', [0, 0.08, 0.25], 0.05)
    for (const x of [-0.6, 0.6]) e.bloc([0.12, 0.95, 0.12], 'bois', [x, 0.55, -0.2], 0.03).rotation.x = -0.3
  },
  radio(e) {
    for (const x of [-0.7, 0.7]) e.rouleau(0.08, 0.14, 'porte', [x, 0.07, 0])
    e.bloc([2, 1.2, 0.75], 'etoffe-rouge', [0, 0.74, 0], 0.18, 'brillant')
    e.bloc([1.8, 1, 0.04], 'creme', [0, 0.74, 0.37], 0.02)
    e.rouleau(0.38, 0.06, 'ardoise', [-0.42, 0.74, 0.4]).rotation.x = Math.PI / 2
    for (const r of [0.14, 0.26, 0.38]) e.anneau(r, 0.025, 'metal', [-0.42, 0.74, 0.44], 'brillant')
    e.bloc([0.72, 0.26, 0.04], 'vitre', [0.42, 1, 0.39], 0.02, 'brillant')
    e.bloc([0.03, 0.24, 0.03], 'ficelle', [0.5, 1, 0.42], 0.01)
    for (const x of [0.22, 0.62]) e.rouleau(0.13, 0.14, 'epi', [x, 0.56, 0.43], 'brillant').rotation.x = Math.PI / 2
    e.fil([[-0.6, 1.3, 0], [-0.5, 1.62, 0], [0.5, 1.62, 0], [0.6, 1.3, 0]], 0.055, 'porte')
    e.fil([[0.8, 1.25, -0.2], [0.95, 1.75, -0.2], [1.1, 2.25, -0.2]], 0.025, 'metal', 'brillant')
    e.boule(0.055, 'metal', [1.1, 2.27, -0.2], 'brillant')
  },
  telephone(e) {
    e.bloc([1.2, 0.18, 0.8], 'bois', [0, 0.09, 0.05], 0.06)
    const tel = new Group()
    tel.add(e.bloc([1, 1.85, 0.16], 'petrole', [0, 0, 0], 0.07, 'brillant'), e.bloc([0.86, 1.55, 0.03], 'etoffe', [0, 0.02, 0.08], 0.015, 'brillant'))
    for (const i of suite(12)) tel.add(e.bloc([0.18, 0.18, 0.03], (['epi', 'fruit', 'vigne', 'creme', 'carotte'] as const)[i % 5]!, [-0.26 + (i % 3) * 0.26, 0.5 - Math.floor(i / 3) * 0.28, 0.105], 0.01))
    tel.add(e.bloc([0.26, 0.04, 0.02], 'metal', [0, 0.86, 0.085], 0.008), e.rouleau(0.05, 0.03, 'metal', [0, -0.84, 0.085], 'brillant'))
    tel.position.set(0, 1.08, 0)
    tel.rotation.x = -0.18
    e.groupe.add(tel)
  },
  frigo(e) {
    for (const x of [-0.5, 0.5]) for (const z of [-0.35, 0.35]) e.rouleau(0.07, 0.12, 'ardoise', [x, 0.06, z])
    e.bloc([1.3, 2.1, 1], 'faience', [0, 1.14, 0], 0.16, 'brillant')
    e.bloc([1.22, 1.25, 0.12], 'creme', [0, 0.78, 0.52], 0.05, 'brillant')
    e.bloc([1.22, 0.62, 0.12], 'creme', [0, 1.78, 0.52], 0.05, 'brillant')
    for (const [y, h] of [[1.05, 0.5], [1.7, 0.34]] as const) e.bloc([0.07, h, 0.09], 'metal', [-0.47, y, 0.62], 0.03, 'brillant')
    e.bloc([0.24, 0.3, 0.02], 'epi', [0.2, 1, 0.59], 0.005).rotation.z = 0.08
    e.boule(0.06, 'fruit', [0.2, 1.16, 0.61], 'brillant')
  },
  velo(e) {
    const arriere = [-0.72, 0.5, 0] as const, avant = [0.76, 0.5, 0] as const, pedales = [-0.08, 0.5, 0] as const, selle = [-0.28, 1.25, 0] as const, guidon = [0.52, 1.32, 0] as const
    for (const [x, y, z] of [arriere, avant]) {
      e.anneau(0.45, 0.06, 'petrole', [x, y, z])
      e.anneau(0.385, 0.025, 'metal', [x, y, z], 'brillant')
      e.rouleau(0.07, 0.16, 'metal', [x, y, z], 'brillant').rotation.x = Math.PI / 2
      e.repeter(new CylinderGeometry(0.01, 0.01, 0.78, 4), 'metal', suite(6).map((i) => place(new Vector3(x, y, z), new Vector3(Math.cos(i * Math.PI / 6), Math.sin(i * Math.PI / 6), 0))))
    }
    for (const [de, vers] of [[arriere, pedales], [arriere, selle], [pedales, selle], [pedales, guidon], [selle, guidon], [guidon, avant]] as const) {
      const a = new Vector3(...de), b = new Vector3(...vers)
      const tube = e.rouleau(0.05, a.distanceTo(b), 'gaz', [0, 0, 0], 'brillant')
      tube.position.copy(a).lerp(b, 0.5)
      tube.quaternion.setFromUnitVectors(HAUT, b.sub(a).normalize())
    }
    e.bloc([0.16, 0.5, 0.18], 'ardoise', [-0.2, 0.9, 0], 0.04).rotation.z = 0.26 // sa batterie, le long du tube de selle
    e.bloc([0.05, 0.2, 0.19], 'epi', [-0.27, 0.92, 0], 0.01).rotation.z = 0.26
    e.rouleau(0.15, 0.2, 'metal', [...pedales], 'brillant').rotation.x = Math.PI / 2
    for (const c of [-1, 1]) e.bloc([0.24, 0.05, 0.14], 'ardoise', [pedales[0] + c * 0.16, 0.5 + c * 0.14, c * 0.2], 0.02)
    e.rouleau(0.04, 0.2, 'metal', [-0.3, 1.34, 0], 'brillant')
    e.bloc([0.44, 0.1, 0.24], 'cuir', [-0.3, 1.46, 0], 0.05)
    e.rouleau(0.04, 0.26, 'metal', [0.5, 1.42, 0], 'brillant')
    e.fil([[0.3, 1.58, -0.42], [0.46, 1.56, -0.25], [0.5, 1.54, 0], [0.46, 1.56, 0.25], [0.3, 1.58, 0.42]], 0.045, 'metal', 'brillant')
    for (const z of [-0.42, 0.42]) e.boule(0.07, 'cuir', [0.3, 1.58, z])
  },
  voiture(e) {
    const bas = new Shape().moveTo(-1.15, 0.3).lineTo(1.15, 0.3).quadraticCurveTo(1.24, 0.5, 1.15, 0.72).quadraticCurveTo(0.9, 0.86, 0.6, 0.88).lineTo(-1.05, 0.92).quadraticCurveTo(-1.24, 0.7, -1.15, 0.3)
    e.decouper(bas, 0.95, 'vigne', [0, 0, 0], 0.06)
    e.decouper(forme([-0.85, 0.9], [0.55, 0.9], [0.18, 1.36], [-0.6, 1.36]), 0.78, 'vitre', [0, 0, 0], 0.04)
    e.bloc([0.92, 0.1, 0.9], 'vigne', [-0.21, 1.42, 0], 0.05, 'brillant')
    for (const z of [-0.44, 0.44]) e.bloc([0.09, 0.5, 0.06], 'vigne', [-0.2, 1.14, z], 0.02)
    for (const x of [-0.66, 0.68]) for (const c of [-1, 1]) {
      e.rouleau(0.3, 0.2, 'petrole', [x, 0.3, c * 0.5]).rotation.x = Math.PI / 2
      e.rouleau(0.16, 0.22, 'metal', [x, 0.3, c * 0.5], 'brillant').rotation.x = Math.PI / 2
    }
    for (const z of [-0.34, 0.34]) {
      e.boule(0.1, 'creme', [1.2, 0.62, z], 'brillant')
      e.boule(0.08, 'fruit', [-1.2, 0.68, z], 'brillant')
    }
    e.fil([[-0.95, 0.72, 0.53], [-1.05, 0.5, 0.85], [-0.6, 0.06, 1.05], [0.1, 0.06, 0.98]], 0.04, 'ardoise') // sa prise
    e.bloc([0.24, 0.12, 0.14], 'epi', [0.2, 0.07, 0.97], 0.03)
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

/** La maquette d'un produit, posée à zéro. Un id inconnu donne une caisse, jamais une erreur. Sa finesse va de 0 à 1 : vue de loin, elle se passe de facettes. */
export function maquette(id: string, palette: Palette, finesse = 1): Object3D {
  const etabli = new Etabli(palette, finesse)
  ;(MODELES.has(id) ? maquettes[id]! : caisse)(etabli)
  return etabli.groupe
}
