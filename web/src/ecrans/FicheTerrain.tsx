import { useState } from 'react'
import type { VueTerrain, VueUsage } from '../api/contrat'
import { euros, genres, nombre } from '../textes'
import { Devis } from './Devis'

interface Props { terrain: VueTerrain; onConstruire: (usage: VueUsage) => void; onFermer: () => void }

/** Un terrain à vendre, et ce que l'on peut y construire. S'il est libre, le joueur choisit le genre, puis le produit. */
export function FicheTerrain({ terrain: t, onConstruire, onFermer }: Props) {
  const libre = t.genre === 'libre'
  const [choix, setChoix] = useState(0)
  const usage = t.usages[choix] ?? t.usages[0]
  if (!usage) return null
  return (
    <aside className="panneau fiche" aria-label="Terrain choisi">
      <header>
        <div>
          <h2>{t.nom}</h2>
          <p className="discret">{libre ? 'Terrain libre à vendre : à vous de choisir' : `Terrain à vendre · ${genres[usage.genre]} · ${usage.nom}`}</p>
        </div>
        <button type="button" onClick={onFermer}>Fermer</button>
      </header>
      {libre && <>
        <div className="choix" role="group" aria-label="Genre du bâtiment">
          {[...new Set(t.usages.map((u) => u.genre))].map((g) => (
            <button key={g} type="button" aria-pressed={g === usage.genre} onClick={() => setChoix(t.usages.findIndex((u) => u.genre === g))}>{genres[g]}</button>
          ))}
        </div>
        <select aria-label="Produit" value={usage.produit} onChange={(e) => setChoix(t.usages.findIndex((u) => u.genre === usage.genre && u.produit === e.target.value))}>
          {t.usages.filter((u) => u.genre === usage.genre).map((u) => <option key={u.produit} value={u.produit}>{u.nom}</option>)}
        </select>
      </>}
      <dl>
        <dt>Capacité par jour</dt><dd>{nombre(usage.capacite)}</dd>
        <dt>Frais par jour</dt><dd>{euros(usage.frais)}</dd>
      </dl>
      <Devis devis={usage.devis} />
      <div>
        <button type="button" className="principal" disabled={!t.peutPayer} onClick={() => onConstruire(usage)}>Construire pour {euros(t.prix)}</button>
        {!t.peutPayer && <p className="discret">La caisse ne suffit pas encore.</p>}
      </div>
      <p className="discret">Il ouvre aussitôt, sans stock, et se relie seul à vos bâtiments de la ville.</p>
    </aside>
  )
}
