import { useEffect, useState } from 'react'
import type { Genre, VueDevis, VueTerrain, VueUsage } from '../api/contrat'
import { lireDevis } from '../api/direct'
import { euros, genres, nombre } from '../textes'
import { Devis } from './Devis'
import { ListeDeProduits, parFamille } from './Familles'
import { Gisement } from './Gisement'

interface Props { terrain: VueTerrain; onConstruire: (genre: Genre, produits: readonly string[]) => void; onFermer: () => void }

/** Un terrain à vendre, et ce que l'on peut y construire. S'il est libre, le joueur choisit le genre, puis le produit, ou les rayons d'une boutique. */
export function FicheTerrain({ terrain: t, onConstruire, onFermer }: Props) {
  const libre = t.genre === 'libre'
  const [choix, setChoix] = useState({ genre: t.usages[0]?.genre, produits: t.usages.slice(0, 1).map((u) => u.produit) })
  const duGenre = t.usages.filter((u) => u.genre === choix.genre)
  const usage = duGenre.find((u) => u.produit === choix.produits[0]) ?? t.usages[0]
  const devis = useDevis(t, choix.genre, choix.produits, usage?.devis)
  if (!usage) return null
  return (
    <aside className="panneau fiche" aria-label="Terrain choisi">
      <header>
        <div>
          <h2>{t.nom}</h2>
          <p className="discret">{libre ? 'Terrain libre à vendre : à vous de choisir' : `Terrain à vendre · ${genres[usage.genre]} · ${usage.nom}`}</p>
        </div>
        <button type="button" onClick={onFermer}>Fermer</button>
      </header>
      {libre && <>
        <div className="choix" role="group" aria-label="Genre du bâtiment">
          {[...new Set(t.usages.map((u) => u.genre))].map((g) => (
            <button key={g} type="button" aria-pressed={g === usage.genre} onClick={() => setChoix({ genre: g, produits: t.usages.filter((u) => u.genre === g).slice(0, 1).map((u) => u.produit) })}>{genres[g]}</button>
          ))}
        </div>
        {usage.genre === 'boutique'
          ? <ChoixDesRayons usages={duGenre} choisis={choix.produits} max={t.rayonsMax} onChoisir={(produits) => setChoix({ ...choix, produits })} />
          : <ListeDeProduits nom="Produit" produits={duGenre.map((u) => ({ id: u.produit, nom: u.nom, famille: u.famille }))} choisi={usage.produit} onChoisir={(produit) => setChoix({ ...choix, produits: [produit] })} />}
      </>}
      <dl>
        {t.gisement && <Gisement gisement={t.gisement} rythme="à pleine capacité" />}
        <dt>Capacité par jour</dt><dd>{nombre(usage.capacite)}</dd>
        <dt>Frais par jour</dt><dd>{euros(usage.frais)}</dd>
      </dl>
      {devis ? <Devis devis={devis} /> : <p className="discret">Calcul du remplissage…</p>}
      <div>
        <button type="button" className="principal" disabled={!t.peutPayer} onClick={() => onConstruire(usage.genre, choix.produits)}>Construire pour {euros(t.prix)}</button>
        {!t.peutPayer && <p className="discret">La caisse ne suffit pas encore.</p>}
      </div>
      <p className="discret">Il ouvre aussitôt, sans stock, et se relie seul à vos bâtiments de la ville.</p>
    </aside>
  )
}

/** Le devis du choix en cours. Celui d'un seul produit arrive avec le terrain ; celui de plusieurs rayons se redemande à chaque état. */
function useDevis(terrain: VueTerrain, genre: Genre | undefined, produits: readonly string[], seul: VueDevis | undefined): VueDevis | undefined {
  const [recu, setRecu] = useState<{ cle: string; devis: VueDevis } | null>(null)
  const cle = produits.join(' ')
  useEffect(() => {
    if (!genre || !cle.includes(' ')) return
    let attendu = true
    lireDevis({ noeud: terrain.id, genre, produits: cle.split(' ') }).then((devis) => { if (attendu) setRecu({ cle, devis }) }, () => { if (attendu) setRecu(null) })
    return () => { attendu = false }
  }, [terrain, genre, cle])
  if (produits.length < 2) return seul
  return recu?.cle === cle ? recu.devis : undefined // jamais le devis d'un autre choix
}

interface ChoixProps { usages: readonly VueUsage[]; choisis: readonly string[]; max: number; onChoisir: (produits: string[]) => void }

/** Une case par produit, famille par famille : il en reste toujours une cochée, et jamais plus que le maximum. */
export function ChoixDesRayons({ usages, choisis, max, onChoisir }: ChoixProps) {
  const basculer = (produit: string) => onChoisir(usages.map((u) => u.produit).filter((p) => (p === produit) !== choisis.includes(p)))
  return (
    <div role="group" aria-label="Rayons">
      <h3>Rayons <span className="discret">{choisis.length} sur {max} au plus</span></h3>
      {parFamille(usages).map((groupe) => (
        <div key={groupe.nom} className="groupe" role="group" aria-label={groupe.nom}>
          <span className="discret">{groupe.nom}</span>
          <ul className="liens">
            {groupe.produits.map(({ produit, nom }) => {
              const coche = choisis.includes(produit)
              return (
                <li key={produit}>
                  <label>
                    <input type="checkbox" checked={coche} disabled={coche ? choisis.length === 1 : choisis.length >= max} onChange={() => basculer(produit)} />
                    <span>{nom}</span>
                  </label>
                </li>
              )
            })}
          </ul>
        </div>
      ))}
    </div>
  )
}
