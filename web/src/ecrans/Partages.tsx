import type { VueChezVous } from '../api/contrat'
import { nombre, part } from '../textes'
import { Bouts, Dates, HAUT, LARGE } from './Evolution'
import { useTaille, useViseur } from './viser'

/** Un changement du dernier jour se voit aussi : sa bande a au moins cette largeur. */
const MINCE = 0.01

/** À qui est la maison du joueur, jour après jour. Sa part monte du bas, celles des rivaux descendent du haut : qui passe le trait a la maison. */
export function Partages({ vous: { autres, partages }, jours }: { vous: VueChezVous; jours: readonly number[] }) {
  // De bas en haut. Le premier rival à en avoir acheté est tout en haut.
  const bandes = [{ nom: 'Vous', teinte: 'joueur' }, { nom: 'Le public', teinte: 'personne' }, ...autres.toReversed()]
  const empiler = (jour: number) => { const p = partages.findLast((p) => p.jour <= jour) ?? partages[0]; return p ? [p.vous, p.public, ...p.autres.toReversed()] : [] }
  const dire = (jour: number) => [`Jour ${nombre(jour)}`, ...empiler(jour).flatMap((n, i) => n > 0 ? `${i === 0 ? 'vous' : i === 1 ? 'le public' : bandes[i]!.nom} ${part(n)}` : [])].join(' · ')
  const { premier, dernier, jour, vise, x, cadre, survol } = useViseur('Les parts de votre maison', jours, dire)
  const { element, haut } = useTaille()
  const y = (pourcents: number) => HAUT - pourcents
  const debut = (i: number) => i === 0 ? 0 : Math.min(1 - MINCE, x(partages[i]!.jour))
  const bord = (parts: readonly number[], n: number) => parts.slice(0, n).reduce((total, p) => total + p, 0)
  const bande = (n: number) => {
    const etapes = partages.map((p, i) => { const parts = [p.vous, p.public, ...p.autres.toReversed()]; return { de: LARGE * debut(i), a: i + 1 < partages.length ? LARGE * debut(i + 1) : LARGE, bas: y(bord(parts, n)), haut: y(bord(parts, n + 1)) } })
    return `M0,${etapes[0]?.haut ?? HAUT}${etapes.map((e) => `V${e.haut.toFixed(2)}H${e.a.toFixed(1)}`).join('')}${etapes.toReversed().map((e) => `V${e.bas.toFixed(2)}H${e.de.toFixed(1)}`).join('')}Z`
  }
  const soir = empiler(dernier)
  const bouts = bandes.flatMap(({ nom, teinte }, i) => soir[i] ? { nom, signe: `puce ${teinte}`, texte: part(soir[i]), y: y(bord(soir, i) + soir[i] / 2) / HAUT } : [])
  return (
    <div className="evolution nommee partages" {...cadre}>
      <p className="lecture">{dire(jour)}</p>
      <div className="graduations" aria-hidden="true">{[0, 25, 50, 75, 100].map((m) => <span key={m} style={{ top: `${y(m)}%` }}>{m} %</span>)}</div>
      <div ref={element} className="trace" {...survol}>
        <svg viewBox={`0 0 ${LARGE} ${HAUT}`} preserveAspectRatio="none" aria-hidden="true">
          {bandes.map(({ nom, teinte }, i) => <path key={nom} className={`bande ${teinte}`} d={bande(i)} />)}
          <line className="milieu" x1={0} x2={LARGE} y1={y(50)} y2={y(50)} />
          {vise && <line className="viseur" x1={LARGE * x(jour)} x2={LARGE * x(jour)} y1={0} y2={HAUT} />}
        </svg>
      </div>
      <Bouts bouts={bouts} haut={haut} />
      <Dates premier={premier} dernier={dernier} x={x} />
    </div>
  )
}
