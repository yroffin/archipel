import { useState } from 'react'
import type { VueBatiment, VueDetails, VueMaison, VueRayon } from '../api/contrat'
import { euros, explication, genres, nombre, pourcent, regards } from '../textes'

interface Props {
  maison: VueMaison
  batiment: VueBatiment
  onPrix: (produit: string, prix: number) => void
  onAgrandir: () => void
  onFermer: () => void
}

/** Tout ce que l'on sait d'un bâtiment, et ce que l'on peut y faire. */
export function Fiche({ maison, batiment, onPrix, onAgrandir, onFermer }: Props) {
  const { details, rayons, genre } = batiment
  return (
    <aside className="panneau fiche" aria-label="Bâtiment choisi">
      <header>
        <div>
          <h2>{batiment.nom}</h2>
          <p className="discret">{maison.nom} · {genres[genre]} · {batiment.produit} · niveau {batiment.niveau}</p>
        </div>
        <button type="button" onClick={onFermer}>Fermer</button>
      </header>
      {details && <p className={`etat ${details.etat}`}>{explication(genre, details.etat)}</p>}
      {rayons.length > 0 && <Rayons rayons={rayons} stocks={details?.stocks} onPrix={onPrix} />}
      <dl>
        {details && <>
          <dt>{genre === 'boutique' ? 'Vendu' : 'Produit'} la veille</dt><dd>{nombre(details.fait)} / {nombre(details.capacite)}</dd>
          {genre !== 'boutique' && details.stocks.map((s) => <Stock key={s.produit} {...s} />)}
          <dt>Frais par jour</dt><dd>{euros(details.frais)}</dd>
          <dt>Dépensé la veille</dt><dd>{euros(details.depenses)}</dd>
          {genre === 'boutique' && <><dt>Encaissé la veille</dt><dd>{euros(details.ventes)}</dd></>}
        </>}
      </dl>
      {!maison.joueur && <p className="discret">Ses stocks et ses comptes restent secrets.</p>}
      {details && <Travaux details={details} onAgrandir={onAgrandir} />}
    </aside>
  )
}

function Stock({ produit, quantite, place, qualite }: VueDetails['stocks'][number]) {
  return <><dt>{produit} en stock</dt><dd>{nombre(quantite)} / {nombre(place)}</dd><dt>Qualité : {produit.toLocaleLowerCase('fr')}</dt><dd>{pourcent(qualite)}</dd></>
}

function Travaux({ details: { prixAgrandir, peutPayer }, onAgrandir }: { details: VueDetails; onAgrandir: () => void }) {
  if (prixAgrandir === null) return <p className="discret">Taille maximale atteinte.</p>
  return (
    <div>
      <button type="button" className="principal" disabled={!peutPayer} onClick={onAgrandir}>Agrandir pour {euros(prixAgrandir)}</button>
      {!peutPayer && <p className="discret">La caisse ne suffit pas encore.</p>}
    </div>
  )
}

/** Un rayon par ligne. Chez le joueur, un clic choisit celui dont on règle le prix. Un rival ne montre pas ses stocks. */
function Rayons({ rayons, stocks, onPrix }: { rayons: readonly VueRayon[]; stocks?: VueDetails['stocks']; onPrix: Props['onPrix'] }) {
  const [choisi, setChoisi] = useState(rayons[0]?.id)
  const rang = Math.max(0, rayons.findIndex((r) => r.id === choisi))
  const rayon = rayons[rang]
  return (
    <>
      <table className="offres rayons">
        <thead><tr><th>Rayon</th><th>Prix</th><th>Clients</th><th>Part</th>{stocks && <th>Stock</th>}</tr></thead>
        <tbody>
          {rayons.map((r, i) => {
            const vide = stocks && stocks[i]?.quantite === 0
            return (
              <tr key={r.id}>
                <td>{stocks && rayons.length > 1 ? <button type="button" className="lien" aria-pressed={i === rang} onClick={() => setChoisi(r.id)}>{r.produit}</button> : r.produit}</td>
                <td>{euros(r.prix)}</td><td>{nombre(r.demande)}</td><td>{pourcent(r.part)}</td>
                {stocks && <td className={vide ? 'alerte' : ''}>{vide ? 'vide' : nombre(stocks[i]?.quantite ?? 0)}</td>}
              </tr>
            )
          })}
        </tbody>
      </table>
      {stocks && rayon && <Reglage key={`${rayon.id} ${rayon.prix}`} rayon={rayon} stock={stocks[rang]} onPrix={(prix) => onPrix(rayon.id, prix)} />}
    </>
  )
}

/** Le prix choisi ne part au serveur qu'avec le bouton. */
function Reglage({ rayon, stock, onPrix }: { rayon: VueRayon; stock?: VueDetails['stocks'][number]; onPrix: (prix: number) => void }) {
  const [choisi, setChoisi] = useState(rayon.prix)
  return (
    <div className="prix">
      <div><label htmlFor="prix">Votre prix : {rayon.produit.toLocaleLowerCase('fr')}</label><output htmlFor="prix">{euros(choisi)}</output></div>
      <input id="prix" type="range" min={rayon.pas} max={rayon.prixMaximal} step={rayon.pas} value={choisi} onChange={(e) => setChoisi(Number(e.target.value))} />
      <p className="discret">Coût de revient {euros(rayon.cout)}, prix habituel {euros(rayon.prixReference)}. {regards[rayon.regard]}</p>
      {stock && <p className="discret">En stock : {nombre(stock.quantite)} / {nombre(stock.place)}, qualité {pourcent(stock.qualite)}.</p>}
      {choisi < rayon.cout && <p className="alerte">À ce prix, vous vendez à perte.</p>}
      <button type="button" className="principal" disabled={choisi === rayon.prix} onClick={() => onPrix(choisi)}>Afficher ce prix</button>
    </div>
  )
}
