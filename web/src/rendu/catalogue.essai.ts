import { readFileSync } from 'node:fs'
import type { Famille, VueFicheProduit } from '../api/contrat'

/** Le vrai config/produits.yaml, lu pour les essais de la page : juste ce qu'il faut de YAML, et un produit mal lu est une erreur. */
export function lireCatalogue(ajout = ''): VueFicheProduit[] {
  const texte = (readFileSync(new URL('../../../config/produits.yaml', import.meta.url), 'utf8') + ajout).replace(/^\s*#.*$/gm, '')
  const produits = texte.split(/^ {2}- /m).slice(1).map((bloc): VueFicheProduit => {
    const lire = (cle: string) => bloc.match(new RegExp(`(?:^|[\\s{,])${cle}: ([^,}\\n]+)`))?.[1]?.trim()
    const recette = [...bloc.matchAll(/\{ produit: (\w+), quantite: (\d+) \}/g)].map(([, produit, quantite]) => ({ produit: produit!, nom: produit!, quantite: Number(quantite), cout: 0 }))
    const prix = lire('prix_reference')
    return {
      id: lire('id')!, nom: lire('nom')!, batiment: lire('site') ?? (recette.length ? 'Atelier' : 'Ferme'), recette, travail: 0, cout: 0,
      vente: prix ? { prix: Math.round(Number(prix) * 100), marge: 0, besoin: Number(lire('besoin')), regard: lire('clients') as 'prix' | 'qualite', famille: lire('famille') as Famille } : null,
    }
  })
  if (produits.length !== texte.match(/\bid: /g)?.length || produits.some((p) => !p.id || !p.nom)) throw new Error('config/produits.yaml est mal lu')
  return produits
}
