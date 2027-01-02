import { BoxGeometry, type BufferGeometry, ConeGeometry, CylinderGeometry, ExtrudeGeometry, Group, IcosahedronGeometry, Mesh, MeshBasicMaterial, OctahedronGeometry, RingGeometry, Shape, TorusGeometry, Vector2 } from 'three'
import type { Genre, Teinte, VueBatiment, VuePlace, VueTerrain, VueVille } from '../api/contrat'
import { euros, nombre, pourcent, zones } from '../textes'
import { couleur, matiere } from './couleurs'
import { Etiquette } from './etiquette'
import { fondre, PEINTE } from './fondre'
import { garnir, type Pose, SOMMET, type Toit } from './toits'

function piece(geometrie: BufferGeometry, nom: string, x: number, y: number, z: number): Mesh {
  const m = new Mesh(geometrie, matiere(nom))
  m.position.set(x, y, z)
  m.castShadow = m.receiveShadow = true
  return m
}
const bloc = (l: number, h: number, p: number, nom: string, x = 0, y = h / 2, z = 0) => piece(new BoxGeometry(l, h, p), nom, x, y, z)
/** Un profil étiré en profondeur, autour de z = 0. */
function profil(points: readonly (readonly [number, number])[], profond: number, nom: string, x: number, y: number, z: number): Mesh {
  const forme = new Shape(points.map(([px, py]) => new Vector2(px, py)))
  return piece(new ExtrudeGeometry(forme, { depth: profond, bevelEnabled: false }).translate(0, 0, -profond / 2), nom, x, y, z)
}

/** Un des quatre pieds d'un chevalement, penché vers le haut. */
function pied(x: number, z: number): Mesh {
  const jambe = bloc(0.16, 2.8, 0.16, 'bois', -0.9 + x * 0.68, 1.4, -0.6 + z * 0.68)
  jambe.rotation.set(-z * 0.19, 0, x * 0.19)
  return jambe
}

/** Une bande du store d'une boutique, en pente vers la rue. */
function bande(i: number, nom: string): Mesh {
  const b = bloc(0.4, 0.08, 1, nom, (i - 3) * 0.4, 1.32, 1.3)
  b.rotation.x = 0.42
  return b
}

type Batiment = Exclude<Genre, 'ville' | 'libre'>

/** Chaque genre a sa silhouette, qui se reconnaît de loin, et un endroit plat où poser ce qu'il fait ou vend. */
const formes: Record<Batiment, (toiture: string) => Mesh[]> = {
  // Une grange au toit brisé, et son silo.
  ferme: (t) => [bloc(2.5, 1.2, 2.3, 'bois', -0.4), profil([[-1.5, 0], [1.5, 0], [1.3, 0.65], [0.95, 0.95], [-0.95, 0.95], [-1.3, 0.65]], 2.6, t, -0.4, 1.2, 0),
    bloc(0.9, 0.95, 0.1, 'porte', -0.4, 0.48, 1.17), piece(new CylinderGeometry(0.52, 0.52, 2.9, 12), 'mur', 1.6, 1.45, -0.4), piece(new ConeGeometry(0.64, 0.7, 12), t, 1.6, 3.25, -0.4)],
  // Un chevalement au bord d'un trou, et le hangar où l'on range ce qui en sort.
  extraction: (t) => [piece(new CylinderGeometry(0.95, 0.95, 0.1, 8), 'porte', -0.9, 0.06, -0.6), piece(new TorusGeometry(1, 0.15, 5, 8).rotateX(Math.PI / 2), 'roche', -0.9, 0.1, -0.6),
    ...[[-1, -1], [-1, 1], [1, -1], [1, 1]].map(([x, z]) => pied(x!, z!)), bloc(1, 0.16, 1, 'bois', -0.9, 2.75, -0.6),
    piece(new CylinderGeometry(0.62, 0.62, 0.18, 14).rotateX(Math.PI / 2), t, -0.9, 3.35, -0.6), bloc(0.06, 2.6, 0.06, 'roche', -0.9, 1.4, -0.6),
    bloc(1.8, 0.95, 1.6, 'mur', 0.8, 0.48, 0.55), bloc(2, 0.18, 1.8, t, 0.8, 1.04, 0.55), bloc(0.8, 0.7, 0.1, 'porte', 0.8, 0.35, 1.36),
    piece(new ConeGeometry(0.6, 0.7, 7), 'deblai', -0.85, 0.35, 1.2)],
  // Une halle à trois dents, sa haute cheminée, et un quai couvert devant.
  atelier: (t) => [bloc(3.3, 1.6, 1.4, 'mur', 0, 0.8, -1),
    ...[-1.65, -0.55, 0.55].flatMap((x) => [profil([[0, 0], [1.1, 0], [0, 0.85]], 1.5, t, x, 1.6, -1), bloc(0.06, 0.6, 1.2, 'vitre', x - 0.02, 2, -1)]),
    piece(new CylinderGeometry(0.2, 0.3, 4.4, 10), 'roche', 1.3, 2.2, -1.4), piece(new CylinderGeometry(0.26, 0.26, 0.3, 10), t, 1.3, 4.3, -1.4),
    bloc(2.6, 1, 1.9, 'mur', 0, 0.5, 0.6), bloc(2.8, 0.18, 2, t, 0, 1.09, 0.7), bloc(0.7, 0.8, 0.1, 'porte', -0.7, 0.4, 1.56), bloc(1, 0.45, 0.1, 'vitre', 0.5, 0.6, 1.56)],
  // Un toit plat, un store rayé et un étal.
  boutique: (t) => [bloc(2.8, 1.6, 2.2, 'mur', 0, 0.8, -0.3), bloc(3, 0.2, 2.7, t, 0, 1.7, -0.3), ...Array.from({ length: 7 }, (_, i) => bande(i, i % 2 ? 'mur' : t)),
    bloc(1.2, 0.8, 0.1, 'vitre', -0.4, 0.75, 0.81), bloc(0.6, 1.1, 0.1, 'porte', 0.85, 0.55, 0.81), bloc(1.6, 0.4, 0.5, 'bois', -0.4, 0.2, 1.6),
    ...['fruit', 'epi', 'vigne'].map((nom, i) => bloc(0.44, 0.18, 0.4, nom, -0.9 + i * 0.5, 0.48, 1.6))],
}

const TOITS: Record<Batiment, Toit> = {
  ferme: { x: -0.4, y: 2.15, z: 0, taille: 0.85 },
  extraction: { x: 0.8, y: 1.13, z: 0.55, taille: 0.7 },
  atelier: { x: 0, y: 1.18, z: 0.7, taille: 0.78 },
  boutique: { x: 0, y: 1.8, z: -0.3, taille: 0.9 },
}
/** Sa matière, au sol d'un gisement à vendre. */
const AU_SOL: Toit = { x: 0, y: 0, z: 0, taille: 1.15 }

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

/** Deux prix se lisent encore sous un nom ; au-delà, la fiche les donne. */
const affiche = (rayons: VueBatiment['rayons']) => rayons.length > 2 ? `${rayons.length} produits` : rayons.map((r) => euros(r.prix)).join(' · ')

const RAYON = 2.3
/** Un socle à `cotes` côtés, l'un d'eux face au joueur. */
const socle = (cotes: number, rayon = RAYON) => new CylinderGeometry(rayon, rayon + 0.15, 0.4, cotes).rotateY(Math.PI / cotes)
/** Le socle dit aussi le genre. Un terrain montre déjà celui de ce qu'on peut y construire, et un terrain libre, aucun des quatre. */
const SOCLES: Record<Exclude<Genre, 'ville'>, BufferGeometry> = { ferme: socle(48), extraction: socle(8), atelier: socle(6), boutique: socle(4, 2.75), libre: socle(3, 2.75) }
const SOCLE_VILLE = new CylinderGeometry(RAYON + 0.3, RAYON + 0.45, 0.4, 48)
const REPERE = new OctahedronGeometry(0.34)
const MAT = new CylinderGeometry(0.1, 0.1, 5.6, 5)
const FANION = new ConeGeometry(0.75, 2, 4).rotateZ(-Math.PI / 2).scale(1, 1, 0.2)
/** Ce qui se vise à la place des produits : leurs formes ont trop de facettes pour chercher dedans à chaque mouvement de la souris. */
const CIBLE = new BoxGeometry(1, 1, 1).translate(0, 0.5, 0)
const BOUFFEE = new IcosahedronGeometry(0.3, 0)
const DESSUS = 0.2
/** La durée d'une apparition, en secondes. */
const NAISSANCE = 0.7

/** Ce que tous les nœuds du graphe ont en commun : un socle, une forme, une étiquette et l'anneau du choix. */
abstract class Noeud {
  readonly id: string
  readonly groupe = new Group()
  protected readonly corps = new Group()
  protected readonly etiquette = new Etiquette()
  readonly #cible = new Mesh(CIBLE, PEINTE)
  /** Ce que la vue pose sur lui. */
  poses: readonly Pose[] = []
  readonly #anneau = new Mesh(new RingGeometry(RAYON + 0.75, RAYON + 1, 48).rotateX(-Math.PI / 2), new MeshBasicMaterial({ color: couleur('choisi') }))

  #age: number

  /** Un nœud neuf grandit sous les yeux du joueur ; ceux du début sont déjà là. */
  constructor({ id, x, z }: { id: string; x: number; z: number }, socle: Mesh, pieces: Mesh[], neuf: boolean) {
    this.id = id
    this.#age = neuf ? 0 : NAISSANCE
    this.groupe.position.set(x, 0, z)
    socle.castShadow = socle.receiveShadow = true
    this.corps.position.y = DESSUS
    if (pieces.length) this.corps.add(batir(pieces))
    this.#cible.visible = false // rien à dessiner, et un rayon la trouve quand même
    this.etiquette.sprite.position.set(0, 0.4, RAYON + 1)
    this.#anneau.position.y = 0.02
    this.groupe.add(socle, this.corps, this.etiquette.sprite, this.#anneau)
    this.groupe.userData.noeud = id
  }

  choisir(choisi: boolean): void { this.#anneau.visible = choisi }

  /** Pose ces produits sur le nœud, et rend la hauteur où ils s'arrêtent. */
  protected garnir(toit: Toit, produits: readonly string[]): number {
    this.poses = garnir(this.corps, toit, produits)
    const haut = this.poses.length ? SOMMET * this.poses[0]!.place.elements[0]! : 0
    if (!this.#cible.parent) this.corps.add(this.#cible)
    this.#cible.position.set(toit.x, toit.y, toit.z)
    this.#cible.scale.set(2.2, Math.max(0.01, haut), 2.2)
    return DESSUS + (toit.y + haut) * this.corps.scale.y
  }

  get grandit(): boolean { return this.#age <= NAISSANCE }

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
    this.corps.traverse((o) => { if (o instanceof Mesh && o.geometry !== BOUFFEE && o.geometry !== CIBLE) o.geometry.dispose() })
    this.#anneau.geometry.dispose()
    this.#anneau.material.dispose()
    this.etiquette.liberer()
  }
}

/** Une seule forme pour toutes les pièces d'un nœud. */
function batir(pieces: Mesh[]): Mesh {
  const corps = new Mesh(fondre(new Group().add(...pieces)), PEINTE)
  for (const { geometry } of pieces) geometry.dispose()
  corps.castShadow = corps.receiveShadow = true
  return corps
}

/** Une ferme, une extraction, un atelier ou une boutique. */
export class NoeudBatiment extends Noeud {
  readonly #repere = new Mesh(REPERE, new MeshBasicMaterial())
  readonly #fumee: Mesh[] = []
  readonly #genre: Batiment
  readonly #aNous: boolean
  #sommet = 0
  #actif = false

  constructor(batiment: VueBatiment, teinte: Teinte, neuf: boolean) {
    const genre = batiment.genre as Batiment
    super(batiment, new Mesh(SOCLES[genre], matiere(`socle-${teinte}`)), formes[genre](teinte), neuf)
    this.#genre = genre
    this.#aNous = teinte === 'joueur'
    this.groupe.add(this.#repere)
    if (genre === 'atelier') {
      for (let i = 0; i < 4; i++) this.#fumee.push(new Mesh(BOUFFEE, matiere('fumee')))
      this.corps.add(...this.#fumee)
    }
  }

  /** Trop de noms se gênent : celui d'un concurrent ne se montre que si on le survole ou si on le choisit. */
  nommer(regarde: boolean): void { this.etiquette.sprite.visible = this.#aNous || regarde }

  montrer({ nom, niveau, produits, details, rayons }: VueBatiment, enMarche: boolean): void {
    this.corps.scale.setScalar(0.72 + 0.07 * niveau)
    this.#sommet = this.garnir(TOITS[this.#genre], produits)
    this.#repere.visible = details !== null
    if (details) this.#repere.material.color.copy(couleur(details.etat))
    this.#actif = enMarche && (details === null || details.fait > 0)
    this.etiquette.ecrire(nom, rayons.length ? affiche(rayons) : details ? `${nombre(details.fait)} / ${nombre(details.capacite)}` : `niveau ${niveau}`)
  }

  override animer(t: number): void {
    this.#repere.position.y = this.#sommet + 0.7 + Math.sin(t * 2) * 0.12
    this.#repere.rotation.y = t
    for (let i = 0; i < this.#fumee.length; i++) {
      const bouffee = this.#fumee[i]!
      const age = (t * 0.35 + i / this.#fumee.length) % 1
      bouffee.visible = this.#actif
      bouffee.position.set(1.3 + age * 0.7, 4.6 + age * 2, -1.4)
      bouffee.scale.setScalar(0.5 + age * 1.1)
    }
  }

  override liberer(): void {
    super.liberer()
    this.#repere.material.dispose()
  }
}

/** Un bâtiment que le joueur s'apprête à poser. Son anneau est vert si la place est bonne, rouge sinon. */
export class NoeudAPoser extends NoeudBatiment {
  readonly anneau = new Mesh(new RingGeometry(RAYON + 0.5, RAYON + 1.05, 48).rotateX(-Math.PI / 2), new MeshBasicMaterial())

  constructor(genre: Genre, produits: readonly string[]) {
    const vue: VueBatiment = { id: '', nom: '', x: 0, z: 0, genre, produit: '', produits, niveau: 1, details: null, rayons: [] }
    super(vue, 'joueur', false)
    this.montrer(vue, false)
    this.choisir(false)
    this.anneau.position.y = 0.03
    this.groupe.add(this.anneau)
    this.juger(null)
  }

  /** Sans verdict, l'anneau n'est ni vert ni rouge. La raison entière s'écrit dans la page : elle est trop longue pour une étiquette. */
  juger(verdict: VuePlace | null): void {
    this.anneau.material.color.copy(couleur(!verdict ? 'arret' : verdict.refus ? 'manque' : 'marche'))
    this.etiquette.ecrire(!verdict ? ' ' : verdict.refus ? 'Pas ici' : euros(verdict.prix), verdict?.zone ? zones[verdict.zone] : ' ')
  }

  override liberer(): void {
    super.liberer()
    this.anneau.geometry.dispose()
    this.anneau.material.dispose()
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

/** Un terrain à vendre : un socle nu, une barrière et un panneau. Un gisement montre plutôt sa matière, posée au sol. */
export class NoeudTerrain extends Noeud {
  constructor(terrain: VueTerrain, neuf: boolean) {
    const gisement = terrain.genre === 'extraction'
    super(terrain, new Mesh(SOCLES[terrain.genre as keyof typeof SOCLES], matiere('socle-terrain')), gisement ? [] : cloture(), neuf)
    if (gisement) this.garnir(AU_SOL, terrain.usages.map((u) => u.produit))
  }

  montrer({ nom, prix: montant }: VueTerrain): void { this.etiquette.ecrire(nom, `à vendre, ${euros(montant)}`) }
}

function cloture(): Mesh[] {
  const piquets = Array.from({ length: 6 }, (_, i) => {
    const angle = (i / 6) * Math.PI * 2
    return bloc(0.14, 0.7, 0.14, 'bois', Math.sin(angle) * 1.8, 0.35, Math.cos(angle) * 1.8)
  })
  return [...piquets, bloc(0.16, 1.5, 0.16, 'porte'), bloc(1.6, 0.8, 0.12, 'mur', 0, 1.6, 0.05)]
}
