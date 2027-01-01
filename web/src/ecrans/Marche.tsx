import type { Famille, VueMaison, VueTerrain, VueVille } from '../api/contrat'
import { euros, pourcent } from '../textes'
import { Familles } from './Familles'

interface Props {
  maisons: readonly VueMaison[]
  villes: readonly VueVille[]
  terrains: readonly VueTerrain[]
  famille: Famille | null
  choisi: string | null
  onFamille: (famille: Famille | null) => void
  onChoisir: (id: string) => void
  onRetour?: () => void
}

/** Un plateau : qui vend à quel prix, produit par produit, et un accès au clavier à chaque nœud du joueur et à chaque ville. */
export function Marche({ maisons, villes, terrains, famille, choisi, onFamille, onChoisir, onRetour }: Props) {
  const joueur = maisons.find((m) => m.joueur)
  const etals = maisons.flatMap((m) => m.batiments.flatMap((b) => b.rayons.map((r) => ({ m, b, r }))))
  const produits = [...new Set(etals.filter(({ r }) => !famille || r.famille === famille).map(({ r }) => r.produit))]
  return (
    <section className="panneau gauche">
      {onRetour && <header><h2>{villes[0]?.nom}</h2><button type="button" onClick={onRetour}>← La carte</button></header>}
      <Familles presentes={etals.map(({ r }) => r.famille)} choisie={famille} onChoisir={onFamille} />
      {produits.length === 0 && <p className="discret">Aucune boutique ouverte ici ne vend de cette famille.</p>}
      <table hidden={produits.length === 0}>
        <thead><tr><th>Boutiques ouvertes</th><th>Prix</th><th>Part</th></tr></thead>
        {produits.map((produit) => (
          <tbody key={produit}>
            <tr><th scope="rowgroup" colSpan={3}>{produit}</th></tr>
            {etals.filter(({ r }) => r.produit === produit).map(({ m, b, r }) => (
              <tr key={b.id} title={m.nom}>
                <td><span className={`puce ${m.teinte}`} />{m.joueur || onRetour ? b.nom : m.nom}</td>
                <td>{m.faillite ? 'fermée' : euros(r.prix)}</td>
                <td>{m.faillite ? '' : pourcent(r.part)}</td>
              </tr>
            ))}
          </tbody>
        ))}
      </table>
      <div className="chaine" role="group" aria-label="Vos bâtiments">
        {joueur?.batiments.map((b) => <button key={b.id} type="button" aria-pressed={b.id === choisi} onClick={() => onChoisir(b.id)}>{b.nom}</button>)}
      </div>
      {terrains.length > 0 && (
        <div className="chaine" role="group" aria-label="Terrains à vendre">
          {terrains.map((t) => <button key={t.id} type="button" aria-pressed={t.id === choisi} onClick={() => onChoisir(t.id)}>À vendre : {t.nom}</button>)}
        </div>
      )}
      <div className="chaine" role="group" aria-label="Les centres-villes">
        {villes.map((v) => <button key={v.id} type="button" aria-pressed={v.id === choisi} onClick={() => onChoisir(v.id)}>{v.nom}</button>)}
      </div>
    </section>
  )
}
