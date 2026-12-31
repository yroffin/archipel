import type { Etat, VueMaison } from '../api/contrat'
import { pourcent, somme } from '../textes'

interface Props { etat: Etat; maison: VueMaison; onVitesse: (vitesse: number) => void }

export function Bandeau({ etat, maison, onVitesse }: Props) {
  const comptes = maison.comptes
  return (
    <header className="panneau bandeau">
      <h1>Archipel & Compagnie</h1>
      <dl>
        <div><dt>Port-Sauge</dt><dd>Jour {etat.jour}</dd></div>
        {comptes && <>
          <div><dt>Caisse</dt><dd className={comptes.tresorerie < 0 ? 'alerte' : ''}>{somme(comptes.tresorerie)}</dd></div>
          <div><dt>Résultat de la veille</dt><dd className={comptes.ventes < comptes.depenses ? 'alerte' : ''}>{somme(comptes.ventes - comptes.depenses)}</dd></div>
          <div><dt>Réputation</dt><dd>{pourcent(comptes.reputation)}</dd></div>
        </>}
      </dl>
      <div className="vitesses" role="group" aria-label="Vitesse du temps">
        {etat.vitesses.map((v) => (
          <button key={v} type="button" aria-pressed={v === etat.vitesse} disabled={etat.finie} onClick={() => onVitesse(v)}>{v === 0 ? 'Pause' : `×${v}`}</button>
        ))}
      </div>
    </header>
  )
}
