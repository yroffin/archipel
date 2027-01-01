import { useState } from 'react'
import type { VueBatiment, VueDetails, VueMaison, VueRayon } from '../api/contrat'
import { euros, explication, genres, nombre, pourcent, regards } from '../textes'
import { Confirmer } from './Confirmer'
import { Devis } from './Devis'
import { ListeDeProduits } from './Familles'
import { Gisement } from './Gisement'

interface Props {
  maison: VueMaison
  batiment: VueBatiment
  onPrix: (produit: string, prix: number) => void
  onAgrandir: () => void
  onRayon: (produit: string, ouvert: boolean) => void
  onProduit: (produit: string) => void
  onLien: (de: string, a: string, ouvert: boolean) => void
  onPriorite: (atelier: string) => void
  onVendre: () => void
  onFermer: () => void
}

/** Tout ce que l'on sait d'un bâtiment, et ce que l'on peut y faire. */
export function Fiche({ maison, batiment, onPrix, onAgrandir, onRayon, onProduit, onLien, onPriorite, onVendre, onFermer }: Props) {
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
      {details && <p className={`etat ${details.etat}`}>{explication(genre, details.etat, details.manques)}{details.reprise > 0 && ` Réouverture le jour ${nombre(details.reprise)}.`}</p>}
      {rayons.length > 0 && <Rayons rayons={rayons} stocks={details?.stocks} onPrix={onPrix} onRetirer={(produit) => onRayon(produit, false)} />}
      <dl>
        {details && <>
          <dt>{genre === 'boutique' ? 'Vendu' : genre === 'extraction' ? 'Extrait' : 'Produit'} la veille</dt><dd>{nombre(details.fait)} / {nombre(details.capacite)}</dd>
          {details.gisement && <Gisement gisement={details.gisement} rythme="au rythme actuel" />}
          {genre !== 'boutique' && details.stocks.map((s) => <Stock key={s.produit} {...s} />)}
          <dt>Frais par jour</dt><dd>{euros(details.frais)}</dd>
          <dt>Dépensé la veille</dt><dd>{euros(details.depenses)}</dd>
          {genre === 'boutique' && <><dt>Encaissé la veille</dt><dd>{euros(details.ventes)}</dd></>}
        </>}
      </dl>
      {!maison.joueur && <p className="discret">Ses stocks et ses comptes restent secrets.</p>}
      {details && <>
        {details.etat !== 'vide' && <Travaux details={details} onAgrandir={onAgrandir} />}
        {details.liens.length > 0 && <Liens liens={details.liens} onLien={onLien} />}
        {details.priorites.length > 0 && <Priorite priorites={details.priorites} onPriorite={onPriorite} />}
        {details.produits.length > 0 && (genre === 'boutique'
          ? <NouveauRayon produits={details.produits} onAjouter={(produit) => onRayon(produit, true)} />
          : <AutreProduit details={details} onProduit={onProduit} />)}
        <section>
          <Confirmer libelle={`Vendre pour ${euros(details.revente)}`} onOui={onVendre}>{details.etat === 'vide'
            ? 'Son stock est perdu. Son terrain ne revient pas en vente : il n’y a plus rien à extraire.'
            : `Le bâtiment ferme, son stock est perdu et son terrain revient en vente${details.gisement ? ', avec ce qui reste du gisement' : ''}.`}</Confirmer>
        </section>
      </>}
    </aside>
  )
}

function Stock({ produit, quantite, place, qualite }: VueDetails['stocks'][number]) {
  return <><dt>{produit} en stock</dt><dd>{nombre(quantite)} / {nombre(place)}</dd><dt>Qualité : {produit.toLocaleLowerCase('fr')}</dt><dd>{pourcent(qualite)}</dd></>
}

function Travaux({ details: { prixAgrandir, peutPayer, devis }, onAgrandir }: { details: VueDetails; onAgrandir: () => void }) {
  if (prixAgrandir === null) return <p className="discret">Taille maximale atteinte.</p>
  return (
    <section>
      <button type="button" className="principal" disabled={!peutPayer} onClick={onAgrandir}>Agrandir pour {euros(prixAgrandir)}</button>
      {!peutPayer && <p className="discret">La caisse ne suffit pas encore.</p>}
      {devis && <Devis devis={devis} />}
    </section>
  )
}

/** Les liens possibles avec vos autres bâtiments. Une case décochée coupe le lien. */
function Liens({ liens, onLien }: { liens: VueDetails['liens']; onLien: Props['onLien'] }) {
  return (
    <section>
      <h3>Liens</h3>
      <ul className="liens">
        {liens.map((l) => (
          <li key={`${l.de} ${l.a}`}>
            <label>
              <input type="checkbox" checked={l.ouverte} onChange={() => onLien(l.de, l.a, !l.ouverte)} />
              <span>{l.produit} {l.arrive ? 'depuis' : 'vers'} {l.autre}</span>
            </label>
          </li>
        ))}
      </ul>
    </section>
  )
}

/** Quand plusieurs ateliers se partagent ce que fait ce bâtiment, le joueur choisit lequel passe d'abord. */
function Priorite({ priorites, onPriorite }: { priorites: VueDetails['priorites']; onPriorite: Props['onPriorite'] }) {
  const premier = priorites.find((p) => p.premier)
  return (
    <section>
      <h3>Livrer d’abord</h3>
      <select aria-label="Atelier livré d’abord" value={premier?.atelier ?? ''} onChange={(e) => onPriorite(e.target.value)}>
        <option value="">Tous à égalité</option>
        {priorites.map((p) => <option key={p.atelier} value={p.atelier}>{p.produit} : {p.nom}</option>)}
      </select>
      <p className="discret">{premier ? 'Les autres ateliers se partagent ce qui reste.' : 'Chaque atelier reçoit la même part.'}</p>
    </section>
  )
}

function NouveauRayon({ produits, onAjouter }: { produits: VueDetails['produits']; onAjouter: (produit: string) => void }) {
  const [voulu, setVoulu] = useState('')
  const choisi = produits.find((p) => p.id === voulu) ?? produits[0]
  return (
    <section>
      <h3>Ajouter un rayon</h3>
      <div className="choix">
        <ListeDeProduits nom="Produit du nouveau rayon" produits={produits} choisi={choisi?.id} onChoisir={setVoulu} />
        <button type="button" onClick={() => choisi && onAjouter(choisi.id)}>Ajouter</button>
      </div>
      <p className="discret">Les rayons se partagent la réserve.</p>
    </section>
  )
}

function AutreProduit({ details: { produits, arret }, onProduit }: { details: VueDetails; onProduit: Props['onProduit'] }) {
  const [voulu, setVoulu] = useState('')
  const choisi = produits.find((p) => p.id === voulu) ?? produits[0]
  if (!choisi) return null
  return (
    <section>
      <h3>Changer de produit</h3>
      <ListeDeProduits nom="Nouveau produit" produits={produits} choisi={choisi.id} onChoisir={setVoulu} />
      <Confirmer key={choisi.id} libelle={`Passer au produit « ${choisi.nom.toLocaleLowerCase('fr')} »`} onOui={() => onProduit(choisi.id)}>Il ferme {nombre(arret)} jours et perd son stock. Ses frais continuent.</Confirmer>
    </section>
  )
}

/** Un rayon par ligne. Chez le joueur, un clic choisit celui dont on règle le prix. Un rival ne montre pas ses stocks. */
function Rayons({ rayons, stocks, onPrix, onRetirer }: { rayons: readonly VueRayon[]; stocks?: VueDetails['stocks']; onPrix: Props['onPrix']; onRetirer: (produit: string) => void }) {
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
      {stocks && rayon && rayons.length > 1 && <Confirmer key={rayon.id} libelle={`Retirer le rayon « ${rayon.produit.toLocaleLowerCase('fr')} »`} onOui={() => onRetirer(rayon.id)}>Son stock est perdu.</Confirmer>}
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
