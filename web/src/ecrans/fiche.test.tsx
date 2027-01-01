import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueBatiment, VueMaison, VueOffre, VueRayon, VueVille } from '../api/contrat'
import { Fiche } from './Fiche'
import { FicheTerrain } from './FicheTerrain'
import { FicheVille } from './FicheVille'
import { Marche } from './Marche'
import { Pays } from './Pays'

const pain: VueRayon = { id: 'pain', produit: 'Pain', regard: 'prix', prix: 160, prixReference: 160, prixMaximal: 480, pas: 5, cout: 100, demande: 616, part: 0.44 }
const vin: VueRayon = { id: 'vin', produit: 'Vin', regard: 'qualite', prix: 550, prixReference: 550, prixMaximal: 1650, pas: 5, cout: 340, demande: 90, part: 0.2 }
const boutique: VueBatiment = {
  id: 'b', nom: 'Boutique', x: 0, z: 0, genre: 'boutique', produit: 'Pain', niveau: 1, rayons: [pain],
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
  expect(page(maison, { ...boutique, genre: 'ferme', rayons: [] })).not.toContain('Encaissé')
})
it('ne propose rien chez un rival', () => {
  const html = page({ ...maison, joueur: false }, { ...boutique, details: null })
  expect(html).toContain('restent secrets')
  expect(html).not.toContain('Agrandir')
  expect(html).not.toContain('type="range"')
})
it('prévient d’une vente à perte', () => {
  expect(page(maison, { ...boutique, rayons: [{ ...pain, prix: 80 }] })).toContain('à perte')
})
it('montre un rayon par ligne, chacun avec son prix', () => {
  const details = boutique.details!
  const stocks = [...details.stocks, { produit: 'Vin', quantite: 120, place: 450, qualite: 0.5 }]
  const deux = { ...boutique, rayons: [pain, vin], details: { ...details, stocks } }
  const html = page(maison, deux)
  expect(html).toMatch(/Pain<\/button><\/td><td>1,60 €<\/td><td>616<\/td>.*?vide<\/td><\/tr><tr>.*?Vin<\/button><\/td><td>5,50 €<\/td><td>90<\/td>.*?120<\/td><\/tr>/)
  expect(html).toContain('Votre prix : pain')
  expect(html).toContain('regardent surtout le prix')
  const rival = page({ ...maison, joueur: false }, { ...deux, details: null })
  expect(rival).toMatch(/<td>Vin<\/td><td>5,50 €/)
  expect(rival).not.toContain('Stock')
})
it('montre la concurrence d’une ville produit par produit', () => {
  const offre: VueOffre = { boutique: 'b', nom: 'Boutique', maison: 'Votre maison', teinte: 'joueur', produit: 'Pain', distance: 2, prix: 160, part: 0.6 }
  const rivale: VueOffre = { ...offre, boutique: 'r', maison: 'Régie', teinte: 'rival', produit: 'Vin', prix: 550, part: 0.3 }
  const besoins = [{ produit: 'Pain', quantite: 280 }, { produit: 'Vin', quantite: 32 }, { produit: 'Manteau', quantite: 8 }]
  const html = renderToStaticMarkup(<FicheVille ville={{ ...lanterne, besoins, offres: [rivale, offre] }} onFermer={rien} />)
  expect(html).toMatch(/Pain<\/strong>.*280 par jour.*Vous.*N’achètent rien.*40.*Vin<\/strong>.*32 par jour.*Régie.*N’achètent rien.*70/)
  expect(html).toContain('Personne ne vend ici : manteau (8 par jour).')
})
it('range les boutiques ouvertes par produit', () => {
  const rival: VueMaison = { ...maison, id: 'r', nom: 'Régie', joueur: false, teinte: 'rival', batiments: [{ ...boutique, id: 'c', nom: 'Boutique des Halles', details: null, rayons: [vin, pain] }] }
  const html = renderToStaticMarkup(<Marche maisons={[{ ...maison, batiments: [{ ...boutique, rayons: [pain, vin] }] }, rival]} villes={[lanterne]} terrains={[]} choisi={null} onChoisir={rien} onRetour={rien} />)
  expect(html).toMatch(/>Pain<\/th>.*1,60 €.*Boutique des Halles.*1,60 €.*>Vin<\/th>.*5,50 €.*Boutique des Halles.*5,50 €/)
  expect(html.match(/rowgroup/g)).toHaveLength(2)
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
