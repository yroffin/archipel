/** Ce qui s'ouvre à droite, à la place d'une fiche. */
export type Volet = 'comptes' | 'journal' | 'partie'

/** Où en est le joueur dans les écrans. Le serveur n'en sait rien. */
export interface Navigation {
  /** La ville où l'on est entré, vide sur la carte. */
  readonly ville: string
  /** Le nœud dont la fiche est ouverte. Elle attend derrière un volet, et revient quand il se ferme. */
  readonly choisi: string | null
  readonly volet: Volet | null
  /** La page des produits remplace la vue du commerce. */
  readonly produits: boolean
  readonly produit: string | null
}

export const DEPART: Navigation = { ville: '', choisi: null, volet: null, produits: false, produit: null }

/** Entre dans une ville, ou revient à la carte. Un bâtiment à montrer s'ouvre en arrivant. */
export const aller = (n: Navigation, ville: string, choisi: string | null = null): Navigation => ({ ...n, ville, choisi, volet: null, produits: false })

/** Ouvre une fiche à la place du volet. Un clic dans le vide ferme d'abord le volet. */
export const choisir = (n: Navigation, id: string | null): Navigation => ({ ...n, choisi: id ?? (n.volet ? n.choisi : null), volet: null })

export const choisirProduit = (n: Navigation, id: string | null): Navigation => ({ ...n, produit: id ?? (n.volet ? n.produit : null), volet: null })

/** Le même bouton ouvre et ferme. */
export const basculer = (n: Navigation, volet: Volet): Navigation => ({ ...n, volet: n.volet === volet ? null : volet })

export const basculerProduits = (n: Navigation): Navigation => ({ ...n, volet: null, produits: !n.produits })

/** Le bouton Carte : il quitte les produits, puis la ville. */
export const versLaCarte = (n: Navigation): Navigation => n.produits || n.volet ? { ...n, volet: null, produits: false } : aller(n, '')

/** Échap ferme ce qui s'est ouvert en dernier : le volet, la page des produits, la fiche, puis la ville. */
export function echapper(n: Navigation): Navigation {
  if (n.volet) return { ...n, volet: null }
  if (n.produits) return { ...n, produits: false }
  return n.choisi ? { ...n, choisi: null } : aller(n, '')
}
