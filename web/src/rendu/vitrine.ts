import { AmbientLight, CanvasTexture, CylinderGeometry, DirectionalLight, DoubleSide, ExtrudeGeometry, Group, InstancedMesh, type Material, Matrix4, Mesh, MeshBasicMaterial, MeshLambertMaterial, MeshPhongMaterial, type Object3D, PCFShadowMap, PerspectiveCamera, PlaneGeometry, QuadraticBezierCurve3, Raycaster, Scene, ShadowMaterial, Shape, SphereGeometry, SRGBColorSpace, TorusGeometry, TubeGeometry, Vector2, Vector3, WebGLRenderer } from 'three'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js'
import type { VueFicheProduit } from '../api/contrat'
import { couleur } from './couleurs'
import { type Aspect, maquette } from './maquettes'
import { chaine, GRADINS, type Places } from './rangement'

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
const RAYON = 1.5, DESSUS = 0.35
const AVANCEE = 1.3 // le premier gradin dépasse : les noms de ses produits ne cachent pas le sien
const MARGE = 5.2 // du dernier produit au bord de son gradin
/** D'où l'on regarde en arrivant : un peu de gauche, et d'assez haut pour voir chaque gradin. */
const REGARD = new Vector3().setFromSphericalCoords(1, 0.92, -0.05)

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
  readonly #ancres: { readonly element: HTMLElement; readonly point: Vector3; readonly cale: number }[] = []
  readonly #coins: Vector3[] = []
  readonly #centre = new Vector3()
  #rogne = 1
  readonly #point = new Vector3()
  readonly #ecart = new Vector2()
  readonly #ecoute = new AbortController()
  readonly #taille: ResizeObserver
  readonly #cadre: Cadre
  readonly #catalogue: readonly VueFicheProduit[]
  #montre = ''
  #sale = true
  #enMain = false // le joueur a tourné ou zoomé : on ne recadre plus à sa place

  constructor(cadre: Cadre, catalogue: readonly VueFicheProduit[], places: Places, choisir: (id: string | null) => void) {
    this.#cadre = cadre
    this.#catalogue = catalogue
    cadre.scene.append(this.#toile)
    this.#rendu = new WebGLRenderer({ canvas: this.#toile, antialias: true, alpha: true })
    this.#rendu.setPixelRatio(Math.min(devicePixelRatio, 2))
    this.#rendu.shadowMap.enabled = true
    this.#rendu.shadowMap.type = PCFShadowMap
    this.#rendu.shadowMap.autoUpdate = false // rien ne bouge : l'ombre se recalcule quand la chaîne choisie change

    const demi = Math.max(0, ...[...places.values()].map((p) => Math.abs(p.x))) * PAS + MARGE
    this.#rogne = (demi - MARGE + 2) / demi
    this.#batir(demi)
    this.#eclairer(demi)
    for (const p of catalogue) this.#poser(p, places)
    this.#relier(places)
    this.#scene.add(this.#produits, this.#liens)

    this.#controles = new OrbitControls(this.#camera, this.#toile)
    Object.assign(this.#controles, { enableDamping: true, minPolarAngle: 0.15, maxPolarAngle: 1.35, minAzimuthAngle: -1.25, maxAzimuthAngle: 1.25 }) // jamais sous les gradins, ni derrière
    this.#controles.addEventListener('change', () => { this.#sale = true })
    this.#controles.addEventListener('start', () => { this.#enMain = true })
    this.#suivre(choisir)
    this.#taille = new ResizeObserver(() => this.#ajuster())
    for (const e of [cadre.scene, cadre.libre]) this.#taille.observe(e)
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
      const haut = g * MARCHE, bas = -1, rond = 1, avance = g ? 0 : AVANCEE, devant = (0.5 - g) * PROFOND + avance, l = demi, p = (PROFOND + avance) / 2
      const plan = new Shape().moveTo(-l + rond, -p).lineTo(l - rond, -p).quadraticCurveTo(l, -p, l, -p + rond).lineTo(l, p - rond).quadraticCurveTo(l, p, l - rond, p).lineTo(-l + rond, p).quadraticCurveTo(-l, p, -l, p - rond).lineTo(-l, -p + rond).quadraticCurveTo(-l, -p, -l + rond, -p)
      const b = 0.12
      const marche = new Mesh(new ExtrudeGeometry(plan, { depth: haut - bas - 2 * b, bevelSize: b, bevelThickness: b, bevelOffset: -b, bevelSegments: 3, curveSegments: 10 }).rotateX(-Math.PI / 2), this.#matiere(g ? 'gradin' : 'gradin-sol'))
      marche.position.set(0, bas + b, devant - p)
      marche.castShadow = marche.receiveShadow = true
      this.#scene.add(marche, this.#graver(nom, -l + rond, haut - (g ? MARCHE : 1) / 2, devant + 0.02))
      for (const x of [-l, l]) this.#coins.push(new Vector3(x, haut, devant), new Vector3(x, bas, devant), new Vector3(x, haut, devant - 2 * p))
    }
    this.#coins.push(...[-1, 1].map((c) => new Vector3(c * (demi - MARGE), 2 * MARCHE + 2.9, -2 * PROFOND))) // le haut des maquettes du fond
    const sol = new Mesh(new PlaneGeometry(demi * 6, demi * 6).rotateX(-Math.PI / 2), new ShadowMaterial({ opacity: 0.12 }))
    this.#matieres.set('sol', sol.material)
    sol.position.y = -1
    sol.receiveShadow = true
    this.#scene.add(sol)
    this.#centre.set(0, MARCHE, -PROFOND)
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

  #poser({ id }: VueFicheProduit, places: Places): void {
    const groupe = new Group(), { x, y, z } = pied(id, places)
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
    this.#ancrer('ancre', id, new Vector3(x, y, z + RAYON + 0.25))
  }

  /** Accroche un texte de la page à un point. `cale` est la part de sa largeur qui passe à gauche du point : au milieu, ou à côté d'un lien. */
  #ancrer(sorte: 'ancre' | 'lien', cle: string, point: Vector3, cale = 0.5): void {
    for (const element of this.#cadre.etiquettes.querySelectorAll<HTMLElement>(`[data-${sorte}]`)) if (element.dataset[sorte] === cle) this.#ancres.push({ element, point, cale })
  }

  /** Un arc du dos de l'ingrédient au devant de ce qu'il sert à faire. Au même bout, les liens s'écartent dans l'ordre où ils partent. */
  #relier(places: Places): void {
    const liens = this.#catalogue.flatMap((p) => p.recette.map((i) => ({ de: i.produit, a: p.id })))
    const x = (id: string) => places.get(id)!.x
    const decalage = (freres: typeof liens, lien: typeof liens[number], autre: 'de' | 'a') => {
      const rang = freres.toSorted((a, b) => x(a[autre]) - x(b[autre])).indexOf(lien), n = freres.length
      return (rang - (n - 1) / 2) * Math.min(0.75, 2 / n)
    }
    for (const lien of liens) {
      const depart = pied(lien.de, places), arrivee = pied(lien.a, places)
      const long = places.get(lien.a)!.gradin - places.get(lien.de)!.gradin > 1
      depart.add(this.#point.set(decalage(liens.filter((l) => l.de === lien.de), lien, 'a'), DESSUS * 0.7, -RAYON * 0.85))
      arrivee.add(this.#point.set(decalage(liens.filter((l) => l.a === lien.a), lien, 'de'), DESSUS, RAYON * 0.85))
      const milieu = depart.clone().add(arrivee).multiplyScalar(0.5).setY(arrivee.y + (long ? 2.6 : 1.8))
      const courbe = new QuadraticBezierCurve3(depart, milieu, arrivee)
      this.#traits.push({ ...lien, courbe })
      this.#ancrer('lien', cleLien(lien.de, lien.a), courbe.getPoint(0.35), x(lien.de) > x(lien.a) + 0.01 ? -0.25 : 1.25)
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
    for (const { x, y, z } of this.#coins) {
      this.#point.set(x * serre, y, z).project(this.#camera)
      p.set(this.#point.x * l / 2, -this.#point.y * h / 2)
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
    const { clientWidth: l, clientHeight: h } = this.#toile
    for (const { element, point, cale } of this.#ancres) {
      this.#point.copy(point).project(this.#camera)
      element.style.transform = `translate(${((this.#point.x + 1) * l / 2).toFixed(1)}px, ${((1 - this.#point.y) * h / 2).toFixed(1)}px) translateX(${-100 * cale}%)`
    }
  }
}

/** Le milieu du dessous d'un socle. */
function pied(id: string, places: Places): Vector3 {
  const { x, gradin } = places.get(id)!
  return new Vector3(x * PAS, gradin * MARCHE, -gradin * PROFOND)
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
