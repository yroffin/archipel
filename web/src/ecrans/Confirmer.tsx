import { type ReactNode, useState } from 'react'

/** Un ordre qui fait perdre quelque chose demande deux clics. */
export function Confirmer({ libelle, children, onOui }: { libelle: string; children: ReactNode; onOui: () => void }) {
  const [demande, setDemande] = useState(false)
  if (!demande) return <button type="button" onClick={() => setDemande(true)}>{libelle}</button>
  return (
    <div className="confirmer" role="group" aria-label={libelle}>
      <p><strong>{libelle} ?</strong> {children}</p>
      <div className="choix">
        <button type="button" className="principal" onClick={() => { setDemande(false); onOui() }}>Confirmer</button>
        <button type="button" onClick={() => setDemande(false)}>Annuler</button>
      </div>
    </div>
  )
}
