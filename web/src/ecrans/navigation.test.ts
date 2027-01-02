import { expect, it } from 'vitest'
import { aller, basculer, basculerBourse, basculerProduits, choisir, choisirProduit, DEPART, echapper, projeter, versLaCarte, voirCotee, voirProduit } from './navigation'

const fiche = choisir(aller(DEPART, 'angers'), 'boutique')

it('ouvre les comptes à la place de la fiche, et Échap la fait revenir', () => {
  const comptes = basculer(fiche, 'comptes')
  expect(comptes).toMatchObject({ volet: 'comptes', choisi: 'boutique' })
  expect(echapper(comptes)).toEqual(fiche)
  expect(basculer(comptes, 'comptes')).toEqual(fiche) // le même bouton les ferme
  expect(basculer(comptes, 'journal').volet).toBe('journal')
})
it('ferme une chose à la fois avec Échap, de la dernière ouverte à la ville', () => {
  let n = basculer(basculerProduits(fiche), 'journal')
  const etapes = []
  for (let i = 0; i < 5; i++) { n = echapper(n); etapes.push([n.produits, n.choisi, n.ville]) }
  expect(etapes).toEqual([[true, 'boutique', 'angers'], [false, 'boutique', 'angers'], [false, null, 'angers'], [false, null, ''], [false, null, '']])
})
it('remplace un volet par la fiche que l’on choisit, et un clic dans le vide ne ferme que lui', () => {
  const comptes = basculer(fiche, 'comptes')
  expect(choisir(comptes, 'ferme')).toMatchObject({ volet: null, choisi: 'ferme' })
  expect(choisir(comptes, null)).toEqual(fiche)
  expect(choisir(fiche, null).choisi).toBeNull()
  expect(choisirProduit(basculer({ ...fiche, produits: true, produit: 'pain' }, 'comptes'), null)).toMatchObject({ volet: null, produit: 'pain' })
})
it('ouvre la fiche d’un produit depuis les comptes, et Échap rend la ville', () => {
  const produit = voirProduit(basculer(fiche, 'comptes'), 'pain')
  expect(produit).toMatchObject({ produits: true, produit: 'pain', volet: null })
  expect(echapper(produit)).toMatchObject({ produits: false, choisi: 'boutique', ville: 'angers' })
})
it('mène d’un problème au bâtiment d’une autre ville, et du bouton Carte à la carte', () => {
  expect(aller(basculer(fiche, 'comptes'), 'tours', 'fournil')).toMatchObject({ ville: 'tours', choisi: 'fournil', volet: null })
  expect(versLaCarte(basculerProduits(fiche))).toEqual(fiche) // on revient où l'on était
  expect(versLaCarte(fiche)).toMatchObject({ ville: '', choisi: null })
})
it('vient acheter une matière dans une fiche, et l’oublie en la quittant', () => {
  const venu = choisir(fiche, 'poterie', 'Gaz')
  expect(venu).toMatchObject({ choisi: 'poterie', matiere: 'Gaz' })
  expect(echapper(basculer(venu, 'comptes'))).toEqual(venu)
  expect([choisir(venu, 'ferme'), echapper(venu), aller(venu, 'tours')].map((n) => n.matiere)).toEqual(['', '', ''])
  expect(choisir(venu, 'poterie', 'Gaz').venues).toBe(venu.venues + 1) // la même, une seconde fois : la commande se rouvre
  expect(aller(DEPART, 'tours', 'poterie', 'Gaz')).toMatchObject({ ville: 'tours', choisi: 'poterie', matiere: 'Gaz' })
})
it('ouvre la bourse à la place de la vue, et Échap remonte de la maison au marché, puis à la ville', () => {
  const marche = basculerBourse(basculerProduits(fiche))
  expect(marche).toMatchObject({ bourse: true, produits: false, cotee: null })
  const maison = voirCotee(marche, 'rivale')
  expect(echapper(basculer(maison, 'comptes'))).toEqual(maison) // un volet se ferme d'abord
  expect(echapper(maison)).toEqual(marche)
  expect(echapper(marche)).toMatchObject({ bourse: false, choisi: 'boutique', ville: 'angers' })
  expect(basculerBourse(basculerBourse(maison))).toMatchObject({ bourse: true, cotee: null }) // elle se rouvre sur le marché
  // Depuis la ville ou un volet, l'alerte d'une menace y mène tout droit.
  for (const depart of [fiche, basculer(basculerProduits(fiche), 'journal')]) expect(voirCotee(depart, 'moi')).toMatchObject({ bourse: true, cotee: 'moi', produits: false, volet: null, ville: 'angers', choisi: 'boutique' })
  for (const ailleurs of [versLaCarte(maison), basculerProduits(maison), voirProduit(maison, 'pain'), aller(maison, 'tours')]) expect(ailleurs.bourse).toBe(false)
})
it('pose un bâtiment à la place d’une fiche, et Échap y renonce sans quitter la ville', () => {
  const projet = { genre: 'boutique', produits: ['pain'] } as const
  const pose = projeter(basculer(fiche, 'commandes'), projet)
  expect(pose).toMatchObject({ projet, choisi: null, volet: null, ville: 'angers' })
  expect(echapper(pose)).toMatchObject({ projet: null, ville: 'angers' })
  for (const ailleurs of [choisir(pose, 'ferme'), choisir(pose, null), basculer(pose, 'journal'), basculerProduits(pose), basculerBourse(pose), versLaCarte(pose), aller(pose, 'tours'), voirProduit(pose, 'pain'), voirCotee(pose, 'moi')]) expect(ailleurs.projet).toBeNull()
})
