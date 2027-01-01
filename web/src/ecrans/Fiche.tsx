import { useState } from 'react'
import type { VueBatiment, VueDetails, VueEtal, VueMaison } from '../api/contrat'
import { euros, explication, genres, nombre, pourcent } from '../textes'

interface Props {
  maison: VueMaison
  batiment: VueBatiment
  onPrix: (prix: number) => void
  onAgrandir: () => void
  onFermer: () => void
}

/** Tout ce que l'on sait d'un bâtiment, et ce que l'on peut y faire. */
export function Fiche({ maison, batiment, onPrix, onAgrandir, onFermer }: Props) {
  const { details, etal, genre } = batiment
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
      {etal && (maison.joueur ? <Reglage key={etal.prix} etal={etal} onPrix={onPrix} /> : <p>Prix affiché : <strong>{euros(etal.prix)}</strong></p>)}
      <dl>
        {etal && <>
          <dt>Clients de la veille</dt><dd>{nombre(etal.demande)}</dd>
          <dt>Part du marché</dt><dd>{pourcent(etal.part)}</dd>
        </>}
        {details && <>
          <dt>{etal ? 'Vendu' : 'Produit'} la veille</dt><dd>{nombre(details.fait)} / {nombre(details.capacite)}</dd>
          {details.stocks.map((s) => <Stock key={s.produit} {...s} />)}
          <dt>Frais par jour</dt><dd>{euros(details.frais)}</dd>
          <dt>Dépensé la veille</dt><dd>{euros(details.depenses)}</dd>
          {etal && <><dt>Encaissé la veille</dt><dd>{euros(details.ventes)}</dd></>}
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

/** Le prix choisi ne part au serveur qu'avec le bouton. */
function Reglage({ etal, onPrix }: { etal: VueEtal; onPrix: (prix: number) => void }) {
  const [choisi, setChoisi] = useState(etal.prix)
  return (
    <div className="prix">
      <div><label htmlFor="prix">Votre prix</label><output htmlFor="prix">{euros(choisi)}</output></div>
      <input id="prix" type="range" min={10} max={etal.prixMaximal} step={10} value={choisi} onChange={(e) => setChoisi(Number(e.target.value))} />
      <p className="discret">Coût de revient {euros(etal.cout)}, prix habituel {euros(etal.prixReference)}.</p>
      {choisi < etal.cout && <p className="alerte">À ce prix, vous vendez à perte.</p>}
      <button type="button" className="principal" disabled={choisi === etal.prix} onClick={() => onPrix(choisi)}>Afficher ce prix</button>
    </div>
  )
}
