import { Color, MeshLambertMaterial } from 'three'

/** Une couleur de theme.css. Une couleur absente est une erreur, pas du noir. */
export function couleur(nom: string): Color {
  const valeur = getComputedStyle(document.documentElement).getPropertyValue(`--c-${nom}`).trim()
  if (!valeur) throw new Error(`--c-${nom} manque dans theme.css`)
  return new Color(valeur)
}

const matieres = new Map<string, MeshLambertMaterial>()

/** Une matière mate par couleur, partagée par tout ce qui la porte. */
export function matiere(nom: string): MeshLambertMaterial {
  let m = matieres.get(nom)
  if (!m) matieres.set(nom, m = new MeshLambertMaterial({ color: couleur(nom), flatShading: true }))
  return m
}
