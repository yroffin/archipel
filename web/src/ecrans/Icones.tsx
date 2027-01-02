/** Les icônes du cadre, dessinées ici : des traits de la couleur du texte, dans un carré de 24. */
const traits = {
  maison: 'M3 11 12 3l9 8M5 10v10h14V10M9 20v-5h6v5',
  carte: 'M3 6l6-2 6 2 6-2v14l-6 2-6-2-6 2zM9 4v14M15 6v14',
  produits: 'M12 3l8 4.5v9L12 21l-8-4.5v-9zM4 7.5l8 4.5 8-4.5M12 12v9',
  commandes: 'M9 5H5v16h14V5h-4M9 3h6v4H9zM8.5 14l2.5 2.5 4.5-5',
  comptes: 'M4 20h16M7 20v-7M12 20V5M17 20v-10',
  banque: 'M3 9l9-5 9 5zM5 9v8M10 9v8M14 9v8M19 9v8M3 20h18M4 17h16',
  bourse: 'M3 17l6-6 4 4 8-8M15 7h6v6M3 21h18',
  journal: 'M4 4h13v16H6a2 2 0 0 1-2-2zM17 9h3v9a2 2 0 0 1-2 2M7.5 8h6M7.5 12h6M7.5 16h4',
  partie: 'M4 7h16M4 12h16M4 17h16',
  evenement: 'M6 21V4h12l-3 4 3 4H6',
  pause: 'M9 6v12M15 6v12',
  fermer: 'M6 6l12 12M18 6 6 18',
  replier: 'M14 6l-6 6 6 6',
  deplier: 'M10 6l6 6-6 6',
} as const

export function Icone({ nom }: { nom: keyof typeof traits }) {
  return <svg className="icone" viewBox="0 0 24 24" aria-hidden="true"><path d={traits[nom]} /></svg>
}
