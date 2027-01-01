import type { VueGisement } from '../api/contrat'
import { duree, nombre } from '../textes'

/** Ce qui reste sous une extraction, et pour combien de temps. Deux lignes d'une liste de chiffres. */
export function Gisement({ gisement: { reste, jours }, rythme }: { gisement: VueGisement; rythme: string }) {
  return (
    <>
      <dt>Reste dans le gisement</dt><dd>{reste === null ? 'sans fin' : nombre(reste)}</dd>
      {jours !== null && reste !== 0 && <><dt>Durée {rythme}</dt><dd>{duree(jours)}</dd></>}
    </>
  )
}
