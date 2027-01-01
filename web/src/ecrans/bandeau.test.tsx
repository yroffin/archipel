import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { Etat, VueBilan, VueComptes, VueMaison } from '../api/contrat'
import { Bandeau } from './Bandeau'

const etat: Etat = {
  partie: 'p', carte: 'France', niveaux: 2, ville: '', fond: [], relief: null, cadre: { x: 0, z: 0, rayon: 1 }, terrains: [],
  jour: 1, vitesse: 1, vitesses: [0, 1], finie: false, maisons: [], villes: [], liens: [], journal: [], fabriques: [], enRayon: [],
}
const bilan: VueBilan = { jours: 0, villes: [], total: { id: '', nom: '', ventes: 0, depenses: 0, resultat: 0 }, investi: 0, premierJour: 0, caisses: [], resultats: [] }
const rien = () => {}
const page = (chiffres: Omit<VueComptes, 'bilan' | 'avantFaillite'>, avantFaillite: number | null = null, produits = false) => {
  const comptes = { ...chiffres, avantFaillite, bilan }
  const maison: VueMaison = { id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, comptes, batiments: [] }
  return renderToStaticMarkup(<Bandeau etat={etat} maison={maison} onVitesse={rien} produits={produits} onComptes={rien} onProduits={rien} onCartes={rien} />)
}

it('porte le nom du jeu', () => {
  expect(page({ tresorerie: 0, ventes: 0, depenses: 0, reputation: 0.5 })).toContain('<h1>Pignon sur rue ')
})
it('ouvre et ferme la page des produits par un bouton, enfoncé tant qu’elle est là', () => {
  const chiffres = { tresorerie: 0, ventes: 0, depenses: 0, reputation: 0.5 }
  expect(page(chiffres)).toContain('aria-pressed="false">Produits</button>')
  expect(page(chiffres, null, true)).toContain('aria-pressed="true">Produits</button>')
})
it('montre la caisse et les pertes en euros, au centime près', () => {
  const html = page({ tresorerie: 800, ventes: 0, depenses: 1200, reputation: 0.5 })
  expect(html).toContain('>8,00 €<')
  expect(html).toContain('>-12,00 €<')
})
it('dit ce qui reste avant la faillite quand la caisse est négative', () => {
  expect(page({ tresorerie: -50000, ventes: 0, depenses: 0, reputation: 0.5 }, 150000)).toMatch(/Avant la faillite.*il reste 1\s500,00 €/)
  expect(page({ tresorerie: 50000, ventes: 0, depenses: 0, reputation: 0.5 })).not.toContain('faillite')
})
