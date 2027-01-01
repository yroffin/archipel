import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { Famille, VueBatiment, VueBesoin, VueMaison, VueOffre, VueRayon, VueTerrain, VueUsage, VueVille } from '../api/contrat'
import { Fiche } from './Fiche'
import { ChoixDesRayons, FicheTerrain } from './FicheTerrain'
import { FicheVille } from './FicheVille'
import { Marche } from './Marche'
import { Pays } from './Pays'

const pain: VueRayon = { id: 'pain', produit: 'Pain', regard: 'prix', famille: 'alimentation', prix: 160, prixReference: 160, prixMaximal: 480, pas: 5, cout: 100, demande: 616, part: 0.44 }
const vin: VueRayon = { id: 'vin', produit: 'Vin', regard: 'qualite', famille: 'alimentation', prix: 550, prixReference: 550, prixMaximal: 1650, pas: 5, cout: 340, demande: 90, part: 0.2 }
const boutique: VueBatiment = {
  id: 'b', nom: 'Boutique', x: 0, z: 0, genre: 'boutique', produit: 'Pain', niveau: 1, rayons: [pain],
  details: { etat: 'manque', fait: 500, capacite: 600, frais: 15000, ventes: 400000, depenses: 15000, stocks: [{ produit: 'Pain', quantite: 0, place: 1800, qualite: 0.5 }], prixAgrandir: 1500000, peutPayer: false,
    devis: { remplissage: 180000, attente: 0, risque: false }, arret: 10, reprise: 0, manques: [], gisement: null, revente: 120000, produits: [{ id: 'vin', nom: 'Vin', famille: 'alimentation' }], liens: [{ de: 'a', a: 'b', autre: 'Fournil', arrive: true, produit: 'Pain', ouverte: true }], priorites: [] },
}
const maison: VueMaison = { id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, comptes: null, batiments: [boutique] }
const lanterne: VueVille = { id: 'v', nom: 'Lanterne', habitants: 8000, x: 0, z: 0, besoins: [{ produit: 'Pain', famille: 'alimentation', quantite: 280 }], parts: [], boutiques: 0, alertes: 0, terrains: 4, offres: [] }
const rien = () => {}
const page = (m: VueMaison, b: VueBatiment) => renderToStaticMarkup(<Fiche maison={m} batiment={b} onPrix={rien} onAgrandir={rien} onRayon={rien} onProduit={rien} onLien={rien} onPriorite={rien} onVendre={rien} onFermer={rien} />)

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
  const besoins: VueBesoin[] = [{ produit: 'Pain', famille: 'alimentation', quantite: 280 }, { produit: 'Vin', famille: 'alimentation', quantite: 32 }, { produit: 'Manteau', famille: 'habillement', quantite: 8 }]
  const html = renderToStaticMarkup(<FicheVille ville={{ ...lanterne, besoins, offres: [rivale, offre] }} famille={null} onFamille={rien} onFermer={rien} />)
  expect(html).toMatch(/Pain<\/strong>.*280 par jour.*Vous.*N’achètent rien.*40.*Vin<\/strong>.*32 par jour.*Régie.*N’achètent rien.*70/)
  expect(html).toContain('Personne ne vend ici : manteau (8 par jour).')
})
it('range les boutiques ouvertes par produit', () => {
  const rival: VueMaison = { ...maison, id: 'r', nom: 'Régie', joueur: false, teinte: 'rival', batiments: [{ ...boutique, id: 'c', nom: 'Boutique des Halles', details: null, rayons: [vin, pain] }] }
  const html = renderToStaticMarkup(<Marche maisons={[{ ...maison, batiments: [{ ...boutique, rayons: [pain, vin] }] }, rival]} villes={[lanterne]} terrains={[]} famille={null} onFamille={rien} choisi={null} onChoisir={rien} onRetour={rien} />)
  expect(html).toMatch(/>Pain<\/th>.*1,60 €.*Boutique des Halles.*1,60 €.*>Vin<\/th>.*5,50 €.*Boutique des Halles.*5,50 €/)
  expect(html.match(/rowgroup/g)).toHaveLength(2)
})
const usage: VueUsage = { genre: 'boutique', produit: 'pain', nom: 'Pain', famille: 'alimentation', capacite: 600, frais: 15000, devis: { remplissage: 180000, attente: 0, risque: false } }
const phare: VueTerrain = { id: 't', nom: 'Phare', genre: 'boutique', x: 0, z: 0, prix: 1500000, peutPayer: false, usages: [usage], rayonsMax: 4, gisement: null }
const ficheTerrain = (t: VueTerrain) => renderToStaticMarkup(<FicheTerrain terrain={t} onConstruire={rien} onFermer={rien} />)
it('bloque un terrain trop cher', () => {
  expect(ficheTerrain(phare)).toMatch(/disabled=""[^>]*>Construire pour/)
})
it('prévient quand le remplissage dépasse la caisse, sans interdire l’achat', () => {
  const html = ficheTerrain({ ...phare, peutPayer: true, usages: [{ ...usage, devis: { remplissage: 306000, attente: 435000, risque: true } }] })
  expect(html).toMatch(/jusqu’à 3\s060,00 €.*encore 4\s350,00 €.*votre caisse ne suffit pas/)
  expect(html).not.toContain('disabled')
  expect(ficheTerrain({ ...phare, peutPayer: true })).not.toContain('ne suffit pas')
  const travaux = page(maison, { ...boutique, details: { ...boutique.details!, peutPayer: true, devis: { remplissage: 180000, attente: 0, risque: true } } })
  expect(travaux).toMatch(/Agrandir pour.*jusqu’à 1\s800,00 €.*votre caisse ne suffit pas/)
  expect(travaux).not.toContain('disabled=""><')
})
it('laisse choisir le genre, puis le produit, d’un terrain libre seulement', () => {
  const ferme: VueUsage = { ...usage, genre: 'ferme', produit: 'ble', nom: 'Blé', famille: null }
  const html = ficheTerrain({ ...phare, genre: 'libre', usages: [ferme, { ...ferme, produit: 'lait', nom: 'Lait' }, usage] })
  expect(html).toMatch(/aria-pressed="true">Ferme<.*aria-pressed="false">Boutique</)
  expect(html).toMatch(/<option[^>]*>Blé<\/option><option[^>]*>Lait<\/option><\/select>/)
  expect(ficheTerrain(phare)).not.toContain('<select')
})
it('fait choisir les rayons d’une boutique, de un à quatre', () => {
  const usages = ['pain', 'fromage', 'brioche', 'vin', 'manteau'].map((produit) => ({ ...usage, produit, nom: produit }))
  const cases = (choisis: string[]) => renderToStaticMarkup(<ChoixDesRayons usages={usages} choisis={choisis} max={4} onChoisir={rien} />).match(/<input[^>]*>/g)!.map((c) => `${c.includes('checked') ? 'x' : '-'}${c.includes('disabled') ? '!' : ''}`).join(' ')
  expect(cases(['fromage'])).toBe('- x! - - -') // le dernier ne se retire pas
  expect(cases(['pain', 'vin'])).toBe('x - - x -')
  expect(cases(['pain', 'fromage', 'brioche', 'vin'])).toBe('x x x x -!')
  const libre = ficheTerrain({ ...phare, genre: 'libre', usages })
  expect(libre).toContain('1 sur 4 au plus')
  expect(libre).not.toContain('<select')
})
it('montre les liens, et dit quand un bâtiment rouvre', () => {
  const html = page(maison, boutique)
  expect(html).toMatch(/checked=""[^>]*\/><span>Pain depuis Fournil/)
  expect(html).toMatch(/Ajouter un rayon.*Vin.*Vendre pour 1\s200,00 €/)
  expect(html).not.toContain('Retirer le rayon') // le dernier reste
  const ferme = page(maison, { ...boutique, genre: 'ferme', rayons: [], details: { ...boutique.details!, etat: 'arret', reprise: 42 } })
  expect(ferme).toMatch(/change de produit. Réouverture le jour 42\..*Passer au produit « vin »/)
})
const carriere: VueBatiment = {
  ...boutique, nom: 'Carrière du Coteau', genre: 'extraction', produit: 'Argile', rayons: [],
  details: { ...boutique.details!, etat: 'marche', fait: 250, capacite: 250, produits: [], liens: [], stocks: [{ produit: 'Argile', quantite: 500, place: 750, qualite: 0.5 }], gisement: { reste: 84000, jours: 336 } },
}
it('dit ce qu’il reste dans un gisement, et pour combien de temps', () => {
  const html = page(maison, carriere)
  expect(html).toMatch(/Extrait la veille<\/dt>.*Reste dans le gisement<\/dt><dd>84\s000<\/dd><dt>Durée au rythme actuel<\/dt><dd>336 jours</)
  expect(html).not.toContain('Changer de produit')
  const avec = (gisement: VueBatiment['details'] & object) => page(maison, { ...carriere, details: gisement })
  expect(avec({ ...carriere.details!, gisement: { reste: 40, jours: 0 } })).toContain('moins d’un jour')
  const sansFin = avec({ ...carriere.details!, gisement: { reste: null, jours: null } })
  expect(sansFin).toContain('<dd>sans fin</dd>')
  expect(sansFin).not.toContain('Durée')
  expect(page(maison, boutique)).not.toContain('gisement')
})
it('ferme un site vide, sans proposer de l’agrandir', () => {
  const html = page(maison, { ...carriere, details: { ...carriere.details!, etat: 'vide', fait: 0, frais: 0, gisement: { reste: 0, jours: null } } })
  expect(html).toMatch(/etat vide">Le gisement est vide.*Reste dans le gisement<\/dt><dd>0</)
  expect(html).not.toContain('Agrandir')
})
it('nomme les matières qui manquent à un atelier', () => {
  const html = page(maison, { ...boutique, genre: 'atelier', rayons: [], details: { ...boutique.details!, manques: ['Argile', 'Gaz'] } })
  expect(html).toContain('Il manque des matières : argile, gaz.')
})
it('dit ce que contient un gisement à vendre', () => {
  const site: VueTerrain = { ...phare, genre: 'extraction', gisement: { reste: 60000, jours: 240 }, usages: [{ ...usage, genre: 'extraction', produit: 'gaz', nom: 'Gaz' }] }
  expect(ficheTerrain(site)).toMatch(/Extraction · Gaz.*Reste dans le gisement<\/dt><dd>60\s000<\/dd><dt>Durée à pleine capacité<\/dt><dd>240 jours</)
  expect(ficheTerrain(phare)).not.toContain('gisement')
})
it('range vos villes avant les autres, avec leurs ennuis', () => {
  const chezVous: VueVille = { ...lanterne, id: 't', nom: 'Tours', parts: [{ teinte: 'joueur', part: 0.25 }], boutiques: 2, alertes: 1, terrains: 3 }
  const html = renderToStaticMarkup(<Pays villes={[lanterne, chezVous]} onEntrer={rien} />)
  expect(html).toMatch(/Vos villes.*Tours.*1 alerte.*25.*Autres villes.*Lanterne.*4 à vendre/)
  expect(html).not.toMatch(/Vos villes.*Lanterne.*Autres villes/)
})

it('ne montre dans une ville que les produits de la famille choisie', () => {
  const offre: VueOffre = { boutique: 'b', nom: 'Boutique', maison: 'Régie', teinte: 'rival', produit: 'Pain', distance: 1, prix: 160, part: 0.6 }
  const besoins: VueBesoin[] = [{ produit: 'Pain', famille: 'alimentation', quantite: 280 }, { produit: 'Soupe', famille: 'alimentation', quantite: 80 }, { produit: 'Meuble', famille: 'maison', quantite: 8 }, { produit: 'Carafe', famille: 'maison', quantite: 16 }]
  const ville = { ...lanterne, besoins, offres: [offre, { ...offre, produit: 'Carafe', prix: 1250 }] }
  const voir = (famille: Famille | null) => renderToStaticMarkup(<FicheVille ville={ville} famille={famille} onFamille={rien} onFermer={rien} />)
  expect(voir('maison')).toMatch(/aria-pressed="true">Maison<.*Carafe<\/strong>.*Personne ne vend ici : meuble \(8 par jour\)\./)
  expect(voir('maison')).not.toMatch(/pain|soupe/i)
  expect(voir('alimentation')).not.toMatch(/carafe|meuble/i)
  expect(voir(null)).toMatch(/aria-pressed="true">Tout<.*aria-pressed="false">Alimentation<.*aria-pressed="false">Maison<.*Pain.*Carafe.*soupe.*meuble/)
  expect(voir(null)).not.toContain('Loisirs') // rien à y montrer
})
it('filtre aussi les boutiques ouvertes, et garde le filtre visible quand il cache tout', () => {
  const voir = (famille: Famille | null, rayons = [pain, { ...vin, produit: 'Carafe', famille: 'maison' as const }]) => renderToStaticMarkup(
    <Marche maisons={[{ ...maison, batiments: [{ ...boutique, rayons }] }]} villes={[lanterne]} terrains={[]} famille={famille} onFamille={rien} choisi={null} onChoisir={rien} />)
  expect(voir('maison')).toContain('Carafe</th>')
  expect(voir('maison')).not.toContain('Pain</th>')
  expect(voir('loisirs')).toMatch(/aria-pressed="true">Loisirs<.*Aucune boutique ouverte ici/)
  expect(voir(null, [pain])).not.toContain('Famille de produits') // une seule famille : rien à filtrer
})
it('range par famille les produits à choisir', () => {
  const produits = [{ id: 'drap', nom: 'Drap', famille: null }, { id: 'vin', nom: 'Vin', famille: 'alimentation' }, { id: 'livre', nom: 'Livre', famille: 'loisirs' }] as const
  expect(page(maison, { ...boutique, genre: 'atelier', rayons: [], details: { ...boutique.details!, produits } })).toMatch(/<optgroup label="À transformer">.*Drap.*<optgroup label="Alimentation">.*Vin.*<optgroup label="Loisirs">.*Livre/)
  const usages: VueUsage[] = [usage, { ...usage, produit: 'livre', nom: 'Livre', famille: 'loisirs' }]
  expect(renderToStaticMarkup(<ChoixDesRayons usages={usages} choisis={['pain']} max={4} onChoisir={rien} />)).toMatch(/Alimentation<\/span>.*Pain.*Loisirs<\/span>.*Livre/)
})
it('laisse choisir l’atelier livré d’abord, quand il y en a plusieurs', () => {
  const priorites = [{ atelier: 'c', nom: 'Atelier du Quai', produit: 'Confiture', premier: true }, { atelier: 'd', nom: 'Atelier du Pont', produit: 'Biscuit', premier: false }]
  const voir = (p: typeof priorites) => page(maison, { ...boutique, genre: 'atelier', rayons: [], details: { ...boutique.details!, priorites: p } })
  expect(voir(priorites)).toMatch(/Livrer d’abord.*Tous à égalité.*<option value="c" selected="">Confiture : Atelier du Quai.*Biscuit : Atelier du Pont.*ce qui reste/)
  expect(voir(priorites.map((p) => ({ ...p, premier: false })))).toMatch(/<option value="" selected="">Tous à égalité.*la même part/)
  expect(voir([])).not.toContain('Livrer d’abord')
})
