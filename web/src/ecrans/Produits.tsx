import { useEffect, useMemo, useRef, useState } from 'react'
import type { Etat, Famille, VueBilanProduits, VueFicheProduit } from '../api/contrat'
import { lireProduits } from '../api/direct'
import { chaine, GRADINS, type Places, ranger } from '../rendu/rangement'
import { cleLien, Vitrine } from '../rendu/vitrine'
import { euros, nombre } from '../textes'
import { Familles } from './Familles'
import { FicheProduit } from './FicheProduit'

/** `couvert` : un volet est ouvert à la place de la fiche. */
interface Props { etat: Etat; bilan: VueBilanProduits | undefined; choisi: string | null; famille: Famille | null; couvert: boolean; onChoisir: (id: string | null) => void; onFamille: (famille: Famille | null) => void }

/** La page des produits : elle demande le catalogue au serveur, une fois, puis le montre. */
export function Produits(props: Props) {
  const [produits, setProduits] = useState<readonly VueFicheProduit[] | null>(null)
  const [erreur, setErreur] = useState('')
  useEffect(() => {
    let la = true
    lireProduits().then((p) => { if (la) setProduits(p) }, (e: Error) => { if (la) setErreur(e.message) })
    return () => { la = false }
  }, [])
  if (erreur) return <p className="panneau message alerte" role="alert">Le catalogue manque : {erreur}.</p>
  return produits && <Gradins {...props} produits={produits} />
}

/** Les produits vendus d'une famille, et tout ce qu'il faut pour les faire. */
export function deLaFamille(produits: readonly VueFicheProduit[], famille: Famille | null): readonly VueFicheProduit[] {
  if (!famille) return produits
  const gardes = new Set(produits.filter((p) => p.vente?.famille === famille).flatMap((p) => [...chaine(produits, p.id)]))
  return produits.filter((p) => gardes.has(p.id))
}

function Gradins({ etat, bilan, choisi, famille, couvert, onChoisir, onFamille, produits: tous }: Props & { produits: readonly VueFicheProduit[] }) {
  const produits = useMemo(() => deLaFamille(tous, famille), [tous, famille])
  const places = useMemo(() => ranger(produits), [produits])
  const scene = useRef<HTMLDivElement>(null), etiquettes = useRef<HTMLDivElement>(null), libre = useRef<HTMLDivElement>(null)
  const vitrine = useRef<Vitrine | null>(null)
  useEffect(() => {
    const nouvelle = new Vitrine({ scene: scene.current!, etiquettes: etiquettes.current!, libre: libre.current! }, produits, places, onChoisir)
    vitrine.current = nouvelle
    return () => { nouvelle.liberer(); vitrine.current = null }
  }, [produits, places, onChoisir])
  useEffect(() => { vitrine.current?.montrer(etat.fabriques, choisi) }, [etat.fabriques, choisi, produits, places, onChoisir])
  const produit = produits.find((p) => p.id === choisi)
  return (
    <>
      <div className="vitrine">
        <div ref={scene} className="scene" />
        <div ref={etiquettes}><Noms produits={produits} places={places} choisi={choisi} onChoisir={onChoisir} /></div>
      </div>
      <div className="filtre"><Familles presentes={tous.flatMap((p) => p.vente?.famille ?? [])} choisie={famille} onChoisir={onFamille} /></div>
      <div ref={libre} className="libre" />
      {!couvert && (produit
        ? <FicheProduit produit={produit} produits={produits} etat={etat} bilan={bilan} onChoisir={onChoisir} />
        : <p className="panneau invite discret">Choisissez un produit pour voir sa chaîne.</p>)}
      <p className="panneau legende">
        <span>{nombre(produits.length)} produits, de la matière au rayon</span>
        <span><i className="socle joueur" />Vous en produisez</span>
        <span><i className="socle" />Pas encore</span>
        <span><i className="trait" />La chaîne choisie</span>
      </p>
    </>
  )
}

interface PropsNoms { produits: readonly VueFicheProduit[]; places: Places; choisi: string | null; onChoisir: (id: string) => void }

/** Les noms posés sur la scène, gradin par gradin et de gauche à droite : l'ordre où le clavier les parcourt. La vitrine les place. */
export function Noms({ produits, places, choisi, onChoisir }: PropsNoms) {
  const eclaires = choisi ? chaine(produits, choisi) : new Set<string>()
  return (
    <>
      {GRADINS.map((nom, g) => (
        <div key={nom} role="group" aria-label={nom} className={`noms gradin-${g}`}>
          {produits.filter((p) => places.get(p.id)!.gradin === g).toSorted((a, b) => places.get(a.id)!.x - places.get(b.id)!.x).map((p) => (
            <button key={p.id} type="button" data-ancre={p.id} className={eclaires.has(p.id) ? 'eclaire' : ''} aria-pressed={p.id === choisi} onClick={() => onChoisir(p.id)}>
              {p.nom} <small>{p.vente ? euros(p.vente.prix) : p.batiment.toLocaleLowerCase('fr')}</small>
            </button>
          ))}
        </div>
      ))}
      <div className="noms quantites" aria-hidden="true">
        {produits.flatMap((p) => p.recette.map((i) => (
          <span key={cleLien(i.produit, p.id)} data-lien={cleLien(i.produit, p.id)} hidden={!eclaires.has(p.id)}>× {nombre(i.quantite)}</span>
        )))}
      </div>
    </>
  )
}
