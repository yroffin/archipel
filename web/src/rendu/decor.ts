import { BoxGeometry, BufferAttribute, BufferGeometry, ConeGeometry, CylinderGeometry, Group, IcosahedronGeometry, InstancedMesh, Matrix4, Mesh, MeshLambertMaterial, PlaneGeometry, Quaternion, Vector3 } from 'three'
import { couleur, matiere } from './couleurs'
import { collines, LOIN, type Plateau, semer, type Sorte, SORTES } from './semis'

/** Des sillons, dans un carré d'une unité. */
function sillons(): BufferGeometry {
  const g = new PlaneGeometry(1, 1, 1, 16).rotateX(-Math.PI / 2)
  const places = g.attributes.position!
  for (let i = 0; i < places.count; i++) places.setY(i, Math.floor(i / 2) % 2 ? 1 : 0.35)
  return g
}
const posee = (g: BufferGeometry) => g.translate(0, 0.5, 0)

/** La forme de chaque sorte, dans un cube d'une unité posé au sol. */
const FORMES: Record<Sorte, BufferGeometry> = {
  rue: new PlaneGeometry(1, 1).rotateX(-Math.PI / 2),
  maison: posee(new BoxGeometry(1, 1, 1)),
  toit: new CylinderGeometry(1, 1, 1, 3).rotateX(-Math.PI / 2).translate(0, 0.5, 0).scale(1 / 1.732, 1 / 1.5, 1),
  tronc: posee(new CylinderGeometry(0.5, 0.5, 1, 5)),
  feuillage: new IcosahedronGeometry(0.5, 1),
  sapin: posee(new ConeGeometry(0.5, 1, 6)),
  haie: posee(new BoxGeometry(1, 1, 1)),
  'champ-mur': sillons(),
  'champ-vert': sillons(),
  'champ-terre': sillons(),
}
const SANS_OMBRE: readonly Sorte[] = ['rue', 'champ-mur', 'champ-vert', 'champ-terre', 'tronc']

/** Ce qui entoure les bâtiments d'une ville. Aucune règle, aucun clic : il n'est là que pour être beau, et s'efface devant le jeu. */
export class Decor {
  readonly groupe = new Group()
  readonly #sol: Mesh<BufferGeometry, MeshLambertMaterial>

  constructor(plateau: Plateau) {
    this.#sol = campagne(plateau)
    this.groupe.add(this.#sol)
    const semis = semer(plateau)
    const matrice = new Matrix4(), place = new Vector3(), tour = new Quaternion(), taille = new Vector3(), haut = new Vector3(0, 1, 0)
    for (const sorte of SORTES) {
      const poses = semis[sorte]
      if (!poses.length) continue
      const maillage = new InstancedMesh(FORMES[sorte], matiere(sorte), poses.length)
      poses.forEach(({ x, y, z, angle, l, h, p }, i) => maillage.setMatrixAt(i, matrice.compose(place.set(x, y, z), tour.setFromAxisAngle(haut, angle), taille.set(l, h, p))))
      maillage.castShadow = !SANS_OMBRE.includes(sorte)
      maillage.receiveShadow = true
      this.groupe.add(maillage)
    }
  }

  liberer(): void {
    this.#sol.geometry.dispose()
    this.#sol.material.dispose()
    for (const m of this.groupe.children) if (m instanceof InstancedMesh) m.dispose()
  }
}

/** Le sol, en anneaux : peu de points au centre, qui est plat, et davantage dans les collines. */
function campagne(plateau: Plateau): Mesh<BufferGeometry, MeshLambertMaterial> {
  const TOURS = 96, ANNEAUX = 44
  const { centre, rayon } = plateau, hauteur = collines(plateau)
  const places: number[] = [centre.x, hauteur(centre.x, centre.z), centre.z], triangles: number[] = []
  const [pre, colline, bord] = ['pre', 'colline', 'plateau'].map(couleur) as [ReturnType<typeof couleur>, ReturnType<typeof couleur>, ReturnType<typeof couleur>]
  const teintes: number[] = pre.toArray()
  for (let a = 1; a <= ANNEAUX; a++) {
    const loin = a === 1 ? 1 : 1 + (LOIN - 1) * (a - 1) / (ANNEAUX - 1)
    for (let t = 0; t < TOURS; t++) {
      const angle = t / TOURS * Math.PI * 2, x = centre.x + Math.cos(angle) * loin * rayon, z = centre.z + Math.sin(angle) * loin * rayon
      places.push(x, a === ANNEAUX ? -0.6 : hauteur(x, z), z)
      const fin = Math.max(0, (loin - LOIN * 0.7) / (LOIN * 0.3))
      teintes.push(...pre.clone().lerp(colline, Math.min(1, (loin - 1) * 2)).lerp(bord, fin).toArray())
      const ici = 1 + (a - 1) * TOURS + t, suivant = 1 + (a - 1) * TOURS + (t + 1) % TOURS
      if (a === 1) triangles.push(0, suivant, ici)
      else triangles.push(ici - TOURS, suivant, ici, ici - TOURS, suivant - TOURS, suivant)
    }
  }
  const geometrie = new BufferGeometry()
  geometrie.setAttribute('position', new BufferAttribute(new Float32Array(places), 3))
  geometrie.setAttribute('color', new BufferAttribute(new Float32Array(teintes), 3))
  geometrie.setIndex(triangles)
  geometrie.computeVertexNormals()
  const sol = new Mesh(geometrie, new MeshLambertMaterial({ vertexColors: true }))
  sol.receiveShadow = true
  return sol
}
