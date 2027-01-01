import { MeshLambertMaterial } from 'three'
import { afterEach, expect, it, vi } from 'vitest'
import type { VueRelief } from '../api/contrat'
import { Fond } from './fond'
import { Altitudes } from './relief'

vi.mock('./couleurs', () => ({ matiere: () => new MeshLambertMaterial() }))

const cadre: VueRelief = { altitudes: 'a.png', image: 'b.jpg', ouest: 0, nord: 0, est: 20, sud: 10, hauteur: 4 }
/** Trois pixels sur deux : la mer à l'ouest, un sommet à l'est. */
const altitudes = new Altitudes(cadre, 3, 2, (i) => [0, 127.5, 255][i % 3]!)
const terre = [{ points: [{ x: 0, z: 0 }, { x: 20, z: 0 }, { x: 20, z: 10 }] }]

it("donne l'altitude d'un endroit, le carré du gris", () => {
  expect(altitudes.en(0, 5)).toBe(0)
  expect(altitudes.en(10, 5)).toBeCloseTo(1)
  expect(altitudes.en(15, 5)).toBeCloseTo(2.5)
  expect(altitudes.en(20, 10)).toBeCloseTo(4)
  expect(altitudes.en(99, -99)).toBeCloseTo(4) // dehors, celle du bord
})

it('dessine un terrain qui passe par ces altitudes, tourné vers le ciel', () => {
  const { position, normal } = altitudes.surface().attributes
  expect(position!.count).toBe(6)
  for (let i = 0; i < 6; i++) {
    expect(position!.getY(i)).toBeCloseTo(altitudes.en(position!.getX(i), position!.getZ(i)))
    expect(normal!.getY(i)).toBeGreaterThan(0)
  }
})

it('ferme les côtes du terrain jusque sous la mer', () => {
  const { position } = altitudes.bords(terre).attributes
  const hauteurs = Array.from({ length: position!.count }, (_, i) => position!.getY(i))
  expect(Math.max(...hauteurs)).toBeCloseTo(4)
  expect(Math.min(...hauteurs)).toBeLessThan(-0.5)
})

afterEach(() => vi.unstubAllGlobals())

/** Un navigateur réduit à ce que lit le relief. */
function navigateur(decode: () => Promise<void>) {
  vi.stubGlobal('Image', class { width = 3; height = 2; decode = decode })
  const contexte = new Proxy({ canvas: { width: 3, height: 2 }, getImageData: () => ({ data: new Uint8Array(24).fill(255) }) } as Record<string, unknown>, { get: (o, k: string) => o[k] ?? (() => undefined) })
  vi.stubGlobal('document', { createElement: () => ({ getContext: () => contexte }) })
}

it('reste plate, sans erreur, quand une image manque', async () => {
  navigateur(() => Promise.reject(new Error('404')))
  const avertir = vi.spyOn(console, 'warn').mockImplementation(() => undefined)
  const change = vi.fn()
  const fond = new Fond(terre, cadre, change)
  await vi.waitFor(() => expect(avertir).toHaveBeenCalled())
  expect(fond.groupe.children).toHaveLength(1)
  expect(fond.hauteur(20, 5)).toBe(0)
  expect(change).not.toHaveBeenCalled()
})

it('remplace les terres plates par le relief, une fois chargé', async () => {
  navigateur(() => Promise.resolve())
  const change = vi.fn()
  const fond = new Fond(terre, cadre, change)
  const plate = fond.groupe.children[0]
  expect(fond.hauteur(20, 5)).toBe(0)
  await vi.waitFor(() => expect(change).toHaveBeenCalledOnce())
  expect(fond.groupe.children).not.toContain(plate)
  expect(fond.hauteur(20, 5)).toBeCloseTo(4)
  fond.liberer()
  expect(fond.groupe.children).toHaveLength(0)
})

it("n'ajoute rien à une vue déjà quittée", async () => {
  navigateur(() => Promise.resolve())
  const change = vi.fn()
  const fond = new Fond(terre, cadre, change)
  fond.liberer()
  await new Promise((r) => setTimeout(r, 20))
  expect(fond.groupe.children).toHaveLength(0)
  expect(change).not.toHaveBeenCalled()
})
