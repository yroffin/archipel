import type { VueMaison, VueTerrain, VueVille } from '../api/contrat'
import { euros, pourcent } from '../textes'

interface Props { maisons: readonly VueMaison[]; villes: readonly VueVille[]; terrains: readonly VueTerrain[]; choisi: string | null; onChoisir: (id: string) => void; onRetour?: () => void }

/** Un plateau : qui vend à quel prix, et un accès au clavier à chaque nœud du joueur et à chaque ville. */
export function Marche({ maisons, villes, terrains, choisi, onChoisir, onRetour }: Props) {
  const joueur = maisons.find((m) => m.joueur)
  return (
    <section className="panneau gauche">
      {onRetour && <header><h2>{villes[0]?.nom}</h2><button type="button" onClick={onRetour}>← La carte</button></header>}
      <table>
        <thead><tr><th>Boutiques ouvertes</th><th>Prix</th><th>Part</th></tr></thead>
        <tbody>
          {maisons.flatMap((m) => m.batiments.filter((b) => b.etal).map((b) => (
            <tr key={b.id} title={m.nom}>
              <td><span className={`puce ${m.teinte}`} />{m.joueur || onRetour ? b.nom : m.nom}</td>
              <td>{m.faillite ? 'fermée' : euros(b.etal!.prix)}</td>
              <td>{m.faillite ? '' : pourcent(b.etal!.part)}</td>
            </tr>
          )))}
        </tbody>
      </table>
      <div className="chaine" role="group" aria-label="Vos bâtiments">
        {joueur?.batiments.map((b) => <button key={b.id} type="button" aria-pressed={b.id === choisi} onClick={() => onChoisir(b.id)}>{b.nom}</button>)}
      </div>
      {terrains.length > 0 && (
        <div className="chaine" role="group" aria-label="Terrains à vendre">
          {terrains.map((t) => <button key={t.id} type="button" aria-pressed={t.id === choisi} onClick={() => onChoisir(t.id)}>À vendre : {t.nom}</button>)}
        </div>
      )}
      <div className="chaine" role="group" aria-label="Les centres-villes">
        {villes.map((v) => <button key={v.id} type="button" aria-pressed={v.id === choisi} onClick={() => onChoisir(v.id)}>{v.nom}</button>)}
      </div>
    </section>
  )
}
