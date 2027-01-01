import type { Etat, VueMaison } from '../api/contrat'
import { pourcent, somme } from '../textes'

/** Donnée à la construction (décision 0008). */
const version = import.meta.env.VITE_APP_VERSION ?? 'dev'

interface Props { etat: Etat; maison: VueMaison; onVitesse: (vitesse: number) => void; onCartes: () => void }

export function Bandeau({ etat, maison, onVitesse, onCartes }: Props) {
  const comptes = maison.comptes
  return (
    <header className="panneau bandeau">
      <h1>Archipel & Compagnie <small className="discret">{version}</small></h1>
      <dl>
        <div><dt>Map</dt><dd>{etat.carte}</dd></div>
        <div><dt>Jour</dt><dd>{etat.jour}</dd></div>
        {comptes && <>
          <div><dt>Caisse</dt><dd className={comptes.tresorerie < 0 ? 'alerte' : ''}>{somme(comptes.tresorerie)}</dd></div>
          <div><dt>Résultat de la veille</dt><dd className={comptes.ventes < comptes.depenses ? 'alerte' : ''}>{somme(comptes.ventes - comptes.depenses)}</dd></div>
          <div><dt>Réputation</dt><dd>{pourcent(comptes.reputation)}</dd></div>
        </>}
      </dl>
      <button type="button" onClick={onCartes}>Nouvelle partie</button>
      <div className="vitesses" role="group" aria-label="Vitesse du temps">
        {etat.vitesses.map((v) => (
          <button key={v} type="button" aria-pressed={v === etat.vitesse} disabled={etat.finie} onClick={() => onVitesse(v)}>{v === 0 ? 'Pause' : `×${v}`}</button>
        ))}
      </div>
    </header>
  )
}
