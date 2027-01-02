import { expect, it } from 'vitest'
import { ecarter, etager, graduer, graduerJours, inscrire } from './tracer'

const LARGE = 760 // la courbe d'une maison en 1280 × 720

it('ne laisse aucune étiquette en couvrir une autre, même à trois jours d’écart', () => {
  // Deux repères à trois jours d'écart sur un an, puis beaucoup de repères serrés.
  const cas = [[357, 360].map((j) => ({ x: LARGE * j / 360, largeur: 190 })), Array.from({ length: 40 }, (_, i) => ({ x: LARGE * i / 40, largeur: 90 + 7 * (i % 15) }))]
  for (const etiquettes of cas) {
    const places = etager(etiquettes, LARGE, 3)
    const posees = places.flatMap((p, i) => p ? [{ ...p, ...etiquettes[i]! }] : [])
    expect(posees.length).toBeGreaterThan(1)
    for (const a of posees) {
      expect(a.gauche).toBeGreaterThanOrEqual(0)
      expect(a.gauche + a.largeur).toBeLessThanOrEqual(LARGE)
      for (const b of posees) {
        if (a === b) continue
        if (a.niveau === b.niveau) expect(a.gauche + a.largeur <= b.gauche || b.gauche + b.largeur <= a.gauche).toBe(true)
        if (a.niveau > b.niveau) expect(a.x < b.gauche || a.x > b.gauche + b.largeur).toBe(true) // ni le trait qui descend à un point
      }
    }
  }
  expect(etager(cas[0]!, LARGE, 3).every((p) => p !== null)).toBe(true)
})
it('laisse sans étiquette un repère qui n’a pas de place', () => {
  expect(etager([{ x: 50, largeur: 90 }, { x: 52, largeur: 90 }], 100, 1)).toEqual([{ gauche: 5, niveau: 0, cote: 'center' }, null])
  expect(etager([{ x: 300, largeur: 190 }, { x: 306, largeur: 150 }], LARGE, 3).every((p) => p !== null)).toBe(true)
  expect(etager([{ x: 50, largeur: 300 }], 100, 3)).toEqual([null])
})
it('écarte les noms au bout des courbes, sans sortir du cadre', () => {
  expect(ecarter([100, 102], 200, 36)).toEqual([100, 136])
  expect(ecarter([195, 190], 200, 36)).toEqual([182, 146])
  expect(ecarter([10, 150], 200, 36)).toEqual([18, 150])
})
it('écrit la part d’un propriétaire là où le trait de la moitié ne la coupe pas', () => {
  expect(inscrire(0, 40)).toBe('left')
  expect(inscrire(0, 51)).toBe('left')
  expect(inscrire(42, 58)).toBe('right') // le public, derrière un fondateur et un rival
  expect(inscrire(51, 49)).toBe('left')
  expect(inscrire(0, 10)).toBeNull() // trop court
  expect(inscrire(42, 20)).toBeNull() // de 42 à 62 % : le trait passerait dessus
})
it('gradue avec des valeurs rondes, autour de ce qu’il y a à montrer', () => {
  expect(graduer(96.5, 128)).toEqual([90, 100, 110, 120, 130])
  expect(graduer(5000, 5000)).toHaveLength(2)
  const pertes = graduer(-40, 90)
  expect(pertes[0]).toBeLessThanOrEqual(-40)
  expect(pertes.at(-1)).toBeGreaterThanOrEqual(90)
  expect(graduerJours(90, 560)).toEqual([90, 180, 270, 360, 450, 540])
  expect(graduerJours(90, 90)).toEqual([90])
  expect(graduerJours(90, 5490).length).toBeLessThanOrEqual(7)
})
