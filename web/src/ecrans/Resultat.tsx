import { euros } from '../textes'

/** La case du résultat d'un produit. Une perte a sa couleur, et un signe pour qui ne la voit pas. */
export function Resultat({ montant }: { montant: number }) {
  return <td className={montant < 0 ? 'alerte' : ''}>{montant < 0 && <span role="img" aria-label="En perte">▼ </span>}{euros(montant)}</td>
}
