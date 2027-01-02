import type { VueVille } from '../api/contrat'
import { nombre } from '../textes'

const dire = (recoltes: VueVille['recoltes']) => recoltes.map((r) => `${r.produit.toLocaleLowerCase('fr')} +${nombre(r.bonus)} %`).join(', ')

/** Ce que la terre d'une ville donne de mieux. */
export function BonneTerre({ recoltes }: Pick<VueVille, 'recoltes'>) {
  if (recoltes.length === 0) return null
  return <p>Bonne terre : <strong>{dire(recoltes)}</strong> <span className="discret">de récolte pour toutes les fermes d’ici.</span></p>
}

/** Sur la carte, où aller planter. */
export function BonnesTerres({ villes, onEntrer }: { villes: readonly VueVille[]; onEntrer: (ville: string) => void }) {
  const bonnes = villes.filter((v) => v.recoltes.length > 0)
  if (bonnes.length === 0) return null
  return (
    <details>
      <summary>Bonnes terres <span className="discret">{nombre(bonnes.length)} ville{bonnes.length > 1 ? 's' : ''}</span></summary>
      <ul className="lieux">
        {bonnes.map((v) => <li key={v.id}><button type="button" className="lien" onClick={() => onEntrer(v.id)}>{v.nom}</button> <span className="discret">{dire(v.recoltes)}</span></li>)}
      </ul>
    </details>
  )
}
