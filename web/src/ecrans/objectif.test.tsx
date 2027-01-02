import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueComptes, VueObjectif } from '../api/contrat'
import { avancer } from '../textes'
import { BilanObjectif } from './BilanObjectif'
import { Partie } from './Partie'

const rien = () => {}
const propre = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const million: VueObjectif = { but: 'caisse', texte: 'avoir 1 000 000 € en caisse, dette déduite, avant le jour 365', fait: 39_400_000, voulu: 100_000_000, jours: 12, apport: 0, issue: null }
const neant = { id: '', nom: '', famille: null, vendus: 0, ventes: 0, cout: 0, frais: 0, resultat: 0, villes: [] }
const comptes: VueComptes = {
  tresorerie: 41_400_000, ventes: 0, depenses: 0, reputation: 0.5, avantFaillite: null,
  bilan: { parProduit: { jours: 0, depuis: null, produits: [], nonAttribue: neant, total: neant }, jours: 30, villes: [], total: { id: '', nom: '', ventes: 0, depenses: 0, achats: 0, transport: 0, publicite: 0, resultat: -250_000 }, investi: 0, interets: 0, emprunte: 0, place: 0, leve: 0, premierJour: 1, caisses: [], resultats: [] },
}
const bilan = (gagnee: boolean, apport = 0) => {
  const issue = { jour: gagnee ? 312 : 365, gagnee, bilan: true }
  return propre(renderToStaticMarkup(<BilanObjectif objectif={{ ...million, apport, issue }} issue={issue} comptes={comptes} dette={2_000_000} onContinuer={rien} onNouvelle={rien} />))
}

it('dit où en est chaque sorte d’objectif', () => {
  const ou = (but: VueObjectif['but'], fait: number, voulu: number) => propre(avancer({ but, fait, voulu }))
  expect(ou('caisse', 39_400_000, 100_000_000)).toBe('394 000 € sur 1 000 000 €')
  expect(ou('part_de_marche', 3, 5)).toBe('3 sur 5 villes')
  expect(ou('commandes', 0, 1)).toBe('0 sur 1 commande')
  expect(ou('dernier_debout', 1, 2)).toBe('1 sur 2 rivaux hors jeu')
})
it('fait le bilan d’une réussite et d’un échec, et laisse continuer', () => {
  expect(bilan(true)).toMatch(/Partie gagnée.*Objectif atteint le jour 312 : avoir 1 000 000 €.*394 000 € sur 1 000 000 €.*Caisse<\/dt><dd>414 000 €.*Dette à la banque<\/dt><dd>20 000 €.*Résultat sur 30 jours<\/dt><dd class="perdu">-2 500 €.*>Continuer<.*>Nouvelle partie</)
  expect(bilan(true)).not.toContain('Reçu du public')
  expect(bilan(true, 12_500_000)).toMatch(/Dette à la banque.*Reçu du public, non compté<\/dt><dd>125 000 €/)
  expect(bilan(false)).toMatch(/Partie perdue.*L’échéance est passée : avoir 1 000 000 €.*>Continuer</)
})
it('garde l’objectif dans la page de la partie, même fini', () => {
  const page = (objectif: VueObjectif | null) => propre(renderToStaticMarkup(<Partie etat={{ carte: 'France', jour: 352, objectif }} onNouvelle={rien} onFermer={rien} />))
  expect(page(null)).not.toContain('Objectif')
  expect(page(million)).toMatch(/avant le jour 365\..*394 000 € sur 1 000 000 €, encore 12 jours/)
  expect(page({ ...million, issue: { jour: 365, gagnee: false, bilan: false } })).toMatch(/Manqué : l’échéance est passée le jour 365\. La partie continue sans objectif/)
})
