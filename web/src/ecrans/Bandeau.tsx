import type { Etat, VueMaison } from '../api/contrat'
import { euros, pourcent } from '../textes'

/** Donnée à la construction (décision 0008). */
const version = import.meta.env.VITE_APP_VERSION ?? 'dev'

interface Props { etat: Etat; maison: VueMaison; onVitesse: (vitesse: number) => void; onComptes: () => void; onCartes: () => void }

export function Bandeau({ etat, maison, onVitesse, onComptes, onCartes }: Props) {
  const comptes = maison.comptes
  return (
    <header className="panneau bandeau">
      <h1>Pignon sur rue <small className="discret">{version}</small></h1>
      <dl>
        <div><dt>Map</dt><dd>{etat.carte}</dd></div>
        <div><dt>Jour</dt><dd>{etat.jour}</dd></div>
        {comptes && <>
          <div><dt>Caisse</dt><dd className={comptes.tresorerie < 0 ? 'alerte' : ''}>{euros(comptes.tresorerie)}</dd></div>
          {comptes.avantFaillite !== null && <div><dt>Avant la faillite</dt><dd className="alerte">il reste {euros(comptes.avantFaillite)}</dd></div>}
          <div><dt>Résultat de la veille</dt><dd className={comptes.ventes < comptes.depenses ? 'alerte' : ''}>{euros(comptes.ventes - comptes.depenses)}</dd></div>
          <div><dt>Réputation</dt><dd>{pourcent(comptes.reputation)}</dd></div>
        </>}
      </dl>
      <button type="button" onClick={onComptes}>Comptes</button>
      <button type="button" onClick={onCartes}>Nouvelle partie</button>
      <div className="vitesses" role="group" aria-label="Vitesse du temps">
        {etat.vitesses.map((v) => (
          <button key={v} type="button" aria-pressed={v === etat.vitesse} disabled={etat.finie} onClick={() => onVitesse(v)}>{v === 0 ? 'Pause' : `×${v}`}</button>
        ))}
      </div>
    </header>
  )
}
