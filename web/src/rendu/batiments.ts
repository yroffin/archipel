import { BoxGeometry, type BufferGeometry, ConeGeometry, CylinderGeometry, Group, IcosahedronGeometry, Mesh, MeshBasicMaterial, OctahedronGeometry, RingGeometry } from 'three'
import type { Genre, VueBatiment } from '../api/contrat'
import { couleur, matiere } from './couleurs'
import { lieu } from './lieux'

function piece(geometrie: BufferGeometry, nom: string, x: number, y: number, z: number): Mesh {
  const m = new Mesh(geometrie, matiere(nom))
  m.position.set(x, y, z)
  m.castShadow = m.receiveShadow = true
  return m
}
const bloc = (l: number, h: number, p: number, nom: string, x = 0, y = h / 2, z = 0) => piece(new BoxGeometry(l, h, p), nom, x, y, z)
/** Un toit à deux pentes : un prisme couché. */
function toit(large: number, haut: number, profond: number, nom: string, y: number, x = 0): Mesh {
  const geometrie = new CylinderGeometry(1, 1, profond, 3).rotateX(-Math.PI / 2).translate(0, 0.5, 0).scale(large / 1.732, haut / 1.5, 1)
  return piece(geometrie, nom, x, y, 0)
}

const formes: Record<Genre, (toiture: string) => Mesh[]> = {
  ferme: (t) => [bloc(2.8, 1.5, 2.2, 'bois'), toit(3.3, 1.2, 2.5, t, 1.5), bloc(0.9, 1, 0.1, 'porte', 0, 0.5, 1.12),
    piece(new CylinderGeometry(0.55, 0.55, 2.4, 10), 'mur', 2.1, 1.2, 0), piece(new ConeGeometry(0.7, 0.7, 10), t, 2.1, 2.75, 0)],
  atelier: (t) => [bloc(3.2, 1.7, 2.3, 'mur'), toit(3.7, 0.9, 2.6, t, 1.7), bloc(0.6, 2, 0.6, 'roche', 1, 2.6, -0.5),
    bloc(0.8, 1.1, 0.1, 'porte', -0.8, 0.55, 1.17), bloc(0.9, 0.6, 0.1, 'vitre', 0.7, 0.95, 1.17)],
  boutique: (t) => [bloc(2.5, 2, 2, 'mur'), bloc(2.7, 0.25, 2.2, t, 0, 2.1), bloc(1.3, 0.8, 0.1, 'vitre', -0.35, 0.95, 1.02),
    bloc(0.6, 1.2, 0.1, 'porte', 0.8, 0.6, 1.02), bloc(2.5, 0.12, 0.9, t, 0, 1.6, 1.35), bloc(1.3, 0.45, 0.5, 'bois', -0.35, 0.22, 1.5)],
}

const REPERE = new OctahedronGeometry(0.32)
const ANNEAU = new RingGeometry(2.4, 2.65, 40).rotateX(-Math.PI / 2)
const BOUFFEE = new IcosahedronGeometry(0.3, 0)
const HAUT: Record<Genre, number> = { ferme: 4.2, atelier: 4.6, boutique: 3.4 }

/** Un bâtiment dans la vue : sa forme, le repère de son état, l'anneau du choix et la fumée. */
export class Maquette {
  readonly groupe = new Group()
  readonly #corps = new Group()
  readonly #repere = new Mesh(REPERE, new MeshBasicMaterial())
  readonly #anneau: Mesh
  readonly #fumee: Mesh[] = []
  readonly #genre: Genre
  #actif = false

  constructor(batiment: VueBatiment, joueur: boolean) {
    this.#genre = batiment.genre
    const { x, z } = lieu(batiment.genre, joueur)
    this.groupe.position.set(x, 0, z)
    this.#corps.add(...formes[batiment.genre](joueur ? 'joueur' : 'rival'))
    this.#anneau = new Mesh(ANNEAU, new MeshBasicMaterial({ color: couleur('choisi') }))
    this.#anneau.position.y = 0.06
    this.groupe.add(this.#corps, this.#repere, this.#anneau)
    if (batiment.genre === 'atelier') {
      for (let i = 0; i < 4; i++) {
        const bouffee = new Mesh(BOUFFEE, matiere('fumee'))
        this.#fumee.push(bouffee)
        this.#corps.add(bouffee)
      }
    }
    this.groupe.traverse((o) => { o.userData.batiment = batiment.id })
  }

  montrer(batiment: VueBatiment, choisi: boolean, enMarche: boolean): void {
    this.#anneau.visible = choisi
    this.#corps.scale.setScalar(0.85 + 0.12 * batiment.niveau)
    const { details } = batiment
    this.#repere.visible = details !== null
    if (details) (this.#repere.material as MeshBasicMaterial).color.copy(couleur(details.etat))
    this.#actif = enMarche && (details === null || details.fait > 0)
  }

  /** Appelée à chaque image : n'alloue rien. */
  animer(t: number): void {
    this.#repere.position.y = HAUT[this.#genre] * this.#corps.scale.x + Math.sin(t * 2) * 0.12
    this.#repere.rotation.y = t
    for (let i = 0; i < this.#fumee.length; i++) {
      const bouffee = this.#fumee[i]!
      const age = (t * 0.35 + i / this.#fumee.length) % 1
      bouffee.visible = this.#actif
      bouffee.position.set(1 + age * 0.7, 3.7 + age * 2, -0.5)
      bouffee.scale.setScalar(0.5 + age * 1.1)
    }
  }

  liberer(): void {
    this.#corps.traverse((o) => { if (o instanceof Mesh && o.geometry !== BOUFFEE) o.geometry.dispose() })
    ;(this.#repere.material as MeshBasicMaterial).dispose()
    ;(this.#anneau.material as MeshBasicMaterial).dispose()
  }
}
