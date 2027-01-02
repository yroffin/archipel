import type { VueRevient } from '../api/contrat'
import { centime, pourcent } from '../textes'

/** Le coût d'une unité, étape par étape. Tout est au centime : la colonne se refait à la main. */
export function Revient({ revient: { total, etapes, estime } }: { revient: VueRevient }) {
  return (
    <section>
      <table className="offres">
        <caption className="discret">{estime ? 'Rien n’est encore sorti d’ici : voici ce que coûterait une unité, sans rien acheter ailleurs.' : 'Ce qu’a vraiment coûté une unité de la réserve, de la matière au produit.'}</caption>
        <thead><tr><th>Étape</th><th>Coût</th><th>Part</th></tr></thead>
        <tbody>{etapes.map((e) => <tr key={e.produit}><td>{e.produit || 'Transport'}</td><td>{centime(e.cout)}</td><td>{pourcent(e.part)}</td></tr>)}</tbody>
        <tfoot><tr><td>En tout</td><td>{centime(total)}</td><td /></tr></tfoot>
      </table>
      <p className="discret">Chaque ligne compte le travail fait à cette étape, ou l’achat si la matière vient d’ailleurs.</p>
    </section>
  )
}
