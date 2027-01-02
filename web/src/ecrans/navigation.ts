/** Ce qui s'ouvre à droite, à la place d'une fiche. */
export type Volet = 'banque' | 'commandes' | 'comptes' | 'journal' | 'partie'

/** Où en est le joueur dans les écrans. Le serveur n'en sait rien. */
export interface Navigation {
  /** La ville où l'on est entré, vide sur la carte. */
  readonly ville: string
  /** Le nœud dont la fiche est ouverte. Elle attend derrière un volet, et revient quand il se ferme. */
  readonly choisi: string | null
  /** Le nom de la matière que l'on vient acheter dans cette fiche, vide sinon. */
  readonly matiere: string
  /** Combien de fois on est venu acheter : redemander la même matière rouvre la commande. */
  readonly venues: number
  readonly volet: Volet | null
  /** La page des produits remplace la vue du commerce. */
  readonly produits: boolean
  readonly produit: string | null
}

export const DEPART: Navigation = { ville: '', choisi: null, matiere: '', venues: 0, volet: null, produits: false, produit: null }

/** Entre dans une ville, ou revient à la carte. Un bâtiment à montrer s'ouvre en arrivant. */
export const aller = (n: Navigation, ville: string, choisi: string | null = null, matiere = ''): Navigation => ({ ...n, ville, choisi, matiere, venues: n.venues + (matiere ? 1 : 0), volet: null, produits: false })

/** Ouvre une fiche à la place du volet. Un clic dans le vide ferme d'abord le volet. */
export const choisir = (n: Navigation, id: string | null, matiere = ''): Navigation => ({ ...n, choisi: id ?? (n.volet ? n.choisi : null), matiere: id ? matiere : n.volet ? n.matiere : '', venues: n.venues + (id && matiere ? 1 : 0), volet: null })

export const choisirProduit = (n: Navigation, id: string | null): Navigation => ({ ...n, produit: id ?? (n.volet ? n.produit : null), volet: null })

/** Montre la fiche d'un produit depuis un autre écran. */
export const voirProduit = (n: Navigation, id: string): Navigation => ({ ...n, produits: true, produit: id, volet: null })

/** Le même bouton ouvre et ferme. */
export const basculer = (n: Navigation, volet: Volet): Navigation => ({ ...n, volet: n.volet === volet ? null : volet })

export const basculerProduits = (n: Navigation): Navigation => ({ ...n, volet: null, produits: !n.produits })

/** Le bouton Carte : il quitte les produits, puis la ville. */
export const versLaCarte = (n: Navigation): Navigation => n.produits || n.volet ? { ...n, volet: null, produits: false } : aller(n, '')

/** Échap ferme ce qui s'est ouvert en dernier : le volet, la page des produits, la fiche, puis la ville. */
export function echapper(n: Navigation): Navigation {
  if (n.volet) return { ...n, volet: null }
  if (n.produits) return { ...n, produits: false }
  return n.choisi ? { ...n, choisi: null, matiere: '' } : aller(n, '')
}
