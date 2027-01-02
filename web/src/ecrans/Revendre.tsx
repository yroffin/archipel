import { useState } from 'react'
import type { VueOffreEnGros, VueRevente } from '../api/contrat'
import { euros, nombre, pourcent } from '../textes'

/** Ce que mènent les boutons d'une offre à revendre. */
export interface Gestes {
  /** Ouvre le rayon dans cette boutique, et le fait livrer par ce vendeur. */
  onRevendre: (de: string, a: string, parJour: number) => void
  /** Va poser une boutique qui vendra ce produit. Nul s'il n'y a pas de place où en ouvrir une. */
  onPoser: ((produit: string) => void) | null
  onChoisir: (batiment: string) => void
}

/** Une offre de gros que les clients achèteraient en boutique. */
export type OffreARevendre = VueOffreEnGros & { readonly revente: VueRevente }
export const aRevendre = (offre: VueOffreEnGros): offre is OffreARevendre => offre.revente !== null

/** Ouvre un rayon et choisit qui le livre, d'un seul geste. Les offres sont celles d'un même produit, la première est proposée. */
export function Revendre({ offres, onRevendre, onPoser, onChoisir }: Gestes & { offres: readonly OffreARevendre[] }) {
  const [vendeur, setVendeur] = useState('')
  const [boutique, setBoutique] = useState('')
  const [saisie, setSaisie] = useState<string | null>(null) // tant que rien n'est saisi, la quantité suit le vendeur
  const offre = offres.find((o) => o.batiment === vendeur) ?? offres[0]
  if (!offre) return null
  const { revente: { produit, habituel, marge, demande, boutiques } } = offre
  const libres = boutiques.filter((b) => !b.refus)
  const choisie = libres.find((b) => b.id === boutique) ?? libres[0]
  const defaut = Math.max(1, Math.min(demande, offre.quantite))
  const parJour = saisie === null ? defaut : Number(saisie)
  const possible = Number.isInteger(parJour) && parJour > 0
  return (
    <form className="commande" onSubmit={(e) => { e.preventDefault(); if (possible && choisie) onRevendre(offre.batiment, choisie.id, parJour) }}>
      {offres.length > 1
        ? <select aria-label="Vendeur en gros" value={offre.batiment} onChange={(e) => { setVendeur(e.target.value); setSaisie(null) }}>
          {offres.map((o) => <option key={o.batiment} value={o.batiment}>{euros(o.prix)} : {o.nom}, {o.maison}</option>)}
        </select>
        : <p>{offre.nom}, {offre.maison}</p>}
      <dl>
        <dt>Prix d’achat</dt><dd>{euros(offre.prix)}</dd>
        <dt>Prix habituel en rayon</dt><dd>{euros(habituel)}</dd>
        <dt>Marge par unité</dt><dd className={marge < 0 ? 'alerte' : ''}>{euros(marge)}</dd>
        <dt>Qualité</dt><dd>{pourcent(offre.qualite)}</dd>
        <dt>Quantité disponible</dt><dd>{nombre(offre.quantite)}</dd>
      </dl>
      {choisie
        ? <>
          {libres.length > 1
            ? <select aria-label="Boutique" value={choisie.id} onChange={(e) => setBoutique(e.target.value)}>{libres.map((b) => <option key={b.id} value={b.id}>{b.nom}</option>)}</select>
            : <p>Dans <strong>{choisie.nom}</strong></p>}
          <label className="quantite"><span>Par jour, au plus <small className="discret">(les clients d’ici en veulent {nombre(demande)})</small></span>
            <input type="number" inputMode="numeric" min={1} step={1} value={saisie ?? defaut} onChange={(e) => setSaisie(e.target.value)} /></label>
          <p className="discret">Le rayon ouvre au prix habituel, livré dès demain et payé à la livraison.</p>
          {marge < 0 && <p className="alerte">À ce prix, vous vendriez à perte.</p>}
          <button type="submit" className="principal" disabled={!possible}>Ouvrir le rayon</button>
        </>
        : <>
          {boutiques.length === 0
            ? <p className="alerte">Vous n’avez pas de boutique dans cette ville.</p>
            : <ul className="achats">{boutiques.map((b) => <li key={b.id}><button type="button" className="lien" onClick={() => onChoisir(b.id)}>{b.nom}</button><p>Impossible ici : {b.refus}.</p></li>)}</ul>}
          {onPoser && <button type="button" onClick={() => onPoser(produit)}>Ouvrir une boutique neuve</button>}
        </>}
    </form>
  )
}
