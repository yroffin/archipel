import type { Etat } from '../api/contrat'
import { nombre } from '../textes'
import { Volet } from './Volet'

/** Donnée à la construction (décision 0008). */
const version = import.meta.env.VITE_APP_VERSION ?? 'dev'

/** La partie en cours, et de quoi en commencer une autre. */
export function Partie({ etat, onNouvelle, onFermer }: { etat: Pick<Etat, 'carte' | 'jour'>; onNouvelle: () => void; onFermer: () => void }) {
  return (
    <Volet nom="Partie" titre="Partie" detail={`Pignon sur rue ${version}`} onFermer={onFermer}>
      <dl><dt>Map</dt><dd>{etat.carte}</dd><dt>Jour</dt><dd>{nombre(etat.jour)}</dd></dl>
      <p className="discret">La partie s’enregistre toute seule.</p>
      <button type="button" onClick={onNouvelle}>Nouvelle partie…</button>
    </Volet>
  )
}
