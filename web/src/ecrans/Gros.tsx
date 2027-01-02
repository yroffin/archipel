import { Fragment, useEffect, useState } from 'react'
import type { VueBatiment, VueFournisseur, VueOffreEnGros, VuePrixDeGros, VueVenteEnGros } from '../api/contrat'
import { lireGros } from '../api/direct'
import { duree, euros, nombre, pourcent, recevoir } from '../textes'
import { Confirmer } from './Confirmer'
import { aRevendre, type Gestes, type OffreARevendre, Revendre } from './Revendre'

/** Achète en gros à un bâtiment d'une autre maison, change la quantité, ou arrête avec 0. */
export type Negocier = (de: string, a: string, parJour: number) => void

/** Ce qu'un bâtiment achète en gros à d'autres maisons, et de quoi acheter plus. */
export function Grossistes({ batiment, fournisseurs, onNegoce, onChoisir }: { batiment: string; fournisseurs: readonly VueFournisseur[]; onNegoce: Negocier; onChoisir: (id: string) => void }) {
  const [ouvert, setOuvert] = useState(false)
  const siens = fournisseurs.filter((f) => f.parJour > 0), offres = fournisseurs.filter((f) => f.fin === 0)
  return (
    <section>
      {siens.length > 0 && <>
        <h3>Acheté en gros</h3>
        <ul className="achats">{siens.map((f) => <Fournisseur key={f.offre.batiment} fournisseur={f} onArreter={() => onNegoce(f.offre.batiment, batiment, 0)} onChoisir={onChoisir} />)}</ul>
      </>}
      {offres.length > 0
        ? <details open={ouvert} onToggle={(e) => setOuvert(e.currentTarget.open)}>
          <summary>Se fournir en gros</summary>
          {ouvert && <Achat offres={offres} onAcheter={(de, parJour) => { setOuvert(false); onNegoce(de, batiment, parJour) }} />}
        </details>
        : siens.length === 0 && <p className="discret">Aucune autre maison ne vend en gros ici ce dont il a besoin.</p>}
    </section>
  )
}

/** Un fournisseur : ce qu'il livre, à quel prix, et s'il arrête. */
function Fournisseur({ fournisseur, onArreter, onChoisir }: { fournisseur: VueFournisseur; onArreter: () => void; onChoisir: (id: string) => void }) {
  const { offre: { batiment, nom, maison, teinte, produit }, bloque, fin } = fournisseur
  return (
    <li>
      <strong>{produit}</strong>
      <span><span className={`puce ${teinte}`} /><button type="button" className="lien" onClick={() => onChoisir(batiment)}>{nom}</button>, {maison}</span>
      {recevoir(fournisseur).map((ligne) => <p key={ligne}>{ligne}</p>)}
      {bloque && <p className="alerte">La caisse n’a pas suffi à tout payer hier.</p>}
      {fin > 0 && <p className="alerte">Il arrête de vendre : dernière livraison le jour {nombre(fin)}.</p>}
      <button type="button" onClick={onArreter}>Ne plus lui acheter</button>
    </li>
  )
}

/** Le choix d'un vendeur et d'une quantité. Le prix, la qualité et la marge se voient avant. */
export function Achat({ offres, onAcheter }: { offres: readonly VueFournisseur[]; onAcheter: (de: string, parJour: number) => void }) {
  const [voulu, setVoulu] = useState('')
  const [saisie, setSaisie] = useState<string | null>(null) // tant que rien n'est saisi, la quantité suit le vendeur
  const choisi = offres.find((f) => f.offre.batiment === voulu) ?? offres[0]
  if (!choisi) return null
  const { offre, besoin, marge } = choisi
  const defaut = choisi.parJour || Math.max(1, besoin)
  const parJour = saisie === null ? defaut : Number(saisie)
  const possible = Number.isInteger(parJour) && parJour > 0
  return (
    <form className="commande" onSubmit={(e) => { e.preventDefault(); if (possible) onAcheter(offre.batiment, parJour) }}>
      <select aria-label="Vendeur en gros" value={offre.batiment} onChange={(e) => { setVoulu(e.target.value); setSaisie(null) }}>
        {offres.map(({ offre: o }) => <option key={o.batiment} value={o.batiment}>{o.produit} à {euros(o.prix)} : {o.nom}, {o.maison}</option>)}
      </select>
      <dl>
        <dt>Prix d’une unité</dt><dd>{euros(offre.prix)}</dd>
        <dt>Qualité</dt><dd>{pourcent(offre.qualite)}</dd>
        <dt>Excédent, à partager entre ses clients</dt><dd>{nombre(offre.quantite)}</dd>
        {marge !== null && <><dt>Votre marge à ce prix</dt><dd className={marge < 0 ? 'alerte' : ''}>{euros(marge)}</dd></>}
      </dl>
      <label className="quantite"><span>Par jour, au plus <small className="discret">(il en faut {nombre(besoin)})</small></span>
        <input type="number" inputMode="numeric" min={1} step={1} value={saisie ?? defaut} onChange={(e) => setSaisie(e.target.value)} /></label>
      <p className="discret">Vos propres bâtiments passent d’abord : seul ce qui leur manque est acheté, et payé à la livraison. Vous arrêtez quand vous voulez.</p>
      {marge !== null && marge < 0 && <p className="alerte">À votre prix, vous vendriez à perte.</p>}
      <button type="submit" className="principal" disabled={!possible || choisi.parJour === parJour}>{choisi.parJour > 0 ? 'Changer la quantité' : 'Acheter dès demain'}</button>
    </form>
  )
}

/** Ce qu'un bâtiment vend aux autres maisons : son prix, ses clients, et de quoi tout garder. */
export function Vente({ batiment, jour, vente, onVendre, onExclure }: { batiment: string; jour: number; vente: VueVenteEnGros; onVendre: (prix: number) => void; onExclure: (ville: string, exclue: boolean) => void }) {
  const { prix, cout, excedent, avis, fin, vendu, recette, clients, villes } = vente
  const offert = prix > 0 && fin === 0
  return (
    <section>
      <p>{fin > 0 ? `Offre retirée : ses clients sont encore livrés jusqu’au jour ${nombre(fin)}.` : offert ? `Son excédent se vend ${euros(prix)} l’unité aux autres maisons.` : 'Tout est réservé à vos bâtiments. Les autres maisons n’en voient rien.'}</p>
      <dl>
        <dt>Excédent attendu demain</dt><dd>{nombre(excedent)}</dd>
        <dt>Coût d’une unité</dt><dd>{euros(cout)}</dd>
        {(prix > 0 || vendu > 0) && <><dt>Vendu en gros hier</dt><dd>{nombre(vendu)}, pour {euros(recette)}</dd></>}
      </dl>
      {clients.length > 0 && <ul className="achats">{clients.map((c) => <li key={c.batiment}><strong>{c.nom}{c.ville && `, ${c.ville}`}, {c.maison}</strong><p>Vendu hier : {nombre(c.vendu)}{c.enRoute > 0 && `, ${nombre(c.enRoute)} en route`}</p>{c.fin > 0 && <p className="alerte">Ville exclue : il est livré jusqu’au jour {nombre(c.fin)}.</p>}</li>)}</ul>}
      {offert && clients.length === 0 && <p className="discret">Aucun client pour l’instant. Chaque concurrent se décide à son rythme, en quelques semaines. Il achète aussi ce qui lui manque dans la ville.</p>}
      <PrixDeGros key={`${prix} ${fin}`} batiment={batiment} jour={jour} vente={vente} offert={offert} onVendre={onVendre} />
      {offert && (clients.length > 0
        ? <Confirmer libelle="Tout garder pour vous" onOui={() => onVendre(0)}>Vos clients sont prévenus, et vous les livrez encore {duree(avis)}.</Confirmer>
        : <button type="button" onClick={() => onVendre(0)}>Tout garder pour vous</button>)}
      {villes.length > 0 && <section aria-label="Villes exclues">
        <h3>Boutiques des rivaux à ne pas livrer</h3>
        <p className="discret">Là où vous avez une boutique, pour toute votre maison. Un client déjà livré l’est encore {duree(avis)}.</p>
        <ul className="liens">{villes.map((v) => <li key={v.id}><label><input type="checkbox" checked={v.exclue} onChange={() => onExclure(v.id, !v.exclue)} /><span>{v.nom}</span></label></li>)}</ul>
      </section>}
    </section>
  )
}

/** Le prix se saisit en euros, et part en centimes. */
function PrixDeGros({ batiment, jour, vente: { prix, cout, conseille, prixMaximal, villes }, offert, onVendre }: { batiment: string; jour: number; vente: VueVenteEnGros; offert: boolean; onVendre: (prix: number) => void }) {
  const [saisie, setSaisie] = useState(() => ((prix || conseille) / 100).toFixed(2))
  const voulu = Math.round(Number(saisie) * 100)
  const possible = voulu > 0 && voulu <= prixMaximal
  const acheteurs = useAcheteurs(batiment, possible ? voulu : 0, `${jour} ${villes.filter((v) => v.exclue).map((v) => v.id).join()}`)
  return (
    <form className="commande" onSubmit={(e) => { e.preventDefault(); if (possible) onVendre(voulu) }}>
      <label className="quantite"><span>Prix de gros, en euros <small className="discret">({euros(prixMaximal)} au plus)</small></span>
        <input type="number" inputMode="decimal" min={0.01} max={(prixMaximal / 100).toFixed(2)} step={0.01} value={saisie} onChange={(e) => setSaisie(e.target.value)} /></label>
      {possible && voulu < cout && <p className="alerte">À ce prix, vous vendez à perte.</p>}
      {acheteurs && <Acheteurs chiffre={acheteurs} onPrix={(max) => setSaisie((max / 100).toFixed(2))} />}
      <button type="submit" className="principal" disabled={!possible || (offert && voulu === prix)}>{offert ? 'Changer le prix' : prix > 0 ? 'Remettre en vente' : 'Vendre l’excédent'}</button>
    </form>
  )
}

/** Les boutiques des rivaux à qui ce prix convient, le prix à ne pas dépasser, et ce que ces clients coûteraient aux gisements. */
export function Acheteurs({ chiffre: { vendable, villes, prixMax, gisements }, onPrix }: { chiffre: VuePrixDeGros; onPrix: (prix: number) => void }) {
  if (!vendable) return <p className="discret">Aucune boutique n’en vend : seul un concurrent de la ville qui en manque peut en acheter.</p>
  if (prixMax === 0) return <p className="discret">Aucune boutique de concurrent, ici ou dans une ville proche, ne peut en ouvrir un rayon.</p>
  const combien = villes.reduce((n, v) => n + v.boutiques, 0)
  return (
    <div role="status">
      {combien === 0
        ? <p className="alerte">Trop cher : aucun concurrent n’y gagnerait. Ne dépassez pas {euros(prixMax)}. <button type="button" className="lien" onClick={() => onPrix(prixMax)}>Mettre ce prix</button></p>
        : <>
          <p>{combien > 1 ? `${nombre(combien)} boutiques de concurrents y gagneraient` : 'Une boutique de concurrent y gagnerait'} : {villes.map((v) => v.boutiques > 1 ? `${v.nom} (${nombre(v.boutiques)})` : v.nom).filter(Boolean).join(', ')}.</p>
          <p className="discret">Au-delà de {euros(prixMax)}, plus aucune.</p>
        </>}
      {gisements.map((g) => <p key={g.nom} className="alerte">{g.nom} : avec ces clients, le gisement serait vide vers le jour {nombre(g.apres)}{g.avant > 0 && `, au lieu du jour ${nombre(g.avant)}`}.</p>)}
    </div>
  )
}

/** Demande au serveur qui achèterait à ce prix, à chaque nouveau moment : un jour de plus change les rayons et les prix des autres, une ville exclue leur nombre. La réponse d'un autre prix ne se montre pas. */
function useAcheteurs(batiment: string, prix: number, moment: string): VuePrixDeGros | null {
  const [recu, setRecu] = useState<{ prix: number; chiffre: VuePrixDeGros } | null>(null)
  useEffect(() => {
    if (prix === 0) return
    let la = true
    lireGros(batiment, prix).then((chiffre) => { if (la) setRecu({ prix, chiffre }) }, () => { if (la) setRecu(null) })
    return () => { la = false }
  }, [batiment, prix, moment])
  return recu?.prix === prix ? recu.chiffre : null
}

/** L'offre à proposer d'abord, puis les autres du même produit, la moins chère en tête. */
const avecLesAutres = (offre: OffreARevendre, offres: readonly VueOffreEnGros[]) => [offre, ...offres.filter(aRevendre).filter((o) => o.produit === offre.produit && o.batiment !== offre.batiment)]

/** L'offre d'un concurrent, ceux de vos bâtiments qui s'en servent, et la boutique qui pourrait la revendre. Les offres sont toutes celles de la ville. */
export function OffreDUnRival({ offre, offres, acheteurs, onRevendre, ...gestes }: Gestes & { offre: VueOffreEnGros; offres: readonly VueOffreEnGros[]; acheteurs: readonly VueBatiment[] }) {
  const [ouvert, setOuvert] = useState(false)
  return (
    <section>
      <h3>Il vend en gros</h3>
      <dl>
        <dt>{offre.produit}, l’unité</dt><dd>{euros(offre.prix)}</dd>
        <dt>Qualité</dt><dd>{pourcent(offre.qualite)}</dd>
        <dt>Excédent</dt><dd>{nombre(offre.quantite)}</dd>
      </dl>
      {acheteurs.length > 0 && <ul className="liens">{acheteurs.map((b) => <li key={b.id}><button type="button" className="lien" onClick={() => gestes.onChoisir(b.id)}>En acheter pour {b.nom}</button></li>)}</ul>}
      {aRevendre(offre)
        ? <details open={ouvert} onToggle={(e) => setOuvert(e.currentTarget.open)}>
          <summary>Revendre ici</summary>
          {ouvert && <Revendre offres={avecLesAutres(offre, offres)} onRevendre={(...ordre) => { setOuvert(false); onRevendre(...ordre) }} {...gestes} />}
        </details>
        : acheteurs.length === 0 && <p className="discret">Aucun de vos bâtiments d’ici n’en a besoin.</p>}
    </section>
  )
}

/** Tout ce qui se vend en gros dans une ville. Ce que les clients achètent se revend d'ici. */
export function OffresDeGros({ offres, onRevendre, ...gestes }: Gestes & { offres: readonly VueOffreEnGros[] }) {
  const [ouverte, setOuverte] = useState('')
  return (
    <section>
      <h3>À vendre en gros</h3>
      {offres.length === 0
        ? <p className="discret">Aucune maison n’a d’excédent à vendre ici.</p>
        : <table className="offres gros">
          <thead><tr><th>Vendeur</th><th>Prix</th><th>Qualité</th><th>Quantité</th></tr></thead>
          <tbody>
            {offres.map((o) => (
              <Fragment key={o.batiment}>
                <tr>
                  <td><strong>{o.produit}</strong><small><span className={`puce ${o.teinte}`} /><button type="button" className="lien" title={o.maison} onClick={() => gestes.onChoisir(o.batiment)}>{o.nom}</button></small>
                    {aRevendre(o) && <button type="button" className="lien" aria-expanded={ouverte === o.batiment} onClick={() => setOuverte(ouverte === o.batiment ? '' : o.batiment)}>Revendre ici</button>}</td>
                  <td>{euros(o.prix)}</td><td>{pourcent(o.qualite)}</td><td>{nombre(o.quantite)}</td>
                </tr>
                {aRevendre(o) && ouverte === o.batiment && <tr className="detail"><td colSpan={4}><Revendre offres={avecLesAutres(o, offres)} onRevendre={(...ordre) => { setOuverte(''); onRevendre(...ordre) }} {...gestes} /></td></tr>}
              </Fragment>
            ))}
          </tbody>
        </table>}
    </section>
  )
}
