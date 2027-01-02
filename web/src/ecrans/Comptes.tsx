import type { VueBilan } from '../api/contrat'
import { euros, nombre } from '../textes'
import { Courbes } from './Courbes'
import { Volet } from './Volet'

interface Props { bilan: VueBilan; onEntrer: (ville: string) => void; onFermer: () => void }

/** Où se gagne l'argent, ville par ville, et la tendance sur un an. */
export function Comptes({ bilan, onEntrer, onFermer }: Props) {
  const { jours, villes, total, investi, caisses } = bilan
  return (
    <Volet nom="Comptes" titre="Comptes" detail="Où se gagne l’argent, et la tendance" onFermer={onFermer}>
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
      {investi !== 0 && <p>{investi > 0 ? 'Terrains, travaux et contrats soldés' : 'Reventes, moins les terrains, travaux et contrats soldés'} : <strong>{euros(Math.abs(investi))}</strong> <span className="discret">comptés à part du résultat.</span></p>}
    </Volet>
  )
}

/** Ce que coûtent les matières achetées ailleurs se lit sous les dépenses, dont elles font partie. */
function Montants({ ventes, depenses, achats, resultat }: { ventes: number; depenses: number; achats: number; resultat: number }) {
  return <><td>{euros(ventes)}</td><td>{euros(depenses)}{achats > 0 && <small>dont achats {euros(achats)}</small>}</td><td className={resultat < 0 ? 'alerte' : ''}>{euros(resultat)}</td></>
}
