import type { VueCotee } from '../api/contrat'
import { nombre, part } from '../textes'
import { inscrire } from './tracer'

/** À qui est une maison, dans l'ordre où la barre le montre. Le joueur est le fondateur de la sienne. */
const parts = ({ vous, teinte, fondateur, joueur, autres, public: reste }: VueCotee) => [
  { nom: vous ? 'Vous' : 'Fondateur', couleur: teinte as string, ...fondateur },
  ...autres.map((a) => ({ nom: a.nom, couleur: a.teinte as string, ...a.part })),
  ...(vous ? [] : [{ nom: 'Vous', couleur: 'joueur', ...joueur }]),
  { nom: 'Public', couleur: 'personne', ...reste },
]

/** Une maison coupée par propriétaire, avec un trait à la moitié. */
export function Proprietaires({ maison }: { maison: VueCotee }) {
  const tous = parts(maison).filter((p) => p.part > 0)
  const debuts = tous.map((_, i) => tous.slice(0, i).reduce((total, p) => total + p.part, 0))
  return (
    <div className="proprietaires" role="img" aria-label={tous.map((p) => `${p.nom} ${part(p.part)}`).join(', ')}>
      {tous.map((p, i) => {
        const cote = inscrire(debuts[i]!, p.part)
        return <span key={p.nom} className={p.couleur} title={`${p.nom} : ${nombre(p.actions)} actions, ${part(p.part)}`} style={{ width: `${p.part}%`, textAlign: cote ?? undefined }}>{cote && <b>{part(p.part)}</b>}</span>
      })}
      <i className="moitie" />
    </div>
  )
}
