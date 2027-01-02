import type { Teinte } from '../api/contrat'
import { nombre } from '../textes'
import { ecarter, etager, graduer, graduerJours } from './tracer'
import { useTaille, useViseur } from './viser'

export interface Serie {
  readonly nom: string
  readonly teinte: Teinte
  readonly points: readonly { readonly jour: number; readonly valeur: number }[]
  /** Une valeur qui reste la même jusqu'à la suivante : un trait en escalier, plus discret. */
  readonly escalier?: boolean
  /** Ce qui est sous la courbe se teinte. */
  readonly aire?: boolean
  /** Ce qui s'écrit au bout de la courbe, à côté de son nom. Sans lui, rien ne s'y écrit. */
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

export const HAUT = 100, LARGE = 1000
/** Une lettre de 12 px, au plus : mieux vaut une étiquette de moins que deux qui se touchent. */
const LETTRE = 6.2
const NIVEAUX = 3

/** La valeur d'une courbe un jour donné : la dernière connue, ou rien avant qu'elle commence. */
export const valeurA = <P extends { readonly jour: number }>(points: readonly P[], jour: number): P | undefined => points.findLast((p) => p.jour <= jour)

/** Des courbes sur les mêmes jours et un seul axe. Passer dessus, ou les flèches du clavier, choisit un jour. */
export function Evolution({ nom, series, reperes = [], graduation, dire }: Props) {
  const jours = [...new Set(series.flatMap((s) => s.points.map((p) => p.jour)))].toSorted((a, b) => a - b)
  const { premier, dernier, jour, vise, x, cadre, survol } = useViseur(nom, jours, dire)
  const { element, large, haut } = useTaille()
  const valeurs = series.flatMap((s) => s.points.map((p) => p.valeur))
  const marques = graduer(Math.min(...valeurs), Math.max(...valeurs))
  const plancher = marques[0]!, plafond = marques.at(-1)!
  const y = (v: number) => 1 - (v - plancher) / (plafond - plancher)

  // Les étiquettes les plus récentes se posent d'abord.
  const recents = reperes.toReversed()
  const largeurs = recents.map((r) => Math.ceil(r.texte.length * LETTRE) + 8)
  const places = etager(recents.map((r, i) => ({ x: x(r.jour) * large, largeur: largeurs[i]! })), large, NIVEAUX)
  const etages = Math.max(0, ...places.map((p) => p ? p.niveau + 1 : 0))
  // Deux courbes d'une même maison ont sa couleur : leur trait les distingue.
  const traits = series.some((s) => s.escalier)
  const bouts = series.flatMap(({ nom, teinte, points, escalier, bout: texte }) => texte === undefined ? [] : { nom, signe: `${traits ? 'trait' : 'puce'}${escalier ? ' escalier' : ''} ${teinte}`, texte, y: y(points.at(-1)?.valeur ?? plancher) })
  const premiere = series[0]
  return (
    <div className={`evolution${bouts.length ? ' nommee' : ''}`} {...cadre}>
      <p className="lecture">{dire(jour)}</p>
      <div className="reperes" style={{ height: etages * 17 }} aria-hidden="true">
        {recents.map((r, i) => { const p = places[i]; return p && <span key={`${r.jour} ${r.texte}`} style={{ left: p.gauche, bottom: p.niveau * 17, width: largeurs[i], textAlign: p.cote }}>{r.texte}</span> })}
      </div>
      <div className="graduations" aria-hidden="true">{marques.map((m) => <span key={m} style={{ top: `${100 * y(m)}%` }}>{graduation(m)}</span>)}</div>
      <div ref={element} className="trace" {...survol}>
        <svg viewBox={`0 0 ${LARGE} ${HAUT}`} preserveAspectRatio="none" aria-hidden="true">
          {marques.map((m) => <line key={m} className="zero" x1={0} x2={LARGE} y1={HAUT * y(m)} y2={HAUT * y(m)} />)}
          {vise && <line className="viseur" x1={LARGE * x(jour)} x2={LARGE * x(jour)} y1={0} y2={HAUT} />}
          {series.filter((s) => s.aire && s.points.length > 1).map((s) => <path key={s.nom} className={`aire ${s.teinte}`} d={`${chemin(s)} L${LARGE},${HAUT} L0,${HAUT}Z`} />)}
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
      <Bouts bouts={bouts} haut={haut} />
      <Dates premier={premier} dernier={dernier} x={x} />
    </div>
  )

  function chemin({ points, escalier }: Serie): string {
    return points.map((p, i) => {
      const a = `${(LARGE * x(p.jour)).toFixed(1)}`, b = (HAUT * y(p.valeur)).toFixed(2)
      return i === 0 ? `M${a},${b}` : escalier ? `H${a}V${b}` : `L${a},${b}`
    }).join('')
  }
}

/** Au-delà, chaque nom tient sur une ligne avec son chiffre. */
const SUR_DEUX_LIGNES = 3

/** Les noms au bout d'un graphique, écartés pour ne pas se toucher. `signe` est leur marque de couleur, comme dans une légende. */
export function Bouts({ bouts, haut }: { bouts: readonly { nom: string; signe: string; texte: string; y: number }[]; haut: number }) {
  if (bouts.length === 0) return null
  const serres = bouts.length > SUR_DEUX_LIGNES
  const hauteurs = ecarter(bouts.map((b) => b.y * haut), haut, serres ? 19 : 36)
  return <div className={`bouts${serres ? ' serres' : ''}`} aria-hidden="true">{bouts.map((b, i) => <span key={b.nom} style={{ top: hauteurs[i] }}><span><i className={b.signe} />{b.nom}</span><strong>{b.texte}</strong></span>)}</div>
}

/** Des jours ronds sous un graphique. Ceux qui touchent un bord ne s'écrivent pas. Un jour seul s'écrit au bord, sous son point. */
export function Dates({ premier, dernier, x }: { premier: number; dernier: number; x: (jour: number) => number }) {
  if (premier === dernier) return <div className="dates" aria-hidden="true"><span className="seul">jour {nombre(premier)}</span></div>
  return <div className="dates" aria-hidden="true">{graduerJours(premier, dernier).filter((j) => x(j) > 0.04 && x(j) < 0.96).map((j) => <span key={j} style={{ left: `${100 * x(j)}%` }}>{nombre(j)}</span>)}</div>
}
