import { useState } from 'react'
import type { VueRayon } from '../api/contrat'
import { euros, regards } from '../textes'

/** Le prix choisi ne part au serveur qu'avec le bouton. */
export function Reglage({ rayon, onPrix }: { rayon: VueRayon; onPrix: (prix: number) => void }) {
  const [choisi, setChoisi] = useState(rayon.prix)
  return <Curseur rayon={rayon} choisi={choisi} onChoisir={setChoisi} onPrix={onPrix} />
}

/** À partir de 100 €, un prix se lit sans centimes : le curseur n'en propose plus. */
const arrondir = (prix: number) => prix < 10_000 ? prix : Math.round(prix / 100) * 100

/** Le curseur, avec deux repères : le coût de revient, et le concurrent le moins cher de la ville s'il y en a un. */
export function Curseur({ rayon: { produit, prix, cout, rival, pas, prixMaximal, prixReference, regard }, choisi, onChoisir, onPrix }: { rayon: VueRayon; choisi: number; onChoisir: (prix: number) => void; onPrix: (prix: number) => void }) {
  const ou = (montant: number) => Math.min(100, Math.max(0, 100 * (montant - pas) / (prixMaximal - pas)))
  return (
    <div className="prix">
      <div><label htmlFor="prix">Votre prix : {produit.toLocaleLowerCase('fr')}{choisi !== prix && <span className="discret"> ({euros(prix)} aujourd’hui)</span>}</label><output htmlFor="prix">{euros(choisi)}</output></div>
      <div className="curseur">
        {rival && <Repere sorte="rival" ou={ou(rival.prix)} texte={`${rival.maison} ${euros(rival.prix)}`} />}
        <input id="prix" type="range" min={pas} max={prixMaximal} step={pas} value={choisi} aria-valuetext={euros(choisi)} onChange={(e) => onChoisir(arrondir(Number(e.target.value)))} />
        <Repere sorte="cout" ou={ou(cout)} texte={`revient à ${euros(cout)}`} />
      </div>
      <p className="discret">Prix habituel {euros(prixReference)}. {regards[regard]}</p>
      {choisi < cout && <p className="alerte">À ce prix, vous vendez à perte.</p>}
      <button type="button" className="principal" disabled={choisi === prix} onClick={() => onPrix(choisi)}>Afficher {euros(choisi)}</button>
    </div>
  )
}

/** Un trait sur le curseur et son texte, qui reste dans le cadre même au bord. */
function Repere({ sorte, ou, texte }: { sorte: 'cout' | 'rival'; ou: number; texte: string }) {
  return (
    <span className={`repere ${sorte}`}>
      <i style={{ left: `${ou.toFixed(1)}%` }} />
      <span style={{ left: `${ou.toFixed(1)}%`, transform: `translateX(-${ou.toFixed(1)}%)` }}>{texte}</span>
    </span>
  )
}
