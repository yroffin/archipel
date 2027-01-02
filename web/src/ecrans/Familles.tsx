import type { Famille } from '../api/contrat'
import { familles } from '../textes'

interface Props {
  /** Les familles de ce que l'écran peut montrer. */
  presentes: readonly Famille[]
  choisie: Famille | null
  onChoisir: (famille: Famille | null) => void
}

/** Le filtre par famille. Il disparaît quand il n'y a rien à filtrer, mais jamais tant qu'il cache quelque chose. */
export function Familles({ presentes, choisie, onChoisir }: Props) {
  const montrees = ordre.filter((f) => presentes.includes(f) || f === choisie)
  if (montrees.length < 2 && !choisie) return null
  return (
    <div className="familles" role="group" aria-label="Famille de produits">
      <button type="button" aria-pressed={!choisie} onClick={() => onChoisir(null)}>Tout</button>
      {montrees.map((f) => <button key={f} type="button" aria-pressed={f === choisie} onClick={() => onChoisir(f)}>{familles[f]}</button>)}
    </div>
  )
}

const ordre = Object.keys(familles) as Famille[]

/** Range des produits par famille, dans l'ordre des écrans. Ce qui ne se vend pas vient d'abord. */
export function parFamille<T extends { readonly famille: Famille | null }>(produits: readonly T[]): { nom: string; produits: T[] }[] {
  return [null, ...ordre].map((f) => ({ nom: f ? familles[f] : 'À transformer', produits: produits.filter((p) => p.famille === f) })).filter((g) => g.produits.length > 0)
}

interface ListeProps { nom: string; produits: readonly { readonly id: string; readonly nom: string; readonly famille: Famille | null; readonly bonus?: number }[]; choisi: string | undefined; onChoisir: (id: string) => void }

/** Un produit à choisir dans une liste, rangée par famille s'il y en a plusieurs. Le bonus est celui de la terre d'ici. */
export function ListeDeProduits({ nom, produits, choisi, onChoisir }: ListeProps) {
  const groupes = parFamille(produits)
  const options = (liste: ListeProps['produits']) => liste.map((p) => <option key={p.id} value={p.id}>{p.nom}{p.bonus ? ` (+${p.bonus} %)` : ''}</option>)
  return (
    <select aria-label={nom} value={choisi} onChange={(e) => onChoisir(e.target.value)}>
      {groupes.length > 1 ? groupes.map((g) => <optgroup key={g.nom} label={g.nom}>{options(g.produits)}</optgroup>) : options(produits)}
    </select>
  )
}
