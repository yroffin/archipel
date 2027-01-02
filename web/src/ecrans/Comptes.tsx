import type { Famille, VueBilan, VueBilanProduits, VueCompteProduit, VueCompteVille } from '../api/contrat'
import { euros, nombre, periode } from '../textes'
import { Courbes } from './Courbes'
import { Familles } from './Familles'
import { Resultat } from './Resultat'
import { Onglets, Volet } from './Volet'

interface Props extends PropsProduits { bilan: VueBilan; onEntrer: (ville: string) => void; onFermer: () => void }
interface PropsProduits { famille: Famille | null; onFamille: (famille: Famille | null) => void; onProduit: (id: string) => void }

/** Où se gagne l'argent, par ville ou par produit, et la tendance sur un an. */
export function Comptes({ bilan, onEntrer, onFermer, ...produits }: Props) {
  const { investi, emprunte, place, leve, caisses } = bilan
  return (
    <Volet nom="Comptes" titre="Comptes" detail="Où se gagne l’argent, et la tendance" onFermer={onFermer}>
      {caisses.length === 0 ? <p>Les comptes commencent au prochain jour.</p> : <>
        <Onglets nom="Les comptes" onglets={[
          { nom: 'Par ville', contenu: <ParVille bilan={bilan} onEntrer={onEntrer} /> },
          { nom: 'Par produit', contenu: <ParProduit bilan={bilan.parProduit} {...produits} /> },
        ]} />
        <Courbes bilan={bilan} />
      </>}
      {investi !== 0 && <p>{investi > 0 ? 'Terrains, travaux et contrats soldés' : 'Reventes, moins les terrains, travaux et contrats soldés'} : <strong>{euros(Math.abs(investi))}</strong> <span className="discret">comptés à part du résultat.</span></p>}
      {emprunte !== 0 && <p>{emprunte > 0 ? 'Emprunté à la banque, moins ce qui lui est rendu' : 'Rendu à la banque, sans les intérêts'} : <strong>{euros(Math.abs(emprunte))}</strong> <span className="discret">comptés à part du résultat.</span></p>}
      {place !== 0 && <p>{place > 0 ? 'Placé en actions, moins les ventes et les dividendes' : 'Rendu par vos actions, moins ce que vous y avez placé'} : <strong>{euros(Math.abs(place))}</strong> <span className="discret">comptés à part du résultat.</span></p>}
      {leve !== 0 && <p>{leve > 0 ? 'Payé par le public pour vos actions, moins vos rachats et dividendes' : 'Rendu au public en rachats et en dividendes, moins ce qu’il a payé'} : <strong>{euros(Math.abs(leve))}</strong> <span className="discret">comptés à part du résultat.</span></p>}
    </Volet>
  )
}

function ParVille({ bilan, onEntrer }: Pick<Props, 'bilan' | 'onEntrer'>) {
  const { villes, interets, total } = bilan
  return (
    <>
    <table className="offres">
      <caption className="discret">{periode(bilan)}</caption>
      <thead><tr><th>Ville</th><th>Ventes</th><th>Dépenses</th><th>Résultat</th></tr></thead>
      <tbody>
        {villes.map((v) => (
          <tr key={v.id}>
            <td>{v.id ? <button type="button" className="lien" onClick={() => onEntrer(v.id)}>{v.nom}</button> : v.nom}</td>
            <Montants {...v} />
          </tr>
        ))}
        {interets > 0 && <tr><td>Intérêts de la banque</td><td /><td>{euros(interets)}</td><td className="alerte">{euros(-interets)}</td></tr>}
      </tbody>
      {(villes.length > 1 || interets > 0) && <tfoot><tr><td>{total.nom}</td><Montants {...total} /></tr></tfoot>}
    </table>
    {total.transport > 0 && <p className="discret">Ce qui part par la route quitte les dépenses de sa ville, et passe avec le transport dans celles de la ville où il va.</p>}
    </>
  )
}

/** Ce que coûtent les matières achetées ailleurs, le transport et la publicité se lit sous les dépenses, dont ils font partie. */
function Montants({ ventes, depenses, achats, transport, publicite, resultat }: Pick<VueCompteVille, 'ventes' | 'depenses' | 'achats' | 'transport' | 'publicite' | 'resultat'>) {
  return <><td>{euros(ventes)}</td><td>{euros(depenses)}{achats > 0 && <small>dont achats {euros(achats)}</small>}{transport > 0 && <small>dont transport {euros(transport)}</small>}{publicite > 0 && <small>dont publicité {euros(publicite)}</small>}</td><td className={resultat < 0 ? 'alerte' : ''}>{euros(resultat)}</td></>
}

/** Ce que rapporte chaque produit vendu, du meilleur au pire. Une famille choisie cache le reste et le total, qui ne sont pas à elle. */
function ParProduit({ bilan, famille, onFamille, onProduit }: PropsProduits & { bilan: VueBilanProduits }) {
  const { jours, produits, nonAttribue, total } = bilan
  if (jours === 0) return <p>Les comptes par produit commencent au prochain jour.</p>
  const montres = produits.filter((p) => !famille || p.famille === famille)
  return (
    <>
      <Familles presentes={produits.flatMap((p) => p.famille ?? [])} choisie={famille} onChoisir={onFamille} />
      <table className="offres par-produit">
        <caption className="discret">{periode(bilan)}</caption>
        <thead><tr><th>Produit</th><th>Ventes</th><th>Coût</th><th>Frais</th><th>Résultat</th></tr></thead>
        <tbody>
          {montres.map((p) => <tr key={p.id}><td><button type="button" className="lien" onClick={() => onProduit(p.id)}>{p.nom}</button><small>{nombre(p.vendus)} vendu{p.vendus > 1 ? 's' : ''}</small></td><Compte {...p} /></tr>)}
          {!famille && <tr><td>{nonAttribue.nom}</td><Compte {...nonAttribue} /></tr>}
        </tbody>
        {!famille && <tfoot><tr><td>{total.nom}</td><Compte {...total} /></tr></tfoot>}
      </table>
      {montres.length === 0 && <p className="discret">Vous n’avez rien vendu{famille ? ' de cette famille' : ''} ces jours-là.</p>}
      <p className="discret">Le coût est celui de ce qui est vendu. Les frais d’un bâtiment vont aux produits qu’il a servis.{!famille && ' « Non attribué » réunit les bâtiments qui n’ont rien livré, ce qui est entré en réserve ou en est sorti, la publicité et les intérêts de la banque.'}</p>
    </>
  )
}

/** Une ligne. Seul un produit est signalé quand il perd : le reste est presque toujours négatif. */
function Compte({ id, ventes, cout, frais, resultat }: VueCompteProduit) {
  return <><td>{id || ventes ? euros(ventes) : ''}</td><td>{euros(cout)}</td><td>{euros(frais)}</td>{id ? <Resultat montant={resultat} /> : <td>{euros(resultat)}</td>}</>
}
