import { type KeyboardEvent, type ReactNode, useId, useRef, useState } from 'react'
import type { Teinte } from '../api/contrat'
import { Icone } from './Icones'

interface Props { nom: string; titre: string; detail?: ReactNode; teinte?: Teinte; onFermer: () => void; children: ReactNode }

/** Le panneau de droite : une fiche, les comptes ou le journal. Il n'y en a jamais deux. */
export function Volet({ nom, titre, detail, teinte, onFermer, children }: Props) {
  return (
    <aside className="panneau volet" aria-label={nom}>
      <header className={teinte}>
        <div><h2>{titre}</h2>{detail && <p>{detail}</p>}</div>
        <button type="button" className="fermer" aria-label="Fermer" title="Fermer (Échap)" onClick={onFermer}><Icone nom="fermer" /></button>
      </header>
      <div className="corps">{children}</div>
    </aside>
  )
}

interface Onglet { readonly nom: string; readonly contenu: ReactNode }

/** Des onglets : les flèches passent de l'un à l'autre. Tous restent dans la page, un seul se voit. */
export function Onglets({ nom, onglets }: { nom: string; onglets: readonly Onglet[] }) {
  const [ouvert, setOuvert] = useState(0)
  const id = useId(), boutons = useRef<(HTMLButtonElement | null)[]>([])
  const touche = (e: KeyboardEvent) => {
    const vers = { ArrowLeft: ouvert - 1, ArrowRight: ouvert + 1, Home: 0, End: onglets.length - 1 }[e.key]
    if (vers === undefined) return
    e.preventDefault()
    const rang = (vers + onglets.length) % onglets.length
    setOuvert(rang)
    boutons.current[rang]?.focus()
  }
  return (
    <>
      <div className="onglets" role="tablist" aria-label={nom} onKeyDown={touche}>
        {onglets.map((o, i) => (
          <button key={o.nom} ref={(b) => { boutons.current[i] = b }} type="button" role="tab" id={`${id}-t${i}`} aria-controls={`${id}-p${i}`} aria-selected={i === ouvert}
            tabIndex={i === ouvert ? 0 : -1} onClick={() => setOuvert(i)}>{o.nom}</button>
        ))}
      </div>
      {onglets.map((o, i) => <div key={o.nom} className="onglet" role="tabpanel" id={`${id}-p${i}`} aria-labelledby={`${id}-t${i}`} hidden={i !== ouvert}>{o.contenu}</div>)}
    </>
  )
}
