import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueBilan } from '../api/contrat'
import { Comptes } from './Comptes'

const lanterne = { id: 'a', nom: 'Lanterne', ventes: 50000, depenses: 20000, achats: 0, resultat: 30000 }
const bilan: VueBilan = {
  jours: 30, investi: 1200000, premierJour: 2, caisses: [2000000, 1900000, 2100000], resultats: [5000, -100000, 200000],
  villes: [lanterne, { id: 'b', nom: 'Le Port', ventes: 10000, depenses: 11200, achats: 0, resultat: -1200 }],
  total: { id: '', nom: 'Toute la maison', ventes: 60000, depenses: 31200, achats: 0, resultat: 28800 },
}
const rien = () => {}
const page = (b: VueBilan) => renderToStaticMarkup(<Comptes bilan={b} onEntrer={rien} onFermer={rien} />)

it('donne une ligne par ville, ses pertes en alerte, et les investissements à part', () => {
  const html = page(bilan)
  expect(html).toContain('Les 30 derniers jours')
  expect(html).toContain('<button type="button" class="lien">Lanterne</button>')
  expect(html).toContain('<td class="alerte">-12,00 €</td>')
  expect(html).toMatch(/Toute la maison<\/td><td>600 €<\/td><td>312 €<\/td><td class="">288 €/)
  expect(html).toMatch(/Terrains, travaux et contrats soldés : <strong>12\s000 €/)
})
it('trace un point par jour et montre le dernier', () => {
  const html = page(bilan)
  expect(html.match(/<polyline points="[^" ]+ [^" ]+ [^" ]+"/g)).toHaveLength(2)
  expect(html).toContain('aria-valuenow="4"')
  expect(html).not.toContain('NaN')
})
it('ne fait pas entrer dans une ville quand la map n’a qu’un niveau', () => {
  expect(page({ ...bilan, villes: [{ ...lanterne, id: '', nom: 'Trois villes' }] })).not.toContain('class="lien"')
})
it('attend le prochain jour quand l’historique est vide, et tient sur un seul', () => {
  expect(page({ ...bilan, villes: [], caisses: [], resultats: [] })).toContain('commencent au prochain jour')
  expect(page({ ...bilan, jours: 1, caisses: [0], resultats: [0] })).not.toContain('NaN')
})
it('montre à part ce que coûtent les matières achetées ailleurs', () => {
  expect(page(bilan)).not.toContain('dont achats')
  expect(page({ ...bilan, villes: [{ ...lanterne, achats: 4500 }] })).toMatch(/<td>200 €<small>dont achats 45,00 €<\/small><\/td>/)
})
