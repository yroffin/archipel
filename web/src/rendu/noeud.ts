import { BoxGeometry, type BufferGeometry, ConeGeometry, CylinderGeometry, Group, IcosahedronGeometry, Mesh, MeshBasicMaterial, OctahedronGeometry, RingGeometry, TorusGeometry } from 'three'
import type { Teinte, VueBatiment, VueTerrain, VueVille } from '../api/contrat'
import { euros, nombre, pourcent } from '../textes'
import { couleur, matiere } from './couleurs'
import { Etiquette } from './etiquette'

function piece(geometrie: BufferGeometry, nom: string, x: number, y: number, z: number): Mesh {
  const m = new Mesh(geometrie, matiere(nom))
  m.position.set(x, y, z)
  m.castShadow = m.receiveShadow = true
  return m
}
const bloc = (l: number, h: number, p: number, nom: string, x = 0, y = h / 2, z = 0) => piece(new BoxGeometry(l, h, p), nom, x, y, z)
/** Un toit à deux pentes : un prisme couché. */
function toit(large: number, haut: number, profond: number, nom: string, y: number): Mesh {
  const geometrie = new CylinderGeometry(1, 1, profond, 3).rotateX(-Math.PI / 2).translate(0, 0.5, 0).scale(large / 1.732, haut / 1.5, 1)
  return piece(geometrie, nom, 0, y, 0)
}

/** Un des quatre pieds d'un chevalement, penché vers le haut. */
function pied(x: number, z: number): Mesh {
  const jambe = bloc(0.16, 2.8, 0.16, 'bois', -0.55 + x * 0.68, 1.4, 0.1 + z * 0.68)
  jambe.rotation.set(-z * 0.19, 0, x * 0.19)
  return jambe
}

const formes: Record<string, (toiture: string) => Mesh[]> = {
  ferme: (t) => [bloc(2.8, 1.5, 2.2, 'bois'), toit(3.3, 1.2, 2.5, t, 1.5), bloc(0.9, 1, 0.1, 'porte', 0, 0.5, 1.12),
    piece(new CylinderGeometry(0.55, 0.55, 2.4, 10), 'mur', 2.1, 1.2, 0), piece(new ConeGeometry(0.7, 0.7, 10), t, 2.1, 2.75, 0)],
  // Un chevalement au bord d'un trou, sa cabane, et ce qui en sort en tas.
  extraction: (t) => [piece(new CylinderGeometry(1.15, 1.15, 0.1, 8), 'porte', -0.55, 0.06, 0.1), piece(new TorusGeometry(1.2, 0.16, 5, 8).rotateX(Math.PI / 2), 'roche', -0.55, 0.1, 0.1),
    ...[[-1, -1], [-1, 1], [1, -1], [1, 1]].map(([x, z]) => pied(x!, z!)), bloc(1, 0.16, 1, 'bois', -0.55, 2.75, 0.1),
    piece(new CylinderGeometry(0.5, 0.5, 0.16, 12).rotateX(Math.PI / 2), t, -0.55, 3.2, 0.1), bloc(0.06, 2.6, 0.06, 'roche', -0.55, 1.4, 0.1),
    bloc(1.2, 0.9, 1, 'mur', 1.35, 0.45, -1), bloc(1.4, 0.18, 1.2, t, 1.35, 0.98, -1),
    piece(new ConeGeometry(0.8, 0.9, 7), 'deblai', 1.35, 0.45, 0.85), piece(new ConeGeometry(0.5, 0.55, 6), 'deblai', 0.75, 0.27, 1.5)],
  atelier: (t) => [bloc(3.2, 1.7, 2.3, 'mur'), toit(3.7, 0.9, 2.6, t, 1.7), bloc(0.6, 2, 0.6, 'roche', 1, 2.6, -0.5),
    bloc(0.8, 1.1, 0.1, 'porte', -0.8, 0.55, 1.17), bloc(0.9, 0.6, 0.1, 'vitre', 0.7, 0.95, 1.17)],
  boutique: (t) => [bloc(2.5, 2, 2, 'mur'), bloc(2.7, 0.25, 2.2, t, 0, 2.1), bloc(1.3, 0.8, 0.1, 'vitre', -0.35, 0.95, 1.02),
    bloc(0.6, 1.2, 0.1, 'porte', 0.8, 0.6, 1.02), bloc(2.5, 0.12, 0.9, t, 0, 1.6, 1.35), bloc(1.3, 0.45, 0.5, 'bois', -0.35, 0.22, 1.5)],
}

/** Des immeubles en cercle autour d'une tour : plus la ville est peuplée, plus il y en a. */
function quartier(habitants: number): Mesh[] {
  const combien = Math.max(4, Math.min(14, Math.round(habitants / 1500)))
  const pieces = [bloc(0.8, 2.6, 0.8, 'mur'), piece(new ConeGeometry(0.75, 1.1, 4).rotateY(Math.PI / 4), 'toit-ville', 0, 3.15, 0)]
  for (let i = 0; i < combien; i++) {
    const angle = (i / combien) * Math.PI * 2, loin = i % 2 ? 1.75 : 1.25, haut = 0.7 + ((i * 7) % 5) * 0.2
    const x = Math.cos(angle) * loin, z = Math.sin(angle) * loin
    pieces.push(bloc(0.5, haut, 0.5, i % 3 ? 'mur' : 'facade', x, haut / 2, z), bloc(0.56, 0.12, 0.56, 'toit-ville', x, haut + 0.06, z))
  }
  return pieces
}

/** La forme dit déjà le genre : « Boutique du Marché » s'écrit « du Marché ». */
const sansGenre = (nom: string) => nom.replace(/^(Ferme|Atelier|Boutique) /, '')

/** Deux prix se lisent encore sous un nom ; au-delà, la fiche les donne. */
const affiche = (rayons: VueBatiment['rayons']) => rayons.length > 2 ? `${rayons.length} produits` : rayons.map((r) => euros(r.prix)).join(' · ')

const RAYON = 2.3
const SOCLE = new CylinderGeometry(RAYON, RAYON + 0.15, 0.4, 6)
const SOCLE_VILLE = new CylinderGeometry(RAYON + 0.3, RAYON + 0.45, 0.4, 48)
const REPERE = new OctahedronGeometry(0.34)
const MAT = new CylinderGeometry(0.1, 0.1, 5.6, 5)
const FANION = new ConeGeometry(0.75, 2, 4).rotateZ(-Math.PI / 2).scale(1, 1, 0.2)
const BOUFFEE = new IcosahedronGeometry(0.3, 0)
const DESSUS = 0.2
/** La durée d'une apparition, en secondes. */
const NAISSANCE = 0.7

/** Ce que tous les nœuds du graphe ont en commun : un socle, une forme, une étiquette et l'anneau du choix. */
abstract class Noeud {
  readonly groupe = new Group()
  protected readonly corps = new Group()
  protected readonly etiquette = new Etiquette()
  readonly #anneau = new Mesh(new RingGeometry(RAYON + 0.75, RAYON + 1, 48).rotateX(-Math.PI / 2), new MeshBasicMaterial({ color: couleur('choisi') }))

  #age: number

  /** Un nœud neuf grandit sous les yeux du joueur ; ceux du début sont déjà là. */
  constructor({ id, x, z }: { id: string; x: number; z: number }, socle: Mesh, pieces: Mesh[], neuf: boolean) {
    this.#age = neuf ? 0 : NAISSANCE
    this.groupe.position.set(x, 0, z)
    socle.castShadow = socle.receiveShadow = true
    this.corps.position.y = DESSUS
    this.corps.add(...pieces)
    this.etiquette.sprite.position.set(0, 0.4, RAYON + 1)
    this.#anneau.position.y = 0.02
    this.groupe.add(socle, this.corps, this.etiquette.sprite, this.#anneau)
    this.groupe.userData.noeud = id
  }

  choisir(choisi: boolean): void { this.#anneau.visible = choisi }

  /** Le temps réel passe même en pause : on voit apparaître ce que l'on vient d'acheter. Appelée à chaque image : n'alloue rien. */
  grandir(ecoule: number): void {
    if (this.#age > NAISSANCE) return
    this.#age += ecoule
    const r = Math.min(1, this.#age / NAISSANCE) - 1
    this.groupe.scale.setScalar(Math.max(0.01, 1 + 2.7 * r * r * r + 1.7 * r * r)) // dépasse un peu, puis se pose
  }

  /** Le temps du jeu. Appelée à chaque image : n'alloue rien. */
  animer(_t: number): void {}

  liberer(): void {
    this.corps.traverse((o) => { if (o instanceof Mesh && o.geometry !== BOUFFEE) o.geometry.dispose() })
    this.#anneau.geometry.dispose()
    this.#anneau.material.dispose()
    this.etiquette.liberer()
  }
}

/** Une ferme, une extraction, un atelier ou une boutique. */
export class NoeudBatiment extends Noeud {
  readonly #repere = new Mesh(REPERE, new MeshBasicMaterial())
  readonly #fumee: Mesh[] = []
  #actif = false

  constructor(batiment: VueBatiment, teinte: Teinte, neuf: boolean) {
    super(batiment, new Mesh(SOCLE, matiere(`socle-${teinte}`)), formes[batiment.genre]!(teinte), neuf)
    this.groupe.add(this.#repere)
    if (batiment.genre === 'atelier') {
      for (let i = 0; i < 4; i++) this.#fumee.push(new Mesh(BOUFFEE, matiere('fumee')))
      this.corps.add(...this.#fumee)
    }
  }

  montrer({ nom, niveau, details, rayons }: VueBatiment, enMarche: boolean): void {
    this.corps.scale.setScalar(0.72 + 0.07 * niveau)
    this.#repere.visible = details !== null
    if (details) this.#repere.material.color.copy(couleur(details.etat))
    this.#actif = enMarche && (details === null || details.fait > 0)
    this.etiquette.ecrire(sansGenre(nom), rayons.length ? affiche(rayons) : details ? `${nombre(details.fait)} / ${nombre(details.capacite)}` : `niveau ${niveau}`)
  }

  override animer(t: number): void {
    this.#repere.position.y = 4 + Math.sin(t * 2) * 0.12
    this.#repere.rotation.y = t
    for (let i = 0; i < this.#fumee.length; i++) {
      const bouffee = this.#fumee[i]!
      const age = (t * 0.35 + i / this.#fumee.length) % 1
      bouffee.visible = this.#actif
      bouffee.position.set(1 + age * 0.7, 3.7 + age * 2, -0.5)
      bouffee.scale.setScalar(0.5 + age * 1.1)
    }
  }

  override liberer(): void {
    super.liberer()
    this.#repere.material.dispose()
  }
}

/** Un centre-ville. La couronne de son socle montre qui sert ses clients : vous, le rival, ou personne. Le repère signale un
    ennui chez vous, et le fanion un événement, annoncé ou en cours. */
export class NoeudVille extends Noeud {
  readonly #couronne = new Group()
  readonly #repere = new Mesh(REPERE, matiere('manque'))
  readonly #drapeau = new Group()
  readonly #toile = new MeshBasicMaterial({ color: couleur('evenement') })
  readonly #surLaCarte: boolean
  #parts = ''

  /** Sur la carte, la ville est plus grosse et n'a que son nom : le reste est dans la liste. */
  constructor(ville: VueVille, neuf: boolean, surLaCarte: boolean) {
    super(ville, new Mesh(SOCLE_VILLE, matiere('socle-ville')), quartier(ville.habitants), neuf)
    this.#couronne.position.y = DESSUS + 0.02
    this.#repere.position.y = 5
    this.#repere.scale.setScalar(1.6)
    const fanion = new Mesh(FANION, this.#toile)
    fanion.position.set(1, 2.1, 0)
    this.#drapeau.add(new Mesh(MAT, matiere('porte')), fanion)
    this.#drapeau.position.set(1.4, 2.8, 0)
    this.groupe.add(this.#couronne, this.#repere, this.#drapeau)
    this.#surLaCarte = surLaCarte
    if (surLaCarte) {
      this.corps.scale.setScalar(1.2)
      this.#drapeau.scale.setScalar(1.9)
      this.#drapeau.position.y *= 1.9
      this.etiquette.fixer()
    }
  }

  montrer(ville: VueVille): void {
    const joueur = ville.parts.find((p) => p.teinte === 'joueur')?.part ?? 0
    this.etiquette.ecrire(ville.nom, this.#surLaCarte ? '' : ville.boutiques ? `${pourcent(joueur)} pour vous` : `${nombre(ville.habitants)} hab.`)
    this.#repere.visible = ville.alertes > 0
    this.#drapeau.visible = ville.evenement !== null
    const parts = ville.parts.map((p) => `${p.teinte}${p.part.toFixed(2)}`).join()
    if (parts === this.#parts) return
    this.#parts = parts
    this.#vider()
    let debut = Math.PI / 2
    const arc = (part: number, nom: string) => {
      if (part <= 0) return
      const forme = new RingGeometry(RAYON - 0.15, RAYON + 0.25, Math.max(3, Math.ceil(part * 48)), 1, debut, part * Math.PI * 2)
      this.#couronne.add(new Mesh(forme.rotateX(-Math.PI / 2), matiere(nom)))
      debut += part * Math.PI * 2
    }
    for (const p of ville.parts) arc(p.part, p.teinte)
    arc(1 - ville.parts.reduce((total, p) => total + p.part, 0), 'personne')
  }

  override animer(t: number): void { this.#repere.rotation.y = t }

  #vider(): void {
    for (const m of this.#couronne.children) (m as Mesh).geometry.dispose()
    this.#couronne.clear()
  }

  override liberer(): void {
    this.#vider()
    this.#toile.dispose()
    super.liberer()
  }
}

/** Un terrain à vendre : un socle nu, une barrière et un panneau. */
export class NoeudTerrain extends Noeud {
  constructor(terrain: VueTerrain, neuf: boolean) {
    const piquets = Array.from({ length: 6 }, (_, i) => {
      const angle = (i / 6) * Math.PI * 2
      return bloc(0.14, 0.7, 0.14, 'bois', Math.sin(angle) * 1.8, 0.35, Math.cos(angle) * 1.8)
    })
    super(terrain, new Mesh(SOCLE, matiere('socle-terrain')), [...piquets, bloc(0.16, 1.5, 0.16, 'porte'), bloc(1.6, 0.8, 0.12, 'mur', 0, 1.6, 0.05)], neuf)
  }

  montrer({ nom, prix: montant }: VueTerrain): void { this.etiquette.ecrire(sansGenre(nom), `à vendre, ${euros(montant)}`) }
}
