import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueBilanProduits, VueCout, VueFicheProduit } from '../api/contrat'
import { lireCatalogue } from '../rendu/catalogue.essai'
import { ranger } from '../rendu/rangement'
import { FicheProduit } from './FicheProduit'
import { deLaFamille, Noms } from './Produits'

const matiere = (id: string, nom: string, batiment: string, cout: number): VueFicheProduit => ({ id, nom, batiment, recette: [], travail: cout, cout, vente: null })
/** Ce que le serveur envoie pour ces produits du jeu. */
const produits: VueFicheProduit[] = [
  matiere('ble', 'Blé', 'Ferme', 40), matiere('sable', 'Sable', 'Carrière', 50), matiere('gaz', 'Gaz', 'Puits', 90),
  { id: 'verre', nom: 'Verre', batiment: 'Atelier', travail: 120, cout: 310, vente: null, recette: [{ produit: 'sable', nom: 'Sable', quantite: 2, cout: 100 }, { produit: 'gaz', nom: 'Gaz', quantite: 1, cout: 90 }] },
  { id: 'pain', nom: 'Pain', batiment: 'Atelier', travail: 20, cout: 100, vente: { prix: 160, marge: 60, besoin: 35, regard: 'prix', famille: 'alimentation' }, recette: [{ produit: 'ble', nom: 'Blé', quantite: 2, cout: 80 }] },
  { id: 'carafe', nom: 'Carafe', batiment: 'Atelier', travail: 300, cout: 610, vente: { prix: 1250, marge: 640, besoin: 2, regard: 'qualite', famille: 'maison' }, recette: [{ produit: 'verre', nom: 'Verre', quantite: 1, cout: 310 }] },
]
const fiche = (id: string, fabriques: string[] = [], enRayon: string[] = [], couts: VueCout[] = [], bilan?: VueBilanProduits) => renderToStaticMarkup(
  <FicheProduit produit={produits.find((p) => p.id === id)!} produits={produits} etat={{ fabriques, enRayon, couts }} bilan={bilan} onChoisir={() => {}} />).replace(/[  ]/g, ' ')
/** Les étapes de la chaîne : « Blé : Vous en produisez ». */
const etapes = (html: string) => [...html.matchAll(/<li[^>]*>(.*?)<\/li>/g)].map(([, li]) => li!.replace(/<span[^>]*>/, ' : ').replace(/<[^>]+>/g, ''))

it('donne le coût, le prix et la marge de la carafe, et des lignes qui font la somme exacte', () => {
  const html = fiche('carafe')
  expect(html).toContain('Coût de revient</dt><dd>6,10 €<')
  expect(html).toContain('Prix habituel</dt><dd>12,50 €<')
  expect(html).toContain('Marge</dt><dd>6,40 €<')
  const recette = html.match(/pour une unité<\/h3>(.*?)<\/section>/)![1]!
  const lignes = [...recette.matchAll(/<dd>(\d+),(\d+) €/g)].map(([, e, c]) => Number(e) * 100 + Number(c))
  expect(lignes).toEqual([310, 300])
  expect(html).toContain('2 par jour')
  expect(html).toContain('surtout la qualité')
})

it('ne montre ni recette, ni prix habituel, ni marge pour une matière', () => {
  const html = fiche('ble')
  expect(html).toContain('0,40 €')
  expect(html).not.toMatch(/pour une unité|Travail|Prix habituel|Marge|La demande/)
})

it('dit ce que le joueur produit, et ce qu’il reste à ouvrir', () => {
  expect(etapes(fiche('pain', ['ble']))).toEqual(['Blé : Vous en produisez', 'Pain : Atelier et boutique à ouvrir'])
  expect(etapes(fiche('pain', ['ble', 'pain']))).toEqual(['Blé : Vous en produisez', 'Pain : Boutique à ouvrir'])
  expect(etapes(fiche('pain', ['ble', 'pain'], ['pain']))).toEqual(['Blé : Vous en produisez', 'Pain : Vous en produisez'])
  // L'atelier de pain est revendu : la boutique reste.
  expect(etapes(fiche('pain', ['ble'], ['pain']))).toEqual(['Blé : Vous en produisez', 'Pain : Atelier à ouvrir'])
  expect(etapes(fiche('carafe'))).toEqual(['Sable : Carrière à ouvrir', 'Gaz : Puits à ouvrir', 'Verre : Atelier à ouvrir', 'Carafe : Atelier et boutique à ouvrir'])
})

it('pose un vrai bouton par produit du catalogue, et n’éclaire que la chaîne choisie', () => {
  const catalogue = lireCatalogue('\n  - id: tarte\n    nom: Tarte\n    travail: 1\n    recette:\n      - { produit: ble, quantite: 3 }\n    prix_reference: 4\n    besoin: 2\n    clients: prix\n')
  const page = (choisi: string | null) => renderToStaticMarkup(<Noms produits={catalogue} places={ranger(catalogue)} choisi={choisi} onChoisir={() => {}} />)
  const html = page('carafe')
  expect(html.match(/<button /g)).toHaveLength(catalogue.length)
  expect([...html.matchAll(/data-ancre="(\w+)" class="eclaire"/g)].map(([, id]) => id).sort()).toEqual(['carafe', 'gaz', 'sable', 'verre'])
  expect([...html.matchAll(/aria-pressed="true"/g)]).toHaveLength(1)
  expect([...html.matchAll(/data-lien="([^"]+)">/g)].map(([, lien]) => lien).sort()).toEqual(['gaz verre', 'sable verre', 'verre carafe'])
  expect(page('tarte')).toMatch(/data-lien="ble tarte">× 3</)
  expect(page(null)).not.toContain('eclaire')
})

it('garde d’une famille ses produits vendus, et toute leur chaîne', () => {
  const ids = (famille: Parameters<typeof deLaFamille>[1]) => deLaFamille(lireCatalogue(), famille).map((p) => p.id).sort()
  expect(ids('loisirs')).toEqual(['acier', 'batterie', 'bois', 'cable', 'circuit', 'cuivre', 'fer', 'gaz', 'jouet', 'lithium', 'livre', 'moteur', 'papier', 'petrole', 'plastique', 'radio', 'sable', 'velo', 'verre'])
  expect(ids('equipement')).toEqual(['acier', 'batterie', 'bois', 'cable', 'circuit', 'cuivre', 'fer', 'gaz', 'lithium', 'moteur', 'outils', 'petrole', 'planche', 'plastique', 'sable', 'telephone', 'verre', 'voiture'])
  expect(ids('habillement')).toEqual(['chaussures', 'cuir', 'drap', 'laine', 'manteau', 'peau'])
  expect(ids(null)).toHaveLength(50)
})

it('montre ce qu’a vraiment coûté le stock du joueur, et la marge qui reste', () => {
  const html = fiche('pain', [], [], [{ produit: 'pain', cout: 118, marge: 42 }])
  expect(html).toMatch(/Coût de revient<\/dt><dd>1,18 €.*Marge<\/dt><dd>0,42 €.*reviendrait à 1,00 €/)
  expect(fiche('ble', [], [], [{ produit: 'pain', cout: 118, marge: 42 }])).toContain('0,40 €')
})

it('montre ce qu’un produit a rapporté, ville par ville', () => {
  const vide = { id: '', nom: '', famille: null, vendus: 0, ventes: 0, cout: 0, frais: 0, resultat: 0, villes: [] }
  const bilan = { jours: 30, depuis: null, nonAttribue: vide, total: vide, produits: [{ ...vide, id: 'pain', nom: 'Pain', vendus: 900, resultat: 5000, villes: [{ nom: 'Angers', vendus: 700, resultat: 9000 }, { nom: 'Tours', vendus: 200, resultat: -4000 }] }] }
  const html = fiche('pain', [], [], [], bilan)
  expect(html).toMatch(/Les 30 derniers jours.*Angers<\/td><td>700<\/td><td class="">90,00 €.*Tours<\/td><td>200<\/td><td class="alerte"><span[^>]*>▼ <\/span>-40,00 €.*En tout<\/td><td>900<\/td><td class="">50,00 €/)
  expect(fiche('carafe', [], [], [], bilan)).not.toContain('vous rapporte')
  // Sur une map à un niveau, il n'y a que le total.
  expect(fiche('pain', [], [], [], { ...bilan, produits: [{ ...bilan.produits[0]!, villes: [] }] })).toMatch(/En tout<\/td><td>900/)
})
