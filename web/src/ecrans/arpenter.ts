import type { VuePlace } from '../api/contrat'

export interface Lieu { readonly x: number; readonly z: number }

interface Echanges {
  /** Demande le verdict du serveur. */
  readonly lire: (lieu: Lieu) => Promise<VuePlace>
  /** Reçoit chaque verdict, ou rien si le serveur n'a pas répondu. */
  readonly dire: (verdict: VuePlace | null) => void
  readonly construire: (lieu: Lieu) => void
}

/**
 * Demande au serveur ce qu'il pense de chaque place visée. Une seule question part à la fois : la souris bouge plus vite que lui, et
 * seule sa dernière place compte. Un clic attend toujours le verdict de sa place, et ne construit que si elle est bonne.
 */
export class Arpentage {
  readonly #echanges: Echanges
  #visee: Lieu | null = null
  #cliquee: Lieu | null = null
  #jugee: Lieu | null = null
  #verdict: VuePlace | null = null
  #occupe = false
  #ferme = false

  constructor(echanges: Echanges) { this.#echanges = echanges }

  viser(x: number, z: number): void {
    const lieu = { x: dixieme(x), z: dixieme(z) }
    if (lieu.x === this.#visee?.x && lieu.z === this.#visee.z) return
    this.#visee = lieu
    void this.#avancer()
  }

  cliquer(): void {
    this.#cliquee = this.#visee
    void this.#avancer()
  }

  /** La partie a avancé : le même endroit peut avoir changé de verdict. */
  relire(): void {
    this.#jugee = null
    void this.#avancer()
  }

  fermer(): void { this.#ferme = true }

  async #avancer(): Promise<void> {
    if (this.#occupe) return
    this.#occupe = true
    for (let lieu = this.#suivant(); lieu; lieu = this.#suivant()) {
      if (lieu !== this.#jugee) {
        this.#verdict = await this.#echanges.lire(lieu).catch(() => null)
        if (this.#ferme) return
        this.#jugee = lieu
        this.#echanges.dire(this.#verdict)
      }
      if (lieu !== this.#cliquee) continue
      this.#cliquee = null
      if (this.#verdict && !this.#verdict.refus) this.#echanges.construire(lieu)
    }
    this.#occupe = false
  }

  /** La place cliquée passe avant celle où la souris est partie depuis. */
  #suivant(): Lieu | null {
    if (this.#ferme) return null
    return this.#cliquee ?? (this.#visee === this.#jugee ? null : this.#visee)
  }
}

const dixieme = (n: number) => Math.round(n * 10) / 10 || 0 // jamais -0
