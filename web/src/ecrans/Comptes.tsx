import type { VueBilan } from '../api/contrat'
import { euros, nombre } from '../textes'
import { Courbes } from './Courbes'

interface Props { bilan: VueBilan; onEntrer: (ville: string) => void; onFermer: () => void }

/** Où se gagne l'argent, ville par ville, et la tendance sur un an. */
export function Comptes({ bilan, onEntrer, onFermer }: Props) {
  const { jours, villes, total, investi, caisses } = bilan
  return (
    <section className="panneau comptes" role="dialog" aria-label="Comptes">
      <header><h2>Comptes</h2><button type="button" onClick={onFermer}>Fermer</button></header>
      {caisses.length === 0 ? <p>Les comptes commencent au prochain jour.</p> : <>
        <table className="offres">
          <caption className="discret">{jours > 1 ? `Les ${nombre(jours)} derniers jours` : 'Le dernier jour'}</caption>
          <thead><tr><th>Ville</th><th>Ventes</th><th>Dépenses</th><th>Résultat</th></tr></thead>
          <tbody>
            {villes.map((v) => (
              <tr key={v.id}>
                <td>{v.id ? <button type="button" className="lien" onClick={() => onEntrer(v.id)}>{v.nom}</button> : v.nom}</td>
                <Montants {...v} />
              </tr>
            ))}
          </tbody>
          {villes.length > 1 && <tfoot><tr><td>{total.nom}</td><Montants {...total} /></tr></tfoot>}
        </table>
        <Courbes bilan={bilan} />
      </>}
      {investi !== 0 && <p>{investi > 0 ? 'Terrains et travaux' : 'Reventes, moins les terrains et travaux'} : <strong>{euros(Math.abs(investi))}</strong> <span className="discret">comptés à part du résultat.</span></p>}
    </section>
  )
}

function Montants({ ventes, depenses, resultat }: { ventes: number; depenses: number; resultat: number }) {
  return <><td>{euros(ventes)}</td><td>{euros(depenses)}</td><td className={resultat < 0 ? 'alerte' : ''}>{euros(resultat)}</td></>
}
