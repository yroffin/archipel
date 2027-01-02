import { Fragment, useState } from 'react'
import type { Famille, VueAlea, VueBesoin, VueMaison, VueOffre, VueVille } from '../api/contrat'
import { besoin, du, euros, nombre, occuper, pourcent } from '../textes'
import { Bandeaux } from './Evenements'
import { Familles } from './Familles'
import { OffresDeGros } from './Gros'
import { Parts } from './Parts'
import { Publicite } from './Publicite'
import { BonneTerre } from './Recoltes'
import { aRevendre, type Gestes, Revendre } from './Revendre'
import { Volet } from './Volet'

interface Props extends Gestes {
  ville: VueVille
  evenements: readonly VueAlea[]
  maisons: readonly Pick<VueMaison, 'id' | 'nom' | 'teinte' | 'joueur'>[]
  famille: Famille | null
  onFamille: (famille: Famille | null) => void
  /** Fixe ce que l'on dépense ici chaque jour pour se faire connaître, en centimes. */
  onPublicite: (budget: number) => void
  onFermer: () => void
}

/** Le marché d'une ville : une ligne par produit. Un clic sur une ligne montre ses boutiques. */
export function FicheVille({ ville, evenements, maisons, famille, onFamille, onPublicite, onFermer, onRevendre, ...gestes }: Props) {
  const [ouvert, setOuvert] = useState('')
  const [revendu, setRevendu] = useState('') // le produit dont on ouvre un rayon
  const besoins = ville.besoins.filter((b) => !famille || b.famille === famille)
  const part = ville.parts.find((p) => p.teinte === 'joueur')?.part ?? 0
  return (
    <Volet nom="Centre-ville choisi" titre={`Le marché ${du(ville.nom)}`} detail={`${nombre(ville.habitants)} habitants, ${pourcent(part)} pour vous`} onFermer={onFermer}>
      <Bandeaux evenements={evenements.filter((e) => e.ville === ville.id || e.ville === '')} />
      <BonneTerre recoltes={ville.recoltes} />
      {ville.limite > 0 && <p>{occuper(ville)} <span className="discret">pour les boutiques et les ateliers de tous.</span></p>}
      <Familles presentes={ville.besoins.map((b) => b.famille)} choisie={famille} onChoisir={onFamille} />
      <table className="tableau">
        <thead><tr><th>Produit</th><th>Qui le vend</th><th>Vous</th><th>Rival, au&nbsp;mieux</th></tr></thead>
        <tbody>
          {besoins.map((b) => (
            <Fragment key={b.produit}>
              <Ligne besoin={b} ouverte={ouvert === b.produit} onOuvrir={() => setOuvert(ouvert === b.produit ? '' : b.produit)} revendue={revendu === b.produit} onRevendre={() => setRevendu(revendu === b.produit ? '' : b.produit)} />
              {b.gros !== null && revendu === b.produit && <tr className="detail"><td colSpan={4}><Revendre offres={ville.gros.filter(aRevendre).filter((o) => o.produit === b.produit && o.quantite > 0)} onRevendre={(...ordre) => { setRevendu(''); onRevendre(...ordre) }} {...gestes} /></td></tr>}
              {ouvert === b.produit && <tr className="detail"><td colSpan={4}><Boutiques offres={ville.offres.filter((o) => o.produit === b.produit)} onChoisir={gestes.onChoisir} /></td></tr>}
            </Fragment>
          ))}
        </tbody>
      </table>
      {besoins.length === 0 && <p className="discret">Cette ville ne veut rien de cette famille.</p>}
      <p className="legendes discret">
        {maisons.map((m) => <span key={m.id}><span className={`puce ${m.teinte}`} />{m.joueur ? 'Vous' : m.nom}</span>)}
        <span><span className="puce personne" />N’achètent rien</span>
      </p>
      <Publicite ville={ville} onPublicite={onPublicite} />
      <OffresDeGros offres={ville.gros} onRevendre={onRevendre} {...gestes} />
    </Volet>
  )
}

interface LigneProps { besoin: VueBesoin; ouverte: boolean; onOuvrir: () => void; revendue: boolean; onRevendre: () => void }

function Ligne({ besoin: { produit, quantite, habituel, parts, prix, rival, gros }, ouverte, onOuvrir, revendue, onRevendre }: LigneProps) {
  const vendu = parts.length > 0
  return (
    <tr>
      <td>{vendu ? <button type="button" className="lien" aria-expanded={ouverte} onClick={onOuvrir}>{produit}</button> : <strong>{produit}</strong>}<small>{quantite === habituel ? `${besoin(quantite)} / jour` : <><span className="cache">D’habitude </span>{besoin(habituel)}<span aria-hidden="true"> → </span><span className="cache"> par jour, aujourd’hui </span><span className="change">{besoin(quantite)}</span></>}</small></td>
      <td>{vendu ? <Parts parts={parts} /> : <span className="libre-ici">Personne : à prendre</span>}{gros !== null && <small>en gros dès {euros(gros)}</small>}</td>
      <td>{prix !== null ? euros(prix) : gros === null ? '–' : <button type="button" className="lien revendre" aria-expanded={revendue} onClick={onRevendre}>Revendre ici</button>}</td>
      <td>{rival === null ? '–' : euros(rival)}</td>
    </tr>
  )
}

/** Où vont les clients d'un produit, boutique par boutique. */
export function Boutiques({ offres, onChoisir }: { offres: readonly VueOffre[]; onChoisir: (boutique: string) => void }) {
  const personne = 1 - offres.reduce((total, o) => total + o.part, 0)
  return (
    <>
      <table className="offres">
        <thead><tr><th>Boutique</th><th>Distance</th><th>Prix</th><th>Clients</th></tr></thead>
        <tbody>
          {offres.map((o) => (
            <tr key={o.boutique}>
              <td><span className={`puce ${o.teinte}`} /><button type="button" className="lien" title={o.maison} onClick={() => onChoisir(o.boutique)}>{o.nom}</button></td>
              <td>{o.distance}</td><td>{euros(o.prix)}</td><td>{pourcent(o.part)}</td>
            </tr>
          ))}
          <tr><td>N’achètent rien</td><td /><td /><td>{pourcent(personne)}</td></tr>
        </tbody>
      </table>
      <p className="discret">Plus une boutique est loin, moins elle attire : un prix plus bas ou une meilleure qualité peuvent compenser.</p>
    </>
  )
}
