import type { VueVille } from '../api/contrat'
import { euros, nombre, pourcent } from '../textes'

/** Un centre-ville : ce qu'il veut, et où vont ses clients. */
export function FicheVille({ ville, onFermer }: { ville: VueVille; onFermer: () => void }) {
  const personne = 1 - ville.offres.reduce((total, o) => total + o.part, 0)
  return (
    <aside className="panneau fiche" aria-label="Centre-ville choisi">
      <header>
        <div>
          <h2>{ville.nom}</h2>
          <p className="discret">Centre-ville · {nombre(ville.habitants)} habitants</p>
        </div>
        <button type="button" onClick={onFermer}>Fermer</button>
      </header>
      <p>Besoins par jour : {ville.besoins.map((b) => `${b.produit.toLocaleLowerCase('fr')} ${nombre(b.quantite)}`).join(', ')}.</p>
      <table className="offres">
        <thead><tr><th>Boutique</th><th>Distance</th><th>Prix</th><th>Clients</th></tr></thead>
        <tbody>
          {ville.offres.map((o) => (
            <tr key={o.boutique}>
              <td><span className={`puce ${o.teinte}`} />{o.teinte === 'joueur' ? 'Vous' : o.maison}</td>
              <td>{o.distance}</td><td>{euros(o.prix)}</td><td>{pourcent(o.part)}</td>
            </tr>
          ))}
          <tr><td>N’achètent rien</td><td /><td /><td>{pourcent(personne)}</td></tr>
        </tbody>
      </table>
      <p className="discret">Plus une boutique est loin, moins elle attire : un prix plus bas ou une meilleure qualité peuvent compenser.</p>
    </aside>
  )
}
