import type { VueTerrain } from '../api/contrat'
import { genres, nombre, somme } from '../textes'

/** Un terrain à vendre, et ce que l'on peut y construire. */
export function FicheTerrain({ terrain: t, onAcheter, onFermer }: { terrain: VueTerrain; onAcheter: () => void; onFermer: () => void }) {
  return (
    <aside className="panneau fiche" aria-label="Terrain choisi">
      <header>
        <div>
          <h2>{t.nom}</h2>
          <p className="discret">Terrain à vendre · {genres[t.genre]} · {t.produit}</p>
        </div>
        <button type="button" onClick={onFermer}>Fermer</button>
      </header>
      <dl>
        <dt>Capacité par jour</dt><dd>{nombre(t.capacite)}</dd>
        <dt>Frais par jour</dt><dd>{somme(t.frais)}</dd>
      </dl>
      <div>
        <button type="button" className="principal" disabled={!t.peutPayer} onClick={onAcheter}>Construire pour {somme(t.prix)}</button>
        {!t.peutPayer && <p className="discret">La caisse ne suffit pas encore.</p>}
      </div>
      <p className="discret">Il ouvre aussitôt, sans stock.</p>
    </aside>
  )
}
