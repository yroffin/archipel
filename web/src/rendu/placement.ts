/** Un texte posé sur la scène, en pixels : son milieu et sa taille. */
export interface Boite {
  x: number
  y: number
  large: number
  haut: number
  /** Où son milieu serait s'il était seul. */
  voulu: number
  /** Le rang du premier nom de la suite où il s'est serré. */
  tete: number
}

const JEU = 3 // l'écart que gardent deux textes
const DESCENTES = 20 // au plus, pour une rangée : hors de l'écran, des positions immenses s'arrondissent trop pour s'écarter juste

/** Ce qu'il faut d'un milieu à l'autre pour que deux textes côte à côte ne se touchent pas. */
const pas = (a: Boite, b: Boite) => (a.large + b.large) / 2 + JEU

const memeHauteur = (a: Boite, b: Boite) => Math.abs(a.y - b.y) < (a.haut + b.haut) / 2 + JEU - 1e-6

export function seTouchent(a: Boite, b: Boite): boolean {
  return memeHauteur(a, b) && Math.abs(a.x - b.x) < pas(a, b) - 1e-6
}

/** Le second n'est pas assez à droite du premier, ou il est même passé à sa gauche. */
const seSerrent = (a: Boite, b: Boite) => memeHauteur(a, b) && b.x - a.x < pas(a, b) - 1e-6

/**
 * Écarte les noms d'une rangée, donnés de gauche à droite, du moins possible : ceux qui se touchent forment une suite, centrée sur
 * les places qu'ils voulaient. Appelée à chaque image qui bouge : elle n'alloue rien.
 */
export function ecarter(rangee: readonly Boite[]): void {
  for (let i = 0; i < rangee.length; i++) {
    rangee[i]!.x = rangee[i]!.voulu
    rangee[i]!.tete = i
    for (let tete = i; tete > 0 && seSerrent(rangee[tete - 1]!, rangee[tete]!);) {
      tete = rangee[tete - 1]!.tete
      let loin = 0, somme = 0
      for (let k = tete; k <= i; k++) {
        if (k > tete) loin += pas(rangee[k - 1]!, rangee[k]!)
        somme += rangee[k]!.voulu - loin
      }
      let x = somme / (i - tete + 1)
      for (let k = tete; k <= i; k++) {
        if (k > tete) x += pas(rangee[k - 1]!, rangee[k]!)
        rangee[k]!.x = x
        rangee[k]!.tete = tete
      }
    }
  }
}

/**
 * Descend une rangée entière quand un de ses noms en touche un d'une rangée de derrière : de loin, ou sur un écran court, elles se
 * rapprochent trop. `rangees` va du premier plan au fond. Elle n'alloue rien, elle non plus.
 */
export function descendre(rangees: readonly (readonly Boite[])[]): void {
  for (let r = rangees.length - 2; r >= 0; r--) {
    for (let essai = 0; essai < DESCENTES; essai++) { // descendue sous l'une, elle peut en toucher une autre
      let bas = 0
      for (let fond = r + 1; fond < rangees.length; fond++) {
        for (const a of rangees[fond]!) for (const b of rangees[r]!) if (seTouchent(a, b)) bas = Math.max(bas, (a.haut + b.haut) / 2 + JEU - b.y + a.y)
      }
      if (bas === 0) break
      for (const b of rangees[r]!) b.y += bas
    }
  }
}
