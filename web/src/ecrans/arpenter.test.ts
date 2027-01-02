import { expect, it } from 'vitest'
import type { VuePlace } from '../api/contrat'
import { Arpentage, type Lieu } from './arpenter'

const verdict = (refus = ''): VuePlace => ({ refus, zone: 'centre', prix: 360000, distance: 1, devis: { remplissage: 0, attente: 0, risque: false } })

/** Un serveur qui attend qu'on lui dise de répondre. Il refuse tout ce qui est à gauche. */
function ouvrir() {
  const questions: Lieu[] = [], dits: (VuePlace | null)[] = [], construits: Lieu[] = [], attentes: ((v: VuePlace | null) => void)[] = []
  const arpentage = new Arpentage({
    lire: (lieu) => { questions.push(lieu); return new Promise((oui, non) => attentes.push((v) => v ? oui(v) : non(new Error('coupé')))) },
    dire: (v) => dits.push(v), construire: (lieu) => construits.push(lieu),
  })
  const repondre = async (coupe = false) => { attentes.shift()!(coupe ? null : verdict(questions.at(-1)!.x < 0 ? 'trop près' : '')); await new Promise((r) => setTimeout(r)) }
  return { arpentage, questions, dits, construits, attentes, repondre }
}

it('ne pose qu’une question à la fois, et passe droit à la dernière place', async () => {
  const { arpentage, questions, dits, attentes, repondre } = ouvrir()
  for (const x of [1, 2, 3, 4.04, 4.01]) arpentage.viser(x, 0)
  expect(questions).toEqual([{ x: 1, z: 0 }])
  await repondre()
  expect(questions).toEqual([{ x: 1, z: 0 }, { x: 4, z: 0 }])
  await repondre()
  expect([dits.length, attentes.length]).toEqual([2, 0])
  arpentage.viser(4.02, -0.01) // la même place, au dixième près
  expect(attentes).toHaveLength(0)
  arpentage.relire() // un jour a passé
  expect(questions).toHaveLength(3)
})
it('attend le verdict de la place cliquée, même si la souris est déjà partie', async () => {
  const { arpentage, construits, repondre } = ouvrir()
  arpentage.cliquer() // la souris n'est pas venue : rien
  arpentage.viser(5, 1)
  arpentage.cliquer()
  arpentage.viser(-3, 0)
  expect(construits).toEqual([])
  await repondre()
  expect(construits).toEqual([{ x: 5, z: 1 }])
  await repondre()
  arpentage.cliquer() // refusée
  await Promise.resolve()
  expect(construits).toHaveLength(1)
})
it('ne construit rien sans réponse, ni après avoir renoncé', async () => {
  const { arpentage, dits, construits, attentes, repondre } = ouvrir()
  arpentage.viser(5, 1)
  arpentage.cliquer()
  await repondre(true)
  expect([dits, construits]).toEqual([[null], []])
  arpentage.viser(6, 1)
  arpentage.cliquer()
  arpentage.fermer()
  await repondre()
  expect([dits.length, construits.length, attentes.length]).toEqual([1, 0, 0])
})
