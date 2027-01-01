import { useState } from 'react'
import type { KeyboardEvent, PointerEvent } from 'react'
import type { VueBilan } from '../api/contrat'
import { euros, nombre } from '../textes'

/** La caisse et le résultat, jour par jour. Leurs échelles diffèrent : une courbe chacun, et un seul jour montré sur les deux. */
export function Courbes({ bilan: { premierJour, caisses, resultats } }: { bilan: VueBilan }) {
  const [choisi, setChoisi] = useState<number | null>(null) // un jour de jeu, ou le dernier
  const dernier = caisses.length - 1
  const rang = choisi === null ? dernier : Math.min(dernier, Math.max(0, choisi - premierJour))
  const viser = (r: number) => setChoisi(premierJour + Math.min(dernier, Math.max(0, r)))
  const survol = (e: PointerEvent<HTMLElement>) => {
    const { left, width } = e.currentTarget.getBoundingClientRect()
    viser(Math.round(((e.clientX - left) / width) * dernier))
  }
  const touche = (e: KeyboardEvent) => {
    const pas = { ArrowLeft: -1, ArrowRight: 1, PageUp: -30, PageDown: 30, Home: -dernier, End: dernier }[e.key]
    if (pas === undefined) return
    e.preventDefault()
    viser(rang + pas)
  }
  const jour = premierJour + rang
  const caisse = caisses[rang] ?? 0, resultat = resultats[rang] ?? 0
  return (
    <div className="courbes" role="slider" tabIndex={0} aria-label="Jour montré sur les courbes" aria-valuemin={premierJour} aria-valuemax={premierJour + dernier}
      aria-valuenow={jour} aria-valuetext={`Jour ${jour} : caisse ${euros(caisse)}, résultat ${euros(resultat)}`}
      onKeyDown={touche} onBlur={() => setChoisi(null)}>
      <p className="discret">Jour {nombre(jour)}</p>
      <Courbe titre="Caisse" valeurs={caisses} rang={rang} onSurvol={survol} onSortie={() => setChoisi(null)} />
      <Courbe titre="Résultat du jour" valeurs={resultats} rang={rang} onSurvol={survol} onSortie={() => setChoisi(null)} />
      <p className="discret bornes"><span>Jour {nombre(premierJour)}</span><span>Jour {nombre(premierJour + dernier)}</span></p>
    </div>
  )
}

const HAUT = 100

interface Props { titre: string; valeurs: readonly number[]; rang: number; onSurvol: (e: PointerEvent<HTMLElement>) => void; onSortie: () => void }

function Courbe({ titre, valeurs, rang, onSurvol, onSortie }: Props) {
  const haut = Math.max(0, ...valeurs), bas = Math.min(0, ...valeurs)
  const large = Math.max(1, valeurs.length - 1)
  const montre = valeurs[rang] ?? 0
  const y = (v: number) => HAUT * (1 - (v - bas) / (haut - bas || 1))
  return (
    <figure>
      <figcaption>{titre} <strong className={montre < 0 ? 'alerte' : ''}>{euros(montre)}</strong></figcaption>
      <div className="trace" onPointerMove={onSurvol} onPointerLeave={onSortie}>
        <svg viewBox={`0 0 ${large} ${HAUT}`} preserveAspectRatio="none" aria-hidden="true">
          <line className="zero" x1={0} x2={large} y1={y(0)} y2={y(0)} />
          <line className="viseur" x1={rang} x2={rang} y1={0} y2={HAUT} />
          <polyline points={valeurs.map((v, i) => `${i},${y(v).toFixed(2)}`).join(' ')} />
        </svg>
        <span className="point" style={{ left: `${(100 * rang) / large}%`, top: `${y(montre)}%` }} />
      </div>
      <p className="discret echelle"><span>{euros(haut)}</span><span>{euros(bas)}</span></p>
    </figure>
  )
}
