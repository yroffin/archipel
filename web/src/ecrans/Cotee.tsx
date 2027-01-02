import { type ReactNode, useState } from 'react'
import type { Teinte, VueBourse, VueCotee, VueMorceaux } from '../api/contrat'
import { bouger, centime, court, euros, evolution, nombre, part } from '../textes'
import { Evolution, valeurA } from './Evolution'
import { Filiale, type OrdresDeBourse } from './Filiale'
import { Ordre } from './Ordre'
import { Proprietaires } from './Proprietaires'

interface Props { maison: VueCotee; bourse: VueBourse; caisse: number; periodes: ReactNode; ordres: OrdresDeBourse; onRetour: () => void }

/** La maison d'un autre en bourse : son cours et ce qu'il vaut, de quoi en acheter ou en vendre, et ce qu'il faut pour la prendre. */
export function Cotee({ maison: m, bourse, caisse, periodes, ordres, onRetour }: Props) {
  const { regles } = bourse
  return (
    <div className="cotee">
      <LeCours maison={m} periodes={periodes} onRetour={onRetour} />
      {m.faillite
        ? <section className="carte" aria-label="Acheter ou vendre"><h2>Cette maison a fait faillite</h2><p>Ses actions ne valent plus rien, et ne s’échangent plus.</p></section>
        : <section className="carte" aria-label="Acheter ou vendre"><Ordre maison={m} bourse={bourse} caisse={caisse} sens={['achat', 'vente']} onPasser={(n) => ordres.echanger(m.id, n)} /></section>}
      {m.controle?.filiale && <Filiale maison={m} controle={m.controle} bourse={bourse} caisse={caisse} ordres={ordres} />}
      <div className="details">
        <section className="carte" aria-label="Les résultats publiés"><Resultats maison={m} bourse={bourse} /></section>
        <section className="carte" aria-label="De quoi est fait ce cours"><Morceaux teinte={m.teinte} morceaux={m.morceaux} annees={regles.annees}>D’après ses derniers comptes publiés. Le cours rejoint cette valeur en quelques semaines. Un gros achat l’en écarte.</Morceaux></section>
        <section className="carte" aria-label="Qui possède cette maison">
          <h2>Qui possède cette maison</h2>
          <Proprietaires maison={m} />
          <dl>
            <dt><i className={`puce ${m.teinte}`} />Le fondateur</dt><dd>{part(m.fondateur.part)}</dd>
            <dt><i className="puce joueur" />Vous, {nombre(m.joueur.actions)} action{m.joueur.actions > 1 ? 's' : ''}</dt><dd>{part(m.joueur.part)}</dd>
            <dt><i className="puce public" />Le public</dt><dd>{part(m.public.part)}</dd>
            <dt>Vos actions valent</dt><dd>{euros(m.joueur.valeur)}</dd>
            <dt>Son dividende sur un an, par action</dt><dd>{centime(m.dividende)}</dd>
            {m.controle && !m.controle.filiale && <>
              <dt>Pour dépasser la moitié, il vous manque</dt><dd>{part(m.controle.manque.part)}</dd>
              <dt>Au cours d’aujourd’hui, cela coûterait</dt><dd>{court(m.controle.manque.valeur)}</dd>
            </>}
          </dl>
          {m.controle && <p className="discret">{m.controle.filiale ? '' : `Au-delà de la moitié, la maison vous obéit mais continue seule, et son fondateur accepte de vendre. À ${nombre(regles.absorption)} %, vous pouvez l’absorber. `}Le dividende arrive avec le résultat, tous les {nombre(regles.publication)} jours.</p>}
        </section>
      </div>
    </div>
  )
}

/** Le cours d'une maison, ce qu'elle possède, et ce qui l'a fait bouger. */
export function LeCours({ maison: m, periodes, onRetour }: { maison: VueCotee; periodes: ReactNode; onRetour: () => void }) {
  const dire = (j: number) => {
    const c = valeurA(m.courbe, j)
    return [`Jour ${nombre(j)}`, ...(c ? [`cours ${centime(c.cours)}`, `possède ${centime(c.possede)} par action`] : []), ...m.reperes.filter((r) => r.jour === j).map((r) => `${bouger(r)}${r.effet === null ? '' : `, ${evolution(r.effet)}`}`)].join(' · ')
  }
  const depuis = m.vous && m.courbe[0]?.jour === m.resultats[0]?.jour ? 'depuis votre entrée en bourse' : 'sur la période'
  return (
    <section className="carte tendances" aria-label="Le cours">
      <header>
        <div>
          <p className="discret"><button type="button" className="lien" onClick={onRetour}>Le marché</button> › {m.nom}</p>
          <p className="grand">{centime(m.cours)} <small className={m.periode < 0 ? 'alerte' : ''}>{m.faillite ? 'en faillite' : `${evolution(m.periode)} ${depuis}`}</small></p>
        </div>
        {periodes}
      </header>
      <Evolution nom={`Le cours de ${m.nom}`} graduation={(v) => v % 100 === 0 ? `${nombre(v / 100)} €` : centime(v)} dire={dire} reperes={m.reperes.map((r) => ({ jour: r.jour, texte: bouger(r) }))}
        series={[
          { nom: 'Le cours', teinte: m.teinte, points: m.courbe.map((c) => ({ jour: c.jour, valeur: c.cours })), aire: true, bout: centime(m.cours) },
          { nom: 'Ce qu’elle possède', teinte: m.teinte, points: m.courbe.map((c) => ({ jour: c.jour, valeur: c.possede })), escalier: true, bout: centime(m.courbe.at(-1)?.possede ?? 0) },
        ]} />
      <p className="discret">Ce qu’elle possède, par action : caisse, bâtiments et actions des autres, moins la dette.</p>
    </section>
  )
}

/** Une barre par résultat publié. Le détail de celle que l'on vise se lit au-dessus. */
export function Resultats({ maison: { vous, teinte, resultats, prochaine, faillite }, bourse: { regles } }: Pick<Props, 'maison' | 'bourse'>) {
  const [choisi, setChoisi] = useState<number | null>(null)
  const fin = resultats.length - 1, rang = Math.min(fin, choisi ?? fin)
  const haut = Math.max(1, ...resultats.map((r) => r.resultat)), bas = Math.min(0, ...resultats.map((r) => r.resultat))
  const lu = resultats[rang]
  if (!lu) return null
  const phrase = `Jour ${nombre(lu.jour)} : ${euros(lu.resultat)} en ${nombre(lu.jours)} jours, dividende ${centime(lu.dividende)} par action`
  return (
    <>
      <h2>Le résultat publié tous les {nombre(regles.publication)} jours</h2>
      <div className="barres" role="slider" tabIndex={0} aria-label="Le résultat montré" aria-valuemin={1} aria-valuemax={resultats.length} aria-valuenow={rang + 1} aria-valuetext={phrase} onBlur={() => setChoisi(null)} onPointerLeave={() => setChoisi(null)}
        onKeyDown={(e) => {
          const vers = { ArrowLeft: rang - 1, ArrowRight: rang + 1, Home: 0, End: fin }[e.key]
          if (vers === undefined) return
          e.preventDefault()
          setChoisi(Math.min(fin, Math.max(0, vers)))
        }}>
        <p className="lecture">{phrase}</p>
        <div className="colonnes">{resultats.map((r, i) => (
          <span key={r.jour} className={i === rang ? 'montre' : ''} onPointerEnter={() => setChoisi(i)}>
            <i className={`${teinte}${r.resultat < 0 ? ' perte' : ''}`} style={{ height: `${100 * Math.abs(r.resultat) / (haut - bas)}%`, bottom: `${100 * ((r.resultat < 0 ? r.resultat : 0) - bas) / (haut - bas)}%` }} />
          </span>
        ))}</div>
        <p className="discret bouts-jours"><span>jour {nombre(resultats[0]!.jour)}</span>{resultats.length > 1 && <span>jour {nombre(resultats[fin]!.jour)}</span>}</p>
      </div>
      <p className="discret">{faillite ? 'Il n’y en aura plus.' : `Entre deux publications, personne ne connaît ${vous ? 'vos' : 'ses'} comptes. Le prochain au jour ${nombre(prochaine)}.`}</p>
    </>
  )
}

/** Ce qui fait la valeur d'une action. Ce qui se retire a une barre claire. */
export function Morceaux({ teinte, morceaux, annees, children }: { teinte: Teinte; morceaux: VueMorceaux; annees: number; children: ReactNode }) {
  const { resultat, caisse, batiments, titres, leve, dette, valeur } = morceaux
  const rares = [['Actions des autres', titres], [leve < 0 ? 'Rachats depuis, à retirer' : 'Émissions depuis', leve], ['Dette, à retirer', dette]] as const
  const lignes = [[`${nombre(annees)} ans de résultat`, resultat], ['Caisse', caisse], ['Bâtiments à la revente', batiments], ...rares.filter(([, n]) => n !== 0)] as const
  const plus = Math.max(1, ...lignes.map(([, n]) => Math.abs(n)))
  return (
    <>
      <h2>De quoi est fait ce cours</h2>
      <dl className="morceaux">
        {lignes.map(([nom, n]) => <div key={nom}><dt>{nom}</dt><dd className="barre"><i className={`${teinte}${n < 0 ? ' perte' : ''}`} style={{ width: `${100 * Math.abs(n) / plus}%` }} /></dd><dd>{centime(n)}</dd></div>)}
        <div className="total"><dt>Valeur d’une action</dt><dd className="barre" /><dd>{centime(valeur)}</dd></div>
      </dl>
      <p className="discret">{children}</p>
    </>
  )
}
