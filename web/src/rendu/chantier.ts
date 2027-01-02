import { CircleGeometry, Group, Mesh, MeshBasicMaterial, RingGeometry } from 'three'
import type { Genre, VuePlace, VueZone } from '../api/contrat'
import { euros, zones as noms } from '../textes'
import { couleur } from './couleurs'
import { Etiquette } from './etiquette'
import { NoeudAPoser } from './noeud'
import { Toits } from './toits'

/** Ce que le joueur s'apprête à poser, et ce qu'il fait de la souris ou du clavier. */
export interface Projet {
  readonly genre: Genre
  readonly produits: readonly string[]
  readonly zones: readonly VueZone[]
  /** Le bâtiment est passé ici. */
  readonly viser: (x: number, z: number) => void
  /** Il faut le construire au dernier endroit visé. */
  readonly construire: () => void
}

/** Au-dessus des rues, sous les socles. */
const SOL = -0.13
const TRAIT = 0.14
/** Les noms des zones se suivent dans cette direction, à droite et un peu devant. */
const NOMS = 0.3

/** Les zones d'une ville, le bâtiment que l'on y promène et son anneau. Rien ici ne se choisit d'un clic. */
export class Chantier {
  readonly groupe = new Group()
  readonly projet: Projet
  readonly #noeud: NoeudAPoser
  readonly #toits = new Toits()
  readonly #etiquettes: Etiquette[] = []
  #pose = false

  constructor(projet: Projet) {
    this.projet = projet
    this.#noeud = new NoeudAPoser(projet.genre, projet.produits)
    this.#toits.montrer(this.#noeud.poses)
    this.#montrer(false) // jusqu'au premier mouvement de la souris
    let dedans = 0
    for (const { nom, rayon, prix, genres } of projet.zones) {
      const permise = genres.includes(projet.genre)
      const teinte = couleur(permise ? `zone-${nom}` : 'zone-fermee')
      const fond = new Mesh(dedans ? new RingGeometry(dedans, rayon, 96) : new CircleGeometry(rayon, 96), new MeshBasicMaterial({ color: teinte, transparent: true, opacity: permise ? 0.5 : 0.35, depthWrite: false }))
      const bord = new Mesh(new RingGeometry(rayon - TRAIT, rayon + TRAIT, 96), new MeshBasicMaterial({ color: teinte, depthWrite: false }))
      bord.position.z = 0.01 // avant d'être couché : au-dessus du fond
      const zone = new Group().add(fond, bord)
      zone.rotation.x = -Math.PI / 2
      zone.position.y = SOL
      const etiquette = new Etiquette()
      etiquette.ecrire(noms[nom], permise ? euros(prix) : 'pas ici')
      const loin = (dedans + rayon) / 2
      etiquette.sprite.scale.multiplyScalar(1.3)
      etiquette.sprite.position.set(Math.cos(NOMS) * loin, 0.4, Math.sin(NOMS) * loin)
      this.#etiquettes.push(etiquette)
      this.groupe.add(zone, etiquette.sprite)
      dedans = rayon
    }
    this.groupe.add(this.#noeud.groupe, this.#toits.groupe)
  }

  /** Où est le bâtiment, ou rien tant qu'on ne l'a pas promené. */
  get place(): { readonly x: number; readonly z: number } | null { return this.#pose ? this.#noeud.groupe.position : null }

  /** Appelée à chaque mouvement de la souris : n'alloue rien. */
  deplacer(x: number, z: number): void {
    this.#noeud.groupe.position.set(x, 0, z)
    if (!this.#pose) this.#montrer(true)
    this.#toits.poser()
    this.projet.viser(x, z)
  }

  juger(verdict: VuePlace | null): void { this.#noeud.juger(verdict) }

  #montrer(pose: boolean): void { this.#pose = this.#noeud.groupe.visible = this.#toits.groupe.visible = pose }

  liberer(): void {
    for (const etiquette of this.#etiquettes) etiquette.liberer()
    this.groupe.remove(this.#noeud.groupe, this.#toits.groupe)
    this.#noeud.liberer()
    this.#toits.liberer()
    this.groupe.traverse((o) => {
      if (!(o instanceof Mesh)) return
      o.geometry.dispose()
      ;(o.material as MeshBasicMaterial).dispose()
    })
  }
}
