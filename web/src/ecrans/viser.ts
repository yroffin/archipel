import { type KeyboardEvent, type PointerEvent, useEffect, useRef, useState } from 'react'

/** Le jour que montre un graphique : le dernier, ou celui que l'on vise en passant dessus ou avec les flèches du clavier. */
export function useViseur(nom: string, jours: readonly number[], dire: (jour: number) => string) {
  const [voulu, setVoulu] = useState<number | null>(null)
  const premier = jours[0] ?? 0, dernier = jours.at(-1) ?? 0
  const jour = voulu === null ? dernier : Math.min(dernier, Math.max(premier, voulu))
  const proche = (j: number) => jours.reduce((a, b) => Math.abs(b - j) < Math.abs(a - j) ? b : a, premier)
  const lacher = () => setVoulu(null)
  return {
    premier, dernier, jour, vise: voulu !== null,
    /** Où tombe un jour, de 0 à 1. */
    x: (j: number) => dernier === premier ? 1 : (j - premier) / (dernier - premier),
    /** Pour le cadre du graphique : on y arrive au clavier, et la phrase du jour s'entend. */
    cadre: {
      role: 'slider', tabIndex: 0, 'aria-label': `${nom} : le jour montré`, 'aria-valuemin': premier, 'aria-valuemax': dernier, 'aria-valuenow': jour, 'aria-valuetext': dire(jour), onBlur: lacher,
      onKeyDown: (e: KeyboardEvent) => {
        const rang = jours.indexOf(proche(jour))
        const vers = { ArrowLeft: jours[rang - 1], ArrowRight: jours[rang + 1], PageUp: proche(jour - 30), PageDown: proche(jour + 30), Home: premier, End: dernier }
        if (!(e.key in vers)) return
        e.preventDefault()
        setVoulu(vers[e.key as keyof typeof vers] ?? jour)
      },
    },
    /** Pour ce qui est tracé. */
    survol: {
      onPointerLeave: lacher,
      onPointerMove: (e: PointerEvent<HTMLElement>) => {
        const { left, width } = e.currentTarget.getBoundingClientRect()
        setVoulu(proche(premier + (e.clientX - left) / width * (dernier - premier)))
      },
    },
  }
}

/** La taille d'un élément à l'écran, qui suit celle de la page. */
export function useTaille() {
  const element = useRef<HTMLDivElement>(null)
  const [taille, setTaille] = useState({ large: 800, haut: 200 })
  useEffect(() => {
    if (!element.current) return
    const mesure = new ResizeObserver(([e]) => { if (e) setTaille({ large: e.contentRect.width, haut: e.contentRect.height }) })
    mesure.observe(element.current)
    return () => mesure.disconnect()
  }, [])
  return { element, ...taille }
}
