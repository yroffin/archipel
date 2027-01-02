import { useEffect, useState } from 'react'
import type { VueCarte } from '../api/contrat'
import { lireCartes } from '../api/direct'

/** Le choix de la map. Un fichier qui a une erreur est montré, avec ce qu'il faut corriger. */
export function Cartes({ onChoisir, onFermer }: { onChoisir: (id: string) => void; onFermer: () => void }) {
  const [cartes, setCartes] = useState<readonly VueCarte[]>([])
  const [panne, setPanne] = useState('')
  const relire = () => { lireCartes().then((c) => { setCartes(c); setPanne('') }, (e: Error) => setPanne(e.message)) }
  useEffect(relire, [])
  return (
    <section className="panneau cartes" role="dialog" aria-label="Nouvelle partie">
      <header><h2>Nouvelle partie</h2><button type="button" onClick={onFermer}>Fermer</button></header>
      <p className="discret">La partie en cours sera remplacée.</p>
      {panne && <p className="alerte" role="alert">{panne}</p>}
      <ul>
        {cartes.map((c) => (
          <li key={c.id}>
            <div>
              <strong>{c.nom}</strong>
              {c.erreur ? <pre className="alerte">{c.erreur}</pre> : <><p className="discret">{c.description}</p>{c.objectif && <p>Objectif : {c.objectif}.</p>}</>}
            </div>
            {!c.erreur && <button type="button" className="principal" aria-label={`Jouer sur ${c.nom}`} onClick={() => onChoisir(c.id)}>Jouer</button>}
          </li>
        ))}
      </ul>
      <button type="button" onClick={relire}>Relire les fichiers</button>
    </section>
  )
}
