import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { Etat, VueBilan, VueComptes, VueMaison } from '../api/contrat'
import { Bandeau } from './Bandeau'
import { Colonne } from './Colonne'
import { DEPART, type Navigation } from './navigation'

const etat: Etat = {
  partie: 'p', carte: 'France', niveaux: 2, ville: '', fond: [], relief: null, cadre: { x: 0, z: 0, rayon: 1 }, terrains: [], placement: null,
  jour: 1, vitesse: 1, vitesses: [0, 1], finie: false, maisons: [], villes: [], liens: [], journal: [], fabriques: [], enRayon: [], alertes: [], chaines: [], evenements: [], couts: [], routes: [], commandes: [], banque: { durees: [], minimum: 0, dette: 0, libre: 0, plafond: 0, revente: 0, resultat: 0, jours: 90, partRevente: 100, partResultat: 100, decouvert: '', emprunts: [] }, objectif: null, acquereur: '', menace: null,
}
const neant = { id: '', nom: '', famille: null, vendus: 0, ventes: 0, cout: 0, frais: 0, resultat: 0, villes: [] }
const bilan: VueBilan = { parProduit: { jours: 0, depuis: null, produits: [], nonAttribue: neant, total: neant }, jours: 0, villes: [], total: { id: '', nom: '', ventes: 0, depenses: 0, achats: 0, transport: 0, publicite: 0, resultat: 0 }, investi: 0, interets: 0, emprunte: 0, place: 0, leve: 0, premierJour: 0, caisses: [], resultats: [] }
const rien = () => {}
const page = (chiffres: Omit<VueComptes, 'bilan' | 'avantFaillite'>, avantFaillite: number | null = null) => {
  const comptes = { ...chiffres, avantFaillite, bilan }
  const maison: VueMaison = { id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, absorbee: false, comptes, batiments: [] }
  return renderToStaticMarkup(<Bandeau etat={etat} maison={maison} onVitesse={rien} onCarte={rien} />)
}

const colonne = (n: Partial<Navigation>, menace = false) => renderToStaticMarkup(<Colonne navigation={{ ...DEPART, ...n }} menace={menace} onCarte={rien} onProduits={rien} onBourse={rien} onVolet={rien} />)
const pages = (html: string) => [...html.matchAll(/aria-pressed="(\w+)">.*?<\/svg>([^<]+)</g)].map(([, ouverte, nom]) => ouverte === 'true' ? nom!.toUpperCase() : nom)
it('porte le nom du jeu, et mène à chaque page', () => {
  expect(colonne({})).toContain('Pignon sur rue</span></h1>')
  expect(pages(colonne({}))).toEqual(['CARTE', 'Produits', 'Commandes', 'Comptes', 'Banque', 'Bourse', 'Journal', 'Partie'])
  expect(pages(colonne({ produits: true }))).toEqual(['Carte', 'PRODUITS', 'Commandes', 'Comptes', 'Banque', 'Bourse', 'Journal', 'Partie'])
  expect(pages(colonne({ produits: true, volet: 'comptes' }))).toEqual(['Carte', 'Produits', 'Commandes', 'COMPTES', 'Banque', 'Bourse', 'Journal', 'Partie'])
  expect(pages(colonne({ bourse: true }))).toEqual(['Carte', 'Produits', 'Commandes', 'Comptes', 'Banque', 'BOURSE', 'Journal', 'Partie'])
})
it('signale sur la bourse qu’un rival peut prendre la maison', () => {
  expect(colonne({}, true)).toMatch(/class="bourse".*Bourse<span class="compte grave" title="Un rival peut prendre votre maison">!/)
  expect(colonne({})).not.toContain('grave')
})
it('dit où l’on est, et ramène à la carte', () => {
  const ici = (e: Partial<Etat>) => renderToStaticMarkup(<Bandeau etat={{ ...etat, ...e }} maison={{ id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, absorbee: false, comptes: null, batiments: [] }} onVitesse={rien} onCarte={rien} />)
  const angers = { id: 'angers', nom: 'Angers', habitants: 1, x: 0, z: 0, besoins: [], parts: [], boutiques: 0, alertes: 0, terrains: 0, prises: 0, limite: 0, offres: [], evenement: null, recoltes: [], gros: [], notorietes: [], publicite: null }
  expect(ici({ ville: 'angers', villes: [angers] })).toMatch(/<button type="button">France<\/button> › <strong>Angers</)
  expect(ici({})).toMatch(/<strong>France<\/strong><\/p>/)
})
it('dit quelle maison on regarde en bourse, et ramène au marché', () => {
  const ici = (detail?: string) => renderToStaticMarkup(<Bandeau etat={{ ...etat, ville: 'angers' }} page={{ nom: 'Bourse', detail, onRetour: rien }} maison={{ id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, absorbee: false, comptes: null, batiments: [] }} onVitesse={rien} onCarte={rien} />)
  expect(ici()).toMatch(/class="chemin"><strong>Bourse<\/strong>/)
  expect(ici('Maison Rivale')).toMatch(/<button type="button">Bourse<\/button> › <strong>Maison Rivale</)
})
it('montre la caisse et les pertes en euros', () => {
  const html = page({ tresorerie: 800, ventes: 0, depenses: 1200, reputation: 0.5 })
  expect(html).toContain('>8,00 €<')
  expect(html).toContain('>-12,00 €<')
})
it('dit ce qui reste avant la faillite quand la caisse est négative', () => {
  expect(page({ tresorerie: -50000, ventes: 0, depenses: 0, reputation: 0.5 }, 150000)).toMatch(/Avant la faillite.*il reste 1\s500 €/)
  expect(page({ tresorerie: 50000, ventes: 0, depenses: 0, reputation: 0.5 })).not.toContain('faillite')
})
it('montre l’objectif et les jours restants, tant qu’il se joue', () => {
  const ici = (objectif: Etat['objectif']) => renderToStaticMarkup(<Bandeau etat={{ ...etat, objectif }} maison={{ id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, absorbee: false, comptes: null, batiments: [] }} onVitesse={rien} onCarte={rien} />).replace(/[\u00a0\u202f]/g, ' ')
  const million = { but: 'caisse', texte: 'avoir', fait: 25_000_000, voulu: 100_000_000, jours: 120, apport: 0, issue: null } as const
  expect(ici(million)).toMatch(/Objectif : <\/span>encore 120 jours<\/dt><dd>250 000 € sur 1 000 000 €<.*width:25%/)
  expect(ici({ ...million, jours: 0 })).toContain('échéance demain')
  expect(ici(null)).not.toContain('Objectif')
  expect(ici({ ...million, issue: { jour: 9, gagnee: true, bilan: true } })).not.toContain('Objectif')
  expect(ici({ ...million, issue: { jour: 9, gagnee: true, bilan: true } })).toContain('disabled')
  expect(ici({ ...million, issue: { jour: 9, gagnee: true, bilan: false } })).not.toContain('disabled')
})
