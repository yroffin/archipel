import type { ReactNode } from 'react'
import type { VueCommande } from '../api/contrat'
import { duree, euros, nombre } from '../textes'
import { Volet } from './Volet'

interface Props {
  commandes: readonly VueCommande[]
  onAccepter: (numero: number) => void
  /** Ouvre, dans sa ville, l'atelier d'une commande ou le terrain où l'ouvrir. */
  onVoir: (ville: string, batiment: string) => void
  onFermer: () => void
}

/** Ce que les villes commandent : ce qui est promis, puis ce qui attend une réponse. */
export function Commandes({ commandes, onAccepter, onVoir, onFermer }: Props) {
  const promises = commandes.filter((c) => c.acceptee), offres = commandes.filter((c) => !c.acceptee)
  return (
    <Volet nom="Commandes" titre="Commandes" detail="Une quantité, une date, une prime" onFermer={onFermer}>
      <p className="discret">Une commande acceptée est livrée avant vos boutiques, qui reçoivent le reste.</p>
      {promises.length > 0 && <section aria-label="À livrer"><h3>À livrer</h3><ul className="carnet">{promises.map((c) => <Promise key={c.numero} commande={c} onVoir={onVoir} />)}</ul></section>}
      <section aria-label="Offres">
        <h3>Offres</h3>
        {offres.length === 0 ? <p>Aucune offre pour l’instant. Les villes où vous avez un bâtiment en font de temps en temps.</p>
          : <ul className="carnet">{offres.map((c) => <Offre key={c.numero} commande={c} onAccepter={onAccepter} onVoir={onVoir} />)}</ul>}
      </section>
    </Volet>
  )
}

const Titre = ({ commande: { produit, nomVille } }: { commande: VueCommande }) => <h4>{produit} pour {nomVille}</h4>

function Promise({ commande, onVoir }: { commande: VueCommande; onVoir: Props['onVoir'] }) {
  const { quantite, livre, montant, penalite, echeance, jours, suffit } = commande
  return (
    <li>
      <Titre commande={commande} />
      <p>{nombre(livre)} sur {nombre(quantite)} livrés, à finir avant le jour {nombre(echeance)}{jours > 0 ? ` : encore ${duree(jours)}` : ''}</p>
      <span className="jauge" aria-hidden="true"><i style={{ width: `${100 * livre / quantite}%` }} /></span>
      <dl>
        <Ligne nom="À la livraison">{euros(montant)}</Ligne>
        <Ligne nom="Pénalité de retard">{euros(penalite)}</Ligne>
        <Rythme commande={commande} />
      </dl>
      {!suffit && <p className="alerte">{jours > 0 ? 'Au rythme d’hier, elle ne sera pas finie à temps.' : 'Il est trop tard pour livrer le reste.'}</p>}
      <Acces commande={commande} onVoir={onVoir} />
    </li>
  )
}

function Offre({ commande, onAccepter, onVoir }: { commande: VueCommande; onAccepter: Props['onAccepter']; onVoir: Props['onVoir'] }) {
  const { numero, quantite, montant, prime, penalite, echeance, expire, ateliers, suffit } = commande
  return (
    <li>
      <Titre commande={commande} />
      <p>{nombre(quantite)} unités avant le jour {nombre(echeance)}</p>
      <dl>
        <Ligne nom="Livrée à temps">{euros(montant)}<small>dont prime {euros(prime)}</small></Ligne>
        <Ligne nom="Pénalité de retard">{euros(penalite)}</Ligne>
        <Rythme commande={commande} />
      </dl>
      {ateliers === 0 ? <p>Vous n’en faites pas encore ici : il faudra ouvrir un atelier.</p>
        : !suffit && <p className="alerte">Au rythme d’hier, vous ne finiriez pas à temps.</p>}
      <div className="choix">
        <button type="button" className="principal" onClick={() => onAccepter(numero)}>Accepter</button>
        <Acces commande={commande} onVoir={onVoir} />
      </div>
      <p className="discret">Encore {duree(expire)} pour répondre. Un concurrent peut la prendre avant vous.</p>
    </li>
  )
}

/** Ce que font les ateliers de la ville, face à ce qu'il faudrait livrer. */
function Rythme({ commande: { ateliers, parJour, pleins, voulu } }: { commande: VueCommande }) {
  return <>
    <Ligne nom={ateliers > 1 ? 'Vos ateliers, hier' : 'Votre atelier, hier'}>{ateliers === 0 ? 'aucun' : <>{nombre(parJour)}<small>{nombre(pleins)} au plus</small></>}</Ligne>
    <Ligne nom="À livrer par jour">{nombre(voulu)}</Ligne>
  </>
}

const Ligne = ({ nom, children }: { nom: string; children: ReactNode }) => <div><dt>{nom}</dt><dd>{children}</dd></div>

function Acces({ commande: { ville, ou, ateliers }, onVoir }: { commande: VueCommande; onVoir: Props['onVoir'] }) {
  return <button type="button" onClick={() => onVoir(ville, ou)}>{ateliers > 0 ? 'Voir l’atelier' : 'Où l’ouvrir'}</button>
}
