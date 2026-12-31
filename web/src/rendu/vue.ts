import { AmbientLight, BoxGeometry, DirectionalLight, Fog, Group, InstancedMesh, Matrix4, Mesh, PCFShadowMap, PerspectiveCamera, Raycaster, Scene, Vector2, WebGLRenderer } from 'three'
import { OrbitControls } from 'three/addons/controls/OrbitControls.js'
import type { Etat } from '../api/contrat'
import { Maquette } from './batiments'
import { couleur, matiere } from './couleurs'
import { bateau, ile } from './ile'
import { entre, lieu } from './lieux'

/** Deux charrettes par étape, pour chacune des deux maisons. */
const CHARRETTES = 8

/** La vue 3D. Elle ne connaît pas React, et ne calcule aucune règle : elle montre l'état reçu. */
export class Vue {
  readonly #rendu: WebGLRenderer
  readonly #scene = new Scene()
  readonly #camera = new PerspectiveCamera(38, 1, 1, 260)
  readonly #controles: OrbitControls
  readonly #maquettes = new Map<string, Maquette>()
  readonly #batiments = new Group()
  readonly #charrettes = new InstancedMesh(new BoxGeometry(0.5, 0.45, 0.75), matiere('bois'), CHARRETTES)
  readonly #bateau = bateau()
  readonly #matrice = new Matrix4()
  readonly #ecoute = new AbortController()
  readonly #taille: ResizeObserver
  #vitesse = 0
  #temps = 0
  #avant = 0

  constructor(toile: HTMLCanvasElement, choisir: (id: string | null) => void) {
    this.#rendu = new WebGLRenderer({ canvas: toile, antialias: true })
    this.#rendu.setPixelRatio(Math.min(devicePixelRatio, 2))
    this.#rendu.shadowMap.enabled = true
    this.#rendu.shadowMap.type = PCFShadowMap
    this.#scene.background = couleur('ciel')
    this.#scene.fog = new Fog(couleur('ciel'), 70, 150)

    const soleil = new DirectionalLight(couleur('soleil'), 2.6)
    soleil.position.set(-16, 26, 14)
    soleil.castShadow = true
    soleil.shadow.mapSize.set(2048, 2048)
    soleil.shadow.normalBias = 0.05
    Object.assign(soleil.shadow.camera, { left: -24, right: 24, top: 24, bottom: -24, near: 1, far: 70 })
    this.#charrettes.castShadow = true
    this.#charrettes.frustumCulled = false
    this.#scene.add(soleil, new AmbientLight(couleur('ambiance'), 1.5), ile(), this.#batiments, this.#charrettes, this.#bateau)

    this.#camera.position.set(0, 27, 37)
    this.#controles = new OrbitControls(this.#camera, toile)
    this.#controles.target.set(0, 0, 0.5)
    Object.assign(this.#controles, { enableDamping: true, minDistance: 14, maxDistance: 62, minPolarAngle: 0.2, maxPolarAngle: 1.35, maxTargetRadius: 14 })

    this.#suivreLesClics(toile, choisir)
    this.#taille = new ResizeObserver(() => this.#ajuster(toile))
    this.#taille.observe(toile)
    this.#ajuster(toile)
    this.#rendu.setAnimationLoop((t) => this.#dessiner(t / 1000))
  }

  montrer(etat: Etat, choisi: string | null): void {
    this.#vitesse = etat.finie ? 0 : etat.vitesse
    for (const maison of etat.maisons) {
      for (const batiment of maison.batiments) {
        let maquette = this.#maquettes.get(batiment.id)
        if (!maquette) {
          maquette = new Maquette(batiment, maison.joueur)
          this.#maquettes.set(batiment.id, maquette)
          this.#batiments.add(maquette.groupe)
        }
        maquette.montrer(batiment, batiment.id === choisi, this.#vitesse > 0 && !maison.faillite)
      }
    }
  }

  liberer(): void {
    this.#rendu.setAnimationLoop(null)
    this.#ecoute.abort()
    this.#taille.disconnect()
    this.#controles.dispose()
    for (const maquette of this.#maquettes.values()) maquette.liberer()
    this.#scene.traverse((o) => { if (o instanceof Mesh && !o.userData.batiment) o.geometry.dispose() })
    this.#charrettes.dispose()
    this.#rendu.dispose()
  }

  /** Un clic choisit, un glissement tourne la vue. */
  #suivreLesClics(toile: HTMLCanvasElement, choisir: (id: string | null) => void): void {
    const debut = new Vector2(), rayon = new Raycaster()
    const { signal } = this.#ecoute
    toile.addEventListener('pointerdown', (e) => { debut.set(e.clientX, e.clientY) }, { signal })
    toile.addEventListener('pointerup', (e) => {
      if (Math.hypot(e.clientX - debut.x, e.clientY - debut.y) > 5) return
      const cadre = toile.getBoundingClientRect()
      rayon.setFromCamera(new Vector2(((e.clientX - cadre.left) / cadre.width) * 2 - 1, 1 - ((e.clientY - cadre.top) / cadre.height) * 2), this.#camera)
      const touche = rayon.intersectObject(this.#batiments, true).find((i) => i.object.visible)
      choisir((touche?.object.userData.batiment as string | undefined) ?? null)
    }, { signal })
  }

  #ajuster(toile: HTMLCanvasElement): void {
    const { clientWidth: l, clientHeight: h } = toile
    if (!l || !h) return
    this.#rendu.setSize(l, h, false)
    this.#camera.aspect = l / h
    this.#camera.fov = l < h ? 62 : 38 // l'île tient aussi sur un écran en hauteur
    this.#camera.updateProjectionMatrix()
  }

  #dessiner(maintenant: number): void {
    const ecoule = Math.min(maintenant - this.#avant, 0.1)
    this.#avant = maintenant
    this.#temps += ecoule * Math.min(this.#vitesse, 3) // en pause, charrettes et fumée s'arrêtent
    for (const maquette of this.#maquettes.values()) maquette.animer(this.#temps)
    this.#placerCharrettes()
    this.#bateau.position.set(3 + Math.sin(maintenant * 0.12) * 1.5, -0.85 + Math.sin(maintenant) * 0.08, 17)
    this.#bateau.rotation.set(0, 1.2, Math.sin(maintenant * 0.9) * 0.04)
    this.#controles.update()
    this.#rendu.render(this.#scene, this.#camera)
  }

  #placerCharrettes(): void {
    for (let i = 0; i < CHARRETTES; i++) {
      const joueur = i % 2 === 0
      const versAtelier = i % 4 < 2
      const de = lieu(versAtelier ? 'ferme' : 'atelier', joueur)
      const a = lieu(versAtelier ? 'atelier' : 'boutique', joueur)
      const { x, z } = entre(de, a, (this.#temps * 0.12 + i / CHARRETTES) % 1)
      this.#matrice.makeRotationY(Math.atan2(a.x - de.x, a.z - de.z)).setPosition(x, 0.3, z)
      this.#charrettes.setMatrixAt(i, this.#matrice)
    }
    this.#charrettes.instanceMatrix.needsUpdate = true
  }
}
