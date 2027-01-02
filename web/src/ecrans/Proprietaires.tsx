import type { VueCotee } from '../api/contrat'
import { nombre, part } from '../textes'

/** Les trois propriétaires, dans l'ordre où la barre les montre. `lisible` est la part à partir de laquelle le chiffre tient sans toucher le trait. */
const parts = ({ teinte, fondateur, joueur, public: autres }: VueCotee) => [
  { nom: 'Fondateur', couleur: teinte as string, lisible: 14, ...fondateur }, { nom: 'Vous', couleur: 'joueur', lisible: 25, ...joueur }, { nom: 'Public', couleur: 'personne', lisible: 14, ...autres },
]

/** Une maison coupée par propriétaire, avec un trait à la moitié. */
export function Proprietaires({ maison }: { maison: VueCotee }) {
  const tous = parts(maison)
  return (
    <div className="proprietaires" role="img" aria-label={tous.map((p) => `${p.nom} ${part(p.part)}`).join(', ')}>
      {tous.filter((p) => p.part > 0).map((p) => <span key={p.nom} className={p.couleur} title={`${p.nom} : ${nombre(p.actions)} actions, ${part(p.part)}`} style={{ width: `${p.part}%` }}>{p.part >= p.lisible && part(p.part)}</span>)}
      <i className="moitie" />
    </div>
  )
}
