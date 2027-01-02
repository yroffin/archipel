import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueBanque, VueEmprunt } from '../api/contrat'
import { Banque, Chiffres } from './Banque'

const rien = () => {}
const lire = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const banque: VueBanque = { durees: [1, 2, 4], minimum: 100000, dette: 0, libre: 2100000, plafond: 2100000, revente: 2100000, resultat: 0, jours: 90, partRevente: 100, partResultat: 100, decouvert: '36 %', emprunts: [] }
const emprunt: VueEmprunt = {
  numero: 1, montant: 500000, taux: '8,85 %', mensualite: 43690, reste: 420000, payees: 2, solde: 421000, epargne: 15000, peutSolder: true,
  echeances: Array.from({ length: 12 }, (_, i) => ({ jour: 31 + 30 * i, montant: 43690, capital: 40000, interets: 3690, reste: 500000 - 40000 * i })),
}
const page = (b: Partial<VueBanque>) => lire(renderToStaticMarkup(<Banque banque={{ ...banque, ...b }} onEmprunter={rien} onRembourser={rien} onFermer={rien} />))

it('dit ce que l’on peut emprunter, et d’où vient ce plafond', () => {
  const html = page({})
  expect(html).toMatch(/Vous devez<\/dt><dd>0,00 €.*Encore possible<\/dt><dd>21 000 €/)
  expect(html).toContain('la revente de vos bâtiments (21 000 €) et votre résultat des 90 derniers jours')
  expect(html).toMatch(/>1 an<.*>2 ans<.*>4 ans</)
  expect(html).toContain('Une caisse négative coûte 36 % par an')
  expect(page({ partRevente: 50, resultat: -500000 })).toMatch(/50 % de la revente.*-5 000 €, une perte ne retire rien/)
})
it('ne laisse rien signer avant la réponse du serveur', () => {
  expect(page({})).toMatch(/<button type="submit" class="principal" disabled="">Emprunter</)
})
it('donne le taux, la mensualité et les intérêts avant de signer', () => {
  const html = lire(renderToStaticMarkup(<Chiffres offre={{ taux: '8,85 %', mois: 12, mensualite: 43690, interets: 24280, premiere: 31 }} />))
  expect(html).toMatch(/Taux par an<\/dt><dd>8,85 %.*12 fois<\/dt><dd>437 €.*Intérêts en tout<\/dt><dd>243 €.*jour 31/)
})
it('affiche tout l’échéancier, et ce qui est déjà payé', () => {
  const html = page({ dette: 420000, emprunts: [emprunt] })
  expect(html).toContain('<details open="">')
  expect(html.match(/<tr class="/g)).toHaveLength(12)
  expect(html.match(/<tr class="payee"/g)).toHaveLength(2)
  expect(html).toContain('2 sur 12 payées')
  expect(html).toContain('>Rembourser en avance</button>')
})
it('dit quand la caisse ne suffit pas pour rembourser en avance', () => {
  const html = page({ dette: 420000, emprunts: [{ ...emprunt, peutSolder: false }] })
  expect(html).toContain('coûterait 4 210 € : la caisse n’y suffit pas')
  expect(html).not.toContain('>Rembourser en avance</button>')
})
