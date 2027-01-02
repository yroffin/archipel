import { renderToStaticMarkup } from 'react-dom/server'
import { expect, it } from 'vitest'
import type { VueNotoriete, VuePublicite } from '../api/contrat'
import { Prevision, Publicite } from './Publicite'

const rien = () => {}
const lire = (html: string) => html.replace(/[\u00a0\u202f]/g, ' ')
const notorietes: VueNotoriete[] = [{ maison: 'Votre maison', teinte: 'joueur', part: 0.2 }, { maison: 'Régie Brumeval', teinte: 'rival', part: 0.61 }]
const arretee: VuePublicite = { budget: 0, maximum: 76000, bloquee: false, reputation: 0.62, moyenne: 0.5, nuit: false }
const page = (publicite: VuePublicite | null, connues = notorietes) => lire(renderToStaticMarkup(<Publicite ville={{ id: 'tours', notorietes: connues, publicite }} onPublicite={rien} />))

it('montre la notoriété de chaque maison, et de quoi faire la sienne', () => {
  const html = page(arretee)
  expect(html).toMatch(/puce joueur"><\/span>Vous<.*width:20.0%.*<td>20 %<.*Régie Brumeval<.*width:61.0%.*<td>61 %</)
  expect(html).toMatch(/réputation est de 62 %, pour une moyenne de 50 %.*plus vous attirez de clients.*\(760 € au plus\).*disabled="">Faire de la publicité</)
  expect(html).not.toMatch(/Arrêter|alerte/)
})
it('prévient que la publicité nuit à une maison mal réputée', () => {
  expect(page({ ...arretee, reputation: 0.499, nuit: true })).toMatch(/class="alerte">Votre réputation est de 49,9 %, sous la moyenne de 50 %.*plus vous perdez de clients/)
})
it('montre le budget en cours, de quoi l’arrêter, et quand la caisse ne suffit pas', () => {
  const html = page({ ...arretee, budget: 4050 })
  expect(html).toMatch(/value="40.5".*disabled="">Changer le budget<.*>Arrêter la publicité</)
  expect(html).not.toContain('n’a pas suffi')
  expect(page({ ...arretee, budget: 4050, bloquee: true })).toContain('La caisse n’a pas suffi hier')
})
it('ne propose rien là où l’on ne vend pas, et ne montre rien d’une ville sans maison', () => {
  expect(page(null)).toMatch(/Régie Brumeval/)
  expect(page(null)).not.toContain('<form')
  expect(page(null, [])).toBe('')
})
it('dit ce que donnerait un budget avant de le payer', () => {
  const html = lire(renderToStaticMarkup(<Prevision offre={{ part: 0.2, jours: 30, alors: 0.45, aTerme: 0.57 }} />))
  expect(html).toMatch(/aujourd’hui<\/dt><dd>20 %.*Dans 30 jours<\/dt><dd>45 %.*Au bout du compte<\/dt><dd>57 %.*ne double pas l’effet/)
})
