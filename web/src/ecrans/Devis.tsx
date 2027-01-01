import type { VueDevis } from '../api/contrat'
import { euros } from '../textes'

/** Ce qu'il faudra encore payer après un achat : des réserves neuves se remplissent d'abord, et vident la caisse. */
export function Devis({ devis: { remplissage, attente, risque } }: { devis: VueDevis }) {
  return (
    <>
      <p className="discret">Remplir ses réserves coûtera ensuite jusqu’à {euros(remplissage)}.{attente > 0 && ` Vos bâtiments neufs en demandent encore ${euros(attente)}.`}</p>
      {risque && <p className="alerte">Attention : votre caisse ne suffit pas à tout payer. Vos ventes devront couvrir le reste avant la faillite.</p>}
    </>
  )
}
