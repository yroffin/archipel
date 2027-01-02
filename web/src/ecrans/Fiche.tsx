import { type ReactNode, useState } from 'react'
import type { VueAlea, VueAlerte, VueBatiment, VueDetails, VueMaison, VueOffreEnGros, VueRayon, VueRoute, VueVenteEnGros, Voie } from '../api/contrat'
import { brider, dire, duree, estGrave, euros, explication, genres, nombre, pourcent, remonter, solder } from '../textes'
import { Ailleurs } from './Ailleurs'
import { Confirmer } from './Confirmer'
import { Reglage } from './Curseur'
import { Devis } from './Devis'
import { ListeDeProduits } from './Familles'
import { Bandeaux } from './Evenements'
import { Forme } from './Gauche'
import { Gisement } from './Gisement'
import { Grossistes, type Negocier, OffreDUnRival, Vente } from './Gros'
import type { Gestes } from './Revendre'
import { Revient } from './Revient'
import { type Expedier, Routes } from './Routes'
import { Onglets, Volet } from './Volet'

interface Props {
  maison: VueMaison
  batiment: VueBatiment
  /** Tous les problèmes en cours : la fiche montre ceux qui la touchent. */
  alertes: readonly VueAlerte[]
  /** Ceux d'ici : la fiche montre ceux qui gênent ce genre de bâtiment. */
  evenements: readonly VueAlea[]
  /** La matière que l'on vient acheter, vide sinon. */
  matiere: string
  jour: number
  /** Toutes les vôtres, ou rien sur une map sans autre ville où aller. */
  routes: readonly VueRoute[] | null
  onRoute: Expedier
  /** Ce que vend en gros le bâtiment d'un concurrent, toutes les offres de la ville, et ceux des vôtres qui peuvent l'acheter. */
  offre: VueOffreEnGros | undefined
  offres: readonly VueOffreEnGros[]
  acheteurs: readonly VueBatiment[]
  onRevendre: Gestes['onRevendre']
  onPoser: Gestes['onPoser']
  onNegoce: Negocier
  onGros: (prix: number) => void
  /** Refuse de vendre en gros aux boutiques d'une ville, ou l'accepte de nouveau. */
  onExclure: (ville: string, exclue: boolean) => void
  onPrix: (produit: string, prix: number) => void
  onAgrandir: () => void
  onRayon: (produit: string, ouvert: boolean) => void
  onProduit: (produit: string) => void
  onLien: (de: string, a: string, ouvert: boolean) => void
  onPriorite: (atelier: string) => void
  onFournir: (produit: string, voie: Voie, parJour: number) => void
  onReconduire: (produit: string, reconduit: boolean) => void
  onVendre: () => void
  onChoisir: (id: string, matiere?: string) => void
  onFermer: () => void
}

/** Un bâtiment : ce qui cloche et pourquoi, trois chiffres, puis ce que l'on peut y faire. */
export function Fiche({ maison, batiment, alertes, evenements, matiere, jour, routes, onRoute, offre, offres, acheteurs, onRevendre, onPoser, onNegoce, onGros, onExclure, onPrix, onAgrandir, onRayon, onProduit, onLien, onPriorite, onFournir, onReconduire, onVendre, onChoisir, onFermer }: Props) {
  const { id, details, rayons, genre, produit, niveau } = batiment
  const detail = `${maison.nom}${genre === 'boutique' ? '' : ` · ${genres[genre]} · ${produit}`}, niveau ${niveau}`
  const genants = details?.etat === 'panne' ? [] : evenements.filter((e) => e.genre === genre) // une panne se dit déjà avec l'état
  if (!details) {
    return (
      <Volet nom="Bâtiment choisi" titre={batiment.nom} detail={detail} teinte={maison.teinte} onFermer={onFermer}>
        <Bandeaux evenements={genants} />
        {rayons.length > 0 && <Etals rayons={rayons} />}
        <p className="discret">Ses stocks et ses comptes restent secrets.</p>
        {offre && <OffreDUnRival offre={offre} offres={offres} acheteurs={acheteurs} onRevendre={onRevendre} onPoser={onPoser} onChoisir={onChoisir} />}
      </Volet>
    )
  }
  const boutique = genre === 'boutique'
  const grossistes = <Grossistes batiment={id} fournisseurs={details.fournisseurs} onNegoce={onNegoce} onChoisir={onChoisir} />
  return (
    <Volet nom="Bâtiment choisi" titre={batiment.nom} detail={detail} teinte={maison.teinte} onFermer={onFermer}>
      <Causes id={id} genre={genre} details={details} alertes={alertes.filter((a) => a.batiment === id || a.touches.includes(id))} onChoisir={onChoisir} />
      {details.amont.length > 0 && <Amont amont={details.amont} onChoisir={onChoisir} />}
      <Bandeaux evenements={genants} />
      <Chiffres boutique={boutique} extraction={genre === 'extraction'} details={details} />
      <Onglets nom="Ce bâtiment" onglets={[
        boutique
          ? { nom: 'Rayons', contenu: <>
            <Rayons id={id} routes={routes} rayons={rayons} stocks={details.stocks} onPrix={onPrix} onRetirer={(p) => onRayon(p, false)} />
            {details.produits.length > 0 && <NouveauRayon produits={details.produits} onAjouter={(p) => onRayon(p, true)} />}
            {grossistes}
          </> }
          : { nom: 'Production', contenu: <>
            <dl>
              {details.gisement && <Gisement gisement={details.gisement} rythme="au rythme actuel" />}
              {details.stocks.map((s) => <Stock key={s.produit} {...s} />)}
            </dl>
            <Ailleurs batiment={id} details={details} matiere={matiere} onFournir={onFournir} onReconduire={onReconduire} />
            {genre === 'atelier' && grossistes}
          </> },
        ...(details.revient ? [{ nom: 'Coût', contenu: <Revient revient={details.revient} /> }] : []),
        { nom: 'Liens', contenu: <>
          {details.liens.length > 0 ? <Liens liens={details.liens} onLien={onLien} /> : <p className="discret">Aucun de vos bâtiments de cette ville n’a besoin de lui, ni lui d’eux.</p>}
          {details.priorites.length > 0 && <Priorite priorites={details.priorites} onPriorite={onPriorite} />}
          {routes && <Routes batiment={id} genre={genre} jour={jour} routes={routes} onRoute={onRoute} />}
        </> },
        ...(details.enGros ? [{ nom: 'Vente en gros', contenu: <Vente batiment={id} jour={jour} vente={details.enGros} onVendre={onGros} onExclure={onExclure} /> }] : []),
        { nom: 'Bâtiment', contenu: <>
          {details.bonus > 0 && <p>Bonne terre : elle récolte {nombre(details.bonus)} % de plus qu’ailleurs.</p>}
          <dl><dt>Frais par jour</dt><dd>{euros(details.frais)}</dd><dt>Dépensé hier</dt><dd>{euros(details.depenses)}</dd></dl>
          <Travaux boutique={boutique} details={details} onAgrandir={onAgrandir} />
          {details.enGros && details.enGros.clients.length > 0 ? <Preavis vente={details.enGros} /> : <>
            {!boutique && details.produits.length > 0 && <AutreProduit details={details} onProduit={onProduit} />}
            <section>
              <Confirmer libelle={`Vendre pour ${euros(details.revente)}`} onOui={onVendre}>{`Le bâtiment ferme, son stock est perdu et son terrain revient en vente${details.gisement ? details.gisement.reste === 0 ? ', avec son filon' : ', avec ce qui reste du gisement' : ''}.`}{solder(details)}</Confirmer>
            </section>
          </>}
        </> },
      ]} />
    </Volet>
  )
}

/** Pourquoi cela va mal. Un problème connu dit sa cause et mène à elle ; sinon, l'état du bâtiment l'explique. */
function Causes({ id, genre, details: { etat, manques, reprise, perdus }, alertes, onChoisir }: { id: string; genre: VueBatiment['genre']; details: VueDetails; alertes: readonly VueAlerte[]; onChoisir: Props['onChoisir'] }) {
  if (alertes.length === 0) {
    if (etat === 'marche') return null
    return <p className={`etat ${etat}`}>{explication(genre, etat, manques)}{reprise > 0 && ` Réouverture le jour ${nombre(reprise)}.`}</p>
  }
  const grave = alertes.some((a) => a.souci !== 'trop' && a.souci !== 'epuise')
  return (
    <div className={`etat ${grave ? 'manque' : 'plein'}`}>
      {alertes.map((a) => {
        const { titre, cause } = dire(a)
        return (
          <p key={`${a.souci} ${a.batiment} ${a.produit}`}>
            <strong><Forme grave={estGrave(a.souci)} />{titre}{a.souci === 'rupture' && ' en rayon'}</strong>
            <span>{cause}.</span>
            {a.batiment !== id && <button type="button" className="lien" onClick={() => onChoisir(a.batiment)}>Voir {a.nom}</button>}
            {a.batiment === id && a.ailleurs && a.ailleurs !== id && <button type="button" className="lien" onClick={() => onChoisir(a.ailleurs, a.produit)}>Se fournir ailleurs</button>}
          </p>
        )
      })}
      {perdus > 0 && <p>{perdus > 1 ? `${nombre(perdus)} clients sont repartis` : 'Un client est reparti'} sans rien hier.</p>}
      {reprise > 0 && <p>Il est fermé, et rouvrira le jour {nombre(reprise)}.</p>}
    </div>
  )
}

/** Ce qui arrête les ateliers dont celui-ci dépend. Un bâtiment d'une autre ville est nommé, sans bouton : il n'est pas sur ce plateau. */
function Amont({ amont, onChoisir }: { amont: VueDetails['amont']; onChoisir: Props['onChoisir'] }) {
  return (
    <div className="etat manque">
      {amont.map((m) => {
        const { titre, cause } = remonter(m)
        return (
          <p key={`${m.batiment} ${m.produit}`}>
            <strong><Forme grave />{titre}</strong>
            <span>{cause}.</span>
            {!m.nomVille && <button type="button" className="lien" onClick={() => onChoisir(m.batiment)}>Voir {m.nom}</button>}
          </p>
        )
      })}
    </div>
  )
}

/** Les trois chiffres qui disent si le bâtiment va bien. */
function Chiffres({ boutique, extraction, details: { ventes, fait, clients, capacite, depenses, stocks } }: { boutique: boolean; extraction: boolean; details: VueDetails }) {
  const sortie = stocks.at(-1)
  const trois: [string, ReactNode][] = boutique
    ? [['Encaissé hier', euros(ventes)], ['Clients servis', <Sur key="c" n={fait} total={clients} />], ['Capacité', pourcent(fait / capacite)]]
    : [[extraction ? 'Extrait hier' : 'Produit hier', <Sur key="p" n={fait} total={capacite} />], ['En réserve', <Sur key="r" n={sortie?.quantite ?? 0} total={sortie?.place ?? 0} />], ['Dépensé hier', euros(depenses)]]
  return <dl className="trois">{trois.map(([nom, valeur]) => <div key={nom}><dt>{nom}</dt><dd>{valeur}</dd></div>)}</dl>
}

const Sur = ({ n, total }: { n: number; total: number }) => <>{nombre(n)} <small>/ {nombre(total)}</small></>

function Stock({ produit, quantite, place, qualite }: VueDetails['stocks'][number]) {
  return <><dt>{produit} en stock</dt><dd>{nombre(quantite)} / {nombre(place)}</dd><dt>Qualité : {produit.toLocaleLowerCase('fr')}</dt><dd>{pourcent(qualite)}</dd></>
}

/** Ce qui bride le bâtiment se lit avant de payer : agrandir ne règle que le manque de place. */
function Travaux({ boutique, details: { prixAgrandir, peutPayer, devis, frein }, onAgrandir }: { boutique: boolean; details: VueDetails; onAgrandir: () => void }) {
  if (prixAgrandir === null) return <p className="discret">Taille maximale atteinte.</p>
  return (
    <section>
      <p className={frein === 'place' ? 'discret' : 'alerte'}>{brider(boutique, frein)}</p>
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
      <h3>Livraisons</h3>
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

function AutreProduit({ details: { produits, arret, du, enRoute }, onProduit }: { details: VueDetails; onProduit: Props['onProduit'] }) {
  const [voulu, setVoulu] = useState('')
  const choisi = produits.find((p) => p.id === voulu) ?? produits[0]
  if (!choisi) return null
  return (
    <section>
      <h3>Changer de produit</h3>
      <ListeDeProduits nom="Nouveau produit" produits={produits} choisi={choisi.id} onChoisir={setVoulu} />
      <Confirmer key={choisi.id} libelle={`Passer au produit « ${choisi.nom.toLocaleLowerCase('fr')} »`} onOui={() => onProduit(choisi.id)}>Il ferme {nombre(arret)} jours et perd son stock. Ses frais continuent.{solder({ du, enRoute })}</Confirmer>
    </section>
  )
}

/** Tant qu'il livre un client en gros, un bâtiment ne se vend pas et garde son produit. */
function Preavis({ vente: { avis, fin } }: { vente: VueVenteEnGros }) {
  return (
    <section>
      <p>Il livre un client en gros : il ne peut ni se vendre ni changer de produit.</p>
      <p className="discret">{fin > 0 ? `Vous êtes libre après le jour ${nombre(fin)}.` : `Dans l’onglet « Vente en gros », gardez tout pour vous : vous serez libre ${duree(avis)} plus tard.`}</p>
    </section>
  )
}

/** Ce que l'on voit des rayons d'un concurrent. */
function Etals({ rayons }: { rayons: readonly VueRayon[] }) {
  return (
    <table className="offres">
      <thead><tr><th>Rayon</th><th>Prix</th><th>Clients</th><th>Part</th></tr></thead>
      <tbody>{rayons.map((r) => <tr key={r.id}><td>{r.produit}</td><td>{euros(r.prix)}</td><td>{nombre(r.demande)}</td><td>{pourcent(r.part)}</td></tr>)}</tbody>
    </table>
  )
}

/** Vos rayons, un par ligne. Un clic choisit celui dont on règle le prix. */
function Rayons({ id, routes, rayons, stocks, onPrix, onRetirer }: { id: string; routes: readonly VueRoute[] | null; rayons: readonly VueRayon[]; stocks: VueDetails['stocks']; onPrix: Props['onPrix']; onRetirer: (produit: string) => void }) {
  const [choisi, setChoisi] = useState(rayons[0]?.id)
  const rang = Math.max(0, rayons.findIndex((r) => r.id === choisi))
  return (
    <ul className="rayons">
      {rayons.map((r, i) => {
        const { quantite = 0, place = 0, qualite = 0 } = stocks[i] ?? {}
        return (
          <li key={r.id}>
            <div className="rayon">
              {rayons.length > 1 ? <button type="button" className="lien" aria-expanded={i === rang} onClick={() => setChoisi(r.id)}>{r.produit}</button> : <strong>{r.produit}</strong>}
              <dl>
                <div><dt>Clients</dt><dd>{nombre(r.demande)}</dd></div>
                <div><dt>Part</dt><dd>{pourcent(r.part)}</dd></div>
                <div><dt>Prix</dt><dd>{euros(r.prix)}</dd></div>
                <div className="reserve"><dt className={quantite === 0 ? 'alerte' : ''}>{quantite === 0 ? 'Stock vide' : `Stock ${nombre(quantite)} / ${nombre(place)}`}</dt><dd><span className="jauge"><i style={{ width: `${place ? 100 * quantite / place : 0}%` }} /></span></dd></div>
              </dl>
            </div>
            {i === rang && <>
              <Reglage key={`${r.id} ${r.prix}`} rayon={r} onPrix={(prix) => onPrix(r.id, prix)} />
              {quantite > 0 && <p className="discret">Qualité en rayon : {pourcent(qualite)}.</p>}
              {rayons.length > 1 && <Confirmer key={r.id} libelle={`Retirer le rayon « ${r.produit.toLocaleLowerCase('fr')} »`} onOui={() => onRetirer(r.id)}>Son stock est perdu{routes?.some((x) => x.a === id && x.produit === r.produit) && ', la route qui le livre ferme et ce qu’elle porte est perdu'}.</Confirmer>}
            </>}
          </li>
        )
      })}
    </ul>
  )
}
