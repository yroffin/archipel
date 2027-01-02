import { AmbientLight, CircleGeometry, DirectionalLight, GridHelper, Group, Mesh, type Object3D, PCFShadowMap, PerspectiveCamera, Plane, Raycaster, Scene, Sprite, Vector2, Vector3, WebGLRenderer } from 'three'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js'
import type { Etat, VueLien, VuePlace } from '../api/contrat'
import { Chantier, type Projet } from './chantier'
import { couleur, matiere } from './couleurs'
import { Decor } from './decor'
import { Fond } from './fond'
import { Lien, type Lieu } from './lien'
import { NoeudBatiment, NoeudTerrain, NoeudVille } from './noeud'
import { plateau } from './semis'
import { Toits } from './toits'

/** La durée d'une entrée dans une ville, en secondes. */
const APPROCHE = 0.6
/** Un second toucher aussi près du bâtiment le construit : un doigt ne survole rien. */
const SOUS_LE_DOIGT = 2.5
/** Les flèches du clavier promènent le bâtiment, d'autant à la fois. */
const FLECHES: Readonly<Record<string, readonly [number, number]>> = { ArrowLeft: [-1, 0], ArrowRight: [1, 0], ArrowUp: [0, -1], ArrowDown: [0, 1] }

/** Le graphe en 3D. Il ne connaît pas React, et ne calcule aucune règle : il montre l'état reçu. */
export class Vue {
  readonly #rendu: WebGLRenderer
  readonly #scene = new Scene()
  readonly #camera = new PerspectiveCamera(38, 1, 1, 1200)
  readonly #controles: OrbitControls
  readonly #batiments = new Map<string, NoeudBatiment>()
  readonly #villes = new Map<string, NoeudVille>()
  readonly #terrains = new Map<string, NoeudTerrain>()
  readonly #liens = new Map<string, Lien>()
  readonly #toits = new Toits()
  readonly #noeuds = new Group()
  readonly #aretes = new Group()
  readonly #sol = new Mesh(new CircleGeometry(900, 64).rotateX(-Math.PI / 2), matiere('plateau'))
  readonly #grille = new GridHelper(240, 120, couleur('grille'), couleur('grille'))
  readonly #soleil = new DirectionalLight(couleur('soleil'), 2.4)
  readonly #depart = new Vector3()
  readonly #arrivee = new Vector3()
  readonly #viseur = new Raycaster()
  readonly #souris = new Vector2()
  readonly #plan = new Plane(new Vector3(0, 1, 0), 0) // le sol où l'on pose
  readonly #auSol = new Vector3()
  #surLaToile = false // la souris, et non un doigt
  #aViser = false // elle a bougé depuis la dernière image, ou la vue a bougé sous elle
  #survole: string | null = null
  #choisi: string | null = null
  readonly #ecoute = new AbortController()
  readonly #taille: ResizeObserver
  #fond: Fond | null = null
  #decor: Decor | null = null
  #chantier: Chantier | null = null
  #construit = '' // ce que le décor entoure
  #partie = ''
  #ville = ''
  #approche = 1
  #routes: { routes: readonly VueLien[]; choisi: string | null } = { routes: [], choisi: null } // celles de la carte
  #vitesse = 0
  #temps = 0
  #avant = 0

  constructor(toile: HTMLCanvasElement, choisir: (id: string | null) => void) {
    this.#rendu = new WebGLRenderer({ canvas: toile, antialias: true })
    this.#rendu.setPixelRatio(Math.min(devicePixelRatio, 2))
    this.#rendu.shadowMap.enabled = true
    this.#rendu.shadowMap.type = PCFShadowMap
    this.#scene.background = couleur('fond')

    const soleil = this.#soleil
    soleil.castShadow = true
    soleil.shadow.mapSize.set(2048, 2048)
    soleil.shadow.normalBias = 0.05
    Object.assign(soleil.shadow, { radius: 2.5, intensity: 0.7 })
    this.#sol.position.y = -0.2
    this.#sol.receiveShadow = true
    this.#grille.position.y = -0.19
    this.#scene.add(soleil, soleil.target, new AmbientLight(couleur('ambiance'), 1.6), this.#sol, this.#grille, this.#noeuds, this.#toits.groupe, this.#aretes)

    this.#controles = new OrbitControls(this.#camera, toile)
    Object.assign(this.#controles, { enableDamping: true, minPolarAngle: 0.05 })

    this.#controles.addEventListener('start', () => { this.#approche = 1 }) // la main du joueur passe devant

    this.#controles.addEventListener('change', () => { this.#aViser = true })

    this.#suivreLesClics(toile, choisir)
    this.#taille = new ResizeObserver(() => this.#ajuster(toile))
    this.#taille.observe(toile)
    this.#ajuster(toile)
    this.reprendre()
  }

  /** Une seule scène tourne à la fois : celle que l'on quitte s'arrête, et garde tout ce qu'elle montre. */
  arreter(): void { this.#rendu.setAnimationLoop(null) }

  reprendre(): void { this.#rendu.setAnimationLoop((t) => this.#dessiner(t / 1000)) }

  montrer(etat: Etat, choisi: string | null): void {
    this.#choisi = choisi
    this.#vitesse = etat.finie ? 0 : etat.vitesse
    const neuf = etat.partie === this.#partie && etat.ville === this.#ville // au premier affichage d'un plateau, rien n'apparaît : tout est là
    if (!neuf) {
      const passage = etat.partie === this.#partie
      this.#vider()
      this.#partie = etat.partie
      this.#ville = etat.ville
      this.#poserFond(etat)
      this.#cadrer(etat)
      if (passage) this.#approcher(etat.ville ? 1.9 : 0.5)
    }
    const lieux = new Map<string, Lieu>()
    const batiments = etat.maisons.flatMap((maison) => maison.batiments.map((b) => ({ b, maison })))
    accorder(this.#terrains, this.#noeuds, etat.terrains, (t) => t.id, (t) => new NoeudTerrain(t, neuf), (noeud, t) => {
      noeud.montrer(t)
      noeud.choisir(t.id === choisi)
    })
    accorder(this.#batiments, this.#noeuds, batiments, ({ b }) => `${b.id} ${b.genre}`, ({ b, maison }) => new NoeudBatiment(b, maison.teinte, neuf), (noeud, { b, maison }) => {
      lieux.set(b.id, b)
      noeud.montrer(b, this.#vitesse > 0 && !maison.faillite)
      noeud.choisir(b.id === choisi)
    })
    this.#nommer()
    this.#toits.montrer([...this.#batiments.values(), ...this.#terrains.values()].flatMap((noeud) => noeud.poses))
    accorder(this.#villes, this.#noeuds, etat.villes, (v) => v.id, (v) => new NoeudVille(v, neuf, etat.niveaux === 2 && etat.ville === ''), (noeud, v) => {
      lieux.set(v.id, v)
      noeud.montrer(v)
      noeud.choisir(v.id === choisi)
    })
    this.#asseoir()
    if (etat.niveaux === 2 && etat.ville === '') this.#relierLesVilles(etat.liens, choisi, neuf)
    else accorder(this.#liens, this.#aretes, etat.liens, (l) => `${l.de} ${l.a} ${l.produit}`, (l) => new Lien(l, lieux.get(l.de)!, lieux.get(l.a)!, neuf, false), (lien, l) => lien.montrer(l))
    this.#decorer(etat)
  }

  /** Montre les zones de la ville et le bâtiment à poser, ou les retire. Un projet qui en remplace un autre garde sa place. */
  placer(projet: Projet | null): void {
    const place = this.#chantier?.place
    const x = place?.x, z = place?.z
    if (this.#chantier) {
      this.#scene.remove(this.#chantier.groupe)
      this.#chantier.liberer()
      this.#chantier = null
    }
    if (!projet) return
    this.#survoler(null)
    this.#chantier = new Chantier(projet)
    this.#scene.add(this.#chantier.groupe) // pas avec les nœuds : il ne se choisit pas
    if (x !== undefined && z !== undefined) this.#chantier.deplacer(x, z)
  }

  /** Le verdict du serveur sur la place visée, qui donne sa couleur à l'anneau. */
  juger(verdict: VuePlace | null): void { this.#chantier?.juger(verdict) }

  /** Les noms du joueur restent, ceux des concurrents suivent la souris et le choix. */
  #nommer(): void {
    for (const noeud of this.#batiments.values()) noeud.nommer(noeud.id === this.#survole || noeud.id === this.#choisi)
  }

  /** Les routes de la carte vont d'une ville à l'autre, à la hauteur de leur sol. Ce qu'elles portent peut changer : elles restent les mêmes. */
  #relierLesVilles(routes: readonly VueLien[], choisi: string | null, neuf: boolean): void {
    this.#routes = { routes, choisi }
    const ou = (id: string) => this.#villes.get(id)!.groupe.position
    accorder(this.#liens, this.#aretes, routes, (l) => `${l.de}>${l.a}`, (l) => new Lien(l, ou(l.de), ou(l.a), neuf, true), (lien, l) => {
      lien.montrer(l)
      lien.choisir(`${l.de}>${l.a}` === choisi)
    })
  }

  /** Le relief arrive après les villes : il les soulève, et leurs routes avec elles. */
  #souleverLesRoutes(): void {
    this.#asseoir()
    accorder(this.#liens, this.#aretes, [], String, jamais, jamais)
    this.#relierLesVilles(this.#routes.routes, this.#routes.choisi, false)
  }

  /** Recule juste assez pour voir toute la map. */
  #cadrer({ fond, cadre: { x, z, rayon } }: Etat): void {
    const { clientWidth: l, clientHeight: h } = this.#rendu.domElement
    const debout = h > l
    const serre = fond.length ? 0.78 : 1 // une terre remplit moins bien son cadre qu'un graphe
    const recul = rayon * serre * (debout ? Math.max(1, 0.68 * h / Math.max(1, l)) : 1)
    const vise = debout ? z - recul * 0.45 : z + 1 // en hauteur, les panneaux couvrent le haut de l'écran
    this.#controles.target.set(x, 0, vise)
    this.#camera.position.set(x, recul * 2.45, vise + recul * 1.6)
    this.#controles.maxDistance = recul * 5
    this.#controles.cursor.set(x, 0, z)
    this.#controles.maxTargetRadius = rayon * 1.3
    this.#approche = 1
    const portee = rayon + 4 // l'ombre couvre tout le plateau
    this.#soleil.position.set(x - portee * 0.8, portee * 1.5, z + portee * 0.7)
    this.#soleil.target.position.set(x, 0, z)
    Object.assign(this.#soleil.shadow.camera, { left: -portee, right: portee, top: portee, bottom: -portee, near: 1, far: portee * 4 })
    this.#soleil.shadow.camera.updateProjectionMatrix()
  }

  /** Arrive d'en haut en entrant dans une ville, et s'en éloigne en revenant à la carte. */
  #approcher(recul: number): void {
    if (matchMedia('(prefers-reduced-motion: reduce)').matches) return
    this.#arrivee.copy(this.#camera.position)
    this.#depart.copy(this.#arrivee).sub(this.#controles.target).multiplyScalar(recul).add(this.#controles.target)
    this.#camera.position.copy(this.#depart)
    this.#approche = 0
  }

  #poserFond({ fond, relief, ville }: Etat): void {
    Object.assign(this.#controles, relief ? { minDistance: 20, maxPolarAngle: 1.25 } : { minDistance: 12, maxPolarAngle: ville ? 1.25 : 1.35 }) // au-dessus des montagnes et des collines
    this.#sol.material = matiere(fond.length ? 'mer' : 'plateau')
    this.#sol.position.y = fond.length || ville ? -0.5 : -0.2
    this.#grille.visible = fond.length === 0 && !ville
    if (!fond.length) return
    this.#fond = new Fond(fond, relief, () => this.#souleverLesRoutes())
    this.#scene.add(this.#fond.groupe)
  }

  /** Entoure les bâtiments d'une ville. Ne refait le décor que si l'on a construit quelque chose. */
  #decorer(etat: Etat): void {
    const vue = plateau(etat)
    if (!vue) return
    const construit = JSON.stringify([vue.noeuds.map(({ x, z }) => [x, z]), vue.fermes.length, etat.liens.map(({ de, a }) => [de, a])])
    if (construit === this.#construit) return
    this.#retirerDecor()
    this.#construit = construit
    this.#decor = new Decor(vue)
    this.#scene.add(this.#decor.groupe) // pas avec les nœuds : il ne se choisit pas
  }

  #retirerDecor(): void {
    this.#construit = ''
    if (!this.#decor) return
    this.#scene.remove(this.#decor.groupe)
    this.#decor.liberer()
    this.#decor = null
  }

  /** Pose chaque ville sur le sol. */
  #asseoir(): void {
    for (const { groupe: { position } } of this.#villes.values()) position.y = this.#fond?.hauteur(position.x, position.z) ?? 0
  }

  #vider(): void {
    this.#routes = { routes: [], choisi: null }
    this.#survole = null
    this.placer(null)
    this.#retirerDecor()
    if (this.#fond) {
      this.#scene.remove(this.#fond.groupe)
      this.#fond.liberer()
      this.#fond = null
    }
    accorder(this.#terrains, this.#noeuds, [], String, jamais, jamais)
    accorder(this.#batiments, this.#noeuds, [], String, jamais, jamais)
    accorder(this.#villes, this.#noeuds, [], String, jamais, jamais)
    accorder(this.#liens, this.#aretes, [], String, jamais, jamais)
  }

  liberer(): void {
    this.arreter()
    this.#ecoute.abort()
    this.#taille.disconnect()
    this.#controles.dispose()
    this.#vider()
    this.#toits.liberer()
    this.#sol.geometry.dispose()
    this.#grille.dispose()
    this.#rendu.dispose()
  }

  /** Un clic choisit, un glissement tourne la vue, et un survol montre un nom. */
  #suivreLesClics(toile: HTMLCanvasElement, choisir: (id: string | null) => void): void {
    const debut = new Vector2(), { signal } = this.#ecoute
    const suivre = (e: PointerEvent) => {
      const cadre = toile.getBoundingClientRect()
      this.#souris.set(((e.clientX - cadre.left) / cadre.width) * 2 - 1, 1 - ((e.clientY - cadre.top) / cadre.height) * 2)
    }
    toile.addEventListener('pointerdown', (e) => { debut.set(e.clientX, e.clientY) }, { signal })
    toile.addEventListener('pointerup', (e) => {
      if (Math.hypot(e.clientX - debut.x, e.clientY - debut.y) > 5) return
      suivre(e)
      if (this.#chantier) { if (e.button === 0) this.#construire(this.#chantier, e.pointerType === 'touch') }
      else choisir(this.#viser())
    }, { signal })
    toile.addEventListener('keydown', (e) => {
      const chantier = this.#chantier, pas = FLECHES[e.key]
      if (!chantier || (!pas && e.key !== 'Enter')) return
      e.preventDefault()
      if (!pas) return chantier.projet.construire()
      const { x, z } = chantier.place ?? this.#controles.target
      chantier.deplacer(x + pas[0], z + pas[1])
    }, { signal })
    toile.addEventListener('pointermove', (e) => {
      if (e.pointerType === 'touch') return // un doigt ne survole rien
      suivre(e)
      this.#surLaToile = this.#aViser = true
    }, { signal })
    toile.addEventListener('pointerleave', () => {
      this.#surLaToile = false
      this.#survoler(null)
    }, { signal })
  }

  /** Ce qui est sous la souris. Une ville passe devant ses routes, et un nom caché ne se vise pas. */
  #viser(): string | null {
    this.#viseur.setFromCamera(this.#souris, this.#camera)
    let touche: Object3D | null = (this.#viseur.intersectObject(this.#noeuds, true).find(({ object }) => !(object instanceof Sprite) || object.visible)
      ?? this.#viseur.intersectObject(this.#aretes, true).find((x) => x.object.userData.noeud))?.object ?? null
    while (touche && !touche.userData.noeud) touche = touche.parent
    return (touche?.userData.noeud as string | undefined) ?? null
  }

  /** Cherche l'endroit du sol sous la souris. Faux si elle vise le ciel. N'alloue rien. */
  #toucherLeSol(): boolean {
    this.#viseur.setFromCamera(this.#souris, this.#camera)
    return this.#viseur.ray.intersectPlane(this.#plan, this.#auSol) !== null
  }

  /** Un clic construit sous la souris. Un doigt amène d'abord le bâtiment, puis le touche pour le construire. */
  #construire(chantier: Chantier, doigt: boolean): void {
    if (!this.#toucherLeSol()) return
    const { x, z } = this.#auSol, place = chantier.place
    const dessus = place !== null && Math.hypot(x - place.x, z - place.z) < SOUS_LE_DOIGT
    if (!doigt || !dessus) chantier.deplacer(x, z)
    if (!doigt || dessus) chantier.projet.construire()
  }

  #survoler(id: string | null): void {
    if (id === this.#survole) return
    this.#survole = id
    this.#nommer()
  }

  #ajuster(toile: HTMLCanvasElement): void {
    const { clientWidth: l, clientHeight: h } = toile
    if (!l || !h) return
    this.#rendu.setSize(l, h, false)
    this.#camera.aspect = l / h
    this.#camera.fov = l < h ? 58 : 38 // le graphe tient aussi sur un écran en hauteur
    this.#camera.updateProjectionMatrix()
  }

  #dessiner(maintenant: number): void {
    const ecoule = Math.min(maintenant - this.#avant, 0.1)
    this.#avant = maintenant
    this.#temps += ecoule * Math.min(this.#vitesse, 3) // en pause, tout s'arrête
    let grandit = false
    for (const noeuds of [this.#batiments, this.#terrains]) for (const noeud of noeuds.values()) grandit ||= noeud.grandit
    for (const tous of [this.#batiments, this.#villes, this.#terrains, this.#liens]) {
      for (const objet of tous.values()) {
        objet.grandir(ecoule)
        objet.animer(this.#temps)
      }
    }
    if (grandit) this.#toits.poser()
    if (this.#approche < 1) {
      this.#approche = Math.min(1, this.#approche + ecoule / APPROCHE)
      this.#camera.position.lerpVectors(this.#depart, this.#arrivee, 1 - (1 - this.#approche) ** 3)
    }
    this.#controles.update()
    if (this.#chantier) { if (this.#aViser && this.#surLaToile && this.#toucherLeSol()) this.#chantier.deplacer(this.#auSol.x, this.#auSol.z) }
    else if (this.#aViser && this.#surLaToile && this.#batiments.size) this.#survoler(this.#viser()) // une fois par image au plus : la souris bouge plus vite
    this.#aViser = false
    this.#rendu.render(this.#scene, this.#camera)
  }
}

const jamais = (): never => { throw new Error('rien à montrer') }

/** Met les objets de la scène d'accord avec une liste : crée ce qui manque, retire ce qui n'y est plus, montre le reste. */
function accorder<T, O extends { groupe: Group; liberer(): void }>(tous: Map<string, O>, ou: Group, liste: readonly T[], cle: (t: T) => string, creer: (t: T) => O, montrer: (o: O, t: T) => void): void {
  const voulus = new Set(liste.map(cle))
  for (const [id, objet] of tous) {
    if (voulus.has(id)) continue
    ou.remove(objet.groupe)
    objet.liberer()
    tous.delete(id)
  }
  for (const t of liste) {
    let objet = tous.get(cle(t))
    if (!objet) {
      objet = creer(t)
      tous.set(cle(t), objet)
      ou.add(objet.groupe)
    }
    montrer(objet, t)
  }
}
