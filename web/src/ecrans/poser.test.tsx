import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VuePlace, VuePlacement, VueVille } from '../api/contrat'
import { BarrePoser, commencer, FichePoser } from './Poser'

const rien = () => {}
const placement: VuePlacement = {
  zones: [
    { nom: 'centre', rayon: 12, prix: 360000, genres: ['boutique'], distance: 1 },
    { nom: 'faubourgs', rayon: 20, prix: 240000, genres: ['boutique', 'atelier'], distance: 2 },
    { nom: 'campagne', rayon: 33, prix: 150000, genres: ['atelier', 'ferme'], distance: 0 },
  ],
  choix: [
    { genre: 'ferme', produit: 'ble', nom: 'Blé', famille: null, capacite: 650, bonus: 30, frais: 9000 },
    { genre: 'atelier', produit: 'pain', nom: 'Pain', famille: 'alimentation', capacite: 500, bonus: 0, frais: 20000 },
    { genre: 'boutique', produit: 'pain', nom: 'Pain', famille: 'alimentation', capacite: 300, bonus: 0, frais: 15000 },
    { genre: 'boutique', produit: 'vase', nom: 'Vase', famille: 'maison', capacite: 300, bonus: 0, frais: 15000 },
  ],
  rayonsMax: 4,
}
const bonne: VuePlace = { refus: '', zone: 'faubourgs', prix: 240000, distance: 2, devis: { remplissage: 270000, attente: 0, risque: false } }
const mauvaise: VuePlace = { ...bonne, refus: 'trop près : Fournil des Halles. Il faut 5 d’écart' }
const lire = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const barre = (genre: 'ferme' | 'atelier' | 'boutique' | null, verdict: VuePlace | null) =>
  lire(renderToStaticMarkup(<BarrePoser placement={placement} ville={{ prises: 15, limite: 32 } as VueVille} projet={genre && commencer(placement, genre)} verdict={verdict} onProjet={rien} />))
const fiche = (genre: 'ferme' | 'atelier' | 'boutique', verdict: VuePlace | null = null) =>
  lire(renderToStaticMarkup(<FichePoser placement={placement} projet={commencer(placement, genre)} verdict={verdict} onProjet={rien} />))

it('a un bouton par genre, et dit les places prises', () => {
  expect(barre(null, null)).toMatch(/>Ferme<.*>Atelier<.*>Boutique<.*15 places prises sur 32/)
  expect(barre(null, null)).not.toMatch(/Extraction|role="status"/)
  expect(barre('atelier', null)).toMatch(/Amenez le bâtiment.*aria-pressed="false">Ferme.*aria-pressed="true">Atelier/)
})
it('dit le prix d’une bonne place, ou pourquoi elle ne l’est pas', () => {
  expect(barre('boutique', bonne)).toMatch(/Faubourgs, 2 400 €<\/strong>, à distance 2 de ses clients\. Un clic construit/)
  expect(barre('atelier', { ...bonne, distance: 0 })).not.toContain('distance')
  expect(barre('boutique', mauvaise)).toMatch(/phrase alerte">trop près : Fournil des Halles\. Il faut 5 d’écart\.</)
  expect(barre('boutique', mauvaise)).not.toContain('Un clic construit')
})
it('fait choisir les produits, et dit ce que vaut chaque zone', () => {
  expect(fiche('boutique')).toMatch(/Boutique à poser.*1 sur 4 au plus.*Pain.*Vase.*Centre<small[^>]*> à distance 1 des clients.*3 600 €.*Faubourgs<small[^>]*> à distance 2 des clients.*2 400 €.*Campagne<\/dt><dd><span[^>]*>pas ici/)
  expect(fiche('ferme')).toMatch(/<select aria-label="Produit".*Blé \(\+30 %\).*Capacité par jour<\/dt><dd>650.*Centre<\/dt><dd><span[^>]*>pas ici.*Campagne<\/dt><dd>1 500 €/)
})
it('annonce le remplissage d’une bonne place seulement', () => {
  expect(fiche('boutique', bonne)).toContain('2 700 €')
  expect(fiche('boutique', mauvaise)).not.toContain('Remplir ses réserves')
})
