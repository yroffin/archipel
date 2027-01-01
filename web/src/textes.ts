import type { EtatBatiment, Genre, Regard } from './api/contrat'

const entier = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 0 })
const precis = new Intl.NumberFormat('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const taux = new Intl.NumberFormat('fr-FR', { style: 'percent', maximumFractionDigits: 0 })

export const nombre = (n: number) => entier.format(n)
export const pourcent = (n: number) => taux.format(n)
/** Un montant, au centime près, comme dans le journal. */
export const euros = (centimes: number) => `${precis.format(centimes / 100)} €`

type Bati = Exclude<Genre, 'ville' | 'libre'>
export const genres: Record<Genre, string> = { ferme: 'Ferme', atelier: 'Atelier', boutique: 'Boutique', ville: 'Centre-ville', libre: 'Libre' }

/** Ce que les clients d'un produit regardent. */
export const regards: Record<Regard, string> = { prix: 'Ses clients regardent surtout le prix.', qualite: 'Ses clients regardent surtout la qualité.' }

const etats: Record<Bati, Record<EtatBatiment, string>> = {
  ferme: { marche: 'La récolte suit son cours.', manque: 'La récolte manque.', plein: 'Les greniers sont pleins : l’atelier n’absorbe pas toute la récolte.', sature: 'La ferme est débordée.', arret: 'La ferme est fermée : elle change de produit.' },
  atelier: { marche: 'Les fours tournent à plein.', manque: 'Il manque des matières : la ferme ne suit pas.', plein: 'Les réserves sont pleines : la boutique ne vend pas assez.', sature: 'L’atelier est débordé.', arret: 'L’atelier est fermé : il change de produit.' },
  boutique: { marche: 'Tous les clients sont servis.', manque: 'Rupture : des clients repartent sans rien, l’atelier ne suit pas.', plein: 'Les rayons sont pleins.', sature: 'Trop de clients : la boutique est trop petite.', arret: 'La boutique est fermée.' },
}
export const explication = (genre: Genre, etat: EtatBatiment) => etats[genre as Bati][etat]
