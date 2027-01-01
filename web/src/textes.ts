import type { EtatBatiment, Genre } from './api/contrat'

const entier = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 0 })
const precis = new Intl.NumberFormat('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const taux = new Intl.NumberFormat('fr-FR', { style: 'percent', maximumFractionDigits: 0 })

export const nombre = (n: number) => entier.format(n)
export const pourcent = (n: number) => taux.format(n)
/** Une grosse somme, sans les centimes. */
export const somme = (centimes: number) => `${entier.format(Math.round(centimes / 100) + 0)} écus`
/** Un prix, au centime près. */
export const prix = (centimes: number) => `${precis.format(centimes / 100)} écus`

type Bati = Exclude<Genre, 'ville'>
export const genres: Record<Genre, string> = { ferme: 'Ferme', atelier: 'Atelier', boutique: 'Boutique', ville: 'Centre-ville' }

const etats: Record<Bati, Record<EtatBatiment, string>> = {
  ferme: { marche: 'La récolte suit son cours.', manque: 'La récolte manque.', plein: 'Les greniers sont pleins : l’atelier n’absorbe pas toute la récolte.', sature: 'La ferme est débordée.' },
  atelier: { marche: 'Les fours tournent à plein.', manque: 'Il manque des matières : la ferme ne suit pas.', plein: 'Les réserves sont pleines : la boutique ne vend pas assez.', sature: 'L’atelier est débordé.' },
  boutique: { marche: 'Tous les clients sont servis.', manque: 'Rupture : des clients repartent sans rien, l’atelier ne suit pas.', plein: 'Les rayons sont pleins.', sature: 'Trop de clients : la boutique est trop petite.' },
}
export const explication = (genre: Genre, etat: EtatBatiment) => etats[genre as Bati][etat]
