import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { Etat, VueAlea, VueAlerte, VueBatiment, VueChaine, VueMaillon, VueMaison, VueMenace, VueVille } from '../api/contrat'
import { dire, euros, raconter, rythme } from '../textes'
import { ARegler, Chaines, Gauche } from './Gauche'
import { chercher, Pays } from './Pays'

const rien = () => {}
const rupture: VueAlerte = { souci: 'rupture', produit: 'Pain', ville: 'angers', nomVille: 'Angers', batiment: 'fournil', nom: 'Fournil du Marché', fait: 500, voulu: 758, fournisseurs: 1, suffit: false, touches: ['gare', 'marche'], ailleurs: '', commande: 0, filon: 0, atelier: '', manquera: 0, parRoute: false, enGros: false }
const lire = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const ville = (id: string, nom: string, plus: Partial<VueVille> = {}): VueVille => ({ id, nom, habitants: 65000, x: 0, z: 0, besoins: [], parts: [], boutiques: 0, alertes: 0, terrains: 4, prises: 0, limite: 0, offres: [], evenement: null, recoltes: [], gros: [], notorietes: [], publicite: null, ...plus })
const batiment = (id: string, nom: string, genre: VueBatiment['genre']): VueBatiment => ({ id, nom, x: 0, z: 0, genre, produit: '', produits: [], niveau: 1, details: null, rayons: [] })
const maison: VueMaison = { id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, absorbee: false, comptes: null, batiments: [batiment('ferme', 'Ferme du Marché', 'ferme'), batiment('fournil', 'Fournil du Marché', 'atelier'), batiment('marche', 'Boutique du Marché', 'boutique'), batiment('gare', 'Boutique de la Gare', 'boutique')] }

it('dit chaque problème avec sa cause et ses deux chiffres', () => {
  const textes = (plus: Partial<VueAlerte>) => { const { titre, cause } = dire({ ...rupture, ...plus }); return lire(`${titre} | ${cause}`) }
  expect(textes({})).toBe('Plus de pain | Fournil du Marché : 500 par jour, pour 758 demandés')
  expect(textes({ fournisseurs: 3 })).toContain('Fournil du Marché et 2 autres : 500 par jour')
  expect(textes({ fait: 800, suffit: true })).toMatch(/800 par jour, pour 758 demandés\. Les réserves se remplissent$/)
  expect(textes({ fournisseurs: 0, nom: 'Boutique de la Gare' })).toBe('Plus de pain | Boutique de la Gare : aucun bâtiment relié n’en livre')
  expect(textes({ fournisseurs: 0, nom: 'Boutique de la Gare', parRoute: true, fait: 30 })).toBe('Plus de pain | Boutique de la Gare : 30 par jour venus d’ailleurs, pour 758 demandés')
  expect(textes({ fournisseurs: 0, nom: 'Boutique de la Gare', parRoute: true, fait: 0 })).toBe('Plus de pain | Boutique de la Gare : rien n’est arrivé par la route hier')
  expect(textes({ fournisseurs: 0, nom: 'Boutique de la Gare', enGros: true, fait: 30 })).toBe('Plus de pain | Boutique de la Gare : 30 par jour achetés à d’autres, pour 758 demandés')
  expect(textes({ fournisseurs: 0, nom: 'Boutique de la Gare', enGros: true, fait: 0 })).toBe('Plus de pain | Boutique de la Gare : son fournisseur en gros n’a rien livré hier')
  expect(textes({ fait: 500, voulu: 300, commande: 450 })).toBe('Plus de pain | Fournil du Marché : 500 par jour, pour 300 demandés. Une commande en a pris 450')
  expect(textes({ souci: 'retard', fait: 90, voulu: 100 })).toBe('Commande de pain en retard | Fournil du Marché : 90 par jour, il en faudrait 100')
  expect(textes({ souci: 'retard', fournisseurs: 0, fait: 0, voulu: 100 })).toBe('Commande de pain en retard | Aucun atelier n’en fait ici, il en faudrait 100 par jour')
  expect(textes({ souci: 'matiere', produit: 'Argile', nom: 'Carrière' })).toMatch(/^Manque d’argile \| Carrière : 500/)
  expect(textes({ souci: 'taille', produit: '', nom: 'Boutique de la Gare', fait: 600 })).toBe('Boutique de la Gare trop petite | 600 ventes par jour au plus, pour 758 clients')
  expect(textes({ souci: 'trop', produit: 'Fromage', nom: 'Fromagerie', fait: 1500, voulu: 186 })).toBe('Trop de fromage | Fromagerie : 1 500 en réserve, 186 vendus par jour')
})
it('montre les problèmes avec une forme en plus de la couleur, et la ville sur la carte seulement', () => {
  const page = (alertes: VueAlerte[], carte: boolean) => renderToStaticMarkup(<ARegler alertes={alertes} carte={carte} onVoir={rien} onAilleurs={rien} onDefendre={rien} />)
  expect(page([rupture, { ...rupture, souci: 'trop' }], false)).toMatch(/forme grave" role="img" aria-label="Grave".*forme gene" role="img" aria-label="Gênant"/)
  expect(page([rupture], false)).not.toContain('Angers')
  expect(page([rupture, { ...rupture, nomVille: 'Le Mans' }], true)).toMatch(/Plus de pain à Angers<.*Plus de pain au Mans</)
  expect(page([], true)).toContain('Rien à régler')
  const sept = Array.from({ length: 7 }, (_, i) => ({ ...rupture, batiment: `f${i}` }))
  expect(page(sept, true)).toMatch(/2 autres problèmes/)
  expect(page(sept, true).match(/<li>/g)).toHaveLength(7)
})

it('propose de se fournir ailleurs quand une matière manque ou va manquer', () => {
  const page = (x: VueAlerte) => lire(renderToStaticMarkup(<ARegler alertes={[x]} carte={false} onVoir={rien} onAilleurs={rien} onDefendre={rien} />))
  const gaz: VueAlerte = { ...rupture, souci: 'matiere', produit: 'Gaz', nom: 'Poterie', batiment: 'poterie', fournisseurs: 0, fait: 250, ailleurs: 'poterie' }
  expect(page(gaz)).toMatch(/Manque de gaz.*Poterie : 250 par jour achetés ailleurs, pour 758 demandés.*>Se fournir ailleurs<\/button>/)
  expect(page({ ...gaz, souci: 'epuise', nom: 'Puits', fait: 500, voulu: 19, filon: 125, atelier: 'Poterie', manquera: 375 })).toMatch(/Bientôt moins de gaz.*Puits : encore 19 jours à 500 par jour, puis 125\. Il en manquera 375 par jour pour Poterie.*Se fournir ailleurs/)
  expect(page(rupture)).not.toContain('Se fournir ailleurs')
})

const maillon = (plus: Partial<VueMaillon>): VueMaillon => ({ nom: 'Blé', genre: 'ferme', batiments: ['ferme'], etat: 'marche', fait: 1177, vides: 0, parRoute: false, enGros: false, ...plus })
it('dit l’état de chaque maillon', () => {
  const dits = [maillon({}), maillon({ etat: 'plein' }), maillon({ etat: 'manque' }), maillon({ batiments: [], etat: 'marche' }), maillon({ batiments: [], parRoute: true }), maillon({ batiments: [], enGros: true }), maillon({ etat: 'arret' }), maillon({ etat: 'panne' }), maillon({ etat: 'epuise' }),
    maillon({ genre: 'boutique', batiments: ['a', 'b'], etat: 'manque', vides: 2 }), maillon({ genre: 'boutique', vides: 1, etat: 'manque' }), maillon({ genre: 'boutique', etat: 'sature' })]
  expect(dits.map(rythme).map(lire)).toEqual(['1 177 / j', 'plein', 'à court', 'à ouvrir', 'par la route', 'en gros', 'fermé', 'en panne', 'épuisé', '2 vides', '1 vide', 'trop petite'])
})
it('suit chaque produit de la matière à la boutique, et montre deux fois un bâtiment partagé', () => {
  const ble = maillon({ etat: 'plein' })
  const chaines: VueChaine[] = ['Pain', 'Biscuit'].map((nom) => ({ nom, maillons: [ble, maillon({ nom, genre: 'atelier', batiments: nom === 'Pain' ? ['fournil'] : [] }), maillon({ nom: '', genre: 'boutique', batiments: ['marche', 'gare'] })] }))
  const html = renderToStaticMarkup(<Chaines chaines={chaines} maison={maison} choisi="fournil" onChoisir={rien} />)
  const boutons = [...html.matchAll(/<button type="button" class="maillon (\w+)"([^>]*)><span>([^<]+)<.*?<small>(?:<span[^>]*><\/span>)?([^<]+)</g)].map(([, etat, plus, nom, dit]) => `${nom} ${etat} ${lire(dit!)}${plus!.includes('disabled') ? ' !' : ''}`)
  expect(boutons).toEqual(['Blé plein plein', 'Pain marche 1 177 / j', 'Boutiques marche 1 177 / j', 'Blé plein plein', 'Biscuit absent à ouvrir !', 'Boutiques marche 1 177 / j'])
  expect(html.match(/aria-pressed="true"/g)).toHaveLength(1)
  expect(html.match(/aria-expanded="false"/g)).toHaveLength(2) // les boutiques sont deux : un clic en montre la liste
})

const etat: Etat = {
  partie: 'p', carte: 'France', niveaux: 2, ville: '', fond: [], relief: null, cadre: { x: 0, z: 0, rayon: 1 }, terrains: [], placement: null, jour: 1, vitesse: 1, vitesses: [0, 1], finie: false,
  maisons: [maison], villes: [ville('angers', 'Angers', { boutiques: 2 }), ville('lyon', 'Lyon')], liens: [], journal: [], fabriques: [], enRayon: [], alertes: [], chaines: [], evenements: [], couts: [], routes: [], commandes: [], banque: { durees: [], minimum: 0, dette: 0, libre: 0, plafond: 0, revente: 0, resultat: 0, jours: 90, partRevente: 100, partResultat: 100, decouvert: '', emprunts: [] }, objectif: null, acquereur: '', menace: null,
}
const gauche = (e: Partial<Etat>) => lire(renderToStaticMarkup(<Gauche etat={{ ...etat, ...e }} choisi={null} onChoisir={rien} onEntrer={rien} onDefendre={rien} />))
it('met en tête un rival qui peut prendre la maison, sur la carte comme en ville', () => {
  const menace: VueMenace = { maison: 'r', nom: 'Régie', teinte: 'rival', part: 36.5, avant: 30, achat: 500, manque: 13.5, public: 20, cout: 1, caisse: null, alerte: 35 }
  for (const ou of ['', 'angers']) expect(gauche({ ville: ou, menace, alertes: [rupture] })).toMatch(/class="compte">2<.*aria-label="Grave"><\/span><strong>Régie peut prendre votre maison<\/strong>.*Sa part : 36,5 %.*Plus de pain/)
  expect(gauche({ menace })).not.toContain('Rien à régler')
  expect(gauche({})).not.toContain('prendre votre maison')
})
it('donne un accès au clavier à tout ce que la ville contient', () => {
  const terrain = { id: 't', nom: 'Terrain du Quai', genre: 'libre' as const, x: 0, z: 0, prix: 180000, peutPayer: true, usages: [], rayonsMax: 4, gisement: null }
  const rival: VueMaison = { ...maison, id: 'r', nom: 'Régie', joueur: false, teinte: 'rival', batiments: [batiment('halles', 'Boutique des Halles', 'boutique')] }
  const html = gauche({ ville: 'angers', villes: [ville('angers', 'Angers')], maisons: [maison, rival], terrains: [terrain, { ...terrain, id: 'u', nom: 'Terrain du Pont', prix: 300000 }], chaines: [{ nom: 'Pain', maillons: [maillon({})] }] })
  expect(html).toMatch(/À régler ici.*Vos chaînes.*Blé.*Le marché d’Angers.*Terrains à vendre.*2, dès 1 800 €.*Terrain du Quai<\/button>.*Terrain du Pont<\/button>.*Chez les concurrents.*Boutique des Halles<\/button>/)
  expect(html).not.toContain('Vos villes')
})
const foire: VueAlea = { sorte: 'foire', ville: 'angers', nomVille: 'Angers', famille: 'alimentation', produit: '', genre: null, effet: 100, debut: 50, fin: 59, commence: false, jours: 7 }
const mode: VueAlea = { ...foire, sorte: 'mode', ville: '', nomVille: '', famille: null, produit: 'Pain', effet: 50, debut: 43, fin: 72, commence: true, jours: 29 }
it('dit ce que change un événement, et jusqu’à quand', () => {
  const textes = (e: VueAlea, carte = true) => { const { titre, effet, quand } = raconter(e, carte); return lire(`${titre} | ${effet}, ${quand}`) }
  expect(textes(foire)).toBe('Foire à Angers | Alimentation : la demande double, du jour 50 au jour 59 (dans 7 jours)')
  expect(textes({ ...foire, commence: true, jours: 1 }, false)).toBe('Foire | Alimentation : la demande double, jusqu’au jour 59 (encore 1 jour)')
  expect(textes(mode)).toBe('Mode : pain | Partout, la demande monte de 50 %, jusqu’au jour 72 (encore 29 jours)')
  expect(textes({ ...foire, sorte: 'canicule', genre: 'ferme', effet: -40, commence: true, jours: 0 })).toBe('Canicule à Angers | Les fermes récoltent 40 % de moins, jusqu’au jour 59 (dernier jour)')
  expect(textes({ ...foire, sorte: 'panne', genre: 'extraction', effet: -100, commence: true, jours: 4 })).toContain('Les extractions sont arrêtées')
})
it('mène à la ville d’un événement, mais pas pour une mode vue de la carte', () => {
  expect(gauche({ evenements: [mode, foire] })).toMatch(/Événements<.*<li><div>.*Mode : pain.*<li><button.*Foire à Angers.*Vos villes/)
  expect(gauche({ ville: 'angers', evenements: [mode, foire] })).toMatch(/<li><button.*Mode : pain.*<li><button.*Foire</)
  expect(gauche({})).not.toContain('Événements')
})
it('montre sur la carte vos villes et ce qu’elles rapportent, puis un champ pour les autres', () => {
  const comptes = [{ id: 'angers', nom: 'Angers', ventes: 0, depenses: 0, achats: 0, transport: 0, publicite: 0, resultat: 888300 }]
  const angers = ville('angers', 'Angers', { boutiques: 2, parts: [{ teinte: 'joueur', part: 0.28 }] })
  const html = lire(renderToStaticMarkup(<Pays villes={[ville('lyon', 'Lyon'), angers]} comptes={comptes} jours={30} onEntrer={rien} />))
  expect(html).toMatch(/Vos villes.*Angers.*\+ 8 883 € en 30 jours.*28 % pour vous.*Aller ailleurs.*1 ville<.*type="search"/)
  expect(html).not.toContain('Lyon')
  expect(gauche({})).toMatch(/À régler<.*Vos villes/)
})
it('trouve une ville par son nom, sans accent ni majuscule', () => {
  const villes = ['Le Mans', 'Orléans', 'Besançon', 'Clermont-Ferrand', 'La Rochelle', 'Lyon'].map((n) => ville(n, n))
  const noms = (debut: string) => chercher(villes, debut).map((v) => v.nom)
  expect(noms('besanc')).toEqual(['Besançon'])
  expect(noms('ORLE')).toEqual(['Orléans'])
  expect(noms('ferr')).toEqual(['Clermont-Ferrand'])
  expect(noms('l')).toEqual(['Le Mans', 'La Rochelle', 'Lyon'])
  expect(noms('mans')).toEqual(['Le Mans'])
  expect(noms(' ')).toEqual([])
})
it('retire les centimes à partir de 100 €', () => {
  expect([9950, 9999, 10000, 3237020, -120050, 0].map(euros).map(lire)).toEqual(['99,50 €', '99,99 €', '100 €', '32 370 €', '-1 201 €', '0,00 €'])
})
