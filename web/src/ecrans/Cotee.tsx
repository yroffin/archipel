import { type ReactNode, useEffect, useState } from 'react'
import type { Limite, VueBourse, VueCotee, VueOrdre, VueSens } from '../api/contrat'
import { lireOrdre } from '../api/direct'
import { bouger, centime, euros, evolution, nombre, part } from '../textes'
import { Evolution, valeurA } from './Evolution'
import { Proprietaires } from './Proprietaires'

interface Props { maison: VueCotee; bourse: VueBourse; caisse: number; periodes: ReactNode; onRetour: () => void; onEchanger: (actions: number) => void }

/** Une maison cotée : son cours et ce qu'il vaut, puis de quoi en acheter ou en vendre. */
export function Cotee({ maison: m, bourse, caisse, periodes, onRetour, onEchanger }: Props) {
  const { regles } = bourse
  const dire = (j: number) => {
    const c = valeurA(m.courbe, j)
    return [`Jour ${nombre(j)}`, ...(c ? [`cours ${centime(c.cours)}`, `possède ${centime(c.possede)} par action`] : []), ...m.reperes.filter((r) => r.jour === j).map((r) => `${bouger(r)}${r.effet === null ? '' : `, ${evolution(r.effet)}`}`)].join(' · ')
  }
  return (
    <div className="cotee">
      <section className="carte tendances" aria-label="Le cours">
        <header>
          <div>
            <p className="discret"><button type="button" className="lien" onClick={onRetour}>Le marché</button> › {m.nom}</p>
            <p className="grand">{centime(m.cours)} <small className={m.periode < 0 ? 'alerte' : ''}>{m.faillite ? 'en faillite' : `${evolution(m.periode)} sur la période`}</small></p>
          </div>
          {periodes}
        </header>
        <Evolution nom={`Le cours de ${m.nom}`} graduation={(v) => v % 100 === 0 ? `${nombre(v / 100)} €` : centime(v)} dire={dire} reperes={m.reperes.map((r) => ({ jour: r.jour, texte: bouger(r) }))}
          series={[
            { nom: 'Le cours', teinte: m.teinte, points: m.courbe.map((c) => ({ jour: c.jour, valeur: c.cours })) },
            { nom: 'Ce qu’elle possède', teinte: m.teinte, points: m.courbe.map((c) => ({ jour: c.jour, valeur: c.possede })), escalier: true },
          ]} />
        <p className="legendes discret"><span><i className={`trait ${m.teinte}`} />Le cours</span><span><i className={`trait escalier ${m.teinte}`} />Ce que la maison possède, par action : caisse et bâtiments, moins la dette</span></p>
      </section>
      {m.faillite
        ? <section className="carte" aria-label="Acheter ou vendre"><h2>Cette maison a fait faillite</h2><p>Ses actions ne valent plus rien, et ne s’échangent plus.</p></section>
        : <Ordre maison={m} bourse={bourse} caisse={caisse} onEchanger={onEchanger} />}
      <div className="details">
        <section className="carte" aria-label="Les résultats publiés"><Resultats maison={m} bourse={bourse} /></section>
        <section className="carte" aria-label="De quoi est fait ce cours"><Morceaux maison={m} annees={regles.annees} /></section>
        <section className="carte" aria-label="Qui possède cette maison">
          <h2>Qui possède cette maison</h2>
          <Proprietaires maison={m} />
          <dl>
            <dt><i className={`puce ${m.teinte}`} />Le fondateur</dt><dd>{part(m.fondateur.part)}</dd>
            <dt><i className="puce joueur" />Vous, {nombre(m.joueur.actions)} action{m.joueur.actions > 1 ? 's' : ''}</dt><dd>{part(m.joueur.part)}</dd>
            <dt><i className="puce public" />Le public</dt><dd>{part(m.public.part)}</dd>
            <dt>Vos actions valent</dt><dd>{euros(m.joueur.valeur)}</dd>
            <dt>Son dividende sur un an, par action</dt><dd>{centime(m.dividende)}</dd>
          </dl>
          <p className="discret">Le fondateur ne vend pas. Le dividende arrive avec le résultat, tous les {nombre(regles.publication)} jours.</p>
        </section>
      </div>
    </div>
  )
}

/** Une barre par résultat publié. Le détail de celle que l'on vise se lit au-dessus. */
export function Resultats({ maison: { teinte, resultats, prochaine, faillite }, bourse: { regles } }: Pick<Props, 'maison' | 'bourse'>) {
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
      <p className="discret">{faillite ? 'Il n’y en aura plus.' : `Entre deux publications, personne ne connaît ses comptes. Le prochain au jour ${nombre(prochaine)}.`}</p>
    </>
  )
}

/** Ce qui fait la valeur d'une action. Une dette se retire : sa barre est claire. */
export function Morceaux({ maison: { teinte, morceaux }, annees }: { maison: VueCotee; annees: number }) {
  const { resultat, caisse, batiments, dette, valeur } = morceaux
  const lignes = [[`${nombre(annees)} ans de résultat`, resultat], ['Caisse', caisse], ['Bâtiments à la revente', batiments], ...(dette === 0 ? [] : [['Dette, à retirer', dette] as const])] as const
  const plus = Math.max(1, ...lignes.map(([, n]) => Math.abs(n)))
  return (
    <>
      <h2>De quoi est fait ce cours</h2>
      <dl className="morceaux">
        {lignes.map(([nom, n]) => <div key={nom}><dt>{nom}</dt><dd className="barre"><i className={`${teinte}${n < 0 ? ' perte' : ''}`} style={{ width: `${100 * Math.abs(n) / plus}%` }} /></dd><dd>{centime(n)}</dd></div>)}
        <div className="total"><dt>Valeur d’une action</dt><dd className="barre" /><dd>{centime(valeur)}</dd></div>
      </dl>
      <p className="discret">D’après ses derniers comptes publiés. Le cours rejoint cette valeur en quelques semaines. Un gros achat l’en écarte.</p>
    </>
  )
}

/** Un ordre. Les prix viennent du serveur : rien ne s'achète sans avoir vu le prix moyen. */
export function Ordre({ maison, bourse, caisse, onEchanger }: Pick<Props, 'maison' | 'bourse' | 'caisse' | 'onEchanger'>) {
  const { regles } = bourse
  const [vente, setVente] = useState(false)
  const sens = vente ? maison.vente : maison.achat
  const [saisie, setSaisie] = useState(() => String(Math.max(1, Math.min(500, maison.achat.auPlus))))
  const n = Number(saisie)
  const { ordre, refus, aJour } = useOrdre(maison, vente ? -n : n, `${bourse.jour} ${maison.cours} ${caisse} ${maison.joueur.actions}`)
  const changer = (v: boolean) => { setVente(v); setSaisie(String(Math.max(1, Math.min(500, (v ? maison.vente : maison.achat).auPlus)))) }
  const verbe = vente ? 'Vendre' : 'Acheter'
  return (
    <section className="carte ordre" aria-label="Acheter ou vendre">
      <form onSubmit={(e) => { e.preventDefault(); if (ordre && aJour) onEchanger(ordre.actions) }}>
        <div className="choix" role="group" aria-label="Le sens de l’ordre">
          <button type="button" aria-pressed={!vente} onClick={() => changer(false)}>Acheter</button>
          <button type="button" aria-pressed={vente} onClick={() => changer(true)}>Vendre</button>
        </div>
        <label className="quantite"><span>Nombre d’actions</span><input type="number" inputMode="numeric" min={1} max={Math.max(1, sens.auPlus)} step={1} value={saisie} onChange={(e) => setSaisie(e.target.value)} /></label>
        {sens.auPlus > 1 && <input type="range" aria-label="Nombre d’actions" min={1} max={sens.auPlus} step={1} value={Math.min(sens.auPlus, n || 1)} onChange={(e) => setSaisie(e.target.value)} />}
        <p className="discret">{limiter(sens, vente, regles)}</p>
        {refus && <p className="alerte" role="alert">Refusé : {refus}.</p>}
        {ordre && <dl>
          <dt>Cours actuel</dt><dd>{centime(ordre.cours)}</dd>
          <dt>Prix moyen de {vente ? 'cette vente' : 'cet achat'}</dt><dd>{centime(ordre.prix)}</dd>
          <dt>{vente ? 'À recevoir' : 'À payer'}, avec {regles.frais} de frais</dt><dd>{euros(ordre.total)}</dd>
          <dt>Caisse après</dt><dd>{euros(ordre.caisse)}</dd>
          <dt>Votre part après</dt><dd>{part(ordre.part)}</dd>
        </dl>}
        {sens.auPlus > 0 && <Pente sens={sens} vente={vente} teinte={maison.teinte} ordre={ordre} />}
        <button type="submit" className="principal" disabled={!ordre || !aJour}>{ordre ? `${verbe} ${nombre(Math.abs(ordre.actions))} action${Math.abs(ordre.actions) > 1 ? 's' : ''} pour ${euros(ordre.total)}` : verbe}</button>
      </form>
    </section>
  )
}

/** Jusqu'où va l'ordre, et pourquoi pas plus loin. */
export function limiter({ auPlus, limite }: VueSens, vente: boolean, { parJour, plafond }: VueBourse['regles']): string {
  const jusque = auPlus > 0 ? `Jusqu’à ${nombre(auPlus)} aujourd’hui : ` : ''
  const raisons: Record<Limite, string> = {
    jour: auPlus > 0 ? `il s’échange au plus ${nombre(parJour)} % d’une maison par jour.` : 'Il ne s’échangera plus d’actions de cette maison aujourd’hui.',
    moitie: auPlus > 0 ? `vous aurez alors ${nombre(plafond)} % de cette maison, le plus possible.` : `Vous avez ${nombre(plafond)} % de cette maison : on ne peut pas en avoir plus.`,
    caisse: auPlus > 0 ? 'votre caisse ne permet pas plus.' : 'Votre caisse ne suffit pas pour une action.',
    portefeuille: auPlus > 0 ? 'c’est tout ce que vous avez.' : `Vous n’avez pas d’action ${vente ? 'à vendre' : 'de cette maison'}.`,
  }
  return jusque + raisons[limite]
}

const LARGE = 1000, HAUT = 100

/** Le prix moyen selon la taille de l'ordre, et celui que l'on prépare. */
function Pente({ sens: { prix }, vente, teinte, ordre }: { sens: VueSens; vente: boolean; teinte: string; ordre: VueOrdre | null }) {
  const debut = prix[0], fin = prix.at(-1)
  if (!debut || !fin || debut === fin) return null
  const bas = Math.min(debut.prix, fin.prix), haut = Math.max(debut.prix, fin.prix)
  const y = (p: number) => 1 - (p - bas) / (haut - bas || 1)
  const n = ordre ? Math.abs(ordre.actions) : 0
  return (
    <figure className="pente">
      <figcaption className="discret">{vente ? 'Plus on vend, plus le prix baisse' : 'Plus on achète, plus le prix monte'}</figcaption>
      <div className="trace">
        <svg viewBox={`0 0 ${LARGE} ${HAUT}`} preserveAspectRatio="none" aria-hidden="true">
          <line className="zero" x1={0} x2={LARGE} y1={HAUT} y2={HAUT} />
          <path className={teinte} d={`M${prix.map((p) => `${LARGE * p.actions / fin.actions},${(HAUT * y(p.prix)).toFixed(2)}`).join(' L')}`} />
        </svg>
        {ordre && n <= fin.actions && (ordre.actions < 0) === vente && <span className={`point ${teinte}`} style={{ left: `${100 * n / fin.actions}%`, top: `${100 * Math.min(1, Math.max(0, y(ordre.prix)))}%` }} />}
      </div>
      <p className="discret"><span>1 action : {centime(debut.prix)}</span><span>{nombre(fin.actions)} : {centime(fin.prix)}</span></p>
    </figure>
  )
}

/** Le devis de l'ordre que l'on prépare. L'ancien reste affiché en attendant le nouveau, mais ne se passe plus. */
function useOrdre({ id }: VueCotee, actions: number, moment: string): { ordre: VueOrdre | null; refus: string; aJour: boolean } {
  const possible = Number.isSafeInteger(actions) && actions !== 0
  const cle = `${id} ${actions} ${moment}`
  const [recu, setRecu] = useState<{ cle: string; ordre: VueOrdre | null; refus: string } | null>(null)
  useEffect(() => {
    if (!possible) return
    let la = true
    lireOrdre({ maison: id, actions }).then((ordre) => { if (la) setRecu({ cle, ordre, refus: '' }) }, (e: Error) => { if (la) setRecu({ cle, ordre: null, refus: e.message }) })
    return () => { la = false }
  }, [id, actions, possible, cle])
  return possible && recu ? { ...recu, aJour: recu.cle === cle } : { ordre: null, refus: '', aJour: false }
}
