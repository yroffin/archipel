import type { Etat, VueBilanProduits, VueFicheProduit } from '../api/contrat'
import { chaine } from '../rendu/rangement'
import { besoin, euros, nombre, periode, regards } from '../textes'
import { Resultat } from './Resultat'
import { Volet } from './Volet'

interface Props {
  produit: VueFicheProduit
  produits: readonly VueFicheProduit[]
  etat: Pick<Etat, 'fabriques' | 'enRayon' | 'couts'>
  bilan?: VueBilanProduits | undefined
  onChoisir: (id: string | null) => void
}

/** Ce qu'il reste à ouvrir pour un produit. Seul celui que l'on regarde a besoin d'une boutique : les autres partent à l'atelier. */
function etape({ id, batiment, vente }: VueFicheProduit, { fabriques, enRayon }: Props['etat'], final: boolean): string {
  const manques = [...(fabriques.includes(id) ? [] : [batiment]), ...(final && vente && !enRayon.includes(id) ? ['Boutique'] : [])]
  if (!manques.length) return 'Vous en produisez'
  return `${manques.map((m, i) => i ? m.toLocaleLowerCase('fr') : m).join(' et ')} à ouvrir`
}

/** Ce que coûte un produit, ce qu'il rapporte, et où en est le joueur pour le faire. Tous les montants viennent du serveur. */
export function FicheProduit({ produit, produits, etat, bilan, onChoisir }: Props) {
  const { nom, batiment, recette, travail, cout, vente } = produit
  const reel = etat.couts.find((c) => c.produit === produit.id)
  const compte = bilan?.produits.find((p) => p.id === produit.id)
  const eclaires = chaine(produits, produit.id)
  const nature = vente ? 'Produit vendu' : recette.length ? 'À transformer' : 'Matière'
  return (
    <Volet nom={nom} titre={nom} detail={`${nature} · ${batiment.toLocaleLowerCase('fr')}`} onFermer={() => onChoisir(null)}>
      <dl className="montants">
        <div><dt>Coût de revient</dt><dd>{euros(reel?.cout ?? cout)}</dd></div>
        {vente && <>
          <div><dt>Prix habituel</dt><dd>{euros(vente.prix)}</dd></div>
          <div className="marge"><dt>Marge</dt><dd>{euros(reel?.marge ?? vente.marge)}</dd></div>
        </>}
      </dl>
      {reel && <p className="discret">C’est ce qu’a vraiment coûté votre stock, toutes villes réunies. Sans rien acheter ailleurs, une unité reviendrait à {euros(cout)}.</p>}
      {bilan && compte && (
        <section>
          <h3>Ce qu’il vous rapporte</h3>
          <table className="offres">
            <caption className="discret">{periode(bilan)}</caption>
            <thead><tr><th>Ville</th><th>Vendus</th><th>Résultat</th></tr></thead>
            <tbody>{compte.villes.map((v) => <tr key={v.nom}><td>{v.nom}</td><td>{nombre(v.vendus)}</td><Resultat montant={v.resultat} /></tr>)}</tbody>
            {compte.villes.length !== 1 && <tfoot><tr><td>En tout</td><td>{nombre(compte.vendus)}</td><Resultat montant={compte.resultat} /></tr></tfoot>}
          </table>
        </section>
      )}
      {recette.length > 0 && (
        <section>
          <h3>Ce qu’il faut pour une unité</h3>
          <dl>
            {recette.map((i) => <div key={i.produit}><dt>{nombre(i.quantite)} × {i.nom.toLocaleLowerCase('fr')}</dt><dd>{euros(i.cout)}</dd></div>)}
            <div><dt>Travail</dt><dd>{euros(travail)}</dd></div>
          </dl>
        </section>
      )}
      <section>
        <h3>Votre chaîne</h3>
        <ol className="etapes">
          {produits.filter((p) => eclaires.has(p.id)).map((p) => (
            <li key={p.id} className={etat.fabriques.includes(p.id) ? 'fait' : ''}>
              {p.id === produit.id ? <b>{p.nom}</b> : <button type="button" className="lien" onClick={() => onChoisir(p.id)}>{p.nom}</button>}
              <span className="discret">{etape(p, etat, p.id === produit.id)}</span>
            </li>
          ))}
        </ol>
      </section>
      {vente && (
        <section>
          <h3>La demande</h3>
          <dl><div><dt>Pour 1 000 habitants</dt><dd>{besoin(vente.besoin)} par jour</dd></div></dl>
          <p className="discret">{regards[vente.regard]}</p>
        </section>
      )}
    </Volet>
  )
}
