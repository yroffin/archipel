import { type BufferGeometry, Color, Mesh, MeshLambertMaterial, type Object3D, type Scene, type Texture } from 'three'
import { beforeEach, expect, it, vi } from 'vitest'
import { lireCatalogue } from './catalogue.essai'
import { maquette, MODELES } from './maquettes'
import { ranger } from './rangement'
import { cleLien, Vitrine } from './vitrine'
import { Vue } from './vue'

vi.mock('./couleurs', () => ({ matiere: () => new MeshLambertMaterial(), couleur: () => new Color() }))

/** Le rendu n'a pas d'écran ici. Il compte ce qui tourne, et ce qu'il a reçu sans qu'on l'ait encore libéré. */
const carte = vi.hoisted(() => ({ actives: new Set<object>(), contextes: 0, gardes: new Set<object>(), boucles: new Map<object, (t: number) => void>() }))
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
  readonly clientWidth = 1280
  readonly clientHeight = 720
  width = 0
  height = 0
  parent: Element | null = null
  get ownerDocument() { return globalThis.document }
  getRootNode() { return globalThis.document }
  append(e: Element) { this.enfants.add(e); e.parent = this }
  remove() { this.parent?.enfants.delete(this) }
  getBoundingClientRect() { return { left: 0, top: 0, right: 1280, bottom: 720, width: 1280, height: 720 } }
  getContext() { return { measureText: () => ({ width: 100 }), fillText() {}, strokeText() {}, clearRect() {} } }
  querySelectorAll(question: string) { return [...this.enfants].filter((e) => question.slice(6, -1) in e.dataset) }
}

const produits = lireCatalogue('\n  - id: tarte\n    nom: Tarte\n    travail: 1\n    recette:\n      - { produit: ble, quantite: 1 }\n    prix_reference: 4\n    besoin: 2\n    clients: prix\n')

beforeEach(() => {
  carte.gardes.clear()
  vi.stubGlobal('document', Object.assign(new EventTarget(), { createElement: () => new Element(), documentElement: {} }))
  vi.stubGlobal('getComputedStyle', () => ({ getPropertyValue: () => 'sans-serif' }))
  vi.stubGlobal('devicePixelRatio', 1)
  vi.stubGlobal('ResizeObserver', class { observe() {} disconnect() {} })
})

function ouvrir() {
  const scene = new Element(), etiquettes = new Element(), libre = new Element()
  const noter = (sorte: string, cle: string) => { const e = new Element(); e.dataset[sorte] = cle; etiquettes.append(e); return e }
  const noms = new Map(produits.map((p) => [p.id, noter('ancre', p.id)]))
  const quantites = new Map(produits.flatMap((p) => p.recette.map((i) => [cleLien(i.produit, p.id), noter('lien', cleLien(i.produit, p.id))] as const)))
  const cadre = { scene, etiquettes, libre } as unknown as ConstructorParameters<typeof Vitrine>[0]
  return { scene, noms, quantites, vitrine: new Vitrine(cadre, produits, ranger(produits), () => {}) }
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
