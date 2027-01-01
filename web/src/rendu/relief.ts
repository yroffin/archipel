import { BufferAttribute, BufferGeometry, CanvasTexture, Mesh, MeshLambertMaterial, SRGBColorSpace } from 'three'
import type { VueContour, VueRelief } from '../api/contrat'

/** La longueur des morceaux de côte, en unités : plus longs, ils couperaient les bosses du terrain. */
const PAS = 0.3
/** Le pied des côtes, sous le niveau de la mer. */
const PIED = -0.6

/** Les altitudes du terrain, lues dans une image grise. */
export class Altitudes {
  readonly #hauteurs: Float32Array
  constructor(readonly cadre: VueRelief, readonly large: number, readonly haut: number, rouges: (i: number) => number) {
    this.#hauteurs = Float32Array.from({ length: large * haut }, (_, i) => (rouges(i) / 255) ** 2 * cadre.hauteur)
  }

  /** L'altitude d'un endroit du plateau, entre ses quatre voisins. Dehors, celle du bord. */
  en(x: number, z: number): number {
    const { ouest, nord, est, sud } = this.cadre
    const u = borner((x - ouest) / (est - ouest)) * (this.large - 1), v = borner((z - nord) / (sud - nord)) * (this.haut - 1)
    const i = Math.min(Math.floor(u), this.large - 2), j = Math.min(Math.floor(v), this.haut - 2)
    const ligne = (rang: number) => this.#hauteurs[rang * this.large + i]! * (1 - u + i) + this.#hauteurs[rang * this.large + i + 1]! * (u - i)
    return ligne(j) * (1 - v + j) + ligne(j + 1) * (v - j)
  }

  /** Le terrain, avec un sommet par pixel. */
  surface(): BufferGeometry {
    const { large, haut, cadre: { ouest, nord, est, sud } } = this
    const places = new Float32Array(large * haut * 3), image = new Float32Array(large * haut * 2)
    const triangles = new Uint32Array((large - 1) * (haut - 1) * 6)
    let t = 0
    for (let j = 0, k = 0; j < haut; j++) {
      for (let i = 0; i < large; i++, k++) {
        const u = i / (large - 1), v = j / (haut - 1)
        places.set([ouest + (est - ouest) * u, this.#hauteurs[k]!, nord + (sud - nord) * v], k * 3)
        image.set([u, 1 - v], k * 2)
        if (i === large - 1 || j === haut - 1) continue
        triangles.set([k, k + large, k + 1, k + 1, k + large, k + large + 1], t)
        t += 6
      }
    }
    const geometrie = new BufferGeometry()
    geometrie.setAttribute('position', new BufferAttribute(places, 3))
    geometrie.setAttribute('uv', new BufferAttribute(image, 2))
    geometrie.setIndex(new BufferAttribute(triangles, 1))
    geometrie.computeVertexNormals()
    return geometrie
  }

  /** Les côtes et les frontières : un mur du terrain jusque sous la mer. */
  bords(contours: readonly VueContour[]): BufferGeometry {
    const places: number[] = []
    for (const { points } of contours) {
      points.forEach((a, i) => {
        const b = points[(i + 1) % points.length]!
        const morceaux = Math.max(1, Math.ceil(Math.hypot(b.x - a.x, b.z - a.z) / PAS))
        for (let m = 0; m < morceaux; m++) {
          const [x1, z1, x2, z2] = [m, m + 1].flatMap((n) => [a.x + (b.x - a.x) * n / morceaux, a.z + (b.z - a.z) * n / morceaux]) as [number, number, number, number]
          const y1 = this.en(x1, z1), y2 = this.en(x2, z2)
          places.push(x1, y1, z1, x1, PIED, z1, x2, y2, z2, x2, y2, z2, x1, PIED, z1, x2, PIED, z2)
        }
      })
    }
    const geometrie = new BufferGeometry()
    geometrie.setAttribute('position', new BufferAttribute(new Float32Array(places), 3))
    geometrie.computeVertexNormals()
    return geometrie
  }
}

const borner = (part: number) => Math.min(1, Math.max(0, part))

/** Charge les deux images d'un relief. Échoue si l'une manque. */
export async function chargerRelief(relief: VueRelief): Promise<{ altitudes: Altitudes; image: HTMLImageElement }> {
  const [gris, image] = await Promise.all([relief.altitudes, relief.image].map(async (nom) => {
    const lue = new Image()
    lue.src = `/api/images/${encodeURIComponent(nom)}`
    await lue.decode()
    return lue
  })) as [HTMLImageElement, HTMLImageElement]
  const c = toile(gris.width, gris.height, true)
  c.drawImage(gris, 0, 0)
  const { data } = c.getImageData(0, 0, gris.width, gris.height)
  return { altitudes: new Altitudes(relief, gris.width, gris.height, (i) => data[i * 4]!), image }
}

/** Le terrain habillé de son image, découpée selon les terres : la mer reste celle du plateau. */
export function terrain(altitudes: Altitudes, image: HTMLImageElement, contours: readonly VueContour[]): Mesh<BufferGeometry, MeshLambertMaterial> {
  const { ouest, nord, est, sud } = altitudes.cadre
  const c = toile(image.width, image.height, false)
  c.beginPath()
  for (const { points } of contours) {
    points.forEach(({ x, z }, i) => {
      const u = (x - ouest) / (est - ouest) * image.width, v = (z - nord) / (sud - nord) * image.height
      if (i) c.lineTo(u, v); else c.moveTo(u, v)
    })
    c.closePath()
  }
  c.clip()
  c.drawImage(image, 0, 0)
  const habit = new CanvasTexture(c.canvas)
  habit.colorSpace = SRGBColorSpace
  habit.anisotropy = 8
  const sol = new Mesh(altitudes.surface(), new MeshLambertMaterial({ map: habit, alphaTest: 0.5 }))
  sol.receiveShadow = true
  return sol
}

function toile(large: number, haut: number, lue: boolean): CanvasRenderingContext2D {
  const toile = document.createElement('canvas')
  toile.width = large
  toile.height = haut
  return toile.getContext('2d', { willReadFrequently: lue })!
}
