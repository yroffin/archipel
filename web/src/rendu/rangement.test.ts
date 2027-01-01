import { expect, it } from 'vitest'
import { lireCatalogue } from './catalogue.essai'
import { chaine, croisements, ranger } from './rangement'

const produits = lireCatalogue()

it('range le catalogue du jeu sans croiser deux liens', () => {
  const places = ranger(produits)
  expect(places.size).toBe(produits.length)
  expect(croisements(produits, places)).toBe(0)
})

it('compte les liens qui se croisent', () => {
  const places = new Map([['ble', { x: 1, gradin: 0 }], ['lait', { x: 0, gradin: 0 }], ['pain', { x: 0, gradin: 2 }], ['fromage', { x: 1, gradin: 2 }]])
  expect(croisements(produits.filter((p) => places.has(p.id)), places)).toBe(1)
})

it('range toujours le même catalogue de la même façon', () => {
  expect([...ranger(lireCatalogue())]).toEqual([...ranger(produits)])
})

it('met les matières devant, ce qui se vend au fond, et laisse un pas entre deux produits', () => {
  const places = ranger(produits)
  expect(['ble', 'gaz', 'drap', 'verre', 'pain', 'carafe'].map((id) => places.get(id)!.gradin)).toEqual([0, 0, 1, 1, 2, 2])
  for (const g of [0, 1, 2]) {
    const xs = [...places.values()].filter((p) => p.gradin === g).map((p) => p.x).sort((a, b) => a - b)
    for (let i = 1; i < xs.length; i++) expect(xs[i]! - xs[i - 1]!).toBeGreaterThan(0.999)
  }
})

it('éclaire la carafe, le verre, le sable et le gaz, et aucun autre', () => {
  expect([...chaine(produits, 'carafe')].sort()).toEqual(['carafe', 'gaz', 'sable', 'verre'])
  expect([...chaine(produits, 'ble')]).toEqual(['ble'])
})

it('place un produit ajouté au catalogue, et range un catalogue de 32 produits sans traîner', () => {
  const plus = lireCatalogue('\n  - id: tarte\n    nom: Tarte\n    travail: 1\n    recette:\n      - { produit: ble, quantite: 1 }\n      - { produit: raisin, quantite: 2 }\n    prix_reference: 4\n    besoin: 2\n    clients: prix\n')
  expect(ranger(plus).get('tarte')!.gradin).toBe(2)
  const double = [...produits, ...produits.map((p) => ({ ...p, id: `${p.id}2`, recette: p.recette.map((i) => ({ ...i, produit: `${i.produit}2` })) }))]
  const debut = performance.now()
  expect(croisements(double, ranger(double))).toBeLessThan(4)
  expect(performance.now() - debut).toBeLessThan(1500)
})

it('accepte un catalogue vide, un seul produit, et un produit fait avec un autre du même gradin', () => {
  expect(ranger([]).size).toBe(0)
  expect(ranger(produits.slice(0, 1)).get('ble')).toEqual({ x: 0, gradin: 0 })
  const sandwich = { ...produits.find((p) => p.id === 'pain')!, id: 'sandwich', recette: [{ produit: 'pain', nom: 'Pain', quantite: 1, cout: 0 }] }
  expect(ranger([...produits, sandwich]).get('sandwich')!.gradin).toBe(2)
})
