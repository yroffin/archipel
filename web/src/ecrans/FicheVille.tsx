import type { Famille, VueBesoin, VueOffre, VueVille } from '../api/contrat'
import { euros, nombre, pourcent } from '../textes'
import { Familles } from './Familles'

interface Props { ville: VueVille; famille: Famille | null; onFamille: (famille: Famille | null) => void; onFermer: () => void }

/** Un centre-ville : ce qu'il veut, et où vont ses clients, produit par produit. Une famille choisie cache les autres. */
export function FicheVille({ ville, famille, onFamille, onFermer }: Props) {
  const besoins = ville.besoins.filter((b) => !famille || b.famille === famille)
  const vendus = besoins.filter((b) => ville.offres.some((o) => o.produit === b.produit))
  const absents = besoins.filter((b) => !vendus.includes(b))
  return (
    <aside className="panneau fiche" aria-label="Centre-ville choisi">
      <header>
        <div>
          <h2>{ville.nom}</h2>
          <p className="discret">Centre-ville · {nombre(ville.habitants)} habitants</p>
        </div>
        <button type="button" onClick={onFermer}>Fermer</button>
      </header>
      <Familles presentes={ville.besoins.map((b) => b.famille)} choisie={famille} onChoisir={onFamille} />
      {vendus.map((b) => <Concurrence key={b.produit} besoin={b} offres={ville.offres.filter((o) => o.produit === b.produit)} />)}
      {absents.length > 0 && <p>Personne ne vend ici : {absents.map((b) => `${b.produit.toLocaleLowerCase('fr')} (${nombre(b.quantite)} par jour)`).join(', ')}.</p>}
      <p className="discret">Plus une boutique est loin, moins elle attire : un prix plus bas ou une meilleure qualité peuvent compenser.</p>
    </aside>
  )
}

function Concurrence({ besoin, offres }: { besoin: VueBesoin; offres: readonly VueOffre[] }) {
  const personne = 1 - offres.reduce((total, o) => total + o.part, 0)
  return (
    <table className="offres">
      <caption><strong>{besoin.produit}</strong> <span className="discret">{nombre(besoin.quantite)} par jour</span></caption>
      <thead><tr><th>Boutique</th><th>Distance</th><th>Prix</th><th>Clients</th></tr></thead>
      <tbody>
        {offres.map((o) => (
          <tr key={o.boutique} title={`${o.maison}, ${o.nom}`}>
            <td><span className={`puce ${o.teinte}`} />{o.teinte === 'joueur' ? 'Vous' : o.maison}</td>
            <td>{o.distance}</td><td>{euros(o.prix)}</td><td>{pourcent(o.part)}</td>
          </tr>
        ))}
        <tr><td>N’achètent rien</td><td /><td /><td>{pourcent(personne)}</td></tr>
      </tbody>
    </table>
  )
}
