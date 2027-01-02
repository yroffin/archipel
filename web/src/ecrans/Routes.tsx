import { useEffect, useState } from 'react'
import type { Genre, VueDestination, VueOffreRoute, VueRoute } from '../api/contrat'
import { lireDestinations, lireRoute } from '../api/direct'
import { cheminer, duree, euros, nombre } from '../textes'
import { Confirmer } from './Confirmer'
import { Volet } from './Volet'

/** Ouvre une route, change sa quantité, ou la ferme avec 0. */
export type Expedier = (de: string, a: string, parJour: number) => void

interface Props { batiment: string; genre: Genre; jour: number; routes: readonly VueRoute[]; onRoute: Expedier }

/** Les routes d'un bâtiment vers vos autres villes, et de quoi en ouvrir une. */
export function Routes({ batiment, genre, jour, routes, onRoute }: Props) {
  const [ouvert, setOuvert] = useState(false)
  const siennes = routes.filter((r) => r.de === batiment || r.a === batiment)
  return (
    <section>
      <h3>Routes vers vos autres villes</h3>
      {genre === 'boutique'
        ? siennes.length === 0 && <p className="discret">Aucune route n’arrive ici. Elle s’ouvre depuis l’atelier d’une autre ville qui fait ce que vous vendez.</p>
        : <details open={ouvert} onToggle={(e) => setOuvert(e.currentTarget.open)}>
          <summary>Ouvrir ou changer une route</summary>
          {ouvert && <Ouverture batiment={batiment} jour={jour} routes={siennes} onRoute={onRoute} />}
        </details>}
      {siennes.length > 0 && <ul className="achats">{siennes.map((r) => <Trajet key={`${r.de} ${r.a} ${r.produit}`} route={r} depuis={batiment} onRoute={onRoute} />)}</ul>}
    </section>
  )
}

/** Une route : ce qu'elle porte, ce qu'elle coûte, et ce qui arrive. Vue d'un bâtiment, elle ne nomme que l'autre bout. */
function Trajet({ route, depuis, onRoute }: { route: VueRoute; depuis?: string; onRoute: Expedier }) {
  const { de, a, nomDe, nomA, nomVilleDe, nomVilleA, produit, bloquee, fermee } = route
  const depart = `depuis ${nomDe}${depuis ? `, ${nomVilleDe}` : ''}`, arrivee = `vers ${nomA}${depuis ? `, ${nomVilleA}` : ''}`
  return (
    <li>
      <strong>{produit} {depuis ? (depuis === de ? arrivee : depart) : `${depart} ${arrivee}`}</strong>
      {cheminer(route).map((ligne) => <p key={ligne}>{ligne}</p>)}
      {bloquee && <p className="alerte">La caisse ne suffit pas au transport : rien n’est parti hier.</p>}
      {!fermee && <Confirmer libelle="Fermer la route" onOui={() => onRoute(de, a, 0)}>Plus rien ne partira, mais ce qui est en route arrive.</Confirmer>}
    </li>
  )
}

/** Le choix d'une arrivée et d'une quantité. Rien ne s'ouvre sans avoir vu ce que coûte le transport. */
function Ouverture({ batiment, jour, routes, onRoute }: Omit<Props, 'genre'>) {
  const destinations = useDestinations(batiment, routes.length)
  const [voulue, setVoulue] = useState('')
  const [saisie, setSaisie] = useState<string | null>(null) // tant que rien n'est saisi, la quantité suit l'arrivée
  const vers = destinations?.find((d) => d.id === voulue) ?? destinations?.[0]
  const deja = routes.find((r) => r.de === batiment && r.a === vers?.id && !r.fermee)
  const defaut = deja?.parJour ?? Math.max(1, vers?.besoin ?? 1)
  const parJour = saisie === null ? defaut : Number(saisie)
  const { offre, refus, aJour } = useOffre(batiment, vers?.id ?? '', parJour, jour)
  if (!destinations) return <p className="discret">Recherche de vos bâtiments…</p>
  if (!vers) return <p className="discret">Aucun de vos bâtiments d’une autre ville n’a besoin de ce qu’il fait. Ouvrez-y une boutique qui le vend, ou un atelier qui s’en sert.</p>
  return (
    <form className="commande" onSubmit={(e) => { e.preventDefault(); if (offre && aJour) { onRoute(batiment, vers.id, parJour); setSaisie(null) } }}>
      <select aria-label="Arrivée de la route" value={vers.id} onChange={(e) => { setVoulue(e.target.value); setSaisie(null) }}>
        {destinations.map((d) => <option key={d.id} value={d.id}>{d.ville} : {d.nom}, {nombre(d.km)} km</option>)}
      </select>
      <label className="quantite"><span>Par jour, au plus <small className="discret">(il en faut {nombre(vers.besoin)})</small></span>
        <input type="number" inputMode="numeric" min={1} step={1} value={saisie ?? defaut} onChange={(e) => setSaisie(e.target.value)} /></label>
      <p className="discret">Sa ville est servie d’abord : la route prend ce qui reste, et seulement ce qui tiendra à l’arrivée. Le transport se paie au départ.</p>
      {refus && <p className="alerte" role="alert">Refusé : {refus}.</p>}
      {offre && <Chiffres offre={offre} />}
      <button type="submit" className="principal" disabled={!offre || !aJour || deja?.parJour === parJour}>{deja ? 'Changer la quantité' : 'Ouvrir la route'}</button>
    </form>
  )
}

/** Ce que donnerait la route. Tous les montants viennent du serveur. */
export function Chiffres({ offre: { km, jours, parUnite, parJour, revient, marge } }: { offre: VueOffreRoute }) {
  return (
    <>
      <dl>
        <dt>Trajet</dt><dd>{nombre(km)} km, {duree(jours)}</dd>
        <dt>Transport d’une unité</dt><dd>{euros(parUnite)}</dd>
        <dt>Transport par jour, au plus</dt><dd>{euros(parJour)}</dd>
        <dt>Coût d’une unité à l’arrivée</dt><dd>{euros(revient)}</dd>
        {marge !== null && <><dt>Marge à l’arrivée</dt><dd className={marge < 0 ? 'alerte' : ''}>{euros(marge)}</dd></>}
      </dl>
      {marge !== null && marge < 0 && <p className="alerte">Au prix de cette boutique, vous vendriez à perte.</p>}
    </>
  )
}

/** Les routes d'une ville à une autre, choisies d'un clic sur la carte. */
export function FicheRoute({ routes, onRoute, onEntrer, onFermer }: { routes: readonly VueRoute[]; onRoute: Expedier; onEntrer: (ville: string, batiment?: string) => void; onFermer: () => void }) {
  const [r] = routes
  if (!r) return null
  return (
    <Volet nom="Route choisie" titre={`${r.nomVilleDe} → ${r.nomVilleA}`} detail={`${nombre(r.km)} km, ${duree(r.jours)} de route`} teinte="joueur" onFermer={onFermer}>
      <ul className="achats">{routes.map((x) => <Trajet key={`${x.de} ${x.a} ${x.produit}`} route={x} onRoute={onRoute} />)}</ul>
      <div className="choix">
        <button type="button" onClick={() => onEntrer(r.villeDe)}>Voir {r.nomVilleDe}</button>
        <button type="button" onClick={() => onEntrer(r.villeA)}>Voir {r.nomVilleA}</button>
      </div>
    </Volet>
  )
}

/** Ce que la vue donne quand on clique sur une route : ses deux villes. */
export const cleDeRoute = ({ villeDe, villeA }: Pick<VueRoute, 'villeDe' | 'villeA'>) => `${villeDe}>${villeA}`

/** Vos routes sur la carte, une ligne par sens entre deux villes. */
export function ListeDesRoutes({ routes, choisi, onChoisir }: { routes: readonly VueRoute[]; choisi: string | null; onChoisir: (cle: string) => void }) {
  if (routes.length === 0) return null
  const cles = [...new Set(routes.map(cleDeRoute))]
  return (
    <section aria-label="Vos routes">
      <h3>Vos routes</h3>
      <ul className="lieux">
        {cles.map((cle) => {
          const ici = routes.filter((r) => cleDeRoute(r) === cle), r = ici[0]!
          return <li key={cle}><button type="button" className="lien" aria-pressed={cle === choisi} onClick={() => onChoisir(cle)}>{r.nomVilleDe} → {r.nomVilleA}</button> <span className="discret">{ici.some((x) => x.bloquee) ? 'caisse vide' : `${nombre(ici.reduce((n, x) => n + x.enRoute, 0))} en route`}</span></li>
        })}
      </ul>
    </section>
  )
}

/** Où la route peut mener. La liste se relit quand une route s'ouvre ou disparaît. */
function useDestinations(batiment: string, routes: number): readonly VueDestination[] | null {
  const [recues, setRecues] = useState<readonly VueDestination[] | null>(null)
  useEffect(() => {
    let la = true
    lireDestinations(batiment).then((d) => { if (la) setRecues(d) }, () => { if (la) setRecues([]) })
    return () => { la = false }
  }, [batiment, routes])
  return recues
}

/** Demande au serveur ce que donnerait cette route, chaque jour : le coût et les prix changent. En attendant, la réponse précédente reste, sans pouvoir servir pour un autre choix. */
function useOffre(de: string, a: string, parJour: number, jour: number): { offre: VueOffreRoute | null; refus: string; aJour: boolean } {
  const possible = a !== '' && Number.isInteger(parJour) && parJour > 0
  const cle = `${de} ${a} ${parJour}`
  const [recu, setRecu] = useState<{ cle: string; offre: VueOffreRoute | null; refus: string } | null>(null)
  useEffect(() => {
    if (!possible) return
    let la = true
    lireRoute({ de, a, parJour }).then((offre) => { if (la) setRecu({ cle, offre, refus: '' }) }, (e: Error) => { if (la) setRecu({ cle, offre: null, refus: e.message }) })
    return () => { la = false }
  }, [de, a, parJour, possible, cle, jour])
  return possible && recu ? { ...recu, aJour: recu.cle === cle } : { offre: null, refus: '', aJour: false }
}
