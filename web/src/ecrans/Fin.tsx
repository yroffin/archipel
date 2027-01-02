import type { Etat } from '../api/contrat'
import { duree } from '../textes'

/** La fin de la partie : la maison a fait faillite, ou un rival l'a prise, et l'on dit lequel. */
export function Fin({ etat: { acquereur, jour }, onNouvelle }: { etat: Pick<Etat, 'acquereur' | 'jour'>; onNouvelle: () => void }) {
  return (
    <div className="panneau message fin" role="alertdialog" aria-label="Fin de la partie">
      <h2>{acquereur ? `${acquereur} a pris votre maison` : 'Votre maison a fait faillite'}</h2>
      <p>{acquereur ? `Ce rival en a plus de la moitié : la partie est perdue, après ${duree(jour)}.` : `Elle aura tenu ${duree(jour)}.`}</p>
      <button type="button" className="principal" onClick={onNouvelle}>Nouvelle partie</button>
    </div>
  )
}
