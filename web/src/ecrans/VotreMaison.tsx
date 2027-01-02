import type { ReactNode } from 'react'
import type { VueBourse, VueChezVous, VueCotee, VueEntree, VueMenace } from '../api/contrat'
import { centime, court, euros, nombre, part } from '../textes'
import { LeCours, Morceaux, Resultats } from './Cotee'
import { Dividende, type OrdresDeBourse } from './Filiale'
import { Ordre } from './Ordre'
import { Partages } from './Partages'

interface Props {
  maison: VueCotee
  bourse: VueBourse
  /** Un rival bien avancé peut encore prendre la maison. */
  danger: boolean
  caisse: number
  /** L'objectif de la partie compte l'argent en caisse, mais pas celui d'une émission. */
  caisseVisee: boolean
  periodes: ReactNode
  ordres: OrdresDeBourse
  onRetour: () => void
}

/** La maison du joueur en bourse : son cours, à qui elle est, et de quoi lever de l'argent sans la perdre. */
export function VotreMaison({ maison: m, bourse, danger, caisse, caisseVisee, periodes, ordres, onRetour }: Props) {
  const { vous, regles } = bourse
  const jours = m.courbe.map((c) => c.jour)
  return (
    <div className="chez-vous">
      <div className="pile">
        <LeCours maison={m} periodes={periodes} onRetour={onRetour} />
        <section className="carte tendances" aria-label="À qui est votre maison">
          <header><div><h2>À qui est votre maison, jour après jour</h2><p className="discret">Chaque émission remplit votre caisse et réduit votre part. Sous la moitié, le trait, un rival peut vous racheter.</p></div></header>
          <Partages vous={vous} jours={jours} />
        </section>
      </div>
      <div className="pile">
        <Garde vous={vous} danger={danger} />
        <section className="carte" aria-label="Ce que vous pouvez faire">
          <h2>Ce que vous pouvez faire</h2>
          <Ordre maison={m} bourse={bourse} caisse={caisse} sens={['achat', 'vente']} onPasser={(n) => ordres.echanger(m.id, n)} />
          <p className="discret">Un rachat fait disparaître les actions. Une émission en crée, une fois tous les {nombre(regles.publication)} jours.{caisseVisee && ' L’argent qu’elle rapporte ne compte pas dans votre objectif.'}</p>
          <Dividende maison={m} onVerser={(p) => ordres.verser(m.id, p)} />
        </section>
      </div>
      <div className="details">
        <section className="carte" aria-label="Les résultats publiés"><Resultats maison={m} bourse={bourse} /></section>
        <section className="carte" aria-label="De quoi est fait ce cours"><Morceaux teinte={m.teinte} morceaux={m.morceaux} annees={regles.annees}>D’après vos derniers comptes publiés. Le cours rejoint cette valeur en quelques semaines. Un gros ordre l’en écarte.</Morceaux></section>
      </div>
    </div>
  )
}

/** Qui peut prendre la maison, et ce qui lui manque. Tout ce qui s'y lit est public. */
export function Garde({ vous: { abri, menace: x }, danger }: { vous: Pick<VueChezVous, 'abri' | 'menace'>; danger: boolean }) {
  return (
    <section className="carte" aria-label="Qui peut vous racheter">
      {x ? <>
        <Alerte menace={x} danger={danger} />
        {x.manque > 0 && <dl>
          <dt>Il lui manque</dt><dd>{part(x.manque)}</dd>
          <dt>Le public peut encore lui vendre</dt><dd>{part(x.public)}</dd>
          <dt>Ce qui lui manque coûterait</dt><dd>{court(x.cout)}</dd>
          <dt>Sa caisse, au dernier résultat publié</dt><dd>{x.caisse === null ? 'inconnue' : court(x.caisse)}</dd>
        </dl>}
      </> : <h2>{abri ? 'Votre maison est à l’abri' : 'Votre maison peut être rachetée'}</h2>}
      <p className={x ? 'discret' : ''}>{
        abri ? 'Vous en avez au moins la moitié : personne ne peut la prendre.'
        : !x ? 'Vous en avez moins de la moitié. Aucun rival n’en a encore, mais l’un d’eux peut en acheter assez au public pour la prendre.'
        : x.manque === 0 ? 'Ce rival en a plus de la moitié : la partie est perdue.'
        : x.public < x.manque ? 'Le public n’a plus assez d’actions à lui vendre : votre maison est hors de sa portée.'
        : 'Vous êtes à l’abri quand le public n’a plus assez d’actions à lui vendre. Il suffit que votre part repasse la moitié.'}</p>
    </section>
  )
}

/** Un rival dans la maison du joueur. En rouge tant qu'il peut la prendre. */
export function Alerte({ menace: x, danger, children }: { menace: VueMenace; danger: boolean; children?: ReactNode }) {
  return (
    <div className={danger ? 'danger' : 'rassure'}>
      <p><strong>{x.nom} a {part(x.part)} de votre maison.</strong></p>
      <p>Sa part était de {part(x.avant)} il y a 30 jours. Son dernier achat date du jour {nombre(x.achat)}.{danger && ' À plus de la moitié, la partie est perdue.'}</p>
      {children}
    </div>
  )
}

/** La maison du joueur avant d'entrer en bourse : ce qu'elle vaudrait, ce que cela permet, et ce que l'on risque. */
export function Entree({ entree: e, regles, caisseVisee, onRetour, onEntrer }: { entree: VueEntree; regles: VueBourse['regles']; caisseVisee: boolean; onRetour: () => void; onEntrer: () => void }) {
  return (
    <section className="carte attente" aria-label="Mettre votre maison en bourse">
      <p className="discret"><button type="button" className="lien" onClick={onRetour}>Le marché</button> › Votre maison</p>
      <h2>Mettre votre maison en bourse</h2>
      <p>Elle y entrerait à <strong>{centime(e.cours)}</strong> l’action, soit <strong>{euros(e.valeur)}</strong> en tout. Ses {nombre(e.actions)} actions seraient toutes à vous, et votre caisse ne change pas.</p>
      <h3>Ce que vous y gagnez</h3>
      <p>Vous pourrez créer des actions et les vendre au public, une fois tous les {nombre(regles.publication)} jours. En émettre {nombre(e.emission)}, le plus possible, mettrait <strong>{euros(e.rapport)}</strong> dans votre caisse, et il vous resterait {part(e.part)} de votre maison.{caisseVisee && ' Cet argent ne compterait pas dans votre objectif.'}</p>
      <h3>Ce que vous risquez</h3>
      <p>Tant que vous avez la moitié de votre maison, personne ne peut la prendre. En dessous, un rival peut en acheter plus de la moitié au public : la partie serait perdue.</p>
      <button type="button" className="principal" onClick={onEntrer}>Entrer en bourse à {centime(e.cours)} l’action</button>
      <p className="discret">C’est définitif : votre maison publiera un résultat tous les {nombre(regles.publication)} jours, comme les autres.</p>
      <Morceaux teinte="joueur" morceaux={e.morceaux} annees={regles.annees}>D’après vos {nombre(e.jours)} derniers jours.</Morceaux>
    </section>
  )
}
