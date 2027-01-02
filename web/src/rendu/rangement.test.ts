import { expect, it } from 'vitest'
import { lireCatalogue } from './catalogue.essai'
import { chaine, croisements, type Places, ranger } from './rangement'

const tout = lireCatalogue()
/** Seize produits dont les liens peuvent ne pas se croiser. Ceux du jeu ne le peuvent pas tous : le blé et le lait vont ensemble à deux d'entre eux. */
const SEIZE = ['ble', 'lait', 'raisin', 'laine', 'sable', 'argile', 'gaz', 'drap', 'verre', 'pain', 'fromage', 'brioche', 'vin', 'manteau', 'vaisselle', 'carafe']
const produits = tout.filter((p) => SEIZE.includes(p.id))

it('ne croise pas deux liens quand c’est possible', () => {
  const places = ranger(produits)
  expect(places.size).toBe(16)
  expect(croisements(produits, places)).toBe(0)
  expect([...places.values()].every((p) => p.rang === 0)).toBe(true)
})

/** Les neuf de l'électrique, qui se servent les uns chez les autres, et de l'acier, du plastique, du verre et du gaz. */
const ELECTRIQUE = ['cuivre', 'cable', 'moteur', 'circuit', 'radio', 'telephone', 'frigo', 'velo', 'voiture']
const sansElectrique = tout.filter((p) => !ELECTRIQUE.includes(p.id))
/** Les neuf de la grande industrie, qui croisent le gaz, le verre et la planche avec le reste. */
const INDUSTRIE = ['petrole', 'fer', 'lithium', 'acier', 'plastique', 'batterie', 'jouet', 'outils', 'lampe']
const sansIndustrie = sansElectrique.filter((p) => !INDUSTRIE.includes(p.id))

it.each([
  { nom: 'les 50 produits du jeu', catalogue: tout, croises: 63, parGradin: [16, 12, 22] },
  { nom: 'les 41 d’avant l’électrique', catalogue: sansElectrique, croises: 19, parGradin: [15, 9, 17] },
  { nom: 'les 32 d’avant la grande industrie', catalogue: sansIndustrie, croises: 11, parGradin: [12, 6, 14] },
])('range $nom, sur deux rangs au-delà de huit par gradin, sur trois au-delà de dix-huit', ({ catalogue, croises, parGradin }) => {
  const debut = performance.now(), places = ranger(catalogue)
  expect(performance.now() - debut).toBeLessThan(1500)
  expect(places.size).toBe(catalogue.length)
  expect(croisements(catalogue, places)).toBeLessThanOrEqual(croises)
  const gradins = [0, 1, 2].map((g) => [...places.values()].filter((p) => p.gradin === g).sort((a, b) => a.x - b.x))
  expect(gradins.map((g) => g.length)).toEqual(parGradin)
  for (const gradin of gradins) {
    const rangs = gradin.length > 18 ? 3 : gradin.length > 8 ? 2 : 1
    gradin.forEach((p, i) => expect(p.rang).toBe(i % rangs))
    for (const rang of [0, 1, 2]) {
      const xs = gradin.filter((p) => p.rang === rang).map((p) => p.x)
      for (let i = 1; i < xs.length; i++) expect(xs[i]! - xs[i - 1]!).toBeGreaterThan(0.999)
    }
  }
})

it('compte les liens qui se croisent', () => {
  const places: Places = new Map([['ble', { x: 1, gradin: 0, rang: 0 }], ['lait', { x: 0, gradin: 0, rang: 0 }], ['pain', { x: 0, gradin: 2, rang: 0 }], ['fromage', { x: 1, gradin: 2, rang: 0 }]] as const)
  expect(croisements(produits.filter((p) => places.has(p.id)), places)).toBe(1)
})

it('range toujours le même catalogue de la même façon', () => {
  expect([...ranger(lireCatalogue())]).toEqual([...ranger(tout)])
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
  expect(ranger(produits.slice(0, 1)).get('ble')).toEqual({ x: 0, gradin: 0, rang: 0 })
  const sandwich = { ...produits.find((p) => p.id === 'pain')!, id: 'sandwich', recette: [{ produit: 'pain', nom: 'Pain', quantite: 1, cout: 0 }] }
  expect(ranger([...produits, sandwich]).get('sandwich')!.gradin).toBe(2)
})
