import { CanvasTexture, Sprite, SpriteMaterial, SRGBColorSpace } from 'three'
import { couleur } from './couleurs'

const LARGE = 512, HAUT = 150

/** Un nom et un chiffre, toujours face à la caméra. Redessinée seulement quand son texte change. */
export class Etiquette {
  readonly sprite: Sprite
  readonly #toile = document.createElement('canvas')
  readonly #image: CanvasTexture
  #ecrit = ''

  constructor() {
    this.#toile.width = LARGE
    this.#toile.height = HAUT
    this.#image = new CanvasTexture(this.#toile)
    this.#image.colorSpace = SRGBColorSpace
    this.sprite = new Sprite(new SpriteMaterial({ map: this.#image, depthTest: false, transparent: true }))
    this.sprite.scale.set(6, (6 * HAUT) / LARGE, 1)
    this.sprite.renderOrder = 2
  }

  /** Garde la même taille à l'écran, de près comme de loin : zoomer écarte les noms. Le texte pend sous son point. */
  fixer(): void {
    const large = innerHeight > innerWidth ? 0.13 : 0.085
    this.sprite.material.sizeAttenuation = false
    this.sprite.scale.set(large, (large * HAUT) / LARGE, 1)
    this.sprite.center.set(0.5, 1)
  }

  /** Un nom court s'écrit plus gros, un nom long se serre : rien n'est coupé. */
  ecrire(nom: string, detail: string): void {
    if (this.#ecrit === nom + detail) return
    this.#ecrit = nom + detail
    const c = this.#toile.getContext('2d')!
    const police = getComputedStyle(document.documentElement).getPropertyValue('--police')
    c.clearRect(0, 0, LARGE, HAUT)
    c.textAlign = 'center'
    c.textBaseline = 'middle'
    c.lineJoin = 'round'
    c.lineWidth = 12
    c.strokeStyle = couleur('halo').getStyle()
    c.fillStyle = couleur('texte').getStyle()
    for (const [texte, y, graisse, taille] of [[nom, 42, 650, 72], [detail, 114, 500, 56]] as const) {
      c.font = `${graisse} ${taille}px ${police}`
      const trop = c.measureText(texte).width / (LARGE - 16)
      if (trop > 1) c.font = `${graisse} ${Math.floor(taille / trop)}px ${police}`
      c.strokeText(texte, LARGE / 2, y)
      c.fillText(texte, LARGE / 2, y)
    }
    this.#image.needsUpdate = true
  }

  liberer(): void {
    this.#image.dispose()
    this.sprite.material.dispose()
  }
}
