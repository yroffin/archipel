import { Box3, Color, Group, InstancedMesh, Matrix4, Mesh, MeshLambertMaterial, type Object3D, Raycaster, Sprite, Vector3 } from 'three'
import { beforeEach, expect, it, vi } from 'vitest'
import type { Genre, VueBatiment, VueTerrain } from '../api/contrat'
import { lireCatalogue } from './catalogue.essai'
import { fondre } from './fondre'
import { maquette, MODELES } from './maquettes'
import { NoeudBatiment, NoeudTerrain } from './noeud'
import { garnir, type Pose, SOMMET, Toits } from './toits'

vi.mock('./couleurs', () => ({ matiere: () => new MeshLambertMaterial(), couleur: () => new Color() }))

const ecrits: string[] = []
beforeEach(() => {
  ecrits.length = 0
  const toile = () => ({ getContext: () => ({ measureText: () => ({ width: 100 }), fillText: (t: string) => ecrits.push(t), strokeText() {}, clearRect() {} }) })
  vi.stubGlobal('document', { createElement: toile, documentElement: {} })
  vi.stubGlobal('getComputedStyle', () => ({ getPropertyValue: () => 'sans-serif' }))
})

const batiment = (genre: Genre, produits: string[], plus: Partial<VueBatiment> = {}): VueBatiment =>
  ({ id: `${genre} ${produits.join()}`, nom: 'Boutique du Marché', x: 0, z: 0, genre, produit: '', produits, niveau: 1, details: null, rayons: [], ...plus })
const noeud = (b: VueBatiment, teinte: 'joueur' | 'rival' = 'joueur') => {
  const n = new NoeudBatiment(b, teinte, false)
  n.montrer(b, false)
  return n
}
const GENRES = ['ferme', 'extraction', 'atelier', 'boutique'] as const

/** La place que prend chaque produit, à l'échelle et à l'endroit où il est posé. */
const boites = new Map<string, Box3>()
function boite({ produit, support, place }: Pose): Box3 {
  if (!boites.has(produit)) boites.set(produit, new Box3().setFromObject(maquette(produit, () => new MeshLambertMaterial()), true))
  support.updateWorldMatrix(true, false)
  return boites.get(produit)!.clone().applyMatrix4(new Matrix4().multiplyMatrices(support.matrixWorld, place))
}
const dessins = (toits: Toits) => toits.groupe.children as InstancedMesh[]
const montres = (toits: Toits) => Object.fromEntries(dessins(toits).map((m, i) => [i, m.count]))

it('pose autant de produits que de rayons, sans qu’ils se touchent', () => {
  const vendus = [...lireCatalogue().filter((p) => p.vente).map((p) => p.id), 'sans-maquette']
  for (const n of [1, 2, 3, 4]) {
    // Chacun passe par chaque place, à côté de chacun des autres.
    for (let i = 0; i < vendus.length; i++) for (let pas = 1; pas < vendus.length; pas++) {
      const poses = garnir(new Group(), { x: 0, y: 0, z: 0, taille: 1 }, Array.from({ length: n }, (_, k) => vendus[(i + k * pas) % vendus.length]!))
      expect(poses).toHaveLength(n)
      const places = poses.map(boite)
      for (const [k, a] of places.entries()) for (const b of places.slice(k + 1)) expect(a.intersectsBox(b), poses.map((p) => p.produit).join()).toBe(false)
    }
  }
})

it('pose les produits au-dessus de chaque bâtiment, et le repère au-dessus d’eux', () => {
  const details = { etat: 'marche', fait: 1, capacite: 1 } as VueBatiment['details']
  for (const genre of GENRES) for (const niveau of [1, 5]) {
    const n = noeud(batiment(genre, genre === 'boutique' ? ['pain', 'vin', 'frigo', 'manteau'] : ['raisin'], { niveau, details }))
    n.animer(0)
    const repere = n.groupe.children.find((o) => o instanceof Mesh && o.geometry.type === 'OctahedronGeometry')!
    expect(n.poses.length).toBe(genre === 'boutique' ? 4 : 1)
    for (const pose of n.poses) expect(new Box3().setFromObject(repere).min.y, `${genre} ${niveau}`).toBeGreaterThan(boite(pose).max.y)
  }
  for (const id of [...MODELES, 'sans-maquette']) expect(boite({ produit: id, support: new Group(), place: new Matrix4() }).max.y, id).toBeLessThan(SOMMET)
})

it('donne à chaque genre son socle et sa silhouette', () => {
  const formes = GENRES.map((g) => noeud(batiment(g, ['pain'])))
  const points = (n: NoeudBatiment, i: number) => (n.groupe.children[i] as Mesh).geometry.attributes.position!.count
  expect(new Set(formes.map((n) => points(n, 0))).size).toBe(4)
  const corps = formes.map((n) => (n.groupe.children[1]!.children[0] as Mesh).geometry.attributes.position!.count)
  expect(new Set(corps).size).toBe(4)
})

it('change les toits quand un bâtiment change de produit ou gagne un rayon', () => {
  const toits = new Toits(), ferme = noeud(batiment('ferme', ['ble'])), boutique = noeud(batiment('boutique', ['pain']))
  const montrer = () => toits.montrer([...ferme.poses, ...boutique.poses])
  montrer()
  const [ble, pain] = dessins(toits)
  expect(montres(toits)).toEqual({ 0: 1, 1: 1 })
  ferme.montrer(batiment('ferme', ['lait']), false)
  boutique.montrer(batiment('boutique', ['pain', 'vin']), false)
  montrer()
  expect(dessins(toits)).toHaveLength(3)
  expect(dessins(toits)).not.toContain(ble)
  expect(dessins(toits)).toContain(pain) // le pain n'est pas refait pour autant
  toits.liberer()
  expect(dessins(toits)).toHaveLength(0)
})

it('dessine une seule fois un produit que plusieurs bâtiments font, chacun à sa place', () => {
  const toits = new Toits(), noeuds = [-10, 0, 10].map((x) => noeud(batiment('atelier', ['pain'], { x })))
  toits.montrer(noeuds.flatMap((n) => n.poses))
  expect(montres(toits)).toEqual({ 0: 3 })
  const place = new Matrix4()
  expect([0, 1, 2].map((i) => { dessins(toits)[0]!.getMatrixAt(i, place); return new Vector3().setFromMatrixPosition(place).x })).toEqual([-10, 0, 10])
})

it('fait grandir les produits avec un bâtiment neuf', () => {
  const b = batiment('ferme', ['ble']), n = new NoeudBatiment(b, 'joueur', true), toits = new Toits(), place = new Matrix4()
  n.montrer(b, false)
  const taille = () => { toits.poser(); dessins(toits)[0]!.getMatrixAt(0, place); return place.elements[0]! }
  n.grandir(0.01)
  toits.montrer(n.poses)
  const avant = taille()
  while (n.grandit) n.grandir(0.1)
  expect(avant).toBeLessThan(0.2)
  expect(taille()).toBeCloseTo(n.poses[0]!.place.elements[0]! * 0.79)
})

it('montre un gisement à vendre par sa matière, et un autre terrain par sa barrière', () => {
  const terrain = (genre: Genre, produit: string) => new NoeudTerrain({ id: 't', nom: 'Puits des Genêts', x: 0, z: 0, genre, prix: 1, usages: [{ produit }] } as unknown as VueTerrain, false)
  const visibles = (n: NoeudTerrain) => n.groupe.children[1]!.children.filter((o) => o.visible).length
  const gisement = terrain('extraction', 'gaz')
  expect(gisement.poses.map((p) => p.produit)).toEqual(['gaz'])
  expect(visibles(gisement)).toBe(0)
  for (const genre of ['libre', 'ferme'] as const) {
    expect(terrain(genre, 'ble').poses).toEqual([])
    expect(visibles(terrain(genre, 'ble'))).toBe(1)
  }
})

it('écrit le nom entier, et cache celui d’un concurrent que l’on ne regarde pas', () => {
  const nous = noeud(batiment('boutique', ['pain'])), lui = noeud(batiment('boutique', ['pain']), 'rival')
  expect(ecrits).toContain('Boutique du Marché')
  const visible = (n: NoeudBatiment) => n.groupe.children.find((o) => o instanceof Sprite)!.visible
  for (const regarde of [true, false]) {
    nous.nommer(regarde)
    lui.nommer(regarde)
    expect([visible(nous), visible(lui)]).toEqual([true, regarde])
  }
})

it('se choisit aussi par ses produits', () => {
  const n = noeud(batiment('boutique', ['pain']))
  n.groupe.updateMatrixWorld(true)
  const haut = boite(n.poses[0]!).max.y - 0.1
  const touche = new Raycaster(new Vector3(0, haut, 20), new Vector3(0, 0, -1)).intersectObject(n.groupe.children[1]!, true)
  expect(touche.length).toBeGreaterThan(0)
})

it('fond une maquette en une seule forme, sans rien perdre, son verre en dernier', () => {
  const palette = (_: string, aspect = 'mat') => new MeshLambertMaterial({ transparent: aspect === 'verre', opacity: aspect === 'verre' ? 0.5 : 1, flatShading: aspect === 'facettes' })
  for (const id of ['ble', 'lithium', 'confiture', 'sans-maquette']) {
    const objet: Object3D = maquette(id, palette), forme = fondre(objet)
    forme.computeBoundingBox()
    let triangles = 0
    objet.traverse((o) => { if (o instanceof Mesh) triangles += (o.geometry.index ?? o.geometry.attributes.position!).count / 3 * (o instanceof InstancedMesh ? o.count : 1) })
    expect(forme.index!.count / 3, id).toBe(triangles)
    expect(new Box3().setFromObject(objet, true).expandByScalar(1e-4).containsBox(forme.boundingBox!), id).toBe(true)
    const teintes = forme.attributes.color!, index = forme.index!
    const opacites = Array.from({ length: index.count }, (_, i) => teintes.getW(index.getX(i)))
    expect(opacites, id).toEqual(opacites.toSorted((a, b) => b - a))
    expect(forme.userData.verre, id).toBe(id === 'confiture')
  }
})

it('tient une ville en moins de dessins que ses bâtiments n’avaient de pièces', () => {
  const toits = new Toits(), produits = [...MODELES]
  const noeuds = Array.from({ length: 36 }, (_, i) => noeud(batiment(GENRES[i % 4]!, produits.slice(i % 8, i % 8 + (i % 4 === 3 ? 4 : 1)))))
  toits.montrer(noeuds.flatMap((n) => n.poses))
  let total = dessins(toits).length
  for (const n of noeuds) n.groupe.traverseVisible((o) => { if (o instanceof Mesh || o instanceof Sprite) total++ })
  expect(total / noeuds.length).toBeLessThan(6)
  expect(dessins(toits).length).toBeLessThanOrEqual(new Set(noeuds.flatMap((n) => n.poses.map((p) => p.produit))).size)
})
