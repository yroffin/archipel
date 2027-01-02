// Où vont les graduations et les étiquettes d'un graphique. Rien ici ne connaît la page ni les règles du jeu.

export interface Etiquette { readonly x: number; readonly largeur: number }
/** `cote` est le bord de l'étiquette qui touche son trait : le texte s'y colle, car sa largeur n'est qu'estimée. */
export interface Place { readonly gauche: number; readonly niveau: number; readonly cote: 'left' | 'right' | 'center' }

const ECART = 8

/**
 * Pose des étiquettes au-dessus d'une courbe, sur quelques niveaux, 0 étant le plus près d'elle. Aucune n'en couvre une autre, ni le trait qui
 * mène une autre à son point. Les premières passent d'abord, sauf si l'ordre inverse en pose davantage. Une étiquette sans place est nulle, et son
 * point reste.
 */
export function etager(etiquettes: readonly Etiquette[], large: number, niveaux: number): readonly (Place | null)[] {
  const voulu = poser(etiquettes, large, niveaux), inverse = poser(etiquettes.toReversed(), large, niveaux).toReversed()
  const posees = (places: readonly (Place | null)[]) => places.filter((p) => p !== null).length
  return posees(inverse) > posees(voulu) ? inverse : voulu
}

function poser(etiquettes: readonly Etiquette[], large: number, niveaux: number): (Place | null)[] {
  const posees: (Place & Etiquette)[] = []
  const coupe = (gauche: number, largeur: number, x: number) => x > gauche - ECART / 3 && x < gauche + largeur + ECART / 3
  return etiquettes.map(({ x, largeur }) => {
    for (let niveau = 0; niveau < niveaux; niveau++) {
      // À droite de son trait, à sa gauche, ou centrée : deux repères voisins ont ainsi chacun leur côté.
      for (const [gauche, cote] of [[x, 'left'], [x - largeur, 'right'], [x - largeur / 2, 'center']] as const) {
        if (gauche < 0 || gauche + largeur > large) continue
        const gene = posees.some((p) => p.niveau === niveau ? gauche < p.gauche + p.largeur + ECART && p.gauche < gauche + largeur + ECART
          : p.niveau > niveau ? coupe(gauche, largeur, p.x) : coupe(p.gauche, p.largeur, x))
        if (gene) continue
        posees.push({ x, largeur, gauche, niveau, cote })
        return { gauche, niveau, cote }
      }
    }
    return null
  })
}

/** Écarte des noms posés au bout des courbes, du haut vers le bas, sans sortir de la hauteur donnée. */
export function ecarter(voulues: readonly number[], haut: number, pas: number): readonly number[] {
  const ordre = voulues.map((_, i) => i).toSorted((a, b) => voulues[a]! - voulues[b]!)
  const places = [...voulues]
  let libre = pas / 2
  for (const i of ordre) { places[i] = Math.max(libre, voulues[i]!); libre = places[i] + pas }
  libre = haut - pas / 2
  for (const i of ordre.toReversed()) { places[i] = Math.min(libre, places[i]!); libre = places[i] - pas }
  return places
}

/** La place d'un chiffre comme « 48,2 % » dans une barre de 288 px, en pourcentage de sa largeur. */
const CHIFFRE = 17

/** De quel côté d'un morceau de barre écrire son chiffre, pour qu'il y tienne sans toucher le trait de la moitié. Nul s'il n'a pas de place. */
export function inscrire(debut: number, part: number): 'left' | 'right' | null {
  const tient = (gauche: number) => gauche >= debut && gauche + CHIFFRE <= debut + part && (gauche > 50 || gauche + CHIFFRE < 50)
  return tient(debut) ? 'left' : tient(debut + part - CHIFFRE) ? 'right' : null
}

/** Des valeurs rondes, qui entourent ce qu'il y a à montrer. */
export function graduer(bas: number, haut: number, combien = 4): readonly number[] {
  const brut = Math.max((haut - bas) / combien, 1e-9)
  const dizaine = 10 ** Math.floor(Math.log10(brut))
  const pas = dizaine * ([1, 2, 5].find((n) => n * dizaine >= brut) ?? 10)
  const premier = Math.floor(bas / pas), dernier = Math.max(premier + 1, Math.ceil(haut / pas))
  return Array.from({ length: dernier - premier + 1 }, (_, i) => (premier + i) * pas)
}

/** Des jours ronds, entre deux dates comprises. */
export function graduerJours(debut: number, fin: number, combien = 6): readonly number[] {
  const pas = [1, 2, 5, 10, 15, 30, 60, 90, 180, 360].find((n) => (fin - debut) / n <= combien) ?? 360 * Math.ceil((fin - debut) / (360 * combien))
  const jours: number[] = []
  for (let j = Math.ceil(debut / pas) * pas; j <= fin; j += pas) jours.push(j)
  return jours
}
