import { renderToStaticMarkup } from 'react-dom/server'
import type { ReactElement } from 'react'
import { expect, it } from 'vitest'
import type { VueBourse, VueChezVous, VueControle, VueCotee, VueEntree, VueMenace } from '../api/contrat'
import { Fermee, Marche } from './Bourse'
import { Cotee } from './Cotee'
import type { OrdresDeBourse } from './Filiale'
import { Fin } from './Fin'
import { limiter } from './Ordre'
import { Partages } from './Partages'
import { Entree, Garde, VotreMaison } from './VotreMaison'

const part = (actions: number) => ({ actions, part: actions / 1000, valeur: actions * 15000 })
const sens = { auPlus: 5000, limite: 'jour', prix: [{ actions: 0, prix: 15000 }, { actions: 5000, prix: 15500 }] } as const
const resultat = { jour: 180, nom: 'Maison Rivale', teinte: 'rival', sorte: 'resultat', par: '', actions: 0, montant: 94_500_000, jours: 90, effet: 3.2 } as const
const controle: VueControle = { filiale: false, manque: part(48_001), fondateur: { auPlus: 0, limite: 'fondateur', prix: [] }, absorption: 1_911_000_000, refus: 'vous n’avez pas assez de cette maison pour l’absorber : il en faut 75 %' }
const rivale: VueCotee = {
  id: 'rivale', nom: 'Maison Rivale', teinte: 'rival', vous: false, faillite: false, cours: 15000, valeur: 1_500_000_000, mois: 4.5, trimestre: null, periode: 20, actions: 100_000,
  fondateur: part(40_000), joueur: part(2_000), autres: [], public: part(58_000), controle, versement: 50, gain: -120_000, dividende: 472, prochaine: 270,
  courbe: [{ jour: 90, cours: 12500, indice: 100, possede: 2000 }, { jour: 180, cours: 14000, indice: 112, possede: 2500 }, { jour: 183, cours: 15000, indice: 120, possede: 2500 }],
  reperes: [resultat, { ...resultat, jour: 183, sorte: 'achat', actions: 2000, montant: 30_000_000, effet: 3 }],
  resultats: [{ jour: 90, jours: 90, resultat: -100_000, dividende: 0 }, { jour: 180, jours: 90, resultat: 94_500_000, dividende: 472 }],
  morceaux: { resultat: 11340, caisse: 2500, batiments: 1000, titres: 0, leve: 0, dette: -200, valeur: 14640 }, achat: sens, vente: { ...sens, auPlus: 2000, limite: 'portefeuille' },
}
const autre: VueCotee = { ...rivale, id: 'autre', nom: 'Autre Comptoir', teinte: 'rival-2', joueur: part(0), public: part(60_000), gain: null, periode: -3 }
// La maison du joueur, qui a émis deux fois, et qu'un rival achète.
const emission = { ...resultat, nom: 'Votre maison', teinte: 'joueur', sorte: 'emission', jours: 0, effet: -7.2 } as const
const rachetee = { ...emission, sorte: 'achat', par: 'Autre Comptoir', actions: 20_000, effet: 6 } as const
const mienne: VueCotee = {
  ...rivale, id: 'moi', nom: 'Votre maison', teinte: 'joueur', vous: true, fondateur: part(48_200), joueur: part(0), autres: [{ nom: 'Autre Comptoir', teinte: 'rival-2', part: part(20_000) }], public: part(31_800),
  controle: null, versement: 30, gain: null, reperes: [{ ...emission, jour: 177, actions: 20_000 }, { ...rachetee, jour: 180 }],
  achat: { ...sens, limite: 'rival' }, vente: { auPlus: 0, limite: 'trimestre', prix: [{ actions: 0, prix: 15000 }, { actions: 20_000, prix: 13000 }] },
}
const menace: VueMenace = { maison: 'autre', nom: 'Autre Comptoir', teinte: 'rival-2', part: 20, avant: 15, achat: 180, manque: 30.1, public: 31.8, cout: 130_000_000, caisse: 417_000_000, alerte: 20 }
const entree: VueEntree = { actions: 100_000, cours: 125, valeur: 12_500_000, jours: 90, morceaux: { resultat: 60, caisse: 50, batiments: 30, titres: 0, leve: 0, dette: -15, valeur: 125 }, emission: 20_000, rapport: 2_140_000, part: 250 / 3 }
const seul: VueChezVous = { entree, emission: 0, abri: true, menace: null, autres: [], partages: [] }
const chezVous: VueChezVous = {
  entree: null, emission: 267, abri: false, menace, autres: [{ nom: 'Autre Comptoir', teinte: 'rival-2' }],
  partages: [{ jour: 90, vous: 100, public: 0, autres: [0] }, { jour: 177, vous: 48.2, public: 51.8, autres: [0] }, { jour: 180, vous: 48.2, public: 31.8, autres: [20] }],
}
const bourse: VueBourse = {
  jour: 183, jours: 0, ouverte: true, maisons: [rivale, autre], avenir: [], nouvelles: [resultat], regles: { publication: 90, annees: 3, parJour: 5, dividende: 50, emission: 20, absorption: 75, prime: 30, frais: '1 %' },
  vous: seul, portefeuille: { actions: 2000, valeur: 30_000_000, paye: 30_300_000, hausse: -300_000, dividendes: 180_000, gain: -0.4, prochaine: 270 },
}
const cotee: VueBourse = { ...bourse, maisons: [mienne, rivale, autre], nouvelles: [{ ...rachetee, jour: 180 }, { ...emission, jour: 177, actions: 20_000 }], vous: chezVous }
const rien = () => {}
const ordres: OrdresDeBourse = { echanger: rien, acheterAuFondateur: rien, verser: rien, absorber: rien, entrer: rien }
const lire = (e: ReactElement) => renderToStaticMarkup(e).replace(/[\u00a0\u202f]/g, ' ')
const marche = (b: Partial<VueBourse> = {}, plus: { menace?: VueMenace; caisseVisee?: boolean } = {}) => lire(<Marche bourse={{ ...bourse, ...b }} periodes={null} onVoir={rien} onVoirLaVotre={rien} {...plus} />)
const fiche = (m: Partial<VueCotee> = {}) => lire(<Cotee maison={{ ...rivale, ...m }} bourse={bourse} caisse={0} periodes={null} ordres={ordres} onRetour={rien} />)
const maison = (m: Partial<VueCotee> = {}, vous: Partial<VueChezVous> = {}, caisseVisee = false) =>
  lire(<VotreMaison maison={{ ...mienne, ...m }} bourse={{ ...cotee, vous: { ...chezVous, ...vous } }} danger caisse={0} caisseVisee={caisseVisee} periodes={null} ordres={ordres} onRetour={rien} />)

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
  expect(html).toContain('Prochain résultat publié : Maison Rivale, au jour 270. S’il est positif, 50 % en sont versés')
  expect(marche({ portefeuille: { ...bourse.portefeuille, actions: 0, gain: null } })).toContain('Vous n’en avez pas encore')
  // Une hausse énorme garde sa place au bout de sa courbe : ses dixièmes n'apprennent rien.
  expect(marche({ maisons: [{ ...rivale, periode: 1895.8 }, autre] })).toContain('<strong>+ 1 896 %</strong>')
})
it('prévient que les actions ne comptent pas dans un objectif de caisse', () => {
  expect(marche({}, { caisseVisee: true })).toContain('il faudra les vendre')
  expect(marche()).not.toContain('il faudra les vendre')
})
it('montre un résultat le même jour sur la courbe et dans les barres', () => {
  const html = fiche()
  expect(html).toMatch(/class="reperes".*Résultat publié : 945 k€ en 90 jours/)
  expect(html).toContain('aria-valuetext="Jour 180 : 945 000 € en 90 jours, dividende 4,72 € par action"')
  expect(html.match(/class="marque rival"/g)).toHaveLength(2)
  expect(html).toContain('rival perte') // le premier résultat est une perte : sa barre descend
})
it('nomme le cours et ce que possède la maison au bout de leur courbe', () => {
  const html = fiche()
  expect(html).toMatch(/trait rival"><\/i>Le cours<\/span><strong>150,00 €<\/strong>.*trait escalier rival"><\/i>Ce qu’elle possède<\/span><strong>25,00 €/)
  expect(html).toMatch(/class="aire rival"/)
  expect(marche()).not.toContain('class="aire') // plusieurs maisons : rien ne se teinte
})
it('détaille la valeur d’une action, dette comprise', () => {
  const html = fiche()
  expect(html).toMatch(/3 ans de résultat<\/dt>.*113,40 €.*Dette, à retirer<\/dt>.*-2,00 €.*Valeur d’une action<\/dt>.*146,40 €/)
  expect(fiche({ morceaux: { ...rivale.morceaux, dette: 0 } })).not.toContain('Dette, à retirer')
  expect(html).not.toMatch(/Actions des autres<|Émissions depuis|Rachats depuis/)
  expect(maison({ morceaux: { ...rivale.morceaux, titres: 300, leve: 410 } })).toMatch(/Actions des autres<\/dt>.*3,00 €.*Émissions depuis<\/dt>.*4,10 €/)
  expect(maison({ morceaux: { ...rivale.morceaux, leve: -410 } })).toMatch(/Rachats depuis, à retirer<\/dt>.*-4,10 €/)
})
it('n’achète rien sans devis, et dit ce qui arrête un ordre', () => {
  expect(fiche()).toMatch(/<button type="submit" class="principal" disabled="">Acheter</)
  const dire = (auPlus: number, limite: VueCotee['achat']['limite'], prochaine?: number) => limiter({ auPlus, limite, prix: [] }, bourse.regles, prochaine).replace(/[\u00a0\u202f]/g, ' ')
  expect(dire(5000, 'jour')).toBe('Jusqu’à 5 000 aujourd’hui : il s’échange au plus 5 % d’une maison par jour.')
  expect(dire(0, 'jour')).toContain('plus d’actions de cette maison aujourd’hui')
  expect(dire(3, 'public')).toContain('le public n’en a pas plus')
  expect(dire(0, 'public')).toBe('Le public n’a plus d’actions à vendre.')
  expect(dire(0, 'fondateur')).toBe('Le fondateur n’a plus d’actions à vendre.')
  expect(dire(0, 'caisse')).toContain('ne suffit pas')
  expect(dire(0, 'portefeuille')).toBe('Vous n’avez pas d’action à vendre.')
  expect(dire(20_000, 'emission')).toContain('une émission ajoute au plus 20 % d’actions')
  expect(dire(0, 'trimestre', 540)).toBe('Prochaine émission possible au jour 540.')
  expect(dire(900, 'rival')).toContain('un rival aurait plus de la moitié')
  expect(dire(0, 'rival')).toContain('à un rival')
})
it('ne propose plus rien quand la maison est en faillite', () => {
  const html = fiche({ faillite: true, cours: 0, periode: -100, controle: null })
  expect(html).toContain('ne valent plus rien')
  expect(html).not.toContain('type="submit"')
  expect(html).not.toContain('dépasser la moitié')
})
it('dit quand la bourse ouvre, et laisse le joueur y entrer le premier', () => {
  const fermee = (b: Partial<VueBourse>) => lire(<Fermee bourse={{ ...bourse, maisons: [], ...b }} onVoirLaVotre={rien} />)
  expect(fermee({ avenir: [{ nom: 'Maison Rivale', teinte: 'rival', jour: 90 }] })).toMatch(/Personne n’est encore en bourse.*Maison Rivale <span class="discret">au jour 90.*La vôtre peut y entrer quand vous voulez/)
  expect(fermee({ avenir: [] })).toMatch(/La bourse est vide.*La vôtre peut y entrer/)
  const sans = fermee({ avenir: [], ouverte: false })
  expect(sans).toContain('Il n’y a pas de bourse ici')
  expect(sans).not.toContain('<button')
})

it('dit ce que donnerait une entrée en bourse, et ce que l’on y risque', () => {
  const html = (caisseVisee: boolean) => lire(<Entree entree={entree} regles={bourse.regles} caisseVisee={caisseVisee} onRetour={rien} onEntrer={rien} />)
  expect(html(false)).toMatch(/1,25 €<\/strong> l’action, soit <strong>125 000 €<\/strong> en tout.*100 000 actions seraient toutes à vous.*En émettre 20 000, le plus possible, mettrait <strong>21 400 €<\/strong>.*il vous resterait 83,3 %.*la partie serait perdue/)
  expect(html(false)).toMatch(/>Entrer en bourse à 1,25 € l’action<\/button>.*définitif.*Valeur d’une action<\/dt>.*1,25 €/)
  expect(html(false)).not.toContain('objectif')
  expect(html(true)).toContain('ne compterait pas dans votre objectif')
  expect(marche()).toMatch(/Votre maison n’est pas en bourse : elle est toute à vous\. <button[^>]*>Y entrer/)
})
it('met la maison du joueur avec les autres, et montre qui la convoite', () => {
  const html = marche(cotee, { menace })
  expect(html).toContain('aria-label="Vous 48,2 %, Autre Comptoir 20 %, Public 31,8 %"')
  expect(html).toMatch(/Votre maison<\/span><span class="alerte">on peut vous racheter/)
  expect(html).toMatch(/Autre Comptoir a 20 % de votre maison.*Sa part était de 15 % il y a 30 jours.*>Voir comment vous défendre<\/button>/)
  expect(html).toContain('<td>48,2 %</td><td>fondateur</td>')
  expect(html).not.toContain('n’est pas en bourse')
  // Dans les nouvelles, un rival garde la majuscule de son nom.
  expect(html).toMatch(/Jour 180<\/span>.*Votre maison : Autre Comptoir achète 20 000 actions<\/span><strong>\+ 6 %.*Jour 177<\/span>.*Votre maison : vous émettez 20 000 actions<\/span><strong>-7,2 %/)
  expect(marche({ ...cotee, vous: { ...chezVous, abri: true, menace: null } })).toMatch(/Votre maison<\/span><span class="discret">à l’abri/)
})
it('garde sur une ligne les noms de cinq maisons au bout de leurs courbes', () => {
  const cinq = ['a', 'b', 'c', 'd', 'e'].map((id) => ({ ...autre, id, nom: `Maison ${id}` }))
  expect(marche({ maisons: cinq })).toContain('class="bouts serres"')
  expect(marche()).toContain('class="bouts"')
})
it('répond à « à qui est ma maison ? », jour après jour, avec un trait à la moitié', () => {
  const html = lire(<Partages vous={chezVous} jours={[90, 180, 183]} />)
  expect(html).toContain('aria-valuetext="Jour 183 · vous 48,2 % · le public 31,8 % · Autre Comptoir 20 %"')
  expect(html).toMatch(/<line class="milieu" x1="0" x2="1000" y1="50" y2="50"/)
  // De bas en haut : le joueur, le public, puis le rival. Ensemble, ils remplissent toute la hauteur.
  const bandes = [...html.matchAll(/class="bande ([\w-]+)" d="([^"]+)"/g)].map(([, teinte, d]) => [teinte, d])
  expect(bandes.map(([teinte]) => teinte)).toEqual(['joueur', 'personne', 'rival-2'])
  expect(bandes[0]![1]).toBe('M0,0V0.00H935.5V51.80H967.7V51.80H1000.0V100.00H967.7V100.00H935.5V100.00H0.0Z')
  expect(bandes[2]![1]).toMatch(/V0\.00H1000\.0V20\.00H967\.7/)
  expect(html).toMatch(/puce rival-2"><\/i>Autre Comptoir<\/span><strong>20 %/)
  // Entré le jour même : une seule bande, sur toute la largeur.
  const jeune = lire(<Partages vous={{ ...chezVous, autres: [], partages: [{ jour: 90, vous: 100, public: 0, autres: [] }] }} jours={[90]} />)
  expect(jeune).toContain('d="M0,0V0.00H1000.0V100.00H0.0Z"')
  expect(jeune).toContain('<span class="seul">jour 90</span>')
  expect(jeune).not.toContain('NaN')
})
it('laisse un changement du jour même se voir', () => {
  const html = lire(<Partages vous={{ ...chezVous, partages: [chezVous.partages[0]!, { jour: 183, vous: 80, public: 20, autres: [0] }] }} jours={[90, 183]} />)
  expect(html).toMatch(/class="bande joueur" d="M0,0V0\.00H990\.0V20\.00H1000\.0/)
})
it('dit qui peut racheter la maison, et ce qui lui manque', () => {
  const garde = (vous: Partial<VueChezVous>, danger = true) => lire(<Garde vous={{ ...chezVous, ...vous }} danger={danger} />)
  expect(garde({})).toMatch(/class="danger".*Autre Comptoir a 20 %.*Son dernier achat date du jour 180\. À plus de la moitié, la partie est perdue.*Il lui manque<\/dt><dd>30,1 %.*encore lui vendre<\/dt><dd>31,8 %.*coûterait<\/dt><dd>1,3 M€.*Sa caisse, au dernier résultat publié<\/dt><dd>4,17 M€.*que votre part repasse la moitié/)
  expect(garde({ menace: { ...menace, public: 12, caisse: null } }, false)).toMatch(/class="rassure".*inconnue.*votre maison est hors de sa portée/)
  const prise = garde({ menace: { ...menace, part: 50.1, manque: 0, cout: 0 } }, false)
  expect(prise).toContain('Ce rival en a plus de la moitié : la partie est perdue')
  expect(prise).not.toContain('Il lui manque')
  expect(garde({ menace: null })).toMatch(/peut être rachetée.*Aucun rival n’en a encore/)
  expect(garde({ menace: null, abri: true })).toMatch(/est à l’abri.*personne ne peut la prendre/)
})
it('laisse racheter, émettre et verser un dividende depuis la page de sa maison', () => {
  const html = maison()
  expect(html).toMatch(/\+ 20 % depuis votre entrée en bourse/)
  expect(html).toMatch(/class="reperes".*Vous émettez 20 000 actions.*<\/div>/)
  expect(html).toMatch(/À qui est votre maison, jour après jour.*Sous la moitié, le trait, un rival peut vous racheter/)
  expect(html).toMatch(/Ce que vous pouvez faire.*aria-pressed="true">Racheter<.*aria-pressed="false">Émettre<.*>Racheter<\/button>/)
  expect(html).toMatch(/Dividende<\/span><output>30 % du résultat.*4,72 € par action la dernière fois.*votre part y reste.*jour 270.*disabled="">30 % aujourd’hui/)
  expect(html).not.toContain('objectif')
  // Qui a toutes ses actions n'a rien à racheter : l'ordre commence par une émission.
  expect(maison({ achat: { auPlus: 0, limite: 'public', prix: [] }, vente: { ...sens, auPlus: 20_000, limite: 'emission' } })).toMatch(/aria-pressed="true">Émettre<.*une émission ajoute au plus 20 % d’actions/)
  expect(maison({}, {}, true)).toContain('ne compte pas dans votre objectif')
  expect(maison({ courbe: mienne.courbe.slice(1) })).toContain('sur la période')
})
it('dit ce qu’il manque pour contrôler un rival', () => {
  const html = fiche()
  expect(html).toMatch(/il vous manque<\/dt><dd>48 %.*cela coûterait<\/dt><dd>7,2 M€.*À 75 %, vous pouvez l’absorber/)
  expect(html).not.toContain('votre filiale')
})
it('pilote une filiale : son dividende, son fondateur, puis l’absorption', () => {
  const filiale = { ...controle, filiale: true, manque: part(0), fondateur: { auPlus: 40_000, limite: 'fondateur', prix: [] } } as const
  const html = fiche({ joueur: part(51_000), public: part(9_000), controle: filiale })
  expect(html).toMatch(/Maison Rivale est votre filiale.*Son dividende.*50 % du résultat.*Acheter à son fondateur.*30 % au-dessus du cours.*Jusqu’à 40 000 aujourd’hui : le fondateur n’en a pas plus/)
  expect(html).toMatch(/19 110 000 €<\/strong>.*disabled="">Absorber Maison Rivale<\/button><p class="discret">Vous n’avez pas assez de cette maison pour l’absorber : il en faut 75 %\.</)
  expect(html).not.toContain('il vous manque')
  const prete = fiche({ joueur: part(76_000), controle: { ...filiale, refus: '' } })
  expect(prete).toMatch(/<button type="button">Absorber Maison Rivale<\/button>/)
  expect(prete).not.toContain('il en faut 75 %')
  expect(marche({ maisons: [{ ...rivale, controle: filiale }, autre] })).toMatch(/Maison Rivale<\/span><span class="discret">votre filiale.*<small>filiale<\/small>/)
})
it('dit qui a pris la maison, quand la partie est perdue', () => {
  const fin = (acquereur: string) => lire(<Fin etat={{ acquereur, jour: 1630 }} onNouvelle={rien} />)
  expect(fin('Autre Comptoir')).toMatch(/role="alertdialog".*Autre Comptoir a pris votre maison.*en a plus de la moitié : la partie est perdue, après 1 630 jours/)
  expect(fin('')).toMatch(/Votre maison a fait faillite.*Elle aura tenu 1 630 jours/)
})
