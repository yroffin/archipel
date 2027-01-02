import { AmbientLight, CanvasTexture, CylinderGeometry, DirectionalLight, DoubleSide, ExtrudeGeometry, Group, InstancedMesh, type Material, Matrix4, Mesh, MeshBasicMaterial, MeshLambertMaterial, MeshPhongMaterial, type Object3D, PCFShadowMap, PerspectiveCamera, PlaneGeometry, QuadraticBezierCurve3, Raycaster, Scene, ShadowMaterial, Shape, SphereGeometry, SRGBColorSpace, TorusGeometry, TubeGeometry, Vector2, Vector3, WebGLRenderer } from 'three'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js'
import type { VueFicheProduit } from '../api/contrat'
import { couleur } from './couleurs'
import { type Aspect, maquette } from './maquettes'
import { type Boite, descendre, ecarter, seTouchent } from './placement'
import { chaine, GRADINS, RANGS, type Place, type Places } from './rangement'

/** Ce que la page prête à la vitrine. Les noms y sont déjà, avec `data-ancre` ; les quantités aussi, avec `data-lien`. */
export interface Cadre {
  /** Où mettre la toile : la vitrine crée la sienne, et la retire. */
  readonly scene: HTMLElement
  readonly etiquettes: HTMLElement
  /** La partie de l'écran qu'aucun panneau ne couvre. */
  readonly libre: HTMLElement
}

/** La clé d'un lien, la même dans la page et dans la scène. */
export const cleLien = (de: string, a: string) => `${de} ${a}`

const PAS = 4.4, PROFOND = 7, MARCHE = 2.2
const ENTRE_RANGS = 5.5 // d'un rang au suivant, sur un gradin qui en a plusieurs
const DEGAGE = 7 // en plus, derrière le premier de trois rangs : les noms du deuxième passent entre leurs maquettes
const RAYON = 1.5, DESSUS = 0.35
const SOMMET = 2.9 // le haut des plus grandes maquettes, au-dessus de leur gradin
const AVANCEE = 1.3 // le premier gradin dépasse : les noms de ses produits ne cachent pas le sien
const LARGE_MIN = 11 // de quoi écrire le nom d'un gradin qui n'a qu'un produit
const MARGE = 4.2 // du dernier produit au bord de son gradin
/** D'où l'on regarde en arrivant : un peu de gauche, et d'assez haut pour voir chaque gradin. */
const REGARD = new Vector3().setFromSphericalCoords(1, 0.92, -0.05)

/** Où une quantité peut se mettre le long de son lien, de la meilleure place à la moins bonne : au tiers, puis de plus en plus loin. */
const ENDROITS = Array.from({ length: 19 }, (_, i) => (i + 1) / 20).sort((a, b) => Math.abs(a - 0.35) - Math.abs(b - 0.35))

interface Nom extends Boite { readonly element: HTMLElement; readonly point: Vector3 }
/** `cote` est le côté du lien qu'elle préfère : -1 à gauche, 1 à droite. */
interface Quantite extends Boite { readonly element: HTMLElement; readonly points: readonly Vector3[]; readonly cote: number }
interface Trait { readonly de: string; readonly a: string; readonly courbe: QuadraticBezierCurve3 }

/** Le catalogue en trois gradins. Elle ne connaît pas React, et ne redessine que ce qui bouge. */
export class Vitrine {
  readonly #rendu: WebGLRenderer
  readonly #toile = document.createElement('canvas')
  readonly #scene = new Scene()
  readonly #camera = new PerspectiveCamera(30, 1, 1, 600)
  readonly #controles: OrbitControls
  readonly #soleil = new DirectionalLight(couleur('soleil'), 2.3)
  readonly #matieres = new Map<string, Material>()
  readonly #produits = new Group()
  readonly #liens = new Group()
  readonly #socles = new Map<string, Mesh>()
  readonly #anneaux = new Map<string, Mesh>()
  readonly #traits: Trait[] = []
  readonly #noms: readonly Nom[][] = Array.from({ length: GRADINS.length * RANGS }, () => []) // rang par rang : les noms d'une même rangée s'écartent entre eux
  readonly #quantites: Quantite[] = []
  readonly #coins: Vector3[] = []
  readonly #centre = new Vector3()
  readonly #places: Places
  /** Le bord avant de chaque gradin, puis le fond du dernier. */
  readonly #bords: readonly number[]
  /** La rangée du fond de la vitrine, si son gradin en a plusieurs : ses noms passent au-dessus d'elle, pour ne pas cacher celle de devant. */
  readonly #auDessus: number
  #rogne = 1
  readonly #point = new Vector3()
  readonly #ecart = new Vector2()
  readonly #ecoute = new AbortController()
  readonly #taille: ResizeObserver
  readonly #textes = new ResizeObserver(() => { this.#sale = true }) // la police arrive après la page, et change la largeur des noms
  readonly #cadre: Cadre
  readonly #catalogue: readonly VueFicheProduit[]
  #montre = ''
  #sale = true
  #enMain = false // le joueur a tourné ou zoomé : on ne recadre plus à sa place

  constructor(cadre: Cadre, catalogue: readonly VueFicheProduit[], places: Places, choisir: (id: string | null) => void) {
    this.#cadre = cadre
    this.#catalogue = catalogue
    this.#places = places
    this.#bords = bords(places)
    const fond = dernierRang(places, GRADINS.length - 1)
    this.#auDessus = fond ? rangee({ gradin: GRADINS.length - 1, rang: fond }) : -1
    cadre.scene.append(this.#toile)
    this.#rendu = new WebGLRenderer({ canvas: this.#toile, antialias: true, alpha: true })
    this.#rendu.setPixelRatio(Math.min(devicePixelRatio, 2))
    this.#rendu.shadowMap.enabled = true
    this.#rendu.shadowMap.type = PCFShadowMap
    this.#rendu.shadowMap.autoUpdate = false // rien ne bouge : l'ombre se recalcule quand la chaîne choisie change

    const demi = Math.max(LARGE_MIN, ...[...places.values()].map((p) => Math.abs(p.x) * PAS + MARGE))
    this.#rogne = (demi - MARGE + 2) / demi
    this.#batir(demi)
    this.#eclairer(demi)
    for (const p of catalogue) this.#poser(p)
    for (const rangee of this.#noms) rangee.sort((a, b) => a.point.x - b.point.x)
    this.#relier()
    this.#scene.add(this.#produits, this.#liens)

    this.#controles = new OrbitControls(this.#camera, this.#toile)
    Object.assign(this.#controles, { enableDamping: true, minPolarAngle: 0.15, maxPolarAngle: 1.35, minAzimuthAngle: -1.25, maxAzimuthAngle: 1.25 }) // jamais sous les gradins, ni derrière
    this.#controles.addEventListener('change', () => { this.#sale = true })
    this.#controles.addEventListener('start', () => { this.#enMain = true })
    this.#suivre(choisir)
    this.#taille = new ResizeObserver(() => this.#ajuster())
    for (const e of [cadre.scene, cadre.libre]) this.#taille.observe(e)
    for (const { element } of [...this.#noms.flat(), ...this.#quantites]) this.#textes.observe(element)
    this.#ajuster()
    this.#rendu.setAnimationLoop(() => this.#dessiner())
  }

  /** Colore ce que le joueur produit, et éclaire la chaîne choisie. Ne fait rien si rien n'a changé. */
  montrer(fabriques: readonly string[], choisi: string | null): void {
    const montre = JSON.stringify([fabriques, choisi])
    if (montre === this.#montre) return
    this.#montre = montre
    const eclaires = choisi ? chaine(this.#catalogue, choisi) : new Set<string>()
    for (const [id, socle] of this.#socles) socle.material = this.#matiere(fabriques.includes(id) ? 'socle-joueur' : 'socle-libre', 'facettes')
    for (const [id, anneau] of this.#anneaux) anneau.visible = eclaires.has(id)
    this.#tracer(eclaires)
    this.#rendu.shadowMap.needsUpdate = true
    this.#sale = true
  }

  liberer(): void {
    this.#rendu.setAnimationLoop(null)
    this.#ecoute.abort()
    this.#taille.disconnect()
    this.#textes.disconnect()
    this.#controles.dispose()
    vider(this.#scene)
    for (const m of this.#matieres.values()) m.dispose()
    this.#soleil.dispose()
    this.#rendu.dispose()
    this.#rendu.forceContextLoss() // un navigateur n'en garde qu'une quinzaine : rendre celui-ci tout de suite
    this.#toile.remove()
  }

  /** Une matière par couleur et par aspect. Elles ne servent qu'à cette vitrine, et partent avec elle. */
  readonly #matiere = (nom: string, aspect: Aspect = 'mat'): Material => {
    const cle = `${nom} ${aspect}`
    let m = this.#matieres.get(cle)
    if (!m) {
      const color = couleur(nom)
      m = aspect === 'brillant' ? new MeshPhongMaterial({ color, specular: couleur('reflet'), shininess: 60 })
        : aspect === 'verre' ? new MeshPhongMaterial({ color, specular: couleur('soleil'), shininess: 90, transparent: true, opacity: 0.45, side: DoubleSide, depthWrite: false })
          : new MeshLambertMaterial({ color, flatShading: aspect === 'facettes', side: DoubleSide })
      this.#matieres.set(cle, m)
    }
    return m
  }

  /** Les trois marches, et leur nom sur la face avant. */
  #batir(demi: number): void {
    for (const [g, nom] of GRADINS.entries()) {
      const haut = g * MARCHE, bas = -1, rond = 1, devant = this.#bords[g]!, l = demi, p = (devant - this.#bords[g + 1]!) / 2
      const plan = new Shape().moveTo(-l + rond, -p).lineTo(l - rond, -p).quadraticCurveTo(l, -p, l, -p + rond).lineTo(l, p - rond).quadraticCurveTo(l, p, l - rond, p).lineTo(-l + rond, p).quadraticCurveTo(-l, p, -l, p - rond).lineTo(-l, -p + rond).quadraticCurveTo(-l, -p, -l + rond, -p)
      const b = 0.12
      const marche = new Mesh(new ExtrudeGeometry(plan, { depth: haut - bas - 2 * b, bevelSize: b, bevelThickness: b, bevelOffset: -b, bevelSegments: 3, curveSegments: 10 }).rotateX(-Math.PI / 2), this.#matiere(g ? 'gradin' : 'gradin-sol'))
      marche.position.set(0, bas + b, devant - p)
      marche.castShadow = marche.receiveShadow = true
      this.#scene.add(marche, this.#graver(nom, -l + rond, haut - (g ? MARCHE : 1) / 2, devant + 0.02))
      for (const x of [-l, l]) this.#coins.push(new Vector3(x, haut, devant), new Vector3(x, bas, devant), new Vector3(x, haut, devant - 2 * p))
    }
    this.#coins.push(...[-1, 1].map((c) => new Vector3(c * (demi - MARGE), 2 * MARCHE + SOMMET, this.#bords[3]! + PROFOND / 2))) // le haut des maquettes du fond, toujours en dernier
    const sol = new Mesh(new PlaneGeometry(demi * 6, demi * 6).rotateX(-Math.PI / 2), new ShadowMaterial({ opacity: 0.12 }))
    this.#matieres.set('sol', sol.material)
    sol.position.y = -1
    sol.receiveShadow = true
    this.#scene.add(sol)
    this.#centre.set(0, MARCHE, (this.#bords[0]! - AVANCEE + this.#bords[3]!) / 2)
  }

  /** Un nom écrit sur une marche, qui commence à `x`. */
  #graver(nom: string, x: number, y: number, z: number): Mesh {
    const toile = document.createElement('canvas'), haut = 96
    const c = toile.getContext('2d')!, police = `650 64px ${getComputedStyle(document.documentElement).getPropertyValue('--police')}`
    c.font = police
    toile.width = Math.ceil(c.measureText(nom).width) + 8
    toile.height = haut
    c.font = police // changer la taille de la toile remet tout à zéro
    c.textBaseline = 'middle'
    c.fillStyle = couleur('discret').getStyle()
    c.fillText(nom, 4, haut / 2)
    const image = new CanvasTexture(toile)
    image.colorSpace = SRGBColorSpace
    image.anisotropy = 8
    const taille = 0.85, long = taille * toile.width / haut
    const gravure = new Mesh(new PlaneGeometry(long, taille), new MeshBasicMaterial({ map: image, transparent: true }))
    this.#matieres.set(`nom ${nom}`, gravure.material)
    gravure.position.set(x + long / 2, y, z)
    return gravure
  }

  #eclairer(demi: number): void {
    const { x, z } = this.#centre, portee = demi + 4
    this.#soleil.position.set(x - demi * 0.7, demi * 1.9, z + demi * 1.1)
    this.#soleil.target.position.set(x, 0, z)
    this.#soleil.castShadow = true
    this.#soleil.shadow.mapSize.set(4096, 4096)
    this.#soleil.shadow.normalBias = 0.05
    Object.assign(this.#soleil.shadow, { radius: 3, intensity: 0.6 })
    Object.assign(this.#soleil.shadow.camera, { left: -portee, right: portee, top: portee, bottom: -portee, near: 1, far: demi * 6 })
    this.#scene.add(this.#soleil, this.#soleil.target, new AmbientLight(couleur('ambiance'), 1.9))
  }

  #poser({ id }: VueFicheProduit): void {
    const groupe = new Group(), { x, y, z } = this.#pied(id)
    groupe.position.set(x, y, z)
    groupe.userData.produit = id
    const socle = new Mesh(new CylinderGeometry(RAYON, RAYON + 0.15, DESSUS, 6).rotateY(0.25), this.#matiere('socle-libre', 'facettes'))
    socle.position.y = DESSUS / 2
    socle.castShadow = socle.receiveShadow = true
    const objet = maquette(id, this.#matiere)
    objet.position.y = DESSUS
    const anneau = new Mesh(new TorusGeometry(RAYON + 0.4, 0.09, 8, 56).rotateX(Math.PI / 2), this.#matiere('choisi'))
    anneau.position.y = 0.1
    anneau.visible = false
    groupe.add(socle, objet, anneau)
    this.#produits.add(groupe)
    this.#socles.set(id, socle)
    this.#anneaux.set(id, anneau)
    const element = this.#texte('ancre', id)
    const rang = rangee(this.#places.get(id)!)
    if (element) this.#noms[rang]!.push({ element, point: rang === this.#auDessus ? new Vector3(x, y + SOMMET, z) : new Vector3(x, y, z + RAYON + 0.25), ...boite() })
  }

  /** Le milieu du dessous d'un socle. */
  #pied(id: string): Vector3 {
    const { x, gradin, rang } = this.#places.get(id)!
    return new Vector3(x * PAS, gradin * MARCHE, this.#bords[gradin]! - (gradin ? 0 : AVANCEE) - PROFOND / 2 - recul(rang, dernierRang(this.#places, gradin)))
  }

  /** Le texte que la page a préparé pour ce produit ou pour ce lien. */
  #texte(sorte: 'ancre' | 'lien', cle: string): HTMLElement | undefined {
    return [...this.#cadre.etiquettes.querySelectorAll<HTMLElement>(`[data-${sorte}]`)].find((e) => e.dataset[sorte] === cle)
  }

  /** Un arc du dos de l'ingrédient au devant de ce qu'il sert à faire. Au même bout, les liens s'écartent dans l'ordre où ils partent. */
  #relier(): void {
    const places = this.#places
    const liens = this.#catalogue.flatMap((p) => p.recette.map((i) => ({ de: i.produit, a: p.id })))
    const x = (id: string) => places.get(id)!.x
    const decalage = (freres: typeof liens, lien: typeof liens[number], autre: 'de' | 'a') => {
      const rang = freres.toSorted((a, b) => x(a[autre]) - x(b[autre])).indexOf(lien), n = freres.length
      return (rang - (n - 1) / 2) * Math.min(0.75, 2 / n)
    }
    for (const lien of liens) {
      const depart = this.#pied(lien.de), arrivee = this.#pied(lien.a)
      const long = places.get(lien.a)!.gradin - places.get(lien.de)!.gradin > 1
      depart.add(this.#point.set(decalage(liens.filter((l) => l.de === lien.de), lien, 'a'), DESSUS * 0.7, -RAYON * 0.85))
      arrivee.add(this.#point.set(decalage(liens.filter((l) => l.a === lien.a), lien, 'de'), DESSUS, RAYON * 0.85))
      const milieu = depart.clone().add(arrivee).multiplyScalar(0.5).setY(arrivee.y + (long ? 2.6 : 1.8))
      const courbe = new QuadraticBezierCurve3(depart, milieu, arrivee)
      this.#traits.push({ ...lien, courbe })
      const element = this.#texte('lien', cleLien(lien.de, lien.a))
      if (element) this.#quantites.push({ element, points: ENDROITS.map((t) => courbe.getPoint(t)), cote: x(lien.de) > x(lien.a) + 0.01 ? 1 : -1, ...boite() })
    }
  }

  /** Retrace tous les liens : ceux de la chaîne choisie sont plus gros, et dorés. */
  #tracer(eclaires: ReadonlySet<string>): void {
    vider(this.#liens)
    for (const choisis of [false, true]) {
      const traits = this.#traits.filter((t) => (eclaires.has(t.de) && eclaires.has(t.a)) === choisis)
      if (!traits.length) continue
      const gros = choisis ? 0.11 : 0.055, matiere = this.#matiere(choisis ? 'choisi' : 'fil')
      const grains = new InstancedMesh(new SphereGeometry(gros * 1.9, 10, 8), matiere, traits.length * 6), ou = new Matrix4()
      for (const [i, { courbe }] of traits.entries()) {
        const tube = new Mesh(new TubeGeometry(courbe, 28, gros, 8), matiere)
        tube.castShadow = true
        this.#liens.add(tube)
        for (let k = 0; k < 6; k++) grains.setMatrixAt(i * 6 + k, ou.setPosition(courbe.getPoint(k / 5)))
      }
      this.#liens.add(grains)
    }
  }

  #suivre(choisir: (id: string | null) => void): void {
    const debut = new Vector2(), viseur = new Raycaster(), { signal } = this.#ecoute, toile = this.#toile
    toile.addEventListener('pointerdown', (e) => { debut.set(e.clientX, e.clientY) }, { signal })
    toile.addEventListener('pointerup', (e) => {
      if (Math.hypot(e.clientX - debut.x, e.clientY - debut.y) > 5) return
      const cadre = toile.getBoundingClientRect()
      viseur.setFromCamera(new Vector2(((e.clientX - cadre.left) / cadre.width) * 2 - 1, 1 - ((e.clientY - cadre.top) / cadre.height) * 2), this.#camera)
      let touche: Object3D | null = viseur.intersectObject(this.#produits, true)[0]?.object ?? null
      while (touche && !touche.userData.produit) touche = touche.parent
      choisir((touche?.userData.produit as string | undefined) ?? null)
    }, { signal })
    // Les noms couvrent la toile : la molette y zoome aussi.
    this.#cadre.etiquettes.addEventListener('wheel', (e) => {
      e.preventDefault()
      toile.dispatchEvent(new WheelEvent('wheel', e))
    }, { signal, passive: false })
    // Au clavier, on peut arriver sur un nom que le zoom a sorti de l'écran : toute la scène revient.
    this.#cadre.etiquettes.addEventListener('focusin', (e) => {
      const nom = (e.target as HTMLElement).getBoundingClientRect(), vue = toile.getBoundingClientRect()
      if (nom.left >= vue.left && nom.right <= vue.right && nom.top >= vue.top && nom.bottom <= vue.bottom) return
      this.#enMain = false
      this.#ajuster()
    }, { signal })
  }

  /** Recule juste assez pour que tout tienne dans la partie libre de l'écran, et l'y centre. */
  #ajuster(): void {
    const { clientWidth: l, clientHeight: h } = this.#cadre.scene
    if (!l || !h) return
    this.#rendu.setSize(l, h, false)
    const scene = this.#cadre.scene.getBoundingClientRect(), libre = this.#cadre.libre.getBoundingClientRect()
    if (!this.#enMain) {
      this.#camera.clearViewOffset()
      this.#camera.aspect = l / h
      this.#camera.updateProjectionMatrix()
      this.#controles.target.copy(this.#centre)
      let pres = 10, loin = 400
      for (let i = 0; i < 24; i++) {
        const recul = (pres + loin) / 2, { large, haut } = this.#emprise(recul, l, h)
        if (large > libre.width || haut > libre.height) pres = recul
        else loin = recul
      }
      this.#ecart.copy(this.#emprise(loin, l, h).milieu)
      Object.assign(this.#controles, { minDistance: loin * 0.3, maxDistance: loin * 1.5, maxTargetRadius: loin * 0.35 })
      this.#controles.cursor.copy(this.#centre)
      this.#controles.update()
    }
    const x = libre.left + libre.width / 2 - scene.left - l / 2, y = libre.top + libre.height / 2 - scene.top - h / 2
    this.#camera.setViewOffset(l, h, this.#ecart.x - x, this.#ecart.y - y, l, h)
    this.#sale = true
  }

  /** La place que prennent les gradins à l'écran, vus d'aussi loin. Le milieu se compte depuis celui de la toile. */
  #emprise(recul: number, l: number, h: number): { large: number; haut: number; milieu: Vector2 } {
    this.#camera.position.copy(this.#centre).addScaledVector(REGARD, recul)
    this.#camera.lookAt(this.#centre)
    this.#camera.updateMatrixWorld()
    const bas = new Vector2(Infinity, Infinity), haut = new Vector2(-Infinity, -Infinity), p = new Vector2()
    const serre = l < h ? this.#rogne : 1 // sur un téléphone, les bords des gradins sortent de l'écran : les noms ont plus de place
    const noms = (this.#noms[this.#auDessus] ?? []).reduce((n, { element }) => Math.max(n, element.offsetHeight), 0)
    for (const [i, { x, y, z }] of this.#coins.entries()) {
      this.#point.set(x * serre, y, z).project(this.#camera)
      p.set(this.#point.x * l / 2, -this.#point.y * h / 2 - (i < this.#coins.length - 2 ? 0 : noms))
      bas.min(p)
      haut.max(p)
    }
    return { large: haut.x - bas.x, haut: haut.y - bas.y, milieu: bas.add(haut).multiplyScalar(0.5).clone() }
  }

  /** Appelée à chaque image : ne dessine, et ne déplace les noms, que si quelque chose a bougé. */
  #dessiner(): void {
    this.#controles.update()
    if (!this.#sale) return
    this.#sale = false
    this.#rendu.render(this.#scene, this.#camera)
    for (const rangee of this.#noms) {
      for (const nom of rangee) {
        mesurer(nom)
        this.#viser(nom.point)
        nom.voulu = this.#point.x
        nom.y = this.#point.y + (rangee === this.#noms[this.#auDessus] ? -1 : 1) * nom.haut / 2
      }
      ecarter(rangee)
    }
    descendre(this.#noms)
    for (const q of this.#quantites) if (!q.element.hidden) q.element.style.visibility = this.#caser(q) ? '' : 'hidden'
    for (const rangee of this.#noms) for (const nom of rangee) deplacer(nom)
    for (const q of this.#quantites) if (!q.element.hidden) deplacer(q)
  }

  /** Met dans `#point` où un point de la scène tombe sur la toile, en pixels. */
  #viser(point: Vector3): void {
    this.#point.copy(point).project(this.#camera)
    this.#point.x = (this.#point.x + 1) * this.#toile.clientWidth / 2
    this.#point.y = (1 - this.#point.y) * this.#toile.clientHeight / 2
  }

  /** Cherche le long du lien une place où la quantité ne touche ni un nom ni une autre quantité. Sans place, elle se cache : la fiche la donne. */
  #caser(q: Quantite): boolean {
    mesurer(q)
    for (const point of q.points) {
      this.#viser(point)
      q.y = this.#point.y
      for (let cote = q.cote, essai = 0; essai < 2; essai++, cote = -cote) {
        q.x = this.#point.x + cote * q.large * 0.75
        if (this.#estLibre(q)) return true
      }
    }
    return false
  }

  #estLibre(q: Quantite): boolean {
    for (const rangee of this.#noms) for (const nom of rangee) if (seTouchent(q, nom)) return false
    for (const autre of this.#quantites) {
      if (autre === q) return true // les suivantes ne sont pas encore posées
      if (!autre.element.hidden && autre.element.style.visibility !== 'hidden' && seTouchent(q, autre)) return false
    }
    return true
  }
}

const boite = (): Boite => ({ x: 0, y: 0, large: 0, haut: 0, voulu: 0, tete: 0 })

function mesurer(texte: Nom | Quantite): void {
  texte.large = texte.element.offsetWidth
  texte.haut = texte.element.offsetHeight
}

function deplacer({ element, x, y }: Nom | Quantite): void {
  element.style.transform = `translate(${x.toFixed(1)}px, ${y.toFixed(1)}px) translate(-50%, -50%)`
}

/** La rangée d'un nom, du premier plan au fond. */
const rangee = ({ gradin, rang }: Pick<Place, 'gradin' | 'rang'>) => RANGS * gradin + rang
/** Le rang du fond d'un gradin : zéro s'il n'en a qu'un. */
const dernierRang = (places: Places, gradin: number) => [...places.values()].reduce<Place['rang']>((n, p) => p.gradin === gradin && p.rang > n ? p.rang : n, 0)

/** De combien un rang recule derrière le premier, sur un gradin dont le rang du fond est celui-là. */
const recul = (rang: number, fond: number) => rang * ENTRE_RANGS + (rang && fond > 1 ? DEGAGE : 0)

/** Où commence chaque gradin, du premier plan au fond. Celui qui a plusieurs rangs est plus profond. */
function bords(places: Places): number[] {
  const tous = [PROFOND / 2 + AVANCEE]
  for (const g of GRADINS.keys()) {
    const fond = dernierRang(places, g)
    tous.push(tous[g]! - PROFOND - (g ? 0 : AVANCEE) - recul(fond, fond))
  }
  return tous
}

/** Libère tout ce qu'un groupe contient, et le vide. Les matières sont à la vitrine. */
function vider(groupe: Object3D): void {
  groupe.traverse((o) => {
    if (!(o instanceof Mesh)) return
    o.geometry.dispose()
    if (o instanceof InstancedMesh) o.dispose()
    if (o.material instanceof MeshBasicMaterial) o.material.map?.dispose()
  })
  groupe.clear()
}
