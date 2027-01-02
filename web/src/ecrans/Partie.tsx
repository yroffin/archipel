import type { Etat, VueObjectif } from '../api/contrat'
import { avancer, duree, nombre } from '../textes'
import { Volet } from './Volet'

/** Donnée à la construction (décision 0008). */
const version = import.meta.env.VITE_APP_VERSION ?? 'dev'

/** La partie en cours, et de quoi en commencer une autre. */
export function Partie({ etat, onNouvelle, onFermer }: { etat: Pick<Etat, 'carte' | 'jour' | 'objectif'>; onNouvelle: () => void; onFermer: () => void }) {
  return (
    <Volet nom="Partie" titre="Partie" detail={`Pignon sur rue ${version}`} onFermer={onFermer}>
      <dl><dt>Map</dt><dd>{etat.carte}</dd><dt>Jour</dt><dd>{nombre(etat.jour)}</dd></dl>
      {etat.objectif && <Objectif objectif={etat.objectif} />}
      <p className="discret">La partie s’enregistre toute seule.</p>
      <button type="button" onClick={onNouvelle}>Nouvelle partie…</button>
    </Volet>
  )
}

/** L'objectif en entier, puis où il en est, ou comment il a fini. */
function Objectif({ objectif }: { objectif: VueObjectif }) {
  const { texte, jours, issue } = objectif
  return (
    <section aria-label="Objectif">
      <h3>Objectif</h3>
      <p className="phrase">{texte}.</p>
      <p>{avancer(objectif)}{issue ? '' : jours > 0 ? `, encore ${duree(jours)}` : ', échéance demain'}</p>
      {issue && <p className="discret">{issue.gagnee ? `Atteint le jour ${nombre(issue.jour)}.` : `Manqué : l’échéance est passée le jour ${nombre(issue.jour)}.`}{!issue.bilan && ' La partie continue sans objectif.'}</p>}
    </section>
  )
}
