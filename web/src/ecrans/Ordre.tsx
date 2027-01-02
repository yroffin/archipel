import { useEffect, useState } from 'react'
import type { Limite, VueBourse, VueCotee, VueOrdre, VueSens } from '../api/contrat'
import { lireFondateur, lireOrdre } from '../api/direct'
import { centime, euros, nombre, part } from '../textes'

/** Ce que l'on peut faire : acheter ou vendre au public, ou acheter au fondateur d'une filiale. */
export type Sens = 'achat' | 'vente' | 'fondateur'

interface Props {
  maison: VueCotee
  bourse: VueBourse
  caisse: number
  /** Un seul, ou plusieurs entre lesquels choisir. */
  sens: readonly [Sens, ...Sens[]]
  /** Donne l'ordre. Une vente a un nombre négatif. */
  onPasser: (actions: number) => void
}

/** Sur sa propre maison, on n'achète ni ne vend : un rachat fait disparaître des actions, une émission en crée. */
const mots = (sens: Sens, vous: boolean) => sens === 'vente'
  ? vous ? { verbe: 'Émettre', ceci: 'cette émission' } : { verbe: 'Vendre', ceci: 'cette vente' }
  : vous ? { verbe: 'Racheter', ceci: 'ce rachat' } : { verbe: 'Acheter', ceci: 'cet achat' }

/** Un ordre. Les prix viennent du serveur : rien ne s'achète sans avoir vu le prix moyen. */
export function Ordre({ maison, bourse, caisse, sens: possibles, onPasser }: Props) {
  const { regles } = bourse, { vous } = maison
  const borner = (s: Sens) => s === 'fondateur' && maison.controle ? maison.controle.fondateur : s === 'vente' ? maison.vente : maison.achat
  // On commence par ce qui se peut aujourd'hui : qui a toutes ses actions n'a rien à racheter.
  const [sens, setSens] = useState<Sens>(() => possibles.find((s) => borner(s).auPlus > 0) ?? possibles[0])
  const proposer = (s: Sens) => String(Math.max(1, Math.min(500, borner(s).auPlus)))
  const [saisie, setSaisie] = useState(() => proposer(sens))
  const n = Number(saisie), borne = borner(sens), vente = sens === 'vente', { verbe, ceci } = mots(sens, vous)
  const { ordre, refus, aJour } = useOrdre(maison.id, sens, n, `${bourse.jour} ${maison.cours} ${maison.actions} ${maison.joueur.actions} ${caisse}`)
  return (
    <form className="ordre" onSubmit={(e) => { e.preventDefault(); if (ordre && aJour) onPasser(ordre.actions) }}>
      {possibles.length > 1 && <div className="choix" role="group" aria-label="Le sens de l’ordre">
        {possibles.map((s) => <button key={s} type="button" aria-pressed={s === sens} onClick={() => { setSens(s); setSaisie(proposer(s)) }}>{mots(s, vous).verbe}</button>)}
      </div>}
      <label className="quantite"><span>Nombre d’actions</span><input type="number" inputMode="numeric" min={1} max={Math.max(1, borne.auPlus)} step={1} value={saisie} onChange={(e) => setSaisie(e.target.value)} /></label>
      {borne.auPlus > 1 && <input type="range" aria-label="Nombre d’actions" min={1} max={borne.auPlus} step={1} value={Math.min(borne.auPlus, n || 1)} onChange={(e) => setSaisie(e.target.value)} />}
      <p className="discret">{limiter(borne, regles, bourse.vous.emission)}</p>
      {refus && borne.auPlus > 0 && <p className="alerte" role="alert">Refusé : {refus}.</p>}
      {ordre && <dl>
        <dt>Cours actuel</dt><dd>{centime(ordre.cours)}</dd>
        <dt>{sens === 'fondateur' ? `Prix demandé, ${nombre(regles.prime)} % de plus` : `Prix moyen de ${ceci}`}</dt><dd>{centime(ordre.prix)}</dd>
        <dt>{vente ? 'À recevoir' : 'À payer'}, {sens === 'fondateur' ? 'sans frais' : `avec ${regles.frais} de frais`}</dt><dd>{euros(ordre.total)}</dd>
        <dt>Caisse après</dt><dd>{euros(ordre.caisse)}</dd>
        <dt>Votre part</dt><dd>{part(vous ? maison.fondateur.part : maison.joueur.part)} → {part(ordre.part)}</dd>
      </dl>}
      {ordre?.expose && <p className="alerte">Vous auriez moins de la moitié de votre maison : un rival pourrait la prendre.</p>}
      {borne.auPlus > 0 && <Pente sens={borne} vente={vente} teinte={maison.teinte} ordre={ordre} />}
      <button type="submit" className="principal" disabled={!ordre || !aJour}>{ordre ? `${verbe} ${nombre(Math.abs(ordre.actions))} action${Math.abs(ordre.actions) > 1 ? 's' : ''} pour ${euros(ordre.total)}` : verbe}</button>
    </form>
  )
}

/** Jusqu'où va l'ordre, et pourquoi pas plus loin. `prochaine` est le jour de la prochaine émission possible. */
export function limiter({ auPlus, limite }: VueSens, { parJour, emission }: VueBourse['regles'], prochaine = 0): string {
  const [assez, rien] = ({
    jour: [`il s’échange au plus ${nombre(parJour)} % d’une maison par jour.`, 'Il ne s’échangera plus d’actions de cette maison aujourd’hui.'],
    public: ['le public n’en a pas plus.', 'Le public n’a plus d’actions à vendre.'],
    fondateur: ['le fondateur n’en a pas plus.', 'Le fondateur n’a plus d’actions à vendre.'],
    caisse: ['votre caisse ne permet pas plus.', 'Votre caisse ne suffit pas pour une action.'],
    portefeuille: ['c’est tout ce que vous avez.', 'Vous n’avez pas d’action à vendre.'],
    emission: [`une émission ajoute au plus ${nombre(emission)} % d’actions.`, 'Votre maison a trop peu d’actions pour en émettre.'],
    trimestre: ['', `Prochaine émission possible au jour ${nombre(prochaine)}.`],
    rival: ['avec moins d’actions en tout, un rival aurait plus de la moitié de votre maison.', 'Un rachat donnerait plus de la moitié de votre maison à un rival.'],
  } satisfies Record<Limite, readonly [string, string]>)[limite]
  return auPlus > 0 ? `Jusqu’à ${nombre(auPlus)} aujourd’hui : ${assez}` : rien!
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
function useOrdre(maison: string, sens: Sens, n: number, moment: string): { ordre: VueOrdre | null; refus: string; aJour: boolean } {
  const possible = Number.isSafeInteger(n) && n > 0
  const cle = `${maison} ${sens} ${n} ${moment}`
  const [recu, setRecu] = useState<{ cle: string; ordre: VueOrdre | null; refus: string } | null>(null)
  useEffect(() => {
    if (!possible) return
    let la = true
    const devis = sens === 'fondateur' ? lireFondateur({ maison, actions: n }) : lireOrdre({ maison, actions: sens === 'vente' ? -n : n })
    devis.then((ordre) => { if (la) setRecu({ cle, ordre, refus: '' }) }, (e: Error) => { if (la) setRecu({ cle, ordre: null, refus: e.message }) })
    return () => { la = false }
  }, [maison, sens, n, possible, cle])
  return possible && recu ? { ...recu, aJour: recu.cle === cle } : { ordre: null, refus: '', aJour: false }
}
