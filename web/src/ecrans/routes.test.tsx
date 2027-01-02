import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueRoute } from '../api/contrat'
import { BonnesTerres } from './Recoltes'
import { Chiffres, cleDeRoute, FicheRoute, ListeDesRoutes, Routes } from './Routes'

const rien = () => {}
const lire = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const route: VueRoute = { de: 'fournil', a: 'phare', villeDe: 'tours', villeA: 'le-mans', nomDe: 'Fournil du Pont', nomA: 'Boutique du Parc', nomVilleDe: 'Tours', nomVilleA: 'Le Mans', produit: 'Pain',
  km: 300, jours: 2, parJour: 50, parUnite: 30, revient: 130, parti: 40, cout: 1200, recu: 0, enRoute: 80, arrivee: 12, bloquee: false, fermee: false }
const fiche = (batiment: string, genre: 'atelier' | 'boutique', routes: VueRoute[]) => lire(renderToStaticMarkup(<Routes batiment={batiment} genre={genre} jour={1} routes={routes} onRoute={rien} />))

it('montre sur chaque bâtiment ses routes, ce qu’elles coûtent par unité et ce qui arrive', () => {
  const html = fiche('fournil', 'atelier', [route, { ...route, de: 'autre', a: 'ailleurs', produit: 'Vin' }])
  expect(html).toContain('<strong>Pain vers Boutique du Parc, Le Mans</strong>')
  expect(html).toContain('Transport : 0,30 € par unité livrée, qui revient alors à 1,30 €')
  expect(html).toContain('Jusqu’à 50 par jour, 300 km en 2 jours')
  expect(html).toContain('Hier : 40 partis, 12,00 € de transport')
  expect(html).toContain('80 en route, prochaine arrivée le jour 12')
  expect(html).toContain('>Fermer la route</button>')
  expect(html).not.toContain('Vin')
  expect(fiche('phare', 'boutique', [route])).toContain('<strong>Pain depuis Fournil du Pont, Tours</strong>')
})
it('dit pourquoi rien ne part', () => {
  expect(fiche('fournil', 'atelier', [{ ...route, parti: 0, cout: 0 }])).toContain('sa ville prend tout, ou la place manque à l’arrivée')
  const bloquee = fiche('fournil', 'atelier', [{ ...route, parti: 0, cout: 0, bloquee: true }])
  expect(bloquee).toContain('La caisse ne suffit pas au transport')
  expect(bloquee).not.toContain('sa ville prend tout')
  const fermee = fiche('fournil', 'atelier', [{ ...route, parti: 0, cout: 0, fermee: true }])
  expect(fermee).toContain('Fermée : ce qui est en route arrive')
  expect(fermee).not.toContain('Fermer la route')
})
it('ouvre une route depuis ce qui produit, jamais depuis une boutique', () => {
  expect(fiche('fournil', 'atelier', [])).toContain('Ouvrir ou changer une route')
  const boutique = fiche('phare', 'boutique', [])
  expect(boutique).toContain('Aucune route n’arrive ici')
  expect(boutique).not.toContain('<summary>')
})
it('donne le coût et la marge avant d’ouvrir', () => {
  const chiffres = (marge: number | null) => lire(renderToStaticMarkup(<Chiffres offre={{ km: 300, jours: 2, parUnite: 30, parJour: 1500, revient: 130, marge }} />))
  expect(chiffres(30)).toMatch(/300 km, 2 jours.*Transport d’une unité<\/dt><dd>0,30 €.*par jour, au plus<\/dt><dd>15,00 €.*à l’arrivée<\/dt><dd>1,30 €.*Marge à l’arrivée<\/dt><dd class="">0,30 €/)
  expect(chiffres(-10)).toContain('à perte')
  expect(chiffres(null)).not.toContain('Marge')
})
it('ouvre d’un clic sur la carte tout ce qui va d’une ville à l’autre', () => {
  const html = lire(renderToStaticMarkup(<FicheRoute routes={[route, { ...route, produit: 'Fromage' }]} onRoute={rien} onEntrer={rien} onFermer={rien} />))
  expect(html).toMatch(/<h2>Tours → Le Mans<\/h2><p>300 km, 2 jours de route.*Pain depuis Fournil du Pont vers Boutique du Parc.*0,30 € par unité livrée.*Fromage.*>Voir Tours<.*>Voir Le Mans</)
  expect(renderToStaticMarkup(<FicheRoute routes={[]} onRoute={rien} onEntrer={rien} onFermer={rien} />)).toBe('')
})
it('liste une fois chaque sens entre deux villes', () => {
  const retour = { ...route, villeDe: 'le-mans', villeA: 'tours', nomVilleDe: 'Le Mans', nomVilleA: 'Tours', enRoute: 0, bloquee: true }
  const html = lire(renderToStaticMarkup(<ListeDesRoutes routes={[route, { ...route, produit: 'Fromage', enRoute: 5 }, retour]} choisi={cleDeRoute(route)} onChoisir={rien} />))
  expect(html.match(/<li>/g)).toHaveLength(2)
  expect(html).toMatch(/aria-pressed="true">Tours → Le Mans<.*85 en route.*aria-pressed="false">Le Mans → Tours<.*caisse vide/)
  expect(renderToStaticMarkup(<ListeDesRoutes routes={[]} choisi={null} onChoisir={rien} />)).toBe('')
})
it('donne sur la carte les villes où la terre est bonne', () => {
  const ville = { id: 'reims', nom: 'Reims', habitants: 1, x: 0, z: 0, besoins: [], parts: [], boutiques: 0, alertes: 0, terrains: 0, prises: 0, limite: 0, offres: [], gros: [], evenement: null, notorietes: [], publicite: null, recoltes: [{ produit: 'Raisin', bonus: 30 }] }
  expect(renderToStaticMarkup(<BonnesTerres villes={[ville, { ...ville, id: 'x', nom: 'Paris', recoltes: [], gros: [] }]} onEntrer={rien} />)).toMatch(/1 ville<.*Reims<.*raisin \+30 %/)
})
