import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { Famille, VueBilan, VueCompteProduit } from '../api/contrat'
import { Comptes } from './Comptes'

const lanterne = { id: 'a', nom: 'Lanterne', ventes: 50000, depenses: 20000, achats: 0, transport: 0, publicite: 0, resultat: 30000 }
const ligne = (id: string, nom: string, famille: Famille | null, vendus: number, ventes: number, cout: number, frais: number): VueCompteProduit =>
  ({ id, nom, famille, vendus, ventes, cout, frais, resultat: ventes - cout - frais, villes: [] })
const bilan: VueBilan = {
  parProduit: {
    jours: 30, depuis: null,
    produits: [ligne('pain', 'Pain', 'alimentation', 7300, 1168000, 730000, 270000), ligne('carafe', 'Carafe', 'maison', 600, 750000, 366000, 420000)],
    nonAttribue: ligne('', 'Non attribué', null, 0, 0, 90000, 10000), total: ligne('', 'Toute la maison', null, 7900, 1918000, 1186000, 700000),
  },
  jours: 30, investi: 1200000, interets: 0, emprunte: 0, place: 0, leve: 0, premierJour: 2, caisses: [2000000, 1900000, 2100000], resultats: [5000, -100000, 200000],
  villes: [lanterne, { id: 'b', nom: 'Le Port', ventes: 10000, depenses: 11200, achats: 0, transport: 0, publicite: 0, resultat: -1200 }],
  total: { id: '', nom: 'Toute la maison', ventes: 60000, depenses: 31200, achats: 0, transport: 0, publicite: 0, resultat: 28800 },
}
const rien = () => {}
const page = (b: VueBilan, famille: Famille | null = null) => renderToStaticMarkup(<Comptes bilan={b} famille={famille} onFamille={rien} onProduit={rien} onEntrer={rien} onFermer={rien} />)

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
  expect(page({ ...bilan, villes: [{ ...lanterne, id: '', nom: 'Trois villes' }] })).not.toContain('class="lien">Trois villes')
})
it('attend le prochain jour quand l’historique est vide, et tient sur un seul', () => {
  expect(page({ ...bilan, villes: [], caisses: [], resultats: [] })).toContain('commencent au prochain jour')
  expect(page({ ...bilan, jours: 1, caisses: [0], resultats: [0] })).not.toContain('NaN')
})
it('montre à part ce que coûtent les matières achetées ailleurs', () => {
  expect(page(bilan)).not.toContain('dont achats')
  expect(page({ ...bilan, villes: [{ ...lanterne, achats: 4500, transport: 0 }] })).toMatch(/<td>200 €<small>dont achats 45,00 €<\/small><\/td>/)
  expect(page(bilan)).not.toContain('dont transport')
  expect(page({ ...bilan, villes: [{ ...lanterne, transport: 900 }] })).toMatch(/<td>200 €<small>dont transport 9,00 €<\/small><\/td>/)
  expect(page(bilan)).not.toContain('dont publicité')
  expect(page({ ...bilan, villes: [{ ...lanterne, publicite: 4000 }] })).toMatch(/<td>200 €<small>dont publicité 40,00 €<\/small><\/td>/)
})

/** L'onglet des produits, cellule par cellule. */
const lignes = (html: string) => [...html.split('class="offres par-produit"')[1]!.split('</table>')[0]!.matchAll(/<tr>(<td.*?)<\/tr>/g)].map(([, l]) => l!.replace(/<\/td>/g, '|').replace(/<[^>]+>/g, '').replace(/\s/g, ' '))

it('donne une ligne par produit, puis ce qui ne revient à aucun, et le total', () => {
  expect(lignes(page(bilan))).toEqual([
    'Pain7 300 vendus|11 680 €|7 300 €|2 700 €|1 680 €|',
    'Carafe600 vendus|7 500 €|3 660 €|4 200 €|▼ -360 €|',
    'Non attribué||900 €|100 €|-1 000 €|',
    'Toute la maison|19 180 €|11 860 €|7 000 €|320 €|',
  ])
})
it('signale un produit en perte par la couleur et par un signe', () => {
  const html = page(bilan)
  expect(html.match(/<td class="alerte"><span role="img" aria-label="En perte">/g)).toHaveLength(1)
})
it('ne garde qu’une famille, sans le reste ni le total', () => {
  const html = page(bilan, 'maison')
  expect(lignes(html).map((l) => l.split('|')[0])).toEqual(['Carafe600 vendus'])
  expect(html).toContain('aria-pressed="true">Maison</button>')
  expect(page(bilan, 'loisirs')).toContain('rien vendu de cette famille')
})
it('dit quand les comptes par produit ont commencé', () => {
  expect(page({ ...bilan, parProduit: { ...bilan.parProduit, jours: 3, depuis: 41 } })).toContain('Les 3 derniers jours : ces comptes commencent au jour 41')
  expect(page({ ...bilan, parProduit: { ...bilan.parProduit, jours: 0, produits: [] } })).toContain('Les comptes par produit commencent au prochain jour')
})
it('montre les intérêts de la banque dans le total, et ce qui est emprunté à part', () => {
  const html = page({ ...bilan, villes: [lanterne], interets: 2400, emprunte: 500000 }).replace(/[\u00a0\u202f]/g, ' ')
  expect(html).toMatch(/Intérêts de la banque<\/td><td><\/td><td>24,00 €<\/td><td class="alerte">-24,00 €.*<tfoot>/)
  expect(html).toContain('Emprunté à la banque, moins ce qui lui est rendu : <strong>5 000 €')
  expect(page({ ...bilan, emprunte: -40000 })).toContain('Rendu à la banque, sans les intérêts')
  expect(page(bilan)).not.toContain('Intérêts de la banque<')
})
it('met à part ce qui est placé en actions', () => {
  expect(page({ ...bilan, place: 500000 })).toMatch(/Placé en actions, moins les ventes et les dividendes : <strong>5\s000 €/)
  expect(page({ ...bilan, place: -500000 })).toMatch(/Rendu par vos actions.* : <strong>5\s000 €/)
  expect(page(bilan)).not.toContain('actions')
})
it('met à part ce que le public a payé pour les actions du joueur', () => {
  expect(page({ ...bilan, leve: 12_500_000 })).toMatch(/Payé par le public pour vos actions, moins vos rachats et dividendes : <strong>125\s000 €/)
  expect(page({ ...bilan, leve: -500000 })).toMatch(/Rendu au public en rachats et en dividendes.* : <strong>5\s000 €/)
  expect(page(bilan)).not.toContain('public ')
})
