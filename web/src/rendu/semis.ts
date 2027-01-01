import type { Etat } from '../api/contrat'

/** Ce qui se répète dans le décor d'une ville. Chaque sorte est un seul maillage dans decor.ts. */
export const SORTES = ['rue', 'maison', 'toit', 'tronc', 'feuillage', 'sapin', 'haie', 'champ-mur', 'champ-vert', 'champ-terre'] as const
export type Sorte = typeof SORTES[number]

/** Un objet posé : sa place, son angle, puis sa largeur, sa hauteur et sa profondeur. */
export interface Pose { readonly x: number; readonly y: number; readonly z: number; readonly angle: number; readonly l: number; readonly h: number; readonly p: number }
export type Semis = Readonly<Record<Sorte, readonly Pose[]>>

interface Point { readonly x: number; readonly z: number }
/** Ce que le décor doit laisser voir. */
export interface Plateau {
  readonly ville: string
  readonly centre: Point
  readonly rayon: number
  readonly noeuds: readonly Point[]
  readonly fermes: readonly Point[]
  readonly liens: readonly (readonly [Point, Point])[]
}

/** La place d'un nœud avec son socle, et celle de son nom, devant lui. */
const SOCLE = 2.5
const NOM = { devant: 3.3, large: 2.7, profond: 0.8 }
/** Le plat s'arrête au bord du plateau, les collines à LOIN fois son rayon. */
export const LOIN = 3.2
const SOL = -0.2

/** Ce qu'il faut voir de la ville, tiré de l'état ; rien hors d'une ville. Un terrain à vendre compte comme un bâtiment, mais n'est pas encore une ferme. */
export function plateau({ ville, cadre, villes, maisons, terrains, liens }: Etat): Plateau | null {
  if (!ville) return null
  const batiments = maisons.flatMap((m) => m.batiments)
  const ou = new Map<string, Point>([...villes, ...batiments].map((n) => [n.id, n]))
  return {
    ville, centre: cadre, rayon: cadre.rayon,
    noeuds: [...villes, ...batiments, ...terrains],
    fermes: batiments.filter((b) => b.genre === 'ferme'),
    liens: liens.flatMap(({ de, a }) => { const d = ou.get(de), f = ou.get(a); return d && f ? [[d, f] as const] : [] }),
  }
}

/** Un hasard qui redonne la même suite pour le même texte : une ville garde son décor. */
export function hasard(texte: string): () => number {
  let g = 2166136261
  for (let i = 0; i < texte.length; i++) g = Math.imul(g ^ texte.charCodeAt(i), 16777619)
  return () => {
    g = (g + 0x6d2b79f5) | 0
    let t = Math.imul(g ^ (g >>> 15), 1 | g)
    t = (t + Math.imul(t ^ (t >>> 7), 61 | t)) ^ t
    return ((t ^ (t >>> 14)) >>> 0) / 2 ** 32
  }
}

const doux = (part: number) => { const t = Math.min(1, Math.max(0, part)); return t * t * (3 - 2 * t) }

/** La hauteur du sol : plat là où l'on joue, des collines autour, puis plus rien. */
export function collines({ ville, centre, rayon }: Plateau): (x: number, z: number) => number {
  const r = hasard(`collines ${ville}`)
  const ondes = Array.from({ length: 5 }, (_, i) => {
    const sens = r() * Math.PI * 2, pas = (i < 2 ? 0.05 : 0.11) * (0.8 + r() * 0.5)
    return { x: Math.cos(sens) * pas, z: Math.sin(sens) * pas, phase: r() * Math.PI * 2, fort: i < 2 ? 1 : 0.45 }
  })
  return (x, z) => {
    const loin = Math.hypot(x - centre.x, z - centre.z) / rayon
    if (loin <= 1) return SOL
    const bosses = ondes.reduce((total, o) => total + o.fort * Math.sin(o.x * x + o.z * z + o.phase), 0)
    return SOL + Math.max(0, 3 + 1.9 * bosses) * doux((loin - 1) / 0.7) * doux((LOIN - loin) / 0.9)
  }
}

const ecart = (a: Point, b: Point) => Math.hypot(a.x - b.x, a.z - b.z)
/** La distance d'un point à un morceau de droite. */
export function aCote(p: Point, [a, b]: readonly [Point, Point]): number {
  const dx = b.x - a.x, dz = b.z - a.z
  const t = Math.min(1, Math.max(0, ((p.x - a.x) * dx + (p.z - a.z) * dz) / Math.max(1e-9, dx * dx + dz * dz)))
  return Math.hypot(p.x - a.x - t * dx, p.z - a.z - t * dz)
}

/**
 * Place tout le décor. Les candidats ne dépendent que de la ville : un bâtiment de plus en retire, mais ne déplace rien.
 * Un tirage se fait donc toujours, même pour un candidat refusé.
 */
export function semer(vue: Plateau): Semis {
  const { ville, centre, rayon, noeuds, fermes, liens } = vue
  const semis = Object.fromEntries(SORTES.map((s) => [s, [] as Pose[]])) as Record<Sorte, Pose[]>
  const sol = collines(vue)
  const poser = (sorte: Sorte, x: number, z: number, angle: number, l: number, h: number, p: number, y = sol(x, z)) => semis[sorte].push({ x, y, z, angle, l, h, p })
  const coeur = noeuds[0] ?? centre

  // Les rues : deux boulevards autour du centre, des ruelles entre eux, et un chemin sous chaque lien.
  const rues: (readonly [Point, Point])[] = []
  const tracer = (a: Point, b: Point, large: number, y: number) => {
    poser('rue', (a.x + b.x) / 2, (a.z + b.z) / 2, Math.atan2(a.z - b.z, b.x - a.x), ecart(a, b) + large * 0.3, 1, large, y)
    rues.push([a, b])
  }
  const autour = (r: number, angle: number): Point => ({ x: coeur.x + Math.cos(angle) * r, z: coeur.z + Math.sin(angle) * r })
  const r1 = 5.2, r2 = Math.min(12.4, rayon * 0.6)
  for (const [r, large, n] of [[r1, 0.8, 32], [r2, 0.9, 56]] as const) {
    for (let i = 0; i < n; i++) tracer(autour(r, i / n * Math.PI * 2), autour(r, (i + 1) / n * Math.PI * 2), large, SOL + 0.025)
  }
  const auHasard = hasard(`rues ${ville}`)
  for (let i = 0; i < 9; i++) {
    const angle = (i + auHasard() * 0.6) / 9 * Math.PI * 2
    tracer(autour(r1, angle), autour(r2, angle + 0.12), 0.45, SOL + 0.02)
  }
  for (const [a, b] of liens) tracer(a, b, 0.7, SOL + 0.03)

  // Les champs, derrière chaque ferme et à côté d'elle. Une ferme garde les siens, quoi qu'on construise ailleurs.
  const champs: Point[] = []
  const COTE = 3.6
  for (const f of fermes) {
    const r = hasard(`champs ${ville} ${f.x.toFixed(2)} ${f.z.toFixed(2)}`)
    const sens = Math.atan2(f.z - coeur.z, f.x - coeur.x)
    for (const [devant, cote] of [[4.7, -2], [4.7, 2], [0.6, -4.9], [0.6, 4.9], [8.6, 0]] as const) {
      const x = f.x + Math.cos(sens) * devant - Math.sin(sens) * cote, z = f.z + Math.sin(sens) * devant + Math.cos(sens) * cote
      const sorte = (['champ-mur', 'champ-mur', 'champ-vert', 'champ-terre'] as const)[Math.floor(r() * 4)]!
      const haut = sorte === 'champ-terre' ? 0.1 : sorte === 'champ-vert' ? 0.2 : 0.32
      if (ecart({ x, z }, centre) + COTE * 0.7 > rayon) continue // pas sur une pente
      if (noeuds.some((n) => ecart(n, { x, z }) < SOCLE + COTE * 0.72)) continue
      // Entre deux fermes voisines, chacune garde son côté.
      if (fermes.some((g) => g !== f && (ecart(g, { x, z }) ** 2 - ecart(f, { x, z }) ** 2) / (2 * ecart(f, g)) < COTE * 0.72)) continue
      if ([...liens, ...rues].some((l) => aCote({ x, z }, l) < COTE * 0.75)) continue
      champs.push({ x, z })
      poser(sorte, x, z, -sens, COTE, haut, COTE)
      if (r() < 0.6) poser('haie', x + Math.cos(sens) * COTE * 0.53, z + Math.sin(sens) * COTE * 0.53, -sens, 0.24, 0.4, COTE)
    }
  }

  const libre = (p: Point, large: number): boolean =>
    !noeuds.some((n) => ecart(n, p) < SOCLE + large || (Math.abs(p.x - n.x) < NOM.large + large && Math.abs(p.z - n.z - NOM.devant) < NOM.profond + large))
    && !liens.some((l) => aCote(p, l) < 0.5 + large)
    && !rues.some((l) => aCote(p, l) < 0.45 + large)
    && !champs.some((c) => ecart(c, p) < COTE * 0.72 + large)

  // Les maisons, serrées au centre.
  const r = hasard(`maisons ${ville}`)
  const maisons: Point[] = []
  for (let i = 0; i < 1400; i++) {
    const p = autour(3.5 + (r2 + 3.5) * r() ** 0.7, r() * Math.PI * 2)
    const l = 0.75 + r() * 0.5, h = 0.4 + r() * 0.4, large = 0.7 + r() * 0.3
    const angle = Math.atan2(coeur.x - p.x, coeur.z - p.z) + (r() < 0.3 ? Math.PI / 2 : 0)
    if (maisons.some((m) => ecart(m, p) < 1.2)) continue // entre candidats, avant de savoir s'ils sont libres : rien ne bougera
    maisons.push(p)
    if (!libre(p, 0.45)) continue
    poser('maison', p.x, p.z, angle, l, h, large)
    poser('toit', p.x, p.z, angle, l * 1.12, 0.42, large * 1.15, SOL + h)
  }

  const arbre = (x: number, z: number, taille: number, sapin: boolean) => {
    const y = sol(x, z)
    poser('tronc', x, z, 0, 0.16 * taille, 0.5 * taille, 0.16 * taille, y)
    if (sapin) poser('sapin', x, z, taille * 9, 0.9 * taille, 1.7 * taille, 0.9 * taille, y + 0.3 * taille)
    else poser('feuillage', x, z, taille * 9, 1.1 * taille, 1.1 * taille, 1.1 * taille, y + 0.85 * taille)
  }
  // Les arbres du plat, par bouquets, et les bois des collines.
  const a = hasard(`arbres ${ville}`)
  for (let i = 0; i < 70; i++) {
    const bouquet = autour(6 + (rayon - 6) * Math.sqrt(a()), a() * Math.PI * 2)
    for (let j = 0; j < 4; j++) {
      const p = { x: bouquet.x + (a() - 0.5) * 3, z: bouquet.z + (a() - 0.5) * 3 }, taille = 0.55 + a() * 0.4, sapin = a() < 0.2
      if (!maisons.some((m) => ecart(m, p) < 1.1) && libre(p, 0.45 * taille)) arbre(p.x, p.z, taille, sapin)
    }
  }
  const b = hasard(`bois ${ville}`)
  for (let i = 0; i < 120; i++) {
    const loin = 1.06 + (LOIN * 0.72 - 1.06) * b(), sens = b() * Math.PI * 2, sapins = b() < 0.45
    for (let j = 0; j < 12; j++) {
      const x = centre.x + Math.cos(sens) * loin * rayon + (b() - 0.5) * 8, z = centre.z + Math.sin(sens) * loin * rayon + (b() - 0.5) * 8, taille = 0.9 + b() * 0.9
      if (ecart({ x, z }, centre) > rayon * 1.02) arbre(x, z, taille, sapins)
    }
  }
  return semis
}
