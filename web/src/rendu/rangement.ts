import type { VueFicheProduit } from '../api/contrat'

/** Les gradins, du premier plan au fond. */
export const GRADINS = ['Du sol et des champs', 'À transformer', 'En rayon'] as const

/** La place d'un produit. `x` se compte en pas entre deux produits, zéro au milieu. `rang` est 0 pour le rang de devant, puis 1 et 2 derrière lui, quand son gradin en a plusieurs. */
export interface Place { readonly x: number; readonly gradin: number; readonly rang: 0 | 1 | 2 }
export type Places = ReadonlyMap<string, Place>

type Produits = readonly VueFicheProduit[]
interface Arete { readonly de: string; readonly a: string }
type Ordres = readonly (readonly string[])[]

/** Ce qu'un gradin a de rangs, au plus. */
export const RANGS = 3
/** Un gradin se range sur deux rangs en quinconce au-delà de huit produits, sur trois au-delà de dix-huit : les noms gardent leur place. */
export const rangs = (n: number) => n > 18 ? 3 : n > 8 ? 2 : 1
const rangDe = (i: number, n: number) => i % rangs(n) as Place['rang']
/** Jusqu'où une place recule, en gradins : assez pour savoir ce qui passe devant quoi. */
const recul = (p: Place) => p.gradin + p.rang * 0.4

/** Ce qui vient du sol devant, ce qui se vend au fond, le reste entre les deux. */
const gradin = ({ recette, vente }: VueFicheProduit) => recette.length === 0 ? 0 : vente ? 2 : 1

/** Un produit et tout ce qu'il faut pour le faire, jusqu'aux matières. */
export function chaine(produits: Produits, id: string): ReadonlySet<string> {
  const connus = new Map(produits.map((p) => [p.id, p])), tous = new Set<string>()
  const suivre = (produit: string) => {
    if (tous.has(produit) || !connus.has(produit)) return
    tous.add(produit)
    for (const i of connus.get(produit)!.recette) suivre(i.produit)
  }
  suivre(id)
  return tous
}

const relier = (produits: Produits): Arete[] => produits.flatMap((p) => p.recette.map((i) => ({ de: i.produit, a: p.id })))

/** Un lien vu d'en haut : d'un point à l'autre. */
interface Trace { readonly de: Place; readonly a: Place; readonly x: number; readonly z: number; readonly dx: number; readonly dz: number }

const tracer = (aretes: readonly Arete[], places: Places): Trace[] => aretes.map((l) => {
  const de = places.get(l.de)!, a = places.get(l.a)!
  return { de, a, x: de.x, z: recul(de), dx: a.x - de.x, dz: recul(a) - recul(de) }
})

/** De quel côté d'un lien tombe un autre point. */
const cote = (t: Trace, x: number, z: number) => t.dx * (z - t.z) - t.dz * (x - t.x)

/** Combien de paires de liens se croisent. Deux liens qui partent ou arrivent au même produit ne se croisent pas. Appelée des milliers de fois : elle s'arrête dès que `assez` est atteint. */
function compter(traces: readonly Trace[], assez = Infinity): number {
  let total = 0
  for (let i = 0; i < traces.length; i++) {
    if (total >= assez) return total
    const un = traces[i]!
    for (let j = i + 1; j < traces.length; j++) {
      const deux = traces[j]!
      if (un.de === deux.de || un.a === deux.a || un.de === deux.a || un.a === deux.de) continue
      if (cote(un, deux.x, deux.z) * cote(un, deux.x + deux.dx, deux.z + deux.dz) < 0 && cote(deux, un.x, un.z) * cote(deux, un.x + un.dx, un.z + un.dz) < 0) total++
    }
  }
  return total
}

export const croisements = (produits: Produits, places: Places): number => compter(tracer(relier(produits), places))

/** Le devant et le fond sont réguliers ; chaque produit du milieu se met entre ses voisins, à un pas au moins du suivant. */
function placer(ordres: Ordres, voisins: ReadonlyMap<string, readonly string[]>): Map<string, Place> {
  const places = new Map<string, Place>()
  /** Deux produits d'un même rang sont à un pas : deux voisins de rangs différents se serrent plus. */
  const ecart = (n: number) => 1 / rangs(n)
  const largeur = Math.max(...ordres.map((o) => (o.length - 1) * ecart(o.length)))
  for (const g of [0, 2]) {
    const ordre = ordres[g]!, n = ordre.length, pas = Math.min(1.5 * ecart(n), largeur / Math.max(1, n - 1))
    ordre.forEach((id, i) => places.set(id, { x: (i - (n - 1) / 2) * pas, gradin: g, rang: rangDe(i, n) }))
  }
  const milieu = ordres[1]!.map((id) => {
    const xs = voisins.get(id)!.flatMap((v) => places.get(v)?.x ?? [])
    return { id, x: xs.length ? xs.reduce((s, x) => s + x, 0) / xs.length : 0 }
  }).sort((a, b) => a.x - b.x)
  const xs: number[] = []
  for (const [i, { x }] of milieu.entries()) xs.push(i ? Math.max(x, xs[i - 1]! + ecart(milieu.length)) : x)
  const recentrer = xs.length ? milieu.reduce((s, { x }, i) => s + x - xs[i]!, 0) / xs.length : 0 // on s'écarte des deux côtés
  milieu.forEach(({ id }, i) => places.set(id, { x: xs[i]! + recentrer, gradin: 1, rang: rangDe(i, milieu.length) }))
  return places
}

/** Ce que l'on veut le plus petit possible : d'abord les croisements, puis les liens qui passent sur un autre produit, puis leur longueur.
 * Un rangement qui atteint `assez` ne sera pas gardé : inutile de finir son compte. */
function defaut(aretes: readonly Arete[], places: Places, assez = Infinity): number {
  const toutes = [...places.values()], traces = tracer(aretes, places)
  let total = compter(traces, assez / 1000) * 1000
  for (const { de, a, x, z, dx, dz } of traces) {
    if (total >= assez) return total
    total += Math.abs(dx)
    for (const p of toutes) {
      const t = (recul(p) - z) / dz
      if (p !== de && p !== a && t > 0 && t < 1 && Math.abs(p.x - x - dx * t) < (p.gradin === 1 ? 0.45 : 0.2)) total += 200
    }
  }
  return total
}

/** Range les produits sur les gradins. Rien n'est tiré au sort : le même catalogue donne toujours le même rangement. */
export function ranger(produits: Produits): Places {
  if (!produits.length) return new Map()
  const voisins = new Map<string, string[]>(produits.map((p) => [p.id, []]))
  const aretes = relier(produits)
  for (const { de, a } of aretes) {
    voisins.get(de)?.push(a)
    voisins.get(a)!.push(de)
  }
  let ordres = GRADINS.map((_, g) => produits.filter((p) => gradin(p) === g).map((p) => p.id))
  let places = placer(ordres, voisins), mieux = defaut(aretes, places)
  const essayer = (essai: string[][]) => {
    const p = placer(essai, voisins), d = defaut(aretes, p, mieux)
    if (d >= mieux - 1e-9) return false
    ;[ordres, places, mieux] = [essai, p, d]
    return true
  }
  /** Un produit, ou une suite de voisins, change de place tant que cela arrange quelque chose. */
  const deplacer = (): boolean => {
    for (const g of [0, 2]) {
      const n = ordres[g]!.length
      for (let taille = 1; taille <= 3; taille++) for (let de = 0; de + taille <= n; de++) for (let vers = 0; vers + taille <= n; vers++) {
        const reste = ordres[g]!.slice(), suite = reste.splice(de, taille)
        reste.splice(vers, 0, ...suite)
        if (vers !== de && essayer(ordres.map((o, i) => i === g ? reste : o))) return true
      }
    }
    return false
  }
  // Chaque gradin se range d'abord sous ce qu'il touche dans l'autre, puis produit par produit.
  for (const g of [2, 0, 2]) {
    const x = (id: string) => {
      const proches = voisins.get(id)!.flatMap((v) => places.get(v)!.x)
      return proches.length ? proches.reduce((s, v) => s + v, 0) / proches.length : places.get(id)!.x
    }
    essayer(ordres.map((o, i) => i === g ? o.toSorted((a, b) => x(a) - x(b)) : o))
  }
  while (deplacer());
  return places
}
