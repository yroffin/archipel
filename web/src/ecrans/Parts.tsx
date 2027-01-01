import type { VuePart } from '../api/contrat'

/** La part de chaque maison, à la suite. Le fond est ce que personne ne sert. */
export function Parts({ parts }: { parts: readonly VuePart[] }) {
  return <span className="parts" aria-hidden="true">{parts.map((p) => <i key={p.teinte} className={p.teinte} style={{ width: `${(100 * p.part).toFixed(1)}%` }} />)}</span>
}
