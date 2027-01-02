import { useState } from 'react'
import type { VueCompteVille, VueVille } from '../api/contrat'
import { gain, nombre, pourcent } from '../textes'
import { Parts } from './Parts'

interface Props { villes: readonly VueVille[]; comptes: readonly VueCompteVille[]; jours: number; onEntrer: (id: string) => void }

/** Vos villes sur la carte, avec ce qu'elles rapportent, puis un champ pour aller dans une autre. */
export function Pays({ villes, comptes, jours, onEntrer }: Props) {
  const compte = (v: VueVille) => comptes.find((c) => c.id === v.id)
  const vous = villes.filter((v) => v.boutiques > 0 || compte(v))
  const autres = villes.filter((v) => !vous.includes(v))
  return (
    <>
      {vous.length > 0 && (
        <section aria-label="Vos villes" className="pays">
          <h3>Vos villes</h3>
          {vous.map((v) => (
            <button key={v.id} type="button" onClick={() => onEntrer(v.id)}>
              <strong>{v.nom}</strong>
              <Parts parts={v.parts} />
              <span className="discret">{gain(compte(v)?.resultat ?? 0)} en {nombre(jours)} jour{jours > 1 ? 's' : ''}</span>
              <span className="discret">{pourcent(v.parts.find((p) => p.teinte === 'joueur')?.part ?? 0)} pour vous</span>
            </button>
          ))}
        </section>
      )}
      <Ailleurs villes={autres} onEntrer={onEntrer} />
    </>
  )
}

const TROUVEES = 6
const simple = (nom: string) => nom.normalize('NFD').replace(/\p{Diacritic}/gu, '').replace(/[-’']/g, ' ').toLowerCase().trim()

/** Les villes dont un mot du nom commence ainsi, sans regarder les accents ni les majuscules. */
export function chercher(villes: readonly VueVille[], debut: string): readonly VueVille[] {
  const voulu = simple(debut)
  return voulu ? villes.filter((v) => ` ${simple(v.nom)}`.includes(` ${voulu}`)).toSorted((a, b) => Number(simple(b.nom).startsWith(voulu)) - Number(simple(a.nom).startsWith(voulu))) : []
}

function Ailleurs({ villes, onEntrer }: { villes: readonly VueVille[]; onEntrer: (id: string) => void }) {
  const [nom, setNom] = useState('')
  const trouvees = chercher(villes, nom)
  if (villes.length === 0) return null
  return (
    <section className="ailleurs">
      <h3><label htmlFor="ville">Aller ailleurs</label> <span className="discret">{nombre(villes.length)} ville{villes.length > 1 ? 's' : ''}</span></h3>
      <form onSubmit={(e) => { e.preventDefault(); if (trouvees[0]) onEntrer(trouvees[0].id) }}>
        <input id="ville" type="search" autoComplete="off" placeholder="Nom d’une ville" value={nom} onChange={(e) => setNom(e.target.value)} />
      </form>
      <div role="status">{nom.trim() && trouvees.length === 0 && <p className="discret">Aucune ville de ce nom.</p>}</div>
      <ul className="lieux">
        {trouvees.slice(0, TROUVEES).map((v) => <li key={v.id}><button type="button" className="lien" onClick={() => onEntrer(v.id)}>{v.nom}</button> {v.terrains > 0 && <span className="discret">{nombre(v.terrains)} gisement{v.terrains > 1 ? 's' : ''} à vendre</span>}</li>)}
      </ul>
    </section>
  )
}
