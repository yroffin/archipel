import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueCommande } from '../api/contrat'
import { Colonne } from './Colonne'
import { Commandes } from './Commandes'
import { basculer, DEPART } from './navigation'

const rien = () => {}
const offre: VueCommande = {
  numero: 6, ville: 'tours', nomVille: 'Tours', produit: 'Pain', quantite: 2340, montant: 449280, prime: 74880, penalite: 89856, echeance: 25, acceptee: false, expire: 7, livre: 0,
  ateliers: 1, parJour: 320, pleins: 500, jours: 18, voulu: 130, suffit: true, part: 147, vite: false, ou: 'fournil', aPoser: '',
}
const page = (...commandes: VueCommande[]) => renderToStaticMarkup(<Commandes commandes={commandes} onAccepter={rien} onRythme={rien} onVoir={rien} onPoser={rien} onFermer={rien} />).replace(/[\u00a0\u202f]/g, ' ')

it('dit la prime, la pénalité et ce que fait l’atelier avant d’accepter', () => {
  const html = page(offre)
  expect(html).toMatch(/Pain pour Tours.*2 340 unités avant le jour 25.*4 493 €<small>dont prime 749 €.*Pénalité de retard<\/dt><dd>899 €.*Votre atelier, hier<\/dt><dd>320<small>500 au plus.*À livrer par jour<\/dt><dd>130<.*>Accepter<.*Voir l’atelier.*Encore 7 jours/)
  expect(html).not.toContain('À livrer</h3>')
  expect(html).not.toContain('class="alerte"')
})
it('prévient quand le rythme ne suffit pas, ou quand il faut ouvrir un atelier', () => {
  expect(page({ ...offre, suffit: false })).toContain('vous ne finiriez pas à temps')
  const neuve = page({ ...offre, ateliers: 0, parJour: 0, pleins: 0, suffit: false })
  expect(neuve).toMatch(/hier<\/dt><dd>aucun<.*il faudra ouvrir un atelier.*Où l’ouvrir/)
  expect(neuve).not.toContain('ne finiriez pas')
})
it('montre l’avancement d’une commande acceptée, sans proposer de l’accepter', () => {
  const promise: VueCommande = { ...offre, acceptee: true, expire: 0, livre: 585, jours: 4, suffit: false }
  const html = page(promise, { ...offre, numero: 9, produit: 'Vin' })
  expect(html).toMatch(/À livrer<.*Pain pour Tours.*585 sur 2 340 livrés, à finir avant le jour 25 : encore 4 jours.*width:25%.*ne sera pas finie à temps.*Offres<.*Vin pour Tours/)
  expect(html.match(/>Accepter</g)).toHaveLength(1)
  expect(page(promise)).toContain('Aucune offre pour l’instant')
  expect(page({ ...promise, jours: 0 })).toContain('trop tard')
})
it('dit ce que prend une commande, et propose de la livrer au plus vite', () => {
  const promise: VueCommande = { ...offre, acceptee: true, expire: 0 }
  expect(page(promise)).toMatch(/Elle en prendra 147 demain\. Vos boutiques auront le reste.*>Livrer au plus vite<.*Voir l’atelier/)
  expect(page({ ...promise, part: 320 })).toContain('elle prend tout ce qui se fait')
  expect(page({ ...promise, part: 2340, vite: true })).toMatch(/payée plus tôt. Vos boutiques attendent.*>Livrer à son rythme</)
  expect(page({ ...promise, ateliers: 0, parJour: 0 })).toContain('Aucun atelier ne la livre encore')
  expect(page({ ...promise, jours: 0, suffit: false })).not.toContain('au plus vite')
  expect(page(offre)).not.toContain('au plus vite')
})
it('a son bouton dans la colonne, avec le nombre d’offres qui attendent', () => {
  const colonne = (offres: number) => renderToStaticMarkup(<Colonne navigation={basculer(DEPART, 'commandes')} offres={offres} onCarte={rien} onProduits={rien} onBourse={rien} onVolet={rien} />)
  expect(colonne(2)).toMatch(/class="commandes" aria-pressed="true".*Commandes<span class="compte"[^>]*>2<span class="cache"> à prendre/)
  expect(colonne(0)).not.toContain('compte"')
})
it('mène au placement d’un atelier quand sa place reste à choisir, sinon à un bâtiment ou à un terrain', () => {
  const clics: string[][] = []
  const noter = (sorte: string) => (...ou: string[]) => clics.push([sorte, ...ou])
  const presser = (commande: VueCommande) => {
    const chercher = (e: unknown): (() => void) | null => {
      if (Array.isArray(e)) return e.map(chercher).find(Boolean) ?? null
      if (!e || typeof e !== 'object') return null
      const { type, props } = e as { type?: unknown; props?: { children?: unknown; onClick?: () => void } }
      if (typeof type === 'function') return chercher((type as (p: unknown) => unknown)(props))
      return type === 'button' && /Voir|ouvrir/.test(String(props?.children)) ? props!.onClick! : chercher(props?.children)
    }
    chercher(<Commandes commandes={[commande]} onAccepter={rien} onRythme={rien} onVoir={noter('voir')} onPoser={noter('poser')} onFermer={rien} />)!()
  }
  presser(offre)
  presser({ ...offre, ateliers: 0, ou: 'terrain' })
  presser({ ...offre, ateliers: 0, ou: 'tours', aPoser: 'pain' })
  expect(clics).toEqual([['voir', 'tours', 'fournil'], ['voir', 'tours', 'terrain'], ['poser', 'tours', 'pain']])
})
