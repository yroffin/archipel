import { InstancedMesh, MeshLambertMaterial, Color } from 'three'
import { expect, it, vi } from 'vitest'
import type { Etat } from '../api/contrat'
import { Decor } from './decor'
import { aCote, collines, plateau, type Plateau, type Pose, semer, type Semis, SORTES } from './semis'

vi.mock('./couleurs', () => ({ matiere: () => new MeshLambertMaterial(), couleur: () => new Color() }))

/** Une ville comme celles de la France : des chaînes en rayons. Les dernières sont des terrains à vendre. */
function ville(nom: string, chaines: number, aVendre: number, combien = chaines): Plateau {
  const noeuds = [{ x: 0, z: 0 }], fermes: Plateau['noeuds'][number][] = [], liens: [Plateau['centre'], Plateau['centre']][] = []
  for (let i = 0; i < combien; i++) {
    const angle = Math.PI / 2 + i / chaines * Math.PI * 2
    const [b, a, f] = [8.9, 15.9, 22.9].map((r) => ({ x: Math.cos(angle) * r, z: Math.sin(angle) * r })) as [Plateau['centre'], Plateau['centre'], Plateau['centre']]
    noeuds.push(b, a, f)
    if (i >= combien - aVendre) continue
    fermes.push(f)
    liens.push([f, a], [a, b], [b, noeuds[0]!])
  }
  return { ville: nom, centre: { x: 0, z: 0 }, rayon: 35, noeuds, fermes, liens }
}
const dresses = (s: Semis) => (['maison', 'tronc', 'haie'] as const).flatMap((k) => s[k])
const champs = (s: Semis) => (['champ-mur', 'champ-vert', 'champ-terre'] as const).flatMap((k) => s[k])
const absents = (de: readonly Pose[], dans: readonly Pose[]) => { const la = new Set(dans.map((p) => JSON.stringify(p))); return de.filter((p) => !la.has(JSON.stringify(p))) }
const tours = ville('tours', 10, 3)

it('est toujours le même dans une ville, et jamais celui d’une autre', () => {
  expect(semer(tours)).toEqual(semer(ville('tours', 10, 3)))
  expect(semer(tours).maison).not.toEqual(semer(ville('paris', 10, 3)).maison)
  expect(semer(tours).maison.length).toBeGreaterThan(50)
})

it.each(['tours', 'paris', 'brest'])('ne recouvre ni bâtiment, ni terrain, ni lien, ni nom à %s', (nom) => {
  const v = ville(nom, 10, 3), semis = semer(v)
  const poses = [...dresses(semis), ...champs(semis)]
  expect(Math.min(...poses.flatMap((p) => v.noeuds.map((n) => Math.hypot(n.x - p.x, n.z - p.z))))).toBeGreaterThan(2.5)
  expect(Math.min(...poses.flatMap((p) => v.liens.map((l) => aCote(p, l))))).toBeGreaterThan(0.5)
  const sousUnNom = (p: Pose) => v.noeuds.some((n) => Math.abs(p.x - n.x) < 2.7 && Math.abs(p.z - n.z - 3.3) < 0.8)
  expect([...semis.maison, ...semis.tronc].filter(sousUnNom)).toEqual([])
})

it('s’efface devant un nouveau bâtiment, sans bouger ailleurs', () => {
  const avant = semer(ville('tours', 10, 0, 7)), apres = semer(ville('tours', 10, 0, 8))
  for (const sorte of ['maison', 'toit', 'tronc', 'feuillage', 'sapin'] as const) expect(absents(apres[sorte], avant[sorte])).toEqual([])
  expect(absents(avant.maison, apres.maison).length).toBeGreaterThan(0)
  for (const p of absents(champs(avant), champs(apres))) expect(Math.hypot(p.x, p.z)).toBeGreaterThan(18) // au plus ceux d'une voisine
})

it('donne des champs à une ferme construite, pas à un terrain à vendre', () => {
  const pres = (s: Semis, f: Plateau['centre']) => champs(s).filter((c) => Math.hypot(c.x - f.x, c.z - f.z) < 9).length
  const vendu = ville('tours', 10, 2), ferme = vendu.fermes[7]!
  expect(pres(semer(tours), ferme)).toBe(0)
  expect(pres(semer(vendu), ferme)).toBeGreaterThan(1)
  // Les champs des autres fermes restent là.
  expect(absents(champs(semer(tours)), champs(semer(vendu)))).toEqual([])
})

it('a un sol plat sous le jeu, et des collines autour', () => {
  const sol = collines(tours)
  for (const [x, z] of [[0, 0], [22.9, 0], [0, -34.9]] as const) expect(sol(x, z)).toBe(-0.2)
  const autour = Array.from({ length: 60 }, (_, i) => sol(Math.cos(i) * 70, Math.sin(i) * 70))
  expect(Math.max(...autour)).toBeGreaterThan(2)
  expect(Math.max(...autour)).toBeLessThan(8)
})

it('dessine chaque sorte en un seul maillage, qui ne se choisit pas', () => {
  const decor = new Decor(tours)
  const maillages = decor.groupe.children.filter((m) => m instanceof InstancedMesh)
  expect(maillages.length).toBeLessThanOrEqual(SORTES.length)
  expect(decor.groupe.children).toHaveLength(maillages.length + 1) // et le sol
  decor.groupe.traverse((o) => expect(o.userData.noeud).toBeUndefined())
  decor.liberer()
})

it('lit la ville dans l’état reçu, et rien sur la carte', () => {
  const n = (id: string, genre: string, x: number) => ({ id, genre, x, z: 0 })
  const etat = {
    ville: 'v', cadre: { x: 0, z: 0, rayon: 20 }, villes: [n('v', 'ville', 0)], terrains: [n('t', 'ferme', -9)],
    maisons: [{ batiments: [n('b', 'boutique', 8), n('f', 'ferme', 15)] }], liens: [{ de: 'b', a: 'v' }, { de: 'f', a: 'ailleurs' }],
  } as unknown as Etat
  const vue = plateau(etat)!
  expect(vue.noeuds).toHaveLength(4)
  expect(vue.fermes.map((f) => f.x)).toEqual([15])
  expect(vue.liens).toHaveLength(1)
  expect(plateau({ ...etat, ville: '' })).toBeNull()
})
