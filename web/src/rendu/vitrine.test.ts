import { type BufferGeometry, Color, Mesh, MeshBasicMaterial, MeshLambertMaterial, type Object3D, RingGeometry, type Scene, Sprite, type Texture } from 'three'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Etat, VueZone } from '../api/contrat'
import { Arpentage, type Lieu } from '../ecrans/arpenter'
import { lireCatalogue } from './catalogue.essai'
import type { Projet } from './chantier'
import { maquette, MODELES } from './maquettes'
import type { NoeudAPoser } from './noeud'
import { chaine, ranger } from './rangement'
import { cleLien, Vitrine } from './vitrine'
import { Vue } from './vue'

/** Trois couleurs suffisent : celles d'un anneau. Le reste est blanc. */
const TEINTES: Readonly<Record<string, readonly [number, number, number]>> = vi.hoisted(() => ({ marche: [0, 1, 0], manque: [1, 0, 0], arret: [0, 0, 1] }))
vi.mock('./couleurs', () => ({ matiere: () => new MeshLambertMaterial(), couleur: (nom: string) => new Color(...TEINTES[nom] ?? [1, 1, 1]) }))

/** Le rendu n'a pas d'écran ici. Il compte ce qui tourne, et ce qu'il a reçu sans qu'on l'ait encore libéré. */
const carte = vi.hoisted(() => ({ actives: new Set<object>(), contextes: 0, gardes: new Set<object>(), scene: null as Scene | null, boucles: new Map<object, (t: number) => void>() }))
vi.mock('three', async (importer) => {
  const trois = await importer<typeof import('three')>()
  class WebGLRenderer {
    readonly shadowMap = {}
    readonly domElement: unknown
    constructor({ canvas }: { canvas: unknown }) { this.domElement = canvas; carte.contextes++ }
    setPixelRatio() {}
    setSize() {}
    setAnimationLoop(boucle: ((t: number) => void) | null) {
      if (boucle) { carte.actives.add(this); carte.boucles.set(this, boucle) } else { carte.actives.delete(this); carte.boucles.delete(this) }
    }
    render(scene: Scene) {
      carte.scene = scene
      const garder = (o: BufferGeometry | Texture | MeshLambertMaterial) => {
        if (carte.gardes.has(o)) return
        carte.gardes.add(o)
        ;(o as Texture).addEventListener('dispose', () => carte.gardes.delete(o))
      }
      scene.traverse((o: Object3D) => {
        if (!(o instanceof trois.Mesh)) return
        for (const g of [o.geometry, o.material, o.material.map, o instanceof trois.InstancedMesh ? o : null]) if (g) garder(g)
      })
    }
    dispose() { this.setAnimationLoop(null) }
    forceContextLoss() { carte.contextes-- }
  }
  return { ...trois, WebGLRenderer }
})

/** Ce que la vitrine demande à la page, et rien de plus. */
class Element extends EventTarget {
  readonly style: Record<string, string> = {}
  readonly dataset: Record<string, string> = {}
  readonly enfants = new Set<Element>()
  readonly clientWidth: number
  readonly clientHeight: number
  offsetWidth = 0
  offsetHeight = 0
  hidden = false
  width = 0
  height = 0
  parent: Element | null = null
  constructor(large = 1280, haut = 720) { super(); this.clientWidth = large; this.clientHeight = haut }
  get ownerDocument() { return globalThis.document }
  getRootNode() { return globalThis.document }
  setPointerCapture() {}
  releasePointerCapture() {}
  append(e: Element) { this.enfants.add(e); e.parent = this }
  remove() { this.parent?.enfants.delete(this) }
  getBoundingClientRect() { return { left: 0, top: 0, right: this.clientWidth, bottom: this.clientHeight, width: this.clientWidth, height: this.clientHeight } }
  getContext() { return { measureText: () => ({ width: 100 }), fillText() {}, strokeText() {}, clearRect() {} } }
  querySelectorAll(question: string) { return [...this.enfants].filter((e) => question.slice(6, -1) in e.dataset) }
}

const tous = lireCatalogue('\n  - id: tarte\n    nom: Tarte\n    travail: 1\n    recette:\n      - { produit: ble, quantite: 1 }\n    prix_reference: 4\n    besoin: 2\n    clients: prix\n')

const toutes = ranger(tous)

beforeEach(() => {
  carte.gardes.clear()
  vi.stubGlobal('document', Object.assign(new EventTarget(), { createElement: () => new Element(), documentElement: {} }))
  vi.stubGlobal('getComputedStyle', () => ({ getPropertyValue: () => 'sans-serif' }))
  vi.stubGlobal('devicePixelRatio', 1)
  vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} })
})

/** Un écran, la partie que les panneaux laissent, et la taille des textes mesurée dans un navigateur : par lettre, puis le bord. */
interface Ecran { taille: [number, number]; libre: [number, number]; lettre: number; bord: number; haut: number; pastille: [number, number] }
const BUREAU: Ecran = { taille: [1280, 720], libre: [904, 556], lettre: 8, bord: 22, haut: 41, pastille: [30, 20] }
const TELEPHONE: Ecran = { taille: [390, 844], libre: [382, 200], lettre: 5, bord: 8, haut: 16, pastille: [20, 14] }

function ouvrir(ecran = BUREAU, produits = tous, places = toutes) {
  const scene = new Element(...ecran.taille), etiquettes = new Element(), libre = new Element(...ecran.libre)
  const noter = (sorte: string, cle: string) => { const e = new Element(); e.dataset[sorte] = cle; etiquettes.append(e); return e }
  const noms = new Map(produits.map((p) => [p.id, noter('ancre', p.id)]))
  const quantites = new Map(produits.flatMap((p) => p.recette.map((i) => [cleLien(i.produit, p.id), noter('lien', cleLien(i.produit, p.id))] as const)))
  for (const p of produits) Object.assign(noms.get(p.id)!, { offsetWidth: Math.max(p.nom.length, ecran === BUREAU ? 7 : 0) * ecran.lettre + ecran.bord, offsetHeight: ecran.haut })
  for (const q of quantites.values()) Object.assign(q, { offsetWidth: ecran.pastille[0], offsetHeight: ecran.pastille[1] })
  const cadre = { scene, etiquettes, libre } as unknown as ConstructorParameters<typeof Vitrine>[0]
  return { scene, noms, quantites, vitrine: new Vitrine(cadre, produits, places, () => {}) }
}
const dessiner = () => { for (const boucle of carte.boucles.values()) boucle(16) }

it('ouvre et ferme vingt fois : une seule scène active, et rien ne reste', () => {
  const toile = new Element()
  const vue = new Vue(toile as unknown as HTMLCanvasElement, () => {})
  const contextes = carte.contextes
  dessiner()
  const avant = new Set(carte.gardes)
  for (let i = 0; i < 20; i++) {
    vue.arreter()
    const { scene, vitrine } = ouvrir()
    vitrine.montrer(['ble'], null)
    dessiner()
    vitrine.montrer(['ble'], 'carafe')
    dessiner()
    expect(carte.actives.size).toBe(1)
    expect(carte.contextes).toBe(contextes + 1)
    expect(carte.gardes.size).toBeGreaterThan(avant.size + 100) // sinon l'essai ne prouve rien
    vitrine.liberer()
    expect(scene.enfants.size).toBe(0)
    vue.reprendre()
    dessiner()
    expect(carte.actives.size).toBe(1)
  }
  expect(carte.contextes).toBe(contextes)
  expect(carte.gardes).toEqual(avant)
  vue.liberer()
  expect(carte.actives.size).toBe(0)
}, 30_000) // vingt fois toutes les maquettes : plusieurs secondes sur une machine chargée

it('montre le nom d’un concurrent sous la souris, ou s’il est choisi, et toujours celui du joueur', () => {
  const toile = new Element()
  const vue = new Vue(toile as unknown as HTMLCanvasElement, () => {})
  const batiment = (id: string, x: number) => ({ id, nom: id, x, z: 0, genre: 'boutique', produits: ['pain'], niveau: 1, details: null, rayons: [] })
  const etat = {
    partie: 'p', ville: 'v', niveaux: 2, vitesse: 0, finie: false, fond: [], relief: null, cadre: { x: 0, z: 0, rayon: 12 }, villes: [], liens: [], terrains: [],
    maisons: [{ teinte: 'rival', faillite: false, batiments: [batiment('lui', 0)] }, { teinte: 'joueur', faillite: false, batiments: [batiment('nous', 9)] }],
  } as unknown as Etat
  const souris = (type: string, clientX: number, clientY: number) => {
    toile.dispatchEvent(Object.assign(new Event(type), { clientX, clientY, pointerType: 'mouse', pointerId: 1, button: 0 }))
    dessiner()
  }
  const noms = () => {
    const vus: string[] = []
    carte.scene!.traverse((o) => { if (o instanceof Sprite && o.visible) vus.push(o.parent!.userData.noeud as string) })
    return vus
  }
  vue.montrer(etat, null)
  dessiner()
  expect(noms()).toEqual(['nous'])
  souris('pointermove', 640, 340) // le milieu de l'écran, où est le concurrent
  expect(noms()).toEqual(['lui', 'nous'])
  vue.montrer(etat, null) // une journée passe
  expect(noms()).toEqual(['lui', 'nous'])
  souris('pointermove', 640, 20)
  expect(noms()).toEqual(['nous'])
  souris('pointermove', 640, 340)
  souris('pointerleave', 0, 0)
  expect(noms()).toEqual(['nous'])
  vue.montrer(etat, 'lui')
  expect(noms()).toEqual(['lui', 'nous'])
  vue.liberer()
})

it('promène un bâtiment à poser, et son anneau est rouge avant le clic là où l’on ne peut pas construire', async () => {
  const toile = new Element(), choisis: (string | null)[] = []
  const vue = new Vue(toile as unknown as HTMLCanvasElement, (id) => choisis.push(id))
  const etat = { partie: 'p', ville: 'v', niveaux: 2, vitesse: 0, finie: false, fond: [], relief: null, cadre: { x: 0, z: 0, rayon: 33 }, villes: [], liens: [], terrains: [], maisons: [] } as unknown as Etat
  const zones: VueZone[] = [{ nom: 'centre', rayon: 12, prix: 360000, genres: ['boutique'], distance: 1 }, { nom: 'faubourgs', rayon: 20, prix: 240000, genres: ['boutique', 'atelier'], distance: 2 }]
  const gestes = (type: string, clientX: number, clientY: number, pointerType = 'mouse') => {
    toile.dispatchEvent(Object.assign(new Event(type), { clientX, clientY, pointerType, pointerId: 1, button: 0 }))
    dessiner()
  }
  const clic = (x: number, y: number, sorte = 'mouse') => { gestes('pointerdown', x, y, sorte); gestes('pointerup', x, y, sorte) }
  const anneau = () => {
    let vu = null as NoeudAPoser['anneau'] | null
    carte.scene!.traverseVisible((o) => { if (o instanceof Mesh && o.material instanceof MeshBasicMaterial && o.geometry instanceof RingGeometry && o.geometry.parameters.innerRadius === 2.8) vu = o as NoeudAPoser['anneau'] })
    return vu && { couleur: vu.material.color.toArray(), ...vu.parent!.position }
  }
  // Le serveur ne veut rien à gauche.
  const construits: Lieu[] = []
  const arpentage = new Arpentage({
    lire: ({ x }) => Promise.resolve({ refus: x < 0 ? 'c’est trop près' : '', zone: 'centre', prix: 360000, distance: 1, devis: { remplissage: 0, attente: 0, risque: false } }),
    dire: (v) => vue.juger(v), construire: (lieu) => construits.push(lieu),
  })
  const projet: Projet = { genre: 'boutique', produits: ['pain'], zones, viser: (x, z) => arpentage.viser(x, z), construire: () => arpentage.cliquer() }
  const reponse = async () => { await new Promise((r) => setTimeout(r)); dessiner() }

  vue.montrer(etat, null)
  dessiner()
  vue.placer(projet)
  dessiner()
  vue.placer(null)
  const avant = new Set(carte.gardes) // les socles, que tous les bâtiments partagent
  vue.placer(projet)
  dessiner()
  expect(anneau()).toBeNull() // la souris n'est pas encore venue
  gestes('pointermove', 500, 340)
  expect(anneau()).toMatchObject({ couleur: TEINTES.arret })
  await reponse()
  expect(anneau()).toMatchObject({ couleur: TEINTES.manque })
  expect(anneau()!.x).toBeLessThan(-1)
  clic(500, 340)
  await reponse()
  expect(construits).toEqual([])
  gestes('pointermove', 780, 340)
  await reponse()
  expect(anneau()).toMatchObject({ couleur: TEINTES.marche })
  clic(780, 340)
  await reponse()
  expect(construits).toHaveLength(1)
  expect(construits[0]!.x).toBeCloseTo(anneau()!.x, 1)

  // D'autres produits gardent la place. Un doigt l'amène d'abord, puis le touche.
  const ici = anneau()!.x
  vue.placer({ ...projet, produits: ['pain', 'fromage'] })
  dessiner()
  expect(anneau()!.x).toBe(ici)
  clic(840, 380, 'touch')
  await reponse()
  expect(construits).toHaveLength(1)
  clic(842, 380, 'touch')
  await reponse()
  expect(construits).toHaveLength(2)
  // Les flèches aussi, puis Entrée.
  const loin = anneau()!.x
  for (const key of ['ArrowRight', 'Enter']) toile.dispatchEvent(Object.assign(new Event('keydown'), { key }))
  await reponse()
  expect(construits[2]!.x).toBeCloseTo(loin + 1, 1)

  expect(choisis).toEqual([]) // rien ne s'est choisi pendant ce temps
  vue.placer(null)
  dessiner()
  expect(anneau()).toBeNull()
  expect([...carte.gardes].filter((g) => !avant.has(g) && !(g instanceof MeshLambertMaterial))).toHaveLength(0) // ici chaque matière est neuve
  clic(780, 340)
  expect(choisis).toEqual([null])
  vue.liberer()
})

it('pose chaque nom et chaque quantité dans l’écran, un produit ajouté au catalogue compris', () => {
  const { noms, quantites, vitrine } = ouvrir()
  vitrine.montrer([], null)
  dessiner()
  for (const [cle, { style }] of [...noms, ...quantites]) {
    const [, x, y] = style.transform?.match(/^translate\((-?[\d.]+)px, (-?[\d.]+)px\)/)?.map(Number) ?? []
    expect(x, cle).toBeGreaterThan(20)
    expect(x, cle).toBeLessThan(1260)
    expect(y, cle).toBeGreaterThan(20)
    expect(y, cle).toBeLessThan(700)
  }
  expect(noms.get('tarte')!.style.transform).toBeTruthy()
  expect(quantites.get(cleLien('ble', 'tarte'))!.style.transform).toBeTruthy()
  vitrine.liberer()
})

it.each([['un bureau', BUREAU], ['un téléphone', TELEPHONE], ['un téléphone court', { ...TELEPHONE, taille: [390, 568], libre: [382, 100] } as Ecran]])('ne laisse aucun nom ni aucune quantité en couvrir un autre, sur %s', (_, ecran) => {
  const { noms, quantites, vitrine } = ouvrir(ecran)
  const place = (e: Element) => {
    const [x, y] = e.style.transform!.match(/-?[\d.]+/g)!.map(Number)
    return { x: x!, y: y!, l: e.offsetWidth, h: e.offsetHeight }
  }
  const couvre = (a: Element, b: Element) => {
    const p = place(a), q = place(b)
    return Math.abs(p.x - q.x) < (p.l + q.l) / 2 && Math.abs(p.y - q.y) < (p.h + q.h) / 2
  }
  let montrees = 0
  for (const { id } of tous) {
    const eclaires = chaine(tous, id)
    for (const [cle, q] of quantites) q.hidden = !eclaires.has(cle.split(' ')[1]!)
    vitrine.montrer([], id)
    dessiner()
    const textes = [...noms, ...[...quantites].filter(([, q]) => !q.hidden && q.style.visibility !== 'hidden')]
    montrees += textes.length - noms.size
    for (const [i, [un, a]] of textes.entries()) for (const [deux, b] of textes.slice(i + 1)) expect(couvre(a, b), `${id} : ${un} et ${deux}`).toBe(false)
  }
  expect(montrees).toBeGreaterThan(10) // elles ne se sont pas toutes cachées
  vitrine.liberer()
})

it.each([
  ['deux rangs', tous.filter((p) => !['radio', 'telephone', 'frigo', 'velo', 'voiture'].includes(p.id)), 2],
  ['trois rangs', tous, 3],
] as const)('laisse voir les maquettes de chaque rang, tout en haut, sur %s', (_, produits, rangs) => {
  const places = ranger(produits), { noms, vitrine } = ouvrir(BUREAU, produits, places)
  vitrine.montrer([], null)
  dessiner()
  const y = (id: string) => Number(noms.get(id)!.style.transform!.match(/-?[\d.]+/g)![1])
  const rang = (r: number) => [...places].filter(([, p]) => p.gradin === 2 && p.rang === r).map(([id]) => y(id))
  expect(rang(rangs - 1)).not.toHaveLength(0)
  expect(rang(rangs)).toHaveLength(0)
  // Les noms du fond passent au-dessus : entre eux et la rangée d'avant, il reste la hauteur des maquettes des deux rangs.
  expect(Math.min(...rang(rangs - 2)) - Math.max(...rang(rangs - 1))).toBeGreaterThan(BUREAU.haut + 60)
  // Devant, entre deux rangées de noms, il reste celle d'un rang.
  if (rangs === 3) expect(Math.min(...rang(0)) - Math.max(...rang(1))).toBeGreaterThan(BUREAU.haut + 30)
  vitrine.liberer()
})

it('ne redessine que si quelque chose a changé', () => {
  const { noms, vitrine } = ouvrir()
  vitrine.montrer(['ble'], 'pain')
  dessiner()
  const nom = noms.get('ble')!.style
  nom.transform = 'ici'
  vitrine.montrer(['ble'], 'pain') // une journée passe
  dessiner()
  expect(nom.transform).toBe('ici')
  vitrine.montrer(['ble', 'pain'], 'pain')
  dessiner()
  expect(nom.transform).not.toBe('ici')
  vitrine.liberer()
})

it('a une maquette pour chaque produit du jeu, et une caisse pour les autres', () => {
  const couleurs: string[] = []
  const pieces = (id: string) => {
    couleurs.length = 0
    let n = 0
    maquette(id, (nom) => { couleurs.push(nom); return new MeshLambertMaterial() }).traverse((o) => { if (o instanceof Mesh) n++ })
    return n
  }
  for (const { id } of lireCatalogue()) {
    expect(MODELES.has(id), id).toBe(true)
    expect(pieces(id), id).toBeGreaterThan(1)
  }
  for (const id of ['tarte', 'constructor']) {
    expect(MODELES.has(id)).toBe(false)
    expect(pieces(id)).toBeGreaterThan(1)
    expect(couleurs).toContain('bois')
  }
})
