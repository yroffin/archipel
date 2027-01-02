import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueFournisseur, VueOffreEnGros, VuePrixDeGros, VueVenteEnGros } from '../api/contrat'
import { Achat, Acheteurs, Grossistes, OffreDUnRival, OffresDeGros, Vente } from './Gros'
import { type OffreARevendre, Revendre } from './Revendre'

const rien = () => {}
const gestes = { onRevendre: rien, onPoser: rien, onChoisir: rien }
const lire = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const offre: VueOffreEnGros = { batiment: 'four', nom: 'Fournil du Quai', maison: 'Régie Brumeval', teinte: 'rival', produit: 'Pain', prix: 130, qualite: 0.7, quantite: 900, revente: null }
const libre: VueFournisseur = { offre, besoin: 120, marge: 30, parJour: 0, recu: 0, paye: 0, bloque: false, fin: 0 }
const pris: VueFournisseur = { ...libre, parJour: 100, recu: 100, paye: 13000 }
const grossistes = (fournisseurs: VueFournisseur[]) => lire(renderToStaticMarkup(<Grossistes batiment="b" fournisseurs={fournisseurs} onNegoce={rien} onChoisir={rien} />))

it('montre dans la ville chaque offre de gros : vendeur, prix, qualité et quantité', () => {
  const html = lire(renderToStaticMarkup(<OffresDeGros {...gestes} offres={[offre, { ...offre, batiment: 'puits', nom: 'Puits', produit: 'Gaz', prix: 78 }]} />))
  expect(html).toMatch(/Pain<\/strong>.*puce rival.*title="Régie Brumeval">Fournil du Quai<.*<td>1,30 €<\/td><td>70 %<\/td><td>900<\/td>.*Gaz<.*0,78 €/)
  expect(renderToStaticMarkup(<OffresDeGros {...gestes} offres={[]} />)).toContain('Aucune maison n’a d’excédent')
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

const vente: VueVenteEnGros = { prix: 0, cout: 100, conseille: 130, prixMaximal: 300, excedent: 400, avis: 7, fin: 0, vendu: 0, recette: 0, clients: [], villes: [] }
const client = { batiment: 'halles', nom: 'Les Halles', maison: 'Maison Vantour', ville: '', vendu: 50, enRoute: 0, fin: 0 }
const vendre = (plus: Partial<VueVenteEnGros>) => lire(renderToStaticMarkup(<Vente batiment="a" jour={1} vente={{ ...vente, ...plus }} onVendre={rien} onExclure={rien} />))
it('propose de vendre l’excédent, à un prix conseillé', () => {
  const html = vendre({})
  expect(html).toMatch(/Tout est réservé à vos bâtiments.*demain<\/dt><dd>400.*Coût d’une unité<\/dt><dd>1,00 €.*\(3,00 € au plus\).*value="1.30".*>Vendre l’excédent</)
  expect(html).not.toContain('Tout garder')
  expect(vendre({ conseille: 80 })).toContain('à perte')
})
it('montre les clients d’une offre, et ce qu’ils ont payé', () => {
  expect(vendre({ prix: 130, vendu: 50, recette: 6500, clients: [client] })).toMatch(/se vend 1,30 €.*hier<\/dt><dd>50, pour 65,00 €.*Les Halles, Maison Vantour.*Vendu hier : 50.*disabled=""[^>]*>Changer le prix.*>Tout garder pour vous</)
  expect(vendre({ prix: 130 })).toContain('Aucun client pour l’instant')
})
it('dit jusqu’à quand ses clients sont livrés une fois l’offre retirée', () => {
  const html = vendre({ prix: 130, fin: 19, clients: [client] })
  expect(html).toMatch(/encore livrés jusqu’au jour 19.*>Remettre en vente</)
  expect(html).not.toContain('Tout garder pour vous')
})
it('mène de l’offre d’un rival à ceux de vos bâtiments qui en ont besoin', () => {
  const boutique = { id: 'b', nom: 'Boutique du Port', x: 0, z: 0, genre: 'boutique' as const, produit: 'Pain', produits: ['pain'], niveau: 1, details: null, rayons: [] }
  const voir = (acheteurs: (typeof boutique)[]) => lire(renderToStaticMarkup(<OffreDUnRival {...gestes} offre={offre} offres={[offre]} acheteurs={acheteurs} />))
  expect(voir([boutique])).toMatch(/Pain, l’unité<\/dt><dd>1,30 €.*>En acheter pour Boutique du Port</)
  expect(voir([])).toContain('Aucun de vos bâtiments d’ici')
})

const revendable: OffreARevendre = { ...offre, batiment: 'chai', nom: 'Chai du Quai', produit: 'Vin', prix: 442, revente: { produit: 'vin', habituel: 550, marge: 108, demande: 90, boutiques: [{ id: 'b', nom: 'Boutique du Port', refus: '' }] } }
const sansRayon = (boutiques: OffreARevendre['revente']['boutiques']): OffreARevendre => ({ ...revendable, revente: { ...revendable.revente, boutiques } })
const revendre = (...offres: OffreARevendre[]) => lire(renderToStaticMarkup(<Revendre {...gestes} offres={offres} />))
it('donne le prix d’achat, le prix en rayon, la marge et la quantité avant de revendre', () => {
  expect(revendre(revendable)).toMatch(/Prix d’achat<\/dt><dd>4,42 €.*habituel en rayon<\/dt><dd>5,50 €.*Marge par unité<\/dt><dd class="">1,08 €.*disponible<\/dt><dd>900.*Boutique du Port.*value="90".*<button type="submit" class="principal">Ouvrir le rayon/)
  expect(revendre({ ...revendable, quantite: 30 })).toContain('value="30"')
  expect(revendre({ ...revendable, revente: { ...revendable.revente, marge: -10 } })).toContain('à perte')
})
it('propose d’abord la première offre, et laisse choisir le vendeur et la boutique', () => {
  const html = revendre(revendable, { ...revendable, batiment: 'cave', nom: 'Cave des Halles', prix: 460 })
  expect(html).toMatch(/aria-label="Vendeur en gros".*<option value="chai" selected="">4,42 € : Chai du Quai.*<option value="cave">4,60 € : Cave des Halles/)
  expect(html).toContain('<dd>4,42 €</dd>')
  expect(html).not.toContain('aria-label="Boutique"')
  expect(revendre(sansRayon([{ id: 'p', nom: 'Pleine', refus: 'une boutique a quatre rayons au plus' }, { id: 'b', nom: 'Port', refus: '' }, { id: 'g', nom: 'Gare', refus: '' }]))).toMatch(/aria-label="Boutique"><option value="b" selected="">Port<\/option><option value="g">Gare<\/option><\/select>/)
})
it('dit pourquoi aucune boutique ne peut le vendre, et mène au remède', () => {
  const pleine = revendre(sansRayon([{ id: 'b', nom: 'Boutique du Port', refus: 'une boutique a quatre rayons au plus' }]))
  expect(pleine).toMatch(/class="lien">Boutique du Port<\/button><p>Impossible ici : une boutique a quatre rayons au plus\..*>Ouvrir une boutique neuve</)
  expect(pleine).not.toContain('Ouvrir le rayon')
  expect(revendre(sansRayon([]))).toMatch(/Vous n’avez pas de boutique dans cette ville.*>Ouvrir une boutique neuve</)
  expect(renderToStaticMarkup(<Revendre {...gestes} onPoser={null} offres={[sansRayon([])]} />)).not.toContain('boutique neuve')
})
it('propose de revendre depuis la fiche du rival et depuis les offres de la ville', () => {
  const fiche = renderToStaticMarkup(<OffreDUnRival {...gestes} offre={revendable} offres={[revendable]} acheteurs={[]} />)
  expect(fiche).toContain('<summary>Revendre ici</summary>')
  expect(fiche).not.toContain('Aucun de vos bâtiments')
  expect(renderToStaticMarkup(<OffresDeGros {...gestes} offres={[revendable, offre]} />).match(/Revendre ici/g)).toHaveLength(1) // une matière ne se revend pas
})

const chiffre: VuePrixDeGros = { vendable: true, villes: [{ nom: 'Tours', km: 0, boutiques: 1 }, { nom: 'Paris', km: 206, boutiques: 3 }], prixMax: 915, gisements: [] }
const acheteurs = (plus: Partial<VuePrixDeGros>) => lire(renderToStaticMarkup(<Acheteurs chiffre={{ ...chiffre, ...plus }} onPrix={rien} />))
it('dit combien de boutiques rivales gagneraient à ce prix, et dans quelles villes', () => {
  expect(acheteurs({})).toMatch(/4 boutiques de concurrents y gagneraient : Tours, Paris \(3\)\..*Au-delà de 9,15 €/)
  expect(acheteurs({ villes: [{ nom: 'Tours', km: 0, boutiques: 1 }] })).toContain('Une boutique de concurrent y gagnerait : Tours.')
})
it('dit le prix à ne pas dépasser quand aucun rival n’y gagnerait', () => {
  expect(acheteurs({ villes: [] })).toMatch(/class="alerte">Trop cher : aucun concurrent n’y gagnerait\. Ne dépassez pas 9,15 €\..*>Mettre ce prix</)
  expect(acheteurs({ villes: [], prixMax: 0 })).toContain('ne peut en ouvrir un rayon')
  expect(acheteurs({ vendable: false, villes: [], prixMax: 0 })).toContain('Aucune boutique n’en vend')
})
it('prévient quand ces clients videraient un gisement plus tôt', () => {
  expect(acheteurs({ gisements: [{ nom: 'Carrière du Coteau', avant: 290, apres: 205 }] })).toContain('Carrière du Coteau : avec ces clients, le gisement serait vide vers le jour 205, au lieu du jour 290.')
  expect(acheteurs({ gisements: [{ nom: 'Carrière du Coteau', avant: 0, apres: 205 }] })).toContain('vers le jour 205.')
})
it('nomme la ville d’un client lointain, et laisse exclure celles où l’on a une boutique', () => {
  const html = vendre({ prix: 130, clients: [{ ...client, ville: 'Paris', enRoute: 80, fin: 19 }], villes: [{ id: 'tours', nom: 'Tours', exclue: false }, { id: 'paris', nom: 'Paris', exclue: true }] })
  expect(html).toMatch(/Les Halles, Paris, Maison Vantour.*Vendu hier : 50, 80 en route.*livré jusqu’au jour 19/)
  expect(html).toMatch(/à ne pas livrer.*<input type="checkbox"\/><span>Tours.*<input type="checkbox" checked=""\/><span>Paris/)
  expect(vendre({})).not.toContain('à ne pas livrer')
})
