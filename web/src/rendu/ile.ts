import { BoxGeometry, type BufferGeometry, CircleGeometry, ConeGeometry, CylinderGeometry, DodecahedronGeometry, Group, InstancedMesh, Matrix4, Mesh, PlaneGeometry, Quaternion, Vector3 } from 'three'
import { matiere } from './couleurs'
import { type Lieu, lieu } from './lieux'

/** Toujours la même suite de nombres : l'île ne change pas d'une visite à l'autre. */
function suite(graine: number): () => number {
  let s = graine
  return () => { s = (s * 16807) % 2147483647; return s / 2147483647 }
}

interface Pose { x: number; y: number; z: number; taille?: number; tour?: number }

/** Tout ce qui se répète est dessiné en une fois. */
function semer(geometrie: BufferGeometry, nom: string, poses: readonly Pose[]): InstancedMesh {
  const semis = new InstancedMesh(geometrie, matiere(nom), poses.length)
  const m = new Matrix4(), tour = new Quaternion(), haut = new Vector3(0, 1, 0)
  poses.forEach(({ x, y, z, taille = 1, tour: angle = 0 }, i) => {
    semis.setMatrixAt(i, m.compose(new Vector3(x, y, z), tour.setFromAxisAngle(haut, angle), new Vector3(taille, taille, taille)))
  })
  semis.castShadow = semis.receiveShadow = true
  return semis
}

function disque(rayon: number, haut: number, y: number, nom: string): Mesh {
  const d = new Mesh(new CylinderGeometry(rayon, rayon + 0.9, haut, 40), matiere(nom))
  d.position.y = y
  d.scale.z = 0.72
  d.receiveShadow = true
  return d
}

function chemin(a: Lieu, b: Lieu): Mesh {
  const long = Math.hypot(b.x - a.x, b.z - a.z)
  const c = new Mesh(new PlaneGeometry(1.1, long + 1), matiere('chemin'))
  c.rotation.set(-Math.PI / 2, 0, Math.atan2(b.x - a.x, b.z - a.z))
  c.position.set((a.x + b.x) / 2, 0.03, (a.z + b.z) / 2)
  c.receiveShadow = true
  return c
}

/** Port-Sauge : la mer, la terre, le village au centre, les champs derrière chaque ferme. */
export function ile(): Group {
  const g = new Group()
  const mer = new Mesh(new CircleGeometry(140, 48), matiere('mer'))
  mer.rotation.x = -Math.PI / 2
  mer.position.y = -1.1
  g.add(mer, disque(21.5, 0.12, -1.08, 'ecume'), disque(19.5, 1, -0.75, 'sable'), disque(17.6, 1, -0.5, 'herbe'))

  const place: Lieu = { x: 0, z: 1 }
  const port: Lieu = { x: 0, z: 13.4 }
  g.add(chemin(place, port))
  for (const joueur of [true, false]) {
    const [ferme, atelier, boutique] = [lieu('ferme', joueur), lieu('atelier', joueur), lieu('boutique', joueur)]
    g.add(chemin(ferme, atelier), chemin(atelier, boutique), chemin(boutique, place))
  }
  const rond = new Mesh(new CircleGeometry(2.3, 24), matiere('chemin'))
  rond.rotation.x = -Math.PI / 2
  rond.position.set(place.x, 0.04, place.z)
  g.add(rond)

  const jeton = new Mesh(new BoxGeometry(1.7, 0.18, 6), matiere('bois'))
  jeton.position.set(port.x, -0.1, port.z + 1.6)
  jeton.castShadow = true
  g.add(jeton)

  const hasard = suite(42)
  const epis: Pose[] = []
  for (const cote of [-1, 1]) {
    for (let rang = 0; rang < 7; rang++) {
      for (let i = 0; i < 16; i++) epis.push({ x: cote * (3.6 + i * 0.27), y: 0.28, z: -9.6 + rang * 0.55, taille: 0.8 + hasard() * 0.4 })
    }
  }
  g.add(semer(new ConeGeometry(0.12, 0.6, 4), 'epi', epis))

  const maisons: Pose[] = [
    { x: -2.9, y: 0, z: -2.2, tour: 0.3 }, { x: 0, y: 0, z: -3.4 }, { x: 2.9, y: 0, z: -2.2, tour: -0.3 },
    { x: -4.9, y: 0, z: 0.6, tour: 1.4 }, { x: 4.9, y: 0, z: 0.6, tour: -1.4 },
  ]
  g.add(semer(new BoxGeometry(1.5, 1.1, 1.2), 'mur', maisons.map((m) => ({ ...m, y: 0.55 }))))
  g.add(semer(new ConeGeometry(1.25, 0.9, 4).rotateY(Math.PI / 4), 'toit-village', maisons.map((m) => ({ ...m, y: 1.55 }))))

  const arbres: Pose[] = []
  const roches: Pose[] = []
  for (let i = 0; i < 46; i++) {
    const angle = (i / 46) * Math.PI * 2
    if (Math.sin(angle) > 0.85) continue // laisse voir le port
    const loin = 15.2 + hasard() * 1.6
    const pose = { x: Math.cos(angle) * loin, y: 0, z: Math.sin(angle) * loin * 0.72, taille: 0.8 + hasard() * 0.6, tour: hasard() * 3 }
    if (hasard() < 0.72) arbres.push(pose)
    else roches.push({ ...pose, y: 0.1, taille: pose.taille * 0.5 })
  }
  g.add(semer(new CylinderGeometry(0.12, 0.17, 0.8, 5).translate(0, 0.4, 0), 'tronc', arbres))
  g.add(semer(new ConeGeometry(0.75, 2, 6).translate(0, 1.6, 0), 'feuillage', arbres))
  g.add(semer(new DodecahedronGeometry(0.8), 'roche', roches))
  return g
}

export function bateau(): Group {
  const b = new Group()
  const coque = new Mesh(new BoxGeometry(1.5, 0.6, 3.4), matiere('bois'))
  const mat = new Mesh(new CylinderGeometry(0.06, 0.06, 3.4, 5), matiere('porte'))
  mat.position.y = 1.7
  const voile = new Mesh(new ConeGeometry(1.25, 2.6, 3), matiere('mur'))
  voile.position.set(0, 2, 0.3)
  voile.scale.x = 0.15
  b.add(coque, mat, voile)
  b.traverse((o) => { o.castShadow = true })
  return b
}
