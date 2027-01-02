import { renderToStaticMarkup } from 'react-dom/server'
import type { ReactElement } from 'react'
import { expect, it } from 'vitest'
import type { VueBourse, VueCotee } from '../api/contrat'
import { Fermee, Marche } from './Bourse'
import { Cotee, limiter } from './Cotee'

const part = (actions: number) => ({ actions, part: actions / 1000, valeur: actions * 15000 })
const sens = { auPlus: 5000, limite: 'jour', prix: [{ actions: 0, prix: 15000 }, { actions: 5000, prix: 15500 }] } as const
const resultat = { jour: 180, nom: 'Maison Rivale', teinte: 'rival', sorte: 'resultat', actions: 0, montant: 94_500_000, jours: 90, effet: 3.2 } as const
const rivale: VueCotee = {
  id: 'rivale', nom: 'Maison Rivale', teinte: 'rival', faillite: false, cours: 15000, valeur: 1_500_000_000, mois: 4.5, trimestre: null, periode: 20, actions: 100_000,
  fondateur: part(40_000), joueur: part(2_000), public: part(58_000), gain: -120_000, dividende: 472, prochaine: 270,
  courbe: [{ jour: 90, cours: 12500, indice: 100, possede: 2000 }, { jour: 180, cours: 14000, indice: 112, possede: 2500 }, { jour: 183, cours: 15000, indice: 120, possede: 2500 }],
  reperes: [resultat, { ...resultat, jour: 183, sorte: 'achat', actions: 2000, montant: 30_000_000, effet: 3 }],
  resultats: [{ jour: 90, jours: 90, resultat: -100_000, dividende: 0 }, { jour: 180, jours: 90, resultat: 94_500_000, dividende: 472 }],
  morceaux: { resultat: 11340, caisse: 2500, batiments: 1000, dette: -200, valeur: 14640 }, achat: sens, vente: { ...sens, auPlus: 2000, limite: 'portefeuille' },
}
const autre: VueCotee = { ...rivale, id: 'autre', nom: 'Autre Comptoir', teinte: 'rival-2', joueur: part(0), public: part(60_000), gain: null, periode: -3 }
const bourse: VueBourse = {
  jour: 183, jours: 0, maisons: [rivale, autre], avenir: [], nouvelles: [resultat], regles: { publication: 90, annees: 3, parJour: 5, plafond: 50, dividende: 50, frais: '1 %' },
  portefeuille: { actions: 2000, valeur: 30_000_000, paye: 30_300_000, hausse: -300_000, dividendes: 180_000, gain: -0.4, prochaine: 270 },
}
const rien = () => {}
const lire = (e: ReactElement) => renderToStaticMarkup(e).replace(/[\u00a0\u202f]/g, ' ')
const marche = (b: Partial<VueBourse> = {}) => lire(<Marche bourse={{ ...bourse, ...b }} periodes={null} onVoir={rien} />)
const fiche = (m: Partial<VueCotee> = {}) => lire(<Cotee maison={{ ...rivale, ...m }} bourse={bourse} caisse={0} periodes={null} onRetour={rien} onEchanger={rien} />)

it('compare les cours depuis 100, avec le nom et la couleur de chaque maison', () => {
  const html = marche()
  expect(html).toContain('ramenés à 100 à leur entrée en bourse')
  expect(html).toMatch(/puce rival"><\/i>Maison Rivale<\/span><strong>\+ 20 %/)
  expect(html).toMatch(/puce rival-2"><\/i>Autre Comptoir<\/span><strong>-3 %/)
  expect(html).toContain('aria-valuetext="Jour 183 · Maison Rivale 120 (150,00 €) · Autre Comptoir 120 (150,00 €)')
  expect(html).not.toContain('NaN')
})
it('coupe chaque maison par propriétaire, avec un trait à la moitié', () => {
  const html = marche()
  expect(html).toContain('aria-label="Fondateur 40 %, Vous 2 %, Public 58 %"')
  expect(html.match(/class="moitie"/g)).toHaveLength(2)
  expect(html).toMatch(/class="personne" title="Public : 58 000 actions, 58 %"/)
})
it('dit ce que valent vos actions, et ce qui a fait bouger les cours', () => {
  const html = marche()
  expect(html).toMatch(/300 000 €<\/p>.*-0,4 %<\/strong> depuis l’achat, dividendes compris/)
  expect(html).toMatch(/Baisse du cours<\/dt><dd>-3 000 €/)
  expect(html).toMatch(/Jour 180<\/span>.*Maison Rivale : résultat publié : 945 k€ en 90 jours<\/span><strong>\+ 3,2 %/)
  expect(marche({ portefeuille: { ...bourse.portefeuille, actions: 0, gain: null } })).toContain('Vous n’en avez pas encore')
})
it('prévient que les actions ne comptent pas dans un objectif de caisse', () => {
  expect(lire(<Marche bourse={bourse} caisseVisee periodes={null} onVoir={rien} />)).toContain('il faudra les vendre')
  expect(marche()).not.toContain('il faudra les vendre')
})
it('montre un résultat le même jour sur la courbe et dans les barres', () => {
  const html = fiche()
  expect(html).toMatch(/class="reperes".*Résultat publié : 945 k€ en 90 jours/)
  expect(html).toContain('aria-valuetext="Jour 180 : 945 000 € en 90 jours, dividende 4,72 € par action"')
  expect(html.match(/class="marque rival"/g)).toHaveLength(2)
  expect(html).toContain('rival perte') // le premier résultat est une perte : sa barre descend
})
it('détaille la valeur d’une action, dette comprise', () => {
  const html = fiche()
  expect(html).toMatch(/3 ans de résultat<\/dt>.*113,40 €.*Dette, à retirer<\/dt>.*-2,00 €.*Valeur d’une action<\/dt>.*146,40 €/)
  expect(fiche({ morceaux: { ...rivale.morceaux, dette: 0 } })).not.toContain('Dette, à retirer')
})
it('n’achète rien sans devis, et dit ce qui arrête un ordre', () => {
  expect(fiche()).toMatch(/<button type="submit" class="principal" disabled="">Acheter</)
  const dire = (auPlus: number, limite: VueCotee['achat']['limite'], vente = false) => limiter({ auPlus, limite, prix: [] }, vente, bourse.regles)
  expect(dire(0, 'moitie')).toBe('Vous avez 50 % de cette maison : on ne peut pas en avoir plus.')
  expect(dire(3, 'moitie')).toContain('le plus possible')
  expect(dire(5000, 'jour')).toContain('5 % d’une maison par jour')
  expect(dire(0, 'caisse')).toContain('ne suffit pas')
  expect(dire(0, 'portefeuille', true)).toBe('Vous n’avez pas d’action à vendre.')
})
it('ne propose plus rien quand la maison est en faillite', () => {
  const html = fiche({ faillite: true, cours: 0, periode: -100 })
  expect(html).toContain('ne valent plus rien')
  expect(html).not.toContain('type="submit"')
})
it('dit quand la bourse ouvre', () => {
  const html = lire(<Fermee bourse={{ ...bourse, maisons: [], avenir: [{ nom: 'Maison Rivale', teinte: 'rival', jour: 90 }] }} />)
  expect(html).toMatch(/pas encore ouverte.*Maison Rivale <span class="discret">au jour 90/)
  expect(lire(<Fermee bourse={{ ...bourse, maisons: [], avenir: [] }} />)).toContain('La bourse est vide')
})
