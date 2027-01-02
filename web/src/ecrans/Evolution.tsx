import { type KeyboardEvent, type PointerEvent, useEffect, useRef, useState } from 'react'
import type { Teinte } from '../api/contrat'
import { nombre } from '../textes'
import { ecarter, etager, graduer, graduerJours } from './tracer'

export interface Serie {
  readonly nom: string
  readonly teinte: Teinte
  readonly points: readonly { readonly jour: number; readonly valeur: number }[]
  /** Une valeur qui reste la même jusqu'à la suivante : un trait en escalier, plus discret. */
  readonly escalier?: boolean
  /** Ce qui s'écrit au bout de la courbe, sous son nom. Sans lui, rien ne s'y écrit. */
  readonly bout?: string
}
export interface Repere { readonly jour: number; readonly texte: string }

interface Props {
  nom: string
  series: readonly Serie[]
  /** Ils se posent sur la première courbe. */
  reperes?: readonly Repere[]
  graduation: (valeur: number) => string
  /** Ce qui se passe un jour donné : la même phrase se lit au-dessus et s'entend au clavier. */
  dire: (jour: number) => string
}

const HAUT = 100, LARGE = 1000
/** Une lettre de 12 px, au plus : mieux vaut une étiquette de moins que deux qui se touchent. */
const LETTRE = 6.2
const NIVEAUX = 3

/** La valeur d'une courbe un jour donné : la dernière connue, ou rien avant qu'elle commence. */
export const valeurA = <P extends { readonly jour: number }>(points: readonly P[], jour: number): P | undefined => points.findLast((p) => p.jour <= jour)

/** Des courbes sur les mêmes jours et un seul axe. Passer dessus, ou les flèches du clavier, choisit un jour. */
export function Evolution({ nom, series, reperes = [], graduation, dire }: Props) {
  const [vise, setVise] = useState<number | null>(null)
  const trace = useRef<HTMLDivElement>(null)
  const [{ large, haut }, setTaille] = useState({ large: 800, haut: 200 })
  useEffect(() => {
    if (!trace.current) return
    const mesure = new ResizeObserver(([e]) => { if (e) setTaille({ large: e.contentRect.width, haut: e.contentRect.height }) })
    mesure.observe(trace.current)
    return () => mesure.disconnect()
  }, [])

  const jours = [...new Set(series.flatMap((s) => s.points.map((p) => p.jour)))].toSorted((a, b) => a - b)
  const premier = jours[0] ?? 0, dernier = jours.at(-1) ?? 0
  const valeurs = series.flatMap((s) => s.points.map((p) => p.valeur))
  const marques = graduer(Math.min(...valeurs), Math.max(...valeurs))
  const plancher = marques[0]!, plafond = marques.at(-1)!
  const x = (jour: number) => dernier === premier ? 1 : (jour - premier) / (dernier - premier)
  const y = (v: number) => 1 - (v - plancher) / (plafond - plancher)

  const jour = vise === null ? dernier : Math.min(dernier, Math.max(premier, vise))
  const proche = (voulu: number) => jours.reduce((a, b) => Math.abs(b - voulu) < Math.abs(a - voulu) ? b : a, premier)
  const survol = (e: PointerEvent<HTMLElement>) => {
    const { left, width } = e.currentTarget.getBoundingClientRect()
    setVise(proche(premier + (e.clientX - left) / width * (dernier - premier)))
  }
  const touche = (e: KeyboardEvent) => {
    const rang = jours.indexOf(proche(jour))
    const vers = { ArrowLeft: jours[rang - 1], ArrowRight: jours[rang + 1], PageUp: proche(jour - 30), PageDown: proche(jour + 30), Home: premier, End: dernier }
    if (!(e.key in vers)) return
    e.preventDefault()
    setVise(vers[e.key as keyof typeof vers] ?? jour)
  }

  // Les étiquettes les plus récentes se posent d'abord.
  const recents = reperes.toReversed()
  const largeurs = recents.map((r) => Math.ceil(r.texte.length * LETTRE) + 8)
  const places = etager(recents.map((r, i) => ({ x: x(r.jour) * large, largeur: largeurs[i]! })), large, NIVEAUX)
  const etages = Math.max(0, ...places.map((p) => p ? p.niveau + 1 : 0))
  const bouts = series.filter((s) => s.bout !== undefined)
  const hauteurs = ecarter(bouts.map((s) => y(s.points.at(-1)?.valeur ?? plancher) * haut), haut, 36)
  const premiere = series[0]
  return (
    <div className={`evolution${bouts.length ? ' nommee' : ''}`} role="slider" tabIndex={0} aria-label={`${nom} : le jour montré`} aria-valuemin={premier} aria-valuemax={dernier} aria-valuenow={jour} aria-valuetext={dire(jour)}
      onKeyDown={touche} onBlur={() => setVise(null)}>
      <p className="lecture">{dire(jour)}</p>
      <div className="reperes" style={{ height: etages * 17 }} aria-hidden="true">
        {recents.map((r, i) => { const p = places[i]; return p && <span key={`${r.jour} ${r.texte}`} style={{ left: p.gauche, bottom: p.niveau * 17, width: largeurs[i], textAlign: p.cote }}>{r.texte}</span> })}
      </div>
      <div className="graduations" aria-hidden="true">{marques.map((m) => <span key={m} style={{ top: `${100 * y(m)}%` }}>{graduation(m)}</span>)}</div>
      <div ref={trace} className="trace" onPointerMove={survol} onPointerLeave={() => setVise(null)}>
        <svg viewBox={`0 0 ${LARGE} ${HAUT}`} preserveAspectRatio="none" aria-hidden="true">
          {marques.map((m) => <line key={m} className="zero" x1={0} x2={LARGE} y1={HAUT * y(m)} y2={HAUT * y(m)} />)}
          {vise !== null && <line className="viseur" x1={LARGE * x(jour)} x2={LARGE * x(jour)} y1={0} y2={HAUT} />}
          {series.length > 0 && bouts.length === 0 && premiere && premiere.points.length > 1 &&
            <path className={`aire ${premiere.teinte}`} d={`${chemin(premiere)} L${LARGE},${HAUT} L0,${HAUT}Z`} />}
          {series.toReversed().map((s) => <path key={s.nom} className={`${s.teinte}${s.escalier ? ' escalier' : ''}`} d={chemin(s)} />)}
        </svg>
        {premiere && reperes.map((r, i) => {
          const la = valeurA(premiere.points, r.jour) ?? premiere.points[0]
          const p = places[reperes.length - 1 - i]
          if (!la) return null
          return (
            <span key={`${r.jour} ${r.texte}`}>
              {p && <i className="fil" style={{ left: `${100 * x(r.jour)}%`, top: -p.niveau * 17, height: y(la.valeur) * haut + p.niveau * 17 }} />}
              <i className={`marque ${premiere.teinte}`} style={{ left: `${100 * x(r.jour)}%`, top: `${100 * y(la.valeur)}%` }} />
            </span>
          )
        })}
        {series.map((s) => { const v = valeurA(s.points, jour); return v && <span key={s.nom} className={`point ${s.teinte}`} style={{ left: `${100 * x(jour)}%`, top: `${100 * y(v.valeur)}%` }} /> })}
      </div>
      {bouts.length > 0 && <div className="bouts" aria-hidden="true">{bouts.map((s, i) => <span key={s.nom} style={{ top: hauteurs[i] }}><span><i className={`puce ${s.teinte}`} />{s.nom}</span><strong>{s.bout}</strong></span>)}</div>}
      <div className="dates" aria-hidden="true">{graduerJours(premier, dernier).filter((j) => x(j) > 0.04 && x(j) < 0.96 || premier === dernier).map((j) => <span key={j} style={{ left: `${100 * x(j)}%` }}>{j === premier || premier === dernier ? `jour ${nombre(j)}` : nombre(j)}</span>)}</div>
    </div>
  )

  function chemin({ points, escalier }: Serie): string {
    return points.map((p, i) => {
      const a = `${(LARGE * x(p.jour)).toFixed(1)}`, b = (HAUT * y(p.valeur)).toFixed(2)
      return i === 0 ? `M${a},${b}` : escalier ? `H${a}V${b}` : `L${a},${b}`
    }).join('')
  }
}
