import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueFournisseur, VueOffreEnGros, VueVenteEnGros } from '../api/contrat'
import { Achat, Grossistes, OffreDUnRival, OffresDeGros, Vente } from './Gros'

const rien = () => {}
const lire = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const offre: VueOffreEnGros = { batiment: 'four', nom: 'Fournil du Quai', maison: 'Régie Brumeval', teinte: 'rival', produit: 'Pain', prix: 130, qualite: 0.7, quantite: 900 }
const libre: VueFournisseur = { offre, besoin: 120, marge: 30, parJour: 0, recu: 0, paye: 0, bloque: false, fin: 0 }
const pris: VueFournisseur = { ...libre, parJour: 100, recu: 100, paye: 13000 }
const grossistes = (fournisseurs: VueFournisseur[]) => lire(renderToStaticMarkup(<Grossistes batiment="b" fournisseurs={fournisseurs} onNegoce={rien} onChoisir={rien} />))

it('montre dans la ville chaque offre de gros : vendeur, prix, qualité et quantité', () => {
  const html = lire(renderToStaticMarkup(<OffresDeGros offres={[offre, { ...offre, batiment: 'puits', nom: 'Puits', produit: 'Gaz', prix: 78 }]} onChoisir={rien} />))
  expect(html).toMatch(/Pain<\/strong>.*puce rival.*title="Régie Brumeval">Fournil du Quai<.*<td>1,30 €<\/td><td>70 %<\/td><td>900<\/td>.*Gaz<.*0,78 €/)
  expect(renderToStaticMarkup(<OffresDeGros offres={[]} onChoisir={rien} />)).toContain('Aucune maison n’a d’excédent')
})
it('montre ce qu’un fournisseur a livré et ce qui a été payé', () => {
  const html = grossistes([pris])
  expect(html).toMatch(/<strong>Pain<\/strong>.*Fournil du Quai<\/button>, Régie Brumeval.*Jusqu’à 100 par jour, à 1,30 €.*Hier : 100 reçus, pour 130 €.*>Ne plus lui acheter</)
  expect(html).not.toContain('alerte')
  expect(grossistes([{ ...pris, recu: 0, paye: 0 }])).toContain('Rien reçu hier')
  expect(grossistes([{ ...pris, recu: 0, paye: 0, bloque: true }])).toMatch(/La caisse n’a pas suffi/)
})
it('prévient quand un fournisseur arrête, et ne le propose plus', () => {
  const html = grossistes([{ ...pris, fin: 19 }])
  expect(html).toContain('dernière livraison le jour 19')
  expect(html).not.toContain('Se fournir en gros')
  expect(grossistes([])).toMatch(/^<section><p class="discret">Aucune autre maison ne vend en gros ici/)
})
it('donne le prix, la qualité et la marge avant d’acheter', () => {
  const achat = (f: VueFournisseur) => lire(renderToStaticMarkup(<Achat offres={[f]} onAcheter={rien} />))
  expect(achat(libre)).toMatch(/Prix d’une unité<\/dt><dd>1,30 €.*Qualité<\/dt><dd>70 %.*ses clients<\/dt><dd>900.*marge à ce prix<\/dt><dd class="">0,30 €.*value="120".*>Acheter dès demain</)
  expect(achat({ ...libre, marge: -10 })).toContain('à perte')
  expect(achat({ ...libre, marge: null })).not.toContain('marge')
  expect(achat({ ...pris, besoin: 300 })).toMatch(/value="100".*disabled=""[^>]*>Changer la quantité/)
})

const vente: VueVenteEnGros = { prix: 0, cout: 100, conseille: 130, prixMaximal: 300, excedent: 400, avis: 7, fin: 0, vendu: 0, recette: 0, clients: [] }
const client = { batiment: 'halles', nom: 'Les Halles', maison: 'Maison Vantour', recu: 50 }
const vendre = (plus: Partial<VueVenteEnGros>) => lire(renderToStaticMarkup(<Vente vente={{ ...vente, ...plus }} onVendre={rien} />))
it('propose de vendre l’excédent, à un prix conseillé', () => {
  const html = vendre({})
  expect(html).toMatch(/Tout est réservé à vos bâtiments.*demain<\/dt><dd>400.*Coût d’une unité<\/dt><dd>1,00 €.*\(3,00 € au plus\).*value="1.30".*>Vendre l’excédent</)
  expect(html).not.toContain('Tout garder')
  expect(vendre({ conseille: 80 })).toContain('à perte')
})
it('montre les clients d’une offre, et ce qu’ils ont payé', () => {
  expect(vendre({ prix: 130, vendu: 50, recette: 6500, clients: [client] })).toMatch(/se vend 1,30 €.*hier<\/dt><dd>50, pour 65,00 €.*Les Halles, Maison Vantour.*Reçu hier : 50.*disabled=""[^>]*>Changer le prix.*>Tout garder pour vous</)
  expect(vendre({ prix: 130 })).toContain('Aucun client pour l’instant')
})
it('dit jusqu’à quand ses clients sont livrés une fois l’offre retirée', () => {
  const html = vendre({ prix: 130, fin: 19, clients: [client] })
  expect(html).toMatch(/encore livrés jusqu’au jour 19.*>Remettre en vente</)
  expect(html).not.toContain('Tout garder pour vous')
})
it('mène de l’offre d’un rival à ceux de vos bâtiments qui en ont besoin', () => {
  const boutique = { id: 'b', nom: 'Boutique du Port', x: 0, z: 0, genre: 'boutique' as const, produit: 'Pain', produits: ['pain'], niveau: 1, details: null, rayons: [] }
  const voir = (acheteurs: (typeof boutique)[]) => lire(renderToStaticMarkup(<OffreDUnRival offre={offre} acheteurs={acheteurs} onChoisir={rien} />))
  expect(voir([boutique])).toMatch(/Pain, l’unité<\/dt><dd>1,30 €.*>En acheter pour Boutique du Port</)
  expect(voir([])).toContain('Aucun de vos bâtiments d’ici')
})
