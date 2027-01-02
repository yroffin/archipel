import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { Famille, Frein, VueAlea, VueAlerte, VueBatiment, VueBesoin, VueMaison, VueOffre, VueRayon, VueTerrain, VueUsage, VueVille, VueMatiere, VueOffreAchat, VueOffreEnGros, VueRoute } from '../api/contrat'
import { Chiffres } from './Ailleurs'
import { Fiche } from './Fiche'
import { ChoixDesRayons, FicheTerrain } from './FicheTerrain'
import { Boutiques, FicheVille } from './FicheVille'
import { Curseur } from './Curseur'
import { solder } from '../textes'

const pain: VueRayon = { id: 'pain', produit: 'Pain', regard: 'prix', famille: 'alimentation', prix: 160, prixReference: 160, prixMaximal: 480, pas: 5, cout: 100, demande: 616, part: 0.44, rival: null }
const vin: VueRayon = { id: 'vin', produit: 'Vin', regard: 'qualite', famille: 'alimentation', prix: 550, prixReference: 550, prixMaximal: 1650, pas: 5, cout: 340, demande: 90, part: 0.2, rival: null }
const boutique: VueBatiment = {
  id: 'b', nom: 'Boutique', x: 0, z: 0, genre: 'boutique', produit: 'Pain', produits: ['pain'], niveau: 1, rayons: [pain],
  details: { etat: 'manque', fait: 500, capacite: 600, bonus: 0, clients: 616, perdus: 116, frais: 15000, ventes: 400000, depenses: 15000, stocks: [{ produit: 'Pain', quantite: 0, place: 1800, qualite: 0.5 }], prixAgrandir: 1500000, peutPayer: false, frein: 'matieres',
    devis: { remplissage: 180000, attente: 0, risque: false }, arret: 10, reprise: 0, manques: [], amont: [], revient: null, gisement: null, revente: 120000, produits: [{ id: 'vin', nom: 'Vin', famille: 'alimentation', bonus: 0 }], liens: [{ de: 'a', a: 'b', autre: 'Fournil', arrive: true, produit: 'Pain', ouverte: true }], priorites: [], matieres: [], fournisseurs: [], enGros: null, du: 0, enRoute: 0 },
}
const maison: VueMaison = { id: 'm', nom: 'Votre maison', joueur: true, teinte: 'joueur', faillite: false, absorbee: false, comptes: null, batiments: [boutique] }
const lanterne: VueVille = { id: 'v', nom: 'Lanterne', habitants: 8000, x: 0, z: 0, besoins: [], parts: [], boutiques: 0, alertes: 0, terrains: 4, prises: 0, limite: 0, offres: [], evenement: null, recoltes: [], gros: [], notorietes: [], publicite: null }
const rien = () => {}
const page = (m: VueMaison, b: VueBatiment, alertes: VueAlerte[] = [], evenements: VueAlea[] = [], matiere = '', routes: readonly VueRoute[] | null = null, offre?: VueOffreEnGros) => renderToStaticMarkup(<Fiche maison={m} batiment={b} alertes={alertes} evenements={evenements} matiere={matiere} jour={1} routes={routes} onRoute={rien} offre={offre} offres={offre ? [offre] : []} acheteurs={[boutique]} onRevendre={rien} onPoser={null} onNegoce={rien} onGros={rien} onExclure={rien} onFournir={rien} onReconduire={rien} onChoisir={rien} onPrix={rien} onAgrandir={rien} onRayon={rien} onProduit={rien} onLien={rien} onPriorite={rien} onVendre={rien} onFermer={rien} />)

it('explique ce qui coince et bloque les travaux trop chers', () => {
  const html = page(maison, boutique)
  expect(html).toContain('Rupture')
  expect(html).toMatch(/<button[^>]*disabled=""[^>]*>Agrandir/)
  expect(html).toContain('type="range"')
})
it('montre ce qu’un bâtiment a coûté la veille, et ce qu’une boutique a encaissé', () => {
  const html = page(maison, boutique)
  expect(html).toContain('<dt>Dépensé hier</dt><dd>150 €</dd>')
  expect(html).toMatch(/<dt>Encaissé hier<\/dt><dd>4\s000 €<\/dd>/)
  expect(page(maison, { ...boutique, genre: 'ferme', rayons: [] })).not.toContain('Encaissé')
})
it('dit ce qui bride un bâtiment avant de payer, et prévient sans interdire', () => {
  const avec = (frein: Frein, genre: VueBatiment['genre'] = 'boutique') => page(maison, { ...boutique, genre, rayons: genre === 'boutique' ? [pain] : [], details: { ...boutique.details!, peutPayer: true, frein } })
  expect(avec('clients')).toMatch(/class="alerte">[^<]*n’amènera pas de clients par lui-même\.<\/p><button type="button" class="principal">Agrandir/)
  expect(avec('matieres')).toMatch(/class="alerte">[^<]*marchandise qui lui manque.*class="principal">Agrandir/)
  expect(avec('matieres', 'atelier')).toMatch(/class="alerte">[^<]*matières qui lui manquent.*class="principal">Agrandir/)
  expect(avec('place')).toMatch(/class="discret">Elle est trop petite.*class="principal">Agrandir/)
  expect(avec('place', 'atelier')).toMatch(/class="discret">Il travaille à plein/)
  expect(avec('inconnu')).toMatch(/class="alerte">[^<]*Attendez demain/)
  expect(avec('arret', 'extraction')).toMatch(/class="alerte">[^<]*à l’arrêt/)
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
  expect(html).toMatch(/Pain<\/button>.*?<dd>616<\/dd>.*?<dd>44\s%<\/dd>.*?<dd>1,60 €<\/dd>.*?Stock vide.*?Vin<\/button>.*?<dd>90<\/dd>.*?<dd>5,50 €<\/dd>.*?Stock 120 \/ 450/)
  expect(html).toContain('Votre prix : pain')
  expect(html).toContain('regardent surtout le prix')
  const rival = page({ ...maison, joueur: false }, { ...deux, details: null })
  expect(rival).toMatch(/<td>Vin<\/td><td>5,50 €/)
  expect(rival).not.toContain('Stock')
})
const regie = { id: 'r', nom: 'Régie', joueur: false, teinte: 'rival' as const }
const besoin = (produit: string, famille: Famille, quantite: number): VueBesoin => ({ produit, famille, quantite, habituel: quantite, parts: [], prix: null, rival: null, gros: null })
it('montre le marché d’une ville dans un seul tableau, une ligne par produit', () => {
  const besoins = [{ ...besoin('Pain', 'alimentation', 280), parts: [{ teinte: 'joueur' as const, part: 0.3 }, { teinte: 'rival' as const, part: 0.4 }], prix: 160, rival: 192 }, { ...besoin('Vin', 'alimentation', 32), parts: [{ teinte: 'rival' as const, part: 0.3 }], rival: 550 }, besoin('Manteau', 'habillement', 8)]
  const html = renderToStaticMarkup(<FicheVille ville={{ ...lanterne, besoins }} evenements={[]} maisons={[maison, regie]} famille={null} onFamille={rien} onChoisir={rien} onPublicite={rien} onRevendre={rien} onPoser={null} onFermer={rien} />)
  expect(html.match(/<table/g)).toHaveLength(1)
  expect(html).toMatch(/Pain<\/button><small>280 \/ jour.*joueur" style="width:30.0%".*rival" style="width:40.0%".*<td>1,60 €<\/td><td>1,92 €<\/td>/)
  expect(html).toMatch(/Vin<\/button>.*<td>–<\/td><td>5,50 €<\/td>/)
  expect(html).toMatch(/<strong>Manteau<\/strong><small>8 \/ jour.*Personne : à prendre.*<td>–<\/td><td>–<\/td>/)
})
it('dit sur la ligne d’un produit que l’on peut le revendre, et à partir de quel prix', () => {
  const vendu = { ...besoin('Vin', 'alimentation', 32), parts: [{ teinte: 'rival' as const, part: 0.3 }], rival: 550, gros: 442 }
  const html = renderToStaticMarkup(<FicheVille ville={{ ...lanterne, besoins: [vendu, { ...besoin('Pain', 'alimentation', 280), prix: 160 }, besoin('Manteau', 'habillement', 8)] }} evenements={[]} maisons={[maison, regie]} famille={null} onFamille={rien} onChoisir={rien} onPublicite={rien} onRevendre={rien} onPoser={null} onFermer={rien} />)
  expect(html).toMatch(/Vin<\/button>.*en gros dès 4,42 €<\/small><\/td><td><button[^>]*aria-expanded="false"[^>]*>Revendre ici<\/button><\/td><td>5,50 €.*Pain.*Manteau/)
  expect(html.match(/Revendre ici/g)).toHaveLength(1)
})
it('donne son onglet à la vente en gros d’un atelier ou d’une ferme', () => {
  const details = { ...boutique.details!, enGros: { prix: 0, cout: 100, conseille: 130, prixMaximal: 300, excedent: 40, avis: 7, fin: 0, vendu: 0, recette: 0, clients: [], villes: [] } }
  for (const genre of ['atelier', 'ferme'] as const) expect(page(maison, { ...boutique, genre, rayons: [], details })).toMatch(/role="tab"[^>]*>Vente en gros<.*role="tabpanel"[^>]*><section><p>Tout est réservé/)
  expect(page(maison, boutique)).not.toContain('Vente en gros')
})
it('détaille un produit boutique par boutique, avec ceux qui n’achètent rien', () => {
  const offre: VueOffre = { boutique: 'b', nom: 'Boutique du Port', maison: 'Votre maison', teinte: 'joueur', produit: 'Pain', distance: 2, prix: 160, part: 0.6 }
  const html = renderToStaticMarkup(<Boutiques offres={[offre, { ...offre, boutique: 'r', nom: 'Boutique des Halles', teinte: 'rival', prix: 155, part: 0.1 }]} onChoisir={rien} />)
  expect(html).toMatch(/Boutique du Port.*<td>2<\/td><td>1,60 €<\/td><td>60.*Boutique des Halles.*1,55 €.*N’achètent rien.*30/)
})
const usage: VueUsage = { genre: 'boutique', produit: 'pain', nom: 'Pain', famille: 'alimentation', capacite: 600, bonus: 0, frais: 15000, devis: { remplissage: 180000, attente: 0, risque: false } }
const phare: VueTerrain = { id: 't', nom: 'Phare', genre: 'boutique', x: 0, z: 0, prix: 1500000, peutPayer: false, usages: [usage], rayonsMax: 4, gisement: null }
const ficheTerrain = (t: VueTerrain) => renderToStaticMarkup(<FicheTerrain terrain={t} onConstruire={rien} onFermer={rien} />)
it('bloque un terrain trop cher', () => {
  expect(ficheTerrain(phare)).toMatch(/disabled=""[^>]*>Construire pour/)
})
it('prévient quand le remplissage dépasse la caisse, sans interdire l’achat', () => {
  const html = ficheTerrain({ ...phare, peutPayer: true, usages: [{ ...usage, devis: { remplissage: 306000, attente: 435000, risque: true } }] })
  expect(html).toMatch(/jusqu’à 3\s060 €.*encore 4\s350 €.*votre caisse ne suffit pas/)
  expect(html).not.toContain('disabled')
  expect(ficheTerrain({ ...phare, peutPayer: true })).not.toContain('ne suffit pas')
  const travaux = page(maison, { ...boutique, details: { ...boutique.details!, peutPayer: true, devis: { remplissage: 180000, attente: 0, risque: true } } })
  expect(travaux).toMatch(/Agrandir pour.*jusqu’à 1\s800 €.*votre caisse ne suffit pas/)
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
  expect(html).toMatch(/Ajouter un rayon.*Vin.*Vendre pour 1\s200 €/)
  expect(html).not.toContain('Retirer le rayon') // le dernier reste
  const ferme = page(maison, { ...boutique, genre: 'ferme', rayons: [], details: { ...boutique.details!, etat: 'arret', reprise: 42 } })
  expect(ferme).toMatch(/change de produit. Réouverture le jour 42\..*Passer au produit « vin »/)
})
const carriere: VueBatiment = {
  ...boutique, nom: 'Carrière du Coteau', genre: 'extraction', produit: 'Argile', rayons: [],
  details: { ...boutique.details!, etat: 'marche', fait: 250, capacite: 250, produits: [], liens: [], stocks: [{ produit: 'Argile', quantite: 500, place: 750, qualite: 0.5 }], gisement: { reste: 84000, jours: 336, filon: 62 } },
}
it('dit ce qu’il reste dans un gisement, et pour combien de temps', () => {
  const html = page(maison, carriere)
  expect(html).toMatch(/Extrait hier<\/dt>.*Reste dans le gisement<\/dt><dd>84\s000<\/dd><dt>Durée au rythme actuel<\/dt><dd>336 jours<\/dd><dt>Ensuite, sans fin<\/dt><dd>62 par jour</)
  expect(html).not.toContain('Changer de produit')
  const avec = (gisement: VueBatiment['details'] & object) => page(maison, { ...carriere, details: gisement })
  expect(avec({ ...carriere.details!, gisement: { reste: 40, jours: 0, filon: 62 } })).toContain('moins d’un jour')
  const sansFin = avec({ ...carriere.details!, gisement: { reste: null, jours: null, filon: 0 } })
  expect(sansFin).toContain('<dd>sans fin</dd>')
  expect(sansFin).not.toMatch(/Durée|par jour<\/dd>/)
  expect(page(maison, boutique)).not.toContain('gisement')
})
it('garde ouvert un site épuisé : il dit son filon, s’agrandit et se vend', () => {
  const html = page(maison, { ...carriere, details: { ...carriere.details!, etat: 'epuise', fait: 62, gisement: { reste: 0, jours: 0, filon: 62 } } })
  expect(html).toMatch(/etat epuise">Le gisement est épuisé.*Ses frais ne changent pas.*Reste dans le gisement<\/dt><dd>épuisé<\/dd><dt>Filon, sans fin<\/dt><dd>62 par jour</)
  expect(html).not.toContain('Durée')
  expect(html).toMatch(/Agrandir pour.*Vendre pour/)
})
it('nomme les matières qui manquent à un atelier', () => {
  const html = page(maison, { ...boutique, genre: 'atelier', rayons: [], details: { ...boutique.details!, manques: ['Argile', 'Gaz'] } })
  expect(html).toContain('Il manque des matières : argile, gaz.')
})
it('dit ce que contient un gisement à vendre', () => {
  const site: VueTerrain = { ...phare, genre: 'extraction', gisement: { reste: 60000, jours: 240, filon: 62 }, usages: [{ ...usage, genre: 'extraction', produit: 'gaz', nom: 'Gaz' }] }
  expect(ficheTerrain(site)).toMatch(/Extraction · Gaz.*Reste dans le gisement<\/dt><dd>60\s000<\/dd><dt>Durée à pleine capacité<\/dt><dd>240 jours<\/dd><dt>Ensuite, sans fin<\/dt><dd>62 par jour</)
  expect(ficheTerrain({ ...site, gisement: { reste: 0, jours: 0, filon: 62 } })).toMatch(/épuisé<\/dd><dt>Filon, sans fin<\/dt><dd>62 par jour<.*Construire pour/)
  expect(ficheTerrain(phare)).not.toContain('gisement')
})
it('ne montre dans une ville que les produits de la famille choisie', () => {
  const vendu = { parts: [{ teinte: 'rival' as const, part: 0.6 }], rival: 160 }
  const besoins = [{ ...besoin('Pain', 'alimentation', 280), ...vendu }, besoin('Soupe', 'alimentation', 80), besoin('Meuble', 'maison', 8), { ...besoin('Carafe', 'maison', 16), ...vendu }]
  const voir = (famille: Famille | null) => renderToStaticMarkup(<FicheVille ville={{ ...lanterne, besoins }} evenements={[]} maisons={[]} famille={famille} onFamille={rien} onChoisir={rien} onPublicite={rien} onRevendre={rien} onPoser={null} onFermer={rien} />)
  expect(voir('maison')).toMatch(/aria-pressed="true">Maison<.*Meuble.*Personne : à prendre.*Carafe/)
  expect(voir('maison')).not.toMatch(/pain|soupe/i)
  expect(voir('alimentation')).not.toMatch(/carafe|meuble/i)
  expect(voir(null)).toMatch(/aria-pressed="true">Tout<.*aria-pressed="false">Alimentation<.*aria-pressed="false">Maison<.*Pain.*Soupe.*Meuble.*Carafe/)
  expect(voir(null)).not.toContain('Loisirs') // rien à y montrer
})
it('range par famille les produits à choisir', () => {
  const produits = [{ id: 'drap', nom: 'Drap', famille: null, bonus: 30 }, { id: 'vin', nom: 'Vin', famille: 'alimentation', bonus: 0 }, { id: 'livre', nom: 'Livre', famille: 'loisirs', bonus: 0 }] as const
  expect(page(maison, { ...boutique, genre: 'atelier', rayons: [], details: { ...boutique.details!, produits } })).toMatch(/<optgroup label="À transformer">.*>Drap \(\+30 %\)<.*<optgroup label="Alimentation">.*>Vin<.*<optgroup label="Loisirs">.*Livre/)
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
it('dit d’abord la cause, et mène au bâtiment en cause', () => {
  const alerte: VueAlerte = { souci: 'rupture', produit: 'Pain', ville: 'v', nomVille: 'Lanterne', batiment: 'a', nom: 'Fournil du Marché', fait: 500, voulu: 758, fournisseurs: 1, suffit: false, touches: ['b'], ailleurs: '', commande: 0, filon: 0, atelier: '', manquera: 0, parRoute: false, enGros: false }
  const html = page(maison, boutique, [alerte, { ...alerte, batiment: 'z', nom: 'Ailleurs', touches: ['y'] }])
  expect(html).toMatch(/Plus de pain en rayon.*Fournil du Marché : 500 par jour, pour 758 demandés\..*Voir Fournil du Marché.*116 clients sont repartis sans rien hier.*Encaissé hier/)
  expect(html).not.toContain('Ailleurs')
  const fournil = page(maison, { ...boutique, id: 'a', genre: 'atelier', rayons: [], details: { ...boutique.details!, perdus: 0 } }, [alerte])
  expect(fournil).toContain('Plus de pain en rayon')
  expect(fournil).not.toContain('Voir Fournil')
  expect(page(maison, { ...boutique, details: { ...boutique.details!, etat: 'marche', perdus: 0 } })).not.toContain('class="etat')
})
it('montre trois chiffres, puis trois onglets, pour chaque genre', () => {
  const titres = (html: string) => [...html.matchAll(/role="tab"[^>]*>([^<]+)</g)].map(([, t]) => t)
  expect(titres(page(maison, boutique))).toEqual(['Rayons', 'Liens', 'Bâtiment'])
  expect(titres(page(maison, carriere))).toEqual(['Production', 'Liens', 'Bâtiment'])
  for (const b of [boutique, carriere]) expect(page(maison, b).match(/<dl class="trois">(.*?)<\/dl>/)![1]!.match(/<dt>/g)).toHaveLength(3)
  expect(titres(page({ ...maison, joueur: false }, { ...boutique, details: null }))).toEqual([])
})

/** Le curseur et ses éléments, tels que React les reçoit : de quoi le déplacer sans navigateur. */
function manier(rayon: VueRayon, choisi: number) {
  const choix: number[] = [], envois: number[] = []
  const tous: { type: unknown; props: Record<string, unknown> }[] = []
  const suivre = (e: unknown): void => {
    if (Array.isArray(e)) return e.forEach(suivre)
    if (!e || typeof e !== 'object' || !('props' in e)) return
    const element = e as (typeof tous)[number]
    tous.push(element)
    suivre(element.props.children)
  }
  const props = { rayon, choisi, onChoisir: (p: number) => { choix.push(p) }, onPrix: (p: number) => { envois.push(p) } }
  suivre(Curseur(props))
  const trouver = (type: string) => tous.find((e) => e.type === type)!.props
  return {
    html: renderToStaticMarkup(<Curseur {...props} />), choix, envois,
    deplacer: (value: number) => (trouver('input').onChange as (e: unknown) => void)({ target: { value: String(value) } }),
    afficher: () => (trouver('button').onClick as () => void)(),
  }
}
it('n’envoie le prix qu’avec le bouton, qui dit le nouveau', () => {
  const avant = manier(pain, 160)
  expect(avant.html).toMatch(/disabled=""[^>]*>Afficher 1,60 €/)
  avant.deplacer(175)
  expect([avant.choix, avant.envois]).toEqual([[175], []])
  const apres = manier(pain, 175)
  expect(apres.html).toMatch(/<button type="button" class="principal">Afficher 1,75 €/)
  apres.afficher()
  expect(apres.envois).toEqual([175])
})
it('ne propose que des prix que l’on peut lire : sans centimes à partir de 100 €', () => {
  const meuble = manier({ ...pain, prix: 6800, prixMaximal: 20400, pas: 50 }, 6800)
  for (const p of [9950, 10050, 20400]) meuble.deplacer(p)
  expect(meuble.choix).toEqual([9950, 10100, 20400])
})
it('pose sur le curseur le coût de revient, et le concurrent le moins cher s’il y en a un', () => {
  const reperes = (html: string) => [...html.matchAll(/class="repere (\w+)"/g)].map(([, sorte]) => sorte)
  const seul = manier(pain, 160).html
  expect(reperes(seul)).toEqual(['cout'])
  expect(seul).toContain('left:20.0%') // 1,00 € entre 0,05 et 4,80 €
  const face = manier({ ...pain, rival: { maison: 'Régie Brumeval', prix: 192 } }, 160).html
  expect(reperes(face)).toEqual(['rival', 'cout'])
  expect(face).toContain('Régie Brumeval 1,92 €')
})

const canicule: VueAlea = { sorte: 'canicule', ville: 'v', nomVille: 'Lanterne', famille: null, produit: '', genre: 'ferme', effet: -40, debut: 10, fin: 24, commence: true, jours: 3 }
it('dit dans la fiche d’une ville ce qui change, pour quels produits et jusqu’à quand', () => {
  const foire: VueAlea = { ...canicule, sorte: 'foire', famille: 'alimentation', genre: null, effet: 100 }
  const besoins = [{ ...besoin('Pain', 'alimentation', 4550), habituel: 2275 }, besoin('Livre', 'loisirs', 130)]
  const html = renderToStaticMarkup(<FicheVille ville={{ ...lanterne, besoins }} evenements={[foire, { ...foire, ville: 'ailleurs', debut: 11 }]} maisons={[]} famille={null} onFamille={rien} onChoisir={rien} onPublicite={rien} onRevendre={rien} onPoser={null} onFermer={rien} />).replace(/[\u00a0\u202f]/g, ' ')
  expect(html.match(/Foire/g)).toHaveLength(1)
  expect(html).toMatch(/la demande double, jusqu’au jour 24 \(encore 3 jours\)\./)
  expect(html.replace(/<[^>]+>/g, '|').replace(/\|+/g, '|')).toMatch(/Pain\|D’habitude \|2 275\| → \| par jour, aujourd’hui \|4 550\|.*Livre\|130 \/ jour\|/)
})
it('prévient dans la fiche des bâtiments qu’un événement gêne, et dit quand une panne finit', () => {
  const ferme: VueBatiment = { ...boutique, genre: 'ferme', rayons: [] }
  expect(page(maison, ferme, [], [canicule])).toContain('Canicule')
  expect(page(maison, boutique, [], [canicule])).not.toContain('Canicule')
  const puits: VueBatiment = { ...boutique, genre: 'extraction', rayons: [], details: { ...boutique.details!, etat: 'panne', fait: 0, reprise: 48 } }
  const html = page(maison, puits, [], [{ ...canicule, sorte: 'panne', genre: 'extraction', effet: -100 }])
  expect(html).toMatch(/Un événement arrête le site\. Ses frais continuent, mais son gisement ne baisse pas\. Réouverture le jour 48\./)
  expect(html).not.toContain('etat evenement')
})

const gaz: VueMatiere = { id: 'gaz', nom: 'Gaz', consommation: 500, livre: 0, manque: 500, offre: 250, produite: true, duree: 60, delai: 10, prixContrat: 135, prixImport: 182, achats: [] }
const contrat = { voie: 'contrat' as const, parJour: 100, prix: 135, fin: 61, jours: 12, reconduit: true, arretee: false, arrivee: 0, enRoute: 0, bloquee: false, recu: 100, perdu: 0 }
const importe = { ...contrat, voie: 'importation' as const, prix: 182, fin: 0, jours: 0, arrivee: 21, enRoute: 800 }
const poterie = (plus: Partial<VueMatiere>, details = {}): VueBatiment => ({ ...boutique, genre: 'atelier', produit: 'Vaisselle', rayons: [], details: { ...boutique.details!, etat: 'marche', matieres: [{ ...gaz, ...plus }], ...details } })
const net = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
it('montre les achats en cours : la quantité, le prix, la fin ou la prochaine arrivée', () => {
  const html = net(page(maison, poterie({ achats: [contrat, importe] })))
  expect(html).toMatch(/Gaz : contrat local.*100 par jour à 1,35 €, encore 12 jours.*Reconduit tout seul le jour 61.*Ne pas reconduire<.*Gaz : importation.*Jusqu’à 100 par jour, à 1,82 € cette semaine.*800 en route, prochaine arrivée le jour 21.*Arrêter l’importation/)
  expect(html).not.toMatch(/Finit le jour|payés et perdus|rien n’est parti/)
  const arretee = net(page(maison, poterie({ achats: [{ ...importe, arretee: true }] })))
  expect(arretee).toContain('Arrêtée : ce qui est en route arrive')
  expect(arretee).not.toContain('Arrêter l’importation')
})
it('dit ce qu’un contrat fait perdre, ce que la caisse bloque, et qu’il finira', () => {
  const html = net(page(maison, poterie({ achats: [{ ...contrat, perdu: 40, reconduit: false }, { ...importe, bloquee: true }] })))
  expect(html).toContain('La réserve était pleine hier : 40 payés et perdus.')
  expect(html).toMatch(/Finit le jour 61<.*>Reconduire</)
  expect(html).not.toMatch(/Reconduit tout seul|Ne pas reconduire/)
  expect(html).toContain('rien n’est parti hier')
})
it('n’ouvre la commande que si une matière manque, ou si l’on vient la chercher', () => {
  expect(page(maison, poterie({}))).toMatch(/<details><summary>Se fournir ailleurs/)
  expect(page(maison, poterie({}, { manques: ['Gaz'] }))).toMatch(/<details open=""><summary>/)
  const venu = net(page(maison, poterie({}), [], [], 'Gaz'))
  expect(venu).toMatch(/aria-pressed="true">Contrat local.*250 par jour au plus\. Pendant 60 jours, tout se paie.*Il se reconduit ensuite tout seul.*« Ne pas reconduire » l’arrête.*value="250".*disabled=""[^>]*>Signer pour 60 jours/) // rien ne se signe avant d'avoir vu le prix
  const epuise = net(page(maison, poterie({ offre: 0 }), [], [], 'Gaz'))
  expect(epuise).toMatch(/disabled="">Contrat local.*n’a plus rien à offrir.*arrive 10 jours après.*value="500".*Commander/)
  const rare = net(page(maison, poterie({ offre: 0, produite: false }), [], [], 'Gaz'))
  expect(rare).toMatch(/disabled="">Contrat local.*Aucun gisement dans cette ville.*par une route, ou de l’étranger.*Commander/)
  expect(rare).not.toContain('n’a plus rien à offrir')
  // Par défaut, seulement ce qui manque.
  expect(net(page(maison, poterie({ livre: 380, manque: 120 }), [], [], 'Gaz'))).toMatch(/il en faut 500, vous en livrez 380.*value="120"/)
  expect(page(maison, boutique)).not.toContain('Se fournir ailleurs')
})
it('montre avant de signer le prix, l’engagement et ce que devient la marge', () => {
  const offre: VueOffreAchat = { prix: 135, parJour: 33750, engagement: 2025000, surplus: 0, produit: 'Vaisselle', cout: 345, coutActuel: 300, marge: 155, margeActuelle: 200 }
  const voir = (o: VueOffreAchat, voie: 'contrat' | 'importation' = 'contrat') => net(renderToStaticMarkup(<Chiffres offre={o} voie={voie} jours={60} />))
  expect(voir(offre)).toMatch(/Prix d’une unité<\/dt><dd>1,35 €.*En tout, sur 60 jours<\/dt><dd>20 250 €.*Marge : vaisselle<\/dt><dd class=""><small>2,00 € → <\/small>1,55 €/)
  expect(voir({ ...offre, marge: -20 })).toContain('vous vendriez à perte')
  const verre = voir({ ...offre, engagement: 0, marge: null, margeActuelle: null })
  expect(verre).toContain('Par jour, au plus')
  expect(verre).not.toMatch(/Marge|En tout|de trop/)
  expect(voir({ ...offre, surplus: 40 })).toContain('C’est 40 de trop par jour')
  expect(voir({ ...offre, surplus: 40 }, 'importation')).toContain('il en partira 40 de moins')
})
it('annonce ce que coûtera un contrat à solder, et mène du puits à l’atelier', () => {
  // Le détail d'une confirmation n'est montré qu'après un clic : son texte se vérifie à part.
  expect(net(solder({ du: 648000, enRoute: 800 }))).toBe(' Ses contrats se paient jusqu’au bout, tout de suite : 6 480 €. Ce qui est en route, 800 unités, est perdu.')
  expect(solder({ du: 0, enRoute: 0 })).toBe('')
  const alerte: VueAlerte = { souci: 'epuise', produit: 'Gaz', ville: '', nomVille: '', batiment: 'b', nom: 'Puits', fait: 500, voulu: 19, fournisseurs: 0, suffit: false, touches: ['p'], ailleurs: 'p', commande: 0, filon: 125, atelier: 'Poterie', manquera: 375, parRoute: false, enGros: false }
  const puits = net(page(maison, { ...boutique, genre: 'extraction', rayons: [] }, [alerte]))
  expect(puits).toMatch(/class="etat plein".*Bientôt moins de gaz.*Puits : encore 19 jours à 500 par jour, puis 125\. Il en manquera 375 par jour pour Poterie\..*Se fournir ailleurs/)
})
it('dit ce que la terre ajoute à une ferme et à sa ville, seulement quand elle est bonne', () => {
  expect(page(maison, { ...boutique, genre: 'ferme', rayons: [], details: { ...boutique.details!, bonus: 30 } })).toContain('récolte 30 % de plus')
  expect(page(maison, boutique)).not.toContain('Bonne terre')
  const marche = (v: VueVille) => renderToStaticMarkup(<FicheVille ville={v} evenements={[]} maisons={[]} famille={null} onFamille={rien} onChoisir={rien} onPublicite={rien} onRevendre={rien} onPoser={null} onFermer={rien} />)
  expect(marche({ ...lanterne, recoltes: [{ produit: 'Raisin', bonus: 30 }, { produit: 'Betterave', bonus: 20 }] })).toContain('raisin +30 %, betterave +20 %')
  expect(marche(lanterne)).not.toContain('Bonne terre')
  expect(ficheTerrain({ ...phare, usages: [{ ...usage, genre: 'ferme', bonus: 30, capacite: 1300 }] })).toMatch(/1\s300<small> \(bonne terre, \+30 %\)/)
})

it('ne vend ni ne transforme un bâtiment qui livre encore un client en gros', () => {
  const details = { ...boutique.details!, produits: [{ id: 'vin', nom: 'Vin', famille: 'alimentation' as const, bonus: 0 }],
    enGros: { prix: 130, cout: 100, conseille: 130, prixMaximal: 300, excedent: 0, avis: 7, fin: 0, vendu: 50, recette: 6500, clients: [{ batiment: 'h', nom: 'Les Halles', maison: 'Régie', ville: '', vendu: 50, enRoute: 0, fin: 0 }], villes: [] } }
  const atelier = { ...boutique, genre: 'atelier' as const, rayons: [], details }
  const html = page(maison, atelier)
  expect(html).toMatch(/Il livre un client en gros.*7 jours plus tard/)
  expect(html).not.toMatch(/Vendre pour|Passer au produit/)
  expect(page(maison, { ...atelier, details: { ...details, enGros: { ...details.enGros, clients: [] } } })).toMatch(/Passer au produit.*Vendre pour/)
})
it('montre ce qu’un rival vend en gros, sans rien dire du reste', () => {
  const offre = { batiment: 'f', nom: 'Fournil', maison: 'Régie', teinte: 'rival' as const, produit: 'Pain', prix: 130, qualite: 0.7, quantite: 900, revente: null }
  const html = page({ ...maison, joueur: false }, { ...boutique, id: 'f', genre: 'atelier', rayons: [], details: null }, [], [], '', null, offre)
  expect(html).toMatch(/restent secrets.*Il vend en gros.*1,30 €.*En acheter pour Boutique/)
})
const fonderie: VueBatiment = {
  ...boutique, id: 'v', nom: 'Atelier des Roues', genre: 'atelier', produit: 'Voiture électrique', rayons: [],
  details: { ...boutique.details!, etat: 'marche', revient: { produit: 'Voiture électrique', total: 50005, estime: false, etapes: [{ produit: 'Cuivre', cout: 1833, part: 0.037 }, { produit: 'Voiture électrique', cout: 47922, part: 0.958 }, { produit: '', cout: 250, part: 0.005 }] } },
}
it('montre le coût d’un atelier étape par étape, au centime, avec le transport à part', () => {
  const html = page(maison, fonderie)
  expect(html).toMatch(/Cuivre<\/td><td>18,33 €<\/td><td>4\s%<.*Voiture électrique<\/td><td>479,22 €.*Transport<\/td><td>2,50 €.*En tout<\/td><td>500,05 €/)
  expect(html).toContain('vraiment coûté')
  const neuf = page(maison, { ...fonderie, details: { ...fonderie.details!, revient: { ...fonderie.details!.revient!, estime: true } } })
  expect(neuf).toContain('Rien n’est encore sorti d’ici')
  expect(page(maison, boutique)).not.toContain('>Coût</button>')
})
it('nomme la matière qui manque au début de la chaîne, et mène à l’atelier qu’elle arrête', () => {
  const amont = [{ produit: 'Cuivre', batiment: 'c', nom: 'Câblerie', nomVille: '' }, { produit: 'Pétrole', batiment: 'p', nom: 'Atelier du Quai', nomVille: 'Le Havre' }]
  const html = page(maison, { ...fonderie, details: { ...fonderie.details!, amont } })
  expect(html).toMatch(/Manque de cuivre plus haut dans la chaîne<\/strong><span>Câblerie ne peut plus travailler\.<\/span><button[^>]*>Voir Câblerie/)
  expect(html).toContain('Atelier du Quai, au Havre, ne peut plus travailler.')
  expect(html).not.toContain('Voir Atelier du Quai') // il n'est pas sur ce plateau
})
it('montre une demande de moins d’une unité par jour', () => {
  const besoins = [{ ...besoin('Voiture électrique', 'equipement', 0.24), habituel: 0.24 }, { ...besoin('Téléphone', 'equipement', 6.5), habituel: 4 }]
  const html = renderToStaticMarkup(<FicheVille ville={{ ...lanterne, besoins }} evenements={[]} maisons={[]} famille={null} onFamille={rien} onChoisir={rien} onPublicite={rien} onRevendre={rien} onPoser={null} onFermer={rien} />)
  expect(html).toMatch(/Voiture électrique<\/strong><small>0,24 \/ jour.*Téléphone.*4<span.*6,5</)
})
