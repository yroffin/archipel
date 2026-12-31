import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueBatiment, VueMaison } from '../api/contrat'
import { Fiche } from './Fiche'

const etal = { prix: 800, prixReference: 800, prixMaximal: 2400, cout: 500, demande: 616, part: 0.44 }
const boutique: VueBatiment = {
  id: 'b', genre: 'boutique', produit: 'Pain', niveau: 1, etal,
  details: { etat: 'manque', fait: 500, capacite: 600, frais: 15000, stocks: [{ produit: 'Pain', quantite: 0, place: 1800, qualite: 0.5 }], prixAgrandir: 1500000, peutPayer: false },
}
const maison: VueMaison = { id: 'm', nom: 'Votre maison', joueur: true, faillite: false, comptes: null, batiments: [boutique] }
const rien = () => {}
const page = (m: VueMaison, b: VueBatiment) => renderToStaticMarkup(<Fiche maison={m} batiment={b} onPrix={rien} onAgrandir={rien} onFermer={rien} />)

it('explique ce qui coince et bloque les travaux trop chers', () => {
  const html = page(maison, boutique)
  expect(html).toContain('Rupture')
  expect(html).toMatch(/<button[^>]*disabled=""[^>]*>Agrandir/)
  expect(html).toContain('type="range"')
})
it('ne propose rien chez un rival', () => {
  const html = page({ ...maison, joueur: false }, { ...boutique, details: null })
  expect(html).toContain('restent secrets')
  expect(html).not.toContain('Agrandir')
  expect(html).not.toContain('type="range"')
})
it('prévient d’une vente à perte', () => {
  expect(page(maison, { ...boutique, etal: { ...etal, prix: 400 } })).toContain('à perte')
})
