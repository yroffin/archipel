import type { Genre } from '../api/contrat'

/** Un bâtiment que le joueur s'apprête à poser dans la ville. */
export interface Projet { readonly genre: Genre; readonly produits: readonly string[] }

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
  /** Tant qu'il est là, un clic dans la vue construit. Tout ce qui s'ouvre l'annule. */
  readonly projet: Projet | null
  /** La page des produits remplace la vue du commerce. */
  readonly produits: boolean
  readonly produit: string | null
  /** La page de la bourse, qui remplace aussi la vue, et la maison que l'on y regarde. Nulle, c'est le marché. */
  readonly bourse: boolean
  readonly cotee: string | null
}

export const DEPART: Navigation = { ville: '', choisi: null, matiere: '', venues: 0, volet: null, projet: null, produits: false, produit: null, bourse: false, cotee: null }

/** Entre dans une ville, ou revient à la carte. Un bâtiment à montrer s'ouvre en arrivant. */
export const aller = (n: Navigation, ville: string, choisi: string | null = null, matiere = ''): Navigation => ({ ...n, ville, choisi, matiere, venues: n.venues + (matiere ? 1 : 0), volet: null, projet: null, produits: false, bourse: false })

/** Ouvre une fiche à la place du volet. Un clic dans le vide ferme d'abord le volet. */
export const choisir = (n: Navigation, id: string | null, matiere = ''): Navigation => ({ ...n, choisi: id ?? (n.volet ? n.choisi : null), matiere: id ? matiere : n.volet ? n.matiere : '', venues: n.venues + (id && matiere ? 1 : 0), volet: null, projet: null })

/** Prend un bâtiment à poser à la place de toute fiche, ou y renonce. */
export const projeter = (n: Navigation, projet: Projet | null): Navigation => projet ? { ...n, choisi: null, matiere: '', volet: null, projet } : { ...n, projet }

export const choisirProduit = (n: Navigation, id: string | null): Navigation => ({ ...n, produit: id ?? (n.volet ? n.produit : null), volet: null })

/** Montre la fiche d'un produit depuis un autre écran. */
export const voirProduit = (n: Navigation, id: string): Navigation => ({ ...n, produits: true, produit: id, bourse: false, volet: null, projet: null })

/** Le même bouton ouvre et ferme. */
export const basculer = (n: Navigation, volet: Volet): Navigation => ({ ...n, volet: n.volet === volet ? null : volet, projet: null })

export const basculerProduits = (n: Navigation): Navigation => ({ ...n, volet: null, projet: null, produits: !n.produits, bourse: false })

/** Le bouton de la bourse l'ouvre toujours sur le marché. */
export const basculerBourse = (n: Navigation): Navigation => ({ ...n, volet: null, projet: null, produits: false, bourse: !n.bourse, cotee: null })

/** Montre une maison en bourse, d'où que l'on vienne. Sans elle, c'est le marché. */
export const voirCotee = (n: Navigation, id: string | null): Navigation => ({ ...n, bourse: true, produits: false, cotee: id, volet: null, projet: null })

/** Le bouton Carte : il quitte les produits ou la bourse, puis la ville. */
export const versLaCarte = (n: Navigation): Navigation => n.produits || n.bourse || n.volet ? { ...n, volet: null, produits: false, bourse: false } : aller(n, '')

/** Échap ferme ce qui s'est ouvert en dernier : le bâtiment à poser ou le volet, la maison regardée en bourse, la page entière, la fiche, puis la ville. */
export function echapper(n: Navigation): Navigation {
  if (n.projet) return projeter(n, null)
  if (n.volet) return { ...n, volet: null }
  if (n.bourse) return n.cotee ? { ...n, cotee: null } : { ...n, bourse: false }
  if (n.produits) return { ...n, produits: false }
  return n.choisi ? { ...n, choisi: null, matiere: '' } : aller(n, '')
}
