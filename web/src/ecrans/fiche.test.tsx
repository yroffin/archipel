import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueBatiment, VueMaison, VueVille } from '../api/contrat'
import { Fiche } from './Fiche'
import { FicheTerrain } from './FicheTerrain'
import { FicheVille } from './FicheVille'
import { Pays } from './Pays'

const etal = { prix: 800, prixReference: 800, prixMaximal: 2400, cout: 500, demande: 616, part: 0.44 }
const boutique: VueBatiment = {
  id: 'b', nom: 'Boutique', x: 0, z: 0, genre: 'boutique', produit: 'Pain', niveau: 1, etal,
  details: { etat: 'manque', fait: 500, capacite: 600, frais: 15000, ventes: 400000, depenses: 15000, stocks: [{ produit: 'Pain', quantite: 0, place: 1800, qualite: 0.5 }], prixAgrandir: 1500000, peutPayer: false },
}
const maison: VueMaison = { id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, comptes: null, batiments: [boutique] }
const lanterne: VueVille = { id: 'v', nom: 'Lanterne', habitants: 8000, x: 0, z: 0, besoins: [{ produit: 'Pain', quantite: 280 }], parts: [], boutiques: 0, alertes: 0, terrains: 4, offres: [] }
const rien = () => {}
const page = (m: VueMaison, b: VueBatiment) => renderToStaticMarkup(<Fiche maison={m} batiment={b} onPrix={rien} onAgrandir={rien} onFermer={rien} />)

it('explique ce qui coince et bloque les travaux trop chers', () => {
  const html = page(maison, boutique)
  expect(html).toContain('Rupture')
  expect(html).toMatch(/<button[^>]*disabled=""[^>]*>Agrandir/)
  expect(html).toContain('type="range"')
})
it('montre ce qu’un bâtiment a coûté la veille, et ce qu’une boutique a encaissé', () => {
  const html = page(maison, boutique)
  expect(html).toContain('<dt>Dépensé la veille</dt><dd>150,00 €</dd>')
  expect(html).toMatch(/<dt>Encaissé la veille<\/dt><dd>4\s000,00 €<\/dd>/)
  expect(page(maison, { ...boutique, genre: 'ferme', etal: null })).not.toContain('Encaissé')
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
it('montre où vont les clients d’une ville', () => {
  const offre = { boutique: 'b', maison: 'Votre maison', teinte: 'joueur', produit: 'Pain', distance: 2, prix: 800, part: 0.6 } as const
  const html = renderToStaticMarkup(<FicheVille ville={{ ...lanterne, offres: [offre] }} onFermer={rien} />)
  expect(html).toContain('pain 280')
  expect(html).toMatch(/N’achètent rien.*40/)
})
it('bloque un terrain trop cher', () => {
  const terrain = { id: 't', nom: 'Phare', genre: 'boutique', produit: 'Pain', x: 0, z: 0, prix: 1500000, peutPayer: false, capacite: 600, frais: 15000 } as const
  expect(renderToStaticMarkup(<FicheTerrain terrain={terrain} onAcheter={rien} onFermer={rien} />)).toMatch(/disabled=""[^>]*>Construire pour/)
})
it('range vos villes avant les autres, avec leurs ennuis', () => {
  const chezVous: VueVille = { ...lanterne, id: 't', nom: 'Tours', parts: [{ teinte: 'joueur', part: 0.25 }], boutiques: 2, alertes: 1, terrains: 3 }
  const html = renderToStaticMarkup(<Pays villes={[lanterne, chezVous]} onEntrer={rien} />)
  expect(html).toMatch(/Vos villes.*Tours.*1 alerte.*25.*Autres villes.*Lanterne.*4 à vendre/)
  expect(html).not.toMatch(/Vos villes.*Lanterne.*Autres villes/)
})
