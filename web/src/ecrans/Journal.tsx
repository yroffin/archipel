import type { Etat } from '../api/contrat'
import { nombre } from '../textes'
import { Volet } from './Volet'

/** Ce qui s'est passé, le plus récent d'abord. Ce qui demande une décision est dans « À régler ». */
export function Journal({ journal, onFermer }: { journal: Etat['journal']; onFermer: () => void }) {
  return (
    <Volet nom="Journal" titre="Journal" detail="Ce qui s’est passé, le plus récent d’abord" onFermer={onFermer}>
      <ul className="nouvelles">{journal.map((e, i) => <li key={journal.length - i}><span className="discret">Jour {nombre(e.jour)}</span> {e.texte}</li>)}</ul>
    </Volet>
  )
}
