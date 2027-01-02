import type { VueGisement } from '../api/contrat'
import { duree, nombre } from '../textes'

/** Ce qui reste sous une extraction, pour combien de temps, et ce que le filon donnera ensuite. Des lignes d'une liste de chiffres. */
export function Gisement({ gisement: { reste, jours, filon }, rythme }: { gisement: VueGisement; rythme: string }) {
  return (
    <>
      <dt>Reste dans le gisement</dt><dd>{reste === null ? 'sans fin' : reste === 0 ? 'épuisé' : nombre(reste)}</dd>
      {jours !== null && reste !== 0 && <><dt>Durée {rythme}</dt><dd>{duree(jours)}</dd></>}
      {reste !== null && <><dt>{reste === 0 ? 'Filon, sans fin' : 'Ensuite, sans fin'}</dt><dd>{nombre(filon)} par jour</dd></>}
    </>
  )
}
