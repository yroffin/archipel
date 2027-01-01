import type { VueFicheProduit } from '../api/contrat'

/** Les gradins, du premier plan au fond. */
export const GRADINS = ['Du sol et des champs', 'À transformer', 'En rayon'] as const

/** La place d'un produit. `x` se compte en pas entre deux produits, zéro au milieu. */
export interface Place { readonly x: number; readonly gradin: number }
export type Places = ReadonlyMap<string, Place>

type Produits = readonly VueFicheProduit[]
interface Arete { readonly de: string; readonly a: string }
type Ordres = readonly (readonly string[])[]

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

/** Deux liens se croisent quand on les voit d'en haut. Deux liens qui partent ou arrivent au même produit ne se croisent pas. */
function seCroisent(places: Places, un: Arete, deux: Arete): boolean {
  if (un.de === deux.de || un.a === deux.a || un.de === deux.a || un.a === deux.de) return false
  const [a, b, c, d] = [places.get(un.de)!, places.get(un.a)!, places.get(deux.de)!, places.get(deux.a)!]
  const cote = (p: Place, q: Place, r: Place) => Math.sign((q.x - p.x) * (r.gradin - p.gradin) - (q.gradin - p.gradin) * (r.x - p.x))
  return cote(a, b, c) * cote(a, b, d) < 0 && cote(c, d, a) * cote(c, d, b) < 0
}

/** Combien de paires de liens se croisent. */
export function croisements(produits: Produits, places: Places): number {
  const aretes = relier(produits)
  let total = 0
  for (const [i, un] of aretes.entries()) for (const deux of aretes.slice(i + 1)) if (seCroisent(places, un, deux)) total++
  return total
}

/** Le devant et le fond sont réguliers ; chaque produit du milieu se met entre ses voisins, à un pas au moins du suivant. */
function placer(ordres: Ordres, voisins: ReadonlyMap<string, readonly string[]>): Map<string, Place> {
  const places = new Map<string, Place>()
  const largeur = Math.max(...ordres.map((o) => o.length)) - 1
  for (const g of [0, 2]) {
    const ordre = ordres[g]!, pas = Math.min(1.5, largeur / Math.max(1, ordre.length - 1))
    ordre.forEach((id, i) => places.set(id, { x: (i - (ordre.length - 1) / 2) * pas, gradin: g }))
  }
  const milieu = ordres[1]!.map((id) => {
    const xs = voisins.get(id)!.flatMap((v) => places.get(v)?.x ?? [])
    return { id, x: xs.length ? xs.reduce((s, x) => s + x, 0) / xs.length : 0 }
  }).sort((a, b) => a.x - b.x)
  const xs: number[] = []
  for (const [i, { x }] of milieu.entries()) xs.push(i ? Math.max(x, xs[i - 1]! + 1) : x)
  const recentrer = xs.length ? milieu.reduce((s, { x }, i) => s + x - xs[i]!, 0) / xs.length : 0 // on s'écarte des deux côtés
  milieu.forEach(({ id }, i) => places.set(id, { x: xs[i]! + recentrer, gradin: 1 }))
  return places
}

/** Ce que l'on veut le plus petit possible : d'abord les croisements, puis les liens qui passent sur un autre produit, puis leur longueur. */
function defaut(produits: Produits, places: Places): number {
  const milieu = produits.filter((p) => places.get(p.id)!.gradin === 1).map((p) => places.get(p.id)!.x)
  let total = croisements(produits, places) * 1000
  for (const { de, a } of relier(produits)) {
    const d = places.get(de)!, f = places.get(a)!
    total += Math.abs(f.x - d.x)
    if (f.gradin - d.gradin === 2) total += 200 * milieu.filter((x) => Math.abs(x - (d.x + f.x) / 2) < 0.45).length
  }
  return total
}

/** Range les produits sur les gradins. Rien n'est tiré au sort : le même catalogue donne toujours le même rangement. */
export function ranger(produits: Produits): Places {
  if (!produits.length) return new Map()
  const voisins = new Map<string, string[]>(produits.map((p) => [p.id, []]))
  for (const { de, a } of relier(produits)) {
    voisins.get(de)?.push(a)
    voisins.get(a)!.push(de)
  }
  let ordres = GRADINS.map((_, g) => produits.filter((p) => gradin(p) === g).map((p) => p.id))
  let places = placer(ordres, voisins), mieux = defaut(produits, places)
  const essayer = (essai: string[][]) => {
    const p = placer(essai, voisins), d = defaut(produits, p)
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
