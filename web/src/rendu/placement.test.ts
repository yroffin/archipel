import { expect, it } from 'vitest'
import { type Boite, descendre, ecarter, seTouchent } from './placement'

const nom = (voulu: number, large = 40, y = 0): Boite => ({ x: 0, y, large, haut: 16, voulu, tete: 0 })
const places = (rangee: Boite[]) => { ecarter(rangee); return rangee.map((b) => b.x) }

it('laisse à leur place des noms qui ne se touchent pas', () => {
  expect(places([nom(0), nom(50), nom(100)])).toEqual([0, 50, 100])
  expect(places([])).toEqual([])
})

it('écarte deux noms de la même distance, et les suivants avec eux', () => {
  expect(places([nom(0), nom(33)])).toEqual([-5, 38])
  expect(places([nom(0), nom(33), nom(66), nom(200)])).toEqual([-10, 33, 76, 200])
})

it('garde l’ordre et un écart entre tous les noms, même très serrés', () => {
  const rangee = [29, 44, 50, 24, 48, 39, 51].map((large, i) => nom(i * 20, large))
  const xs = places(rangee)
  for (let i = 1; i < xs.length; i++) {
    expect(xs[i]!).toBeGreaterThan(xs[i - 1]!)
    expect(seTouchent(rangee[i - 1]!, rangee[i]!)).toBe(false)
  }
})

it('garde l’ordre quand une suite en pousse un plus loin que le suivant', () => {
  const rangee = [nom(0, 60), nom(5, 60), nom(10, 60), nom(15, 60), nom(20, 20)]
  const xs = places(rangee)
  expect(xs).toEqual(xs.toSorted((a, b) => a - b))
  for (const [i, a] of rangee.entries()) for (const b of rangee.slice(i + 1)) expect(seTouchent(a, b)).toBe(false)
})

it('ne pousse pas deux noms que la hauteur sépare déjà', () => {
  expect(places([nom(0), nom(10, 40, 30)])).toEqual([0, 10])
})

it('descend une rangée qui touche celle de derrière, et seulement elle', () => {
  const rangee = (y: number, ...xs: number[]) => xs.map((x) => ({ ...nom(x, 40, y), x }))
  const devant = rangee(25, 0, 50), milieu = rangee(10, 20, 70), fond = rangee(0, 0, 50), loin = rangee(-60, 20)
  descendre([devant, milieu, fond, loin])
  expect([devant, milieu, fond, loin].map((r) => r.map((b) => b.y))).toEqual([[38, 38], [19, 19], [0, 0], [-60]])
})

it('descend encore quand elle tombe sur une autre, même si elle a déjà glissé plus bas qu’elle', () => {
  const rangee = (y: number, ...xs: number[]) => xs.map((x) => ({ ...nom(x, 40, y), x }))
  const devant = rangee(12, 0, 50), milieu = rangee(10, 0, 50), fond = rangee(0, 0, 50)
  descendre([devant, milieu, fond])
  for (const a of [...milieu, ...fond]) for (const b of devant) expect(seTouchent(a, b)).toBe(false)
  for (const a of fond) for (const b of milieu) expect(seTouchent(a, b)).toBe(false)
})

it('finit toujours de descendre, quelles que soient les hauteurs', () => {
  const rangee = (y: number) => [0, 50].map((x) => ({ ...nom(x, 40, y), x }))
  for (let i = 0; i < 20_000; i++) {
    const y = i * 0.0371, devant = rangee(y + (i * 0.618) % 19), fond = rangee(y)
    descendre([devant, fond])
    expect(devant.some((a) => fond.some((b) => seTouchent(a, b)))).toBe(false)
  }
  for (const y of [1e9, 1e14, 1e17, Infinity, NaN]) descendre([rangee(y), rangee(y), rangee(y)]) // un nom derrière la caméra
})
