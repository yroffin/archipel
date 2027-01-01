import type { VueVille } from '../api/contrat'
import { nombre, pourcent } from '../textes'

/** La carte en liste : vos villes, puis les autres. Un clic entre dans la ville, comme sur la carte. */
export function Pays({ villes, onEntrer }: { villes: readonly VueVille[]; onEntrer: (id: string) => void }) {
  const groupes = [['Vos villes', villes.filter((v) => v.boutiques > 0)], ['Autres villes', villes.filter((v) => v.boutiques === 0)]] as const
  return (
    <section className="panneau gauche">
      {groupes.map(([titre, liste]) => liste.length > 0 && (
        <div key={titre} className="pays" role="group" aria-label={titre}>
          <h2>{titre}</h2>
          {liste.map((v) => (
            <button key={v.id} type="button" onClick={() => onEntrer(v.id)}>
              <span>{v.nom}</span>
              <span className="discret">
                {v.alertes > 0 && <strong className="alerte">{nombre(v.alertes)} {v.alertes > 1 ? 'alertes' : 'alerte'} </strong>}
                {v.boutiques > 0 ? pourcent(partJoueur(v)) : `${nombre(v.terrains)} à vendre`}
              </span>
            </button>
          ))}
        </div>
      ))}
    </section>
  )
}

const partJoueur = (v: VueVille) => v.parts.find((p) => p.teinte === 'joueur')?.part ?? 0
