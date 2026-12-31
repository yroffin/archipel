import type { VueMaison } from '../api/contrat'
import { genres, pourcent, prix } from '../textes'

interface Props { maisons: readonly VueMaison[]; choisi: string | null; onChoisir: (id: string) => void }

/** Qui vend à quel prix, et un accès au clavier à chaque bâtiment du joueur. */
export function Marche({ maisons, choisi, onChoisir }: Props) {
  const joueur = maisons.find((m) => m.joueur)
  return (
    <section className="panneau gauche">
      <table>
        <thead><tr><th>Le pain à Port-Sauge</th><th>Prix</th><th>Part</th></tr></thead>
        <tbody>
          {maisons.flatMap((m) => m.batiments.filter((b) => b.etal).map((b) => (
            <tr key={b.id}>
              <td><span className={m.joueur ? 'puce joueur' : 'puce'} />{m.nom}</td>
              <td>{m.faillite ? 'fermée' : prix(b.etal!.prix)}</td>
              <td>{m.faillite ? '' : pourcent(b.etal!.part)}</td>
            </tr>
          )))}
        </tbody>
      </table>
      <div className="chaine" role="group" aria-label="Vos bâtiments">
        {joueur?.batiments.map((b) => <button key={b.id} type="button" aria-pressed={b.id === choisi} onClick={() => onChoisir(b.id)}>{genres[b.genre]}</button>)}
      </div>
    </section>
  )
}
