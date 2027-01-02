import { type RefObject, useEffect, useRef, useState } from 'react'
import type { Genre, VueChoix, VuePlace, VuePlacement, VueVille, VueZone } from '../api/contrat'
import { lirePlace } from '../api/direct'
import type { Vue } from '../rendu/vue'
import { euros, genres, nombre, occuper, zones } from '../textes'
import { Arpentage, type Lieu } from './arpenter'
import { Devis } from './Devis'
import { ListeDeProduits } from './Familles'
import { ChoixDesRayons } from './FicheTerrain'
import type { Projet } from './navigation'
import { Volet } from './Volet'

/** Promène un bâtiment à poser dans la vue, et rend le dernier verdict du serveur. Sans projet, la vue redevient celle de la ville. */
export function usePlacement(vue: RefObject<Vue | null>, ville: string, projet: Projet | null, placement: VuePlacement | null, construire: (lieu: Lieu) => void): VuePlace | null {
  const [verdict, setVerdict] = useState<VuePlace | null>(null)
  const arpentage = useRef<Arpentage | null>(null)
  const ordre = useRef(construire)
  useEffect(() => { ordre.current = construire })
  const pret = projet !== null && placement !== null
  const couronnes = JSON.stringify(placement?.zones) // elles reviennent avec chaque jour, et ne changent pas
  useEffect(() => {
    if (!projet || !pret) return vue.current?.placer(null)
    const nouveau = new Arpentage({
      lire: (lieu) => lirePlace({ ville, ...projet, ...lieu }),
      dire: (v) => { setVerdict(v); vue.current?.juger(v) },
      construire: (lieu) => ordre.current(lieu),
    })
    arpentage.current = nouveau
    vue.current?.placer({ ...projet, zones: JSON.parse(couronnes) as VueZone[], viser: (x, z) => nouveau.viser(x, z), construire: () => nouveau.cliquer() })
    return () => { nouveau.fermer(); arpentage.current = null; setVerdict(null) }
  }, [vue, ville, projet, pret, couronnes])
  useEffect(() => { arpentage.current?.relire() }, [placement]) // un jour a passé : la caisse ou la ville a pu changer
  return verdict
}

/** Dans l'ordre des chaînes, du champ à la boutique. */
const POSABLES = ['ferme', 'atelier', 'boutique'] as const

/** Un projet neuf, avec le premier produit de ce genre. */
export function commencer({ choix }: VuePlacement, genre: Genre): Projet {
  return { genre, produits: choix.filter((c) => c.genre === genre).slice(0, 1).map((c) => c.produit) }
}

interface BarreProps { placement: VuePlacement; ville: VueVille | undefined; projet: Projet | null; verdict: VuePlace | null; onProjet: (projet: Projet | null) => void }

/** En bas de la vue d'une ville : ce que l'on y pose, puis ce que vaut la place sous la souris. */
export function BarrePoser({ placement, ville, projet, verdict, onProjet }: BarreProps) {
  return (
    <section className="panneau poser" aria-label="Construire">
      {projet && <p role="status" className={verdict?.refus ? 'phrase alerte' : undefined}>{juger(projet, verdict)}</p>}
      <div className="choix" role="group" aria-label="Genre du bâtiment">
        {POSABLES.map((g) => <button key={g} type="button" aria-pressed={projet?.genre === g} onClick={() => onProjet(projet?.genre === g ? null : commencer(placement, g))}>{genres[g]}</button>)}
      </div>
      {ville && ville.limite > 0 && <p className="discret">{occuper(ville)}</p>}
    </section>
  )
}

function juger({ genre }: Projet, verdict: VuePlace | null) {
  if (!verdict) return 'Amenez le bâtiment dans la ville : son anneau devient vert là où il peut ouvrir.'
  if (verdict.refus) return `${verdict.refus}.`
  return <><strong>{zones[verdict.zone]}, {euros(verdict.prix)}</strong>{genre === 'boutique' && `, à distance ${nombre(verdict.distance)} de ses clients`}. Un clic construit.</>
}

interface FicheProps { placement: VuePlacement; projet: Projet; verdict: VuePlace | null; onProjet: (projet: Projet | null) => void }

/** Ce que l'on s'apprête à poser : ses produits, et ce que coûte chaque zone. */
export function FichePoser({ placement: { choix, zones: couronnes, rayonsMax }, projet, verdict, onProjet }: FicheProps) {
  const { genre, produits } = projet
  const duGenre = choix.filter((c) => c.genre === genre)
  const premier: VueChoix | undefined = duGenre.find((c) => c.produit === produits[0])
  const choisir = (voulus: readonly string[]) => onProjet({ genre, produits: voulus })
  return (
    <Volet nom="Bâtiment à poser" titre={`${genres[genre]} à poser`} detail="Un clic dans la ville construit, Échap annule" onFermer={() => onProjet(null)}>
      {genre === 'boutique'
        ? <ChoixDesRayons usages={duGenre} choisis={produits} max={rayonsMax} onChoisir={choisir} />
        : <ListeDeProduits nom="Produit" produits={duGenre.map((c) => ({ id: c.produit, nom: c.nom, famille: c.famille, bonus: c.bonus }))} choisi={produits[0]} onChoisir={(p) => choisir([p])} />}
      <dl>
        {premier && <>
          <dt>Capacité par jour</dt><dd>{nombre(premier.capacite)}{premier.bonus > 0 && <small> (bonne terre, +{nombre(premier.bonus)} %)</small>}</dd>
          <dt>Frais par jour</dt><dd>{euros(premier.frais)}</dd>
        </>}
      </dl>
      <section aria-label="Les zones">
        <h3>Où l’ouvrir</h3>
        <dl>{couronnes.map((z) => <Zone key={z.nom} zone={z} genre={genre} />)}</dl>
      </section>
      {verdict && !verdict.refus && <Devis devis={verdict.devis} />}
      <p className="discret">Il ouvre aussitôt, sans stock, et se relie seul à vos bâtiments de la ville.</p>
    </Volet>
  )
}

function Zone({ zone: { nom, prix, genres: acceptes, distance }, genre }: { zone: VueZone; genre: Genre }) {
  const ouverte = acceptes.includes(genre)
  return <div><dt>{zones[nom]}{ouverte && genre === 'boutique' && <small className="discret"> à distance {nombre(distance)} des clients</small>}</dt><dd>{ouverte ? euros(prix) : <span className="discret">pas ici</span>}</dd></div>
}
