import type { Ref } from 'react'
import { Icone } from './Icones'
import { nombre } from '../textes'
import type { Navigation, Volet } from './navigation'

interface Props {
  navigation: Navigation
  /** Les offres qui attendent une réponse : elles partent vite. */
  offres?: number
  /** Un rival peut prendre la maison du joueur. */
  menace?: boolean
  /** Le bouton à qui rendre le clavier quand sa page se ferme. */
  dernier?: Ref<HTMLButtonElement>
  onCarte: () => void
  onProduits: () => void
  onBourse: () => void
  onVolet: (volet: Volet) => void
}

/** La colonne de gauche : une page par bouton. Une page de plus y ajoute le sien. */
export function Colonne({ navigation: { volet, produits, bourse }, offres = 0, menace = false, dernier, onCarte, onProduits, onBourse, onVolet }: Props) {
  const bouton = (nom: 'carte' | 'produits' | 'bourse' | Volet, titre: string, ouvert: boolean, onClick: () => void) => (
    <button type="button" className={nom} aria-pressed={ouvert} ref={ouvert && nom !== 'carte' ? dernier : undefined} onClick={onClick}><Icone nom={nom} />{titre}{nom === 'commandes' && offres > 0 && <span className="compte" title="Des offres attendent votre réponse">{nombre(offres)}<span className="cache"> à prendre</span></span>}{nom === 'bourse' && menace && <span className="compte grave" title="Un rival peut prendre votre maison">!<span className="cache"> Un rival peut prendre votre maison</span></span>}</button>
  )
  return (
    <nav className="colonne" aria-label="Les pages">
      <h1 title="Pignon sur rue"><Icone nom="maison" /><span className="cache">Pignon sur rue</span></h1>
      {bouton('carte', 'Carte', !produits && !bourse && !volet, onCarte)}
      {bouton('produits', 'Produits', produits && !volet, onProduits)}
      {bouton('commandes', 'Commandes', volet === 'commandes', () => onVolet('commandes'))}
      {bouton('comptes', 'Comptes', volet === 'comptes', () => onVolet('comptes'))}
      {bouton('banque', 'Banque', volet === 'banque', () => onVolet('banque'))}
      {bouton('bourse', 'Bourse', bourse && !volet, onBourse)}
      {bouton('journal', 'Journal', volet === 'journal', () => onVolet('journal'))}
      {bouton('partie', 'Partie', volet === 'partie', () => onVolet('partie'))}
    </nav>
  )
}
