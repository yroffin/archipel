import type { VueAlea } from '../api/contrat'
import { raconter } from '../textes'
import { Icone } from './Icones'

/** Ce qui arrive ou va arriver. Un clic mène à la ville touchée ; ce qui touche toute la map n'y mène que si l'on est déjà dans une ville. */
export function Evenements({ evenements, ville, carte, onVoir }: { evenements: readonly VueAlea[]; ville: string; carte: boolean; onVoir: (ville: string) => void }) {
  if (evenements.length === 0) return null
  return (
    <section className="evenements" aria-label="Événements">
      <h3>Événements</h3>
      <ul className="alertes">
        {evenements.map((e) => {
          const lieu = e.ville || ville
          return <li key={cle(e)}>{lieu ? <button type="button" onClick={() => onVoir(lieu)}><Contenu evenement={e} carte={carte} /></button> : <div><Contenu evenement={e} carte={carte} /></div>}</li>
        })}
      </ul>
    </section>
  )
}

function Contenu({ evenement, carte }: { evenement: VueAlea; carte: boolean }) {
  const { titre, effet, quand } = raconter(evenement, carte)
  return <><Icone nom="evenement" /><strong>{titre}</strong><span className="discret">{effet}, {quand}</span></>
}

/** Le même, en tête d'une fiche qu'il concerne. */
export function Bandeaux({ evenements }: { evenements: readonly VueAlea[] }) {
  return evenements.map((e) => {
    const { titre, effet, quand } = raconter(e, false)
    return <p key={cle(e)} className="etat evenement"><strong><Icone nom="evenement" />{titre}</strong><span>{effet}, {quand}.</span></p>
  })
}

const cle = (e: VueAlea) => `${e.sorte} ${e.ville} ${e.debut}`
