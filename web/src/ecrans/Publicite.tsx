import { useEffect, useState } from 'react'
import type { VueOffrePublicite, VuePublicite, VueVille } from '../api/contrat'
import { lirePublicite } from '../api/direct'
import { duree, euros, part, pourcent } from '../textes'
import { Parts } from './Parts'

interface Props { ville: Pick<VueVille, 'id' | 'notorietes' | 'publicite'>; onPublicite: (budget: number) => void }

/** Qui est connu dans une ville, et ce que l'on y dépense pour l'être davantage. */
export function Publicite({ ville: { id, notorietes, publicite }, onPublicite }: Props) {
  if (notorietes.length === 0) return null
  return (
    <section aria-label="Notoriété et publicité">
      <h3>Qui est connu ici</h3>
      <table className="offres notorietes">
        <thead><tr><th>Maison</th><th /><th>Notoriété</th></tr></thead>
        <tbody>
          {notorietes.map((n) => (
            <tr key={n.teinte}><td><span className={`puce ${n.teinte}`} />{n.teinte === 'joueur' ? 'Vous' : n.maison}</td><td><Parts parts={[n]} /></td><td>{pourcent(n.part)}</td></tr>
          ))}
        </tbody>
      </table>
      {publicite && <>
        <Effet {...publicite} />
        {publicite.bloquee && <p className="alerte">La caisse n’a pas suffi hier : votre publicité n’a pas eu lieu.</p>}
        <Budget key={publicite.budget} ville={id} publicite={publicite} notoriete={notorietes.find((n) => n.teinte === 'joueur')?.part ?? 0} onPublicite={onPublicite} />
      </>}
    </section>
  )
}

/** Être connu amplifie la réputation, bonne ou mauvaise : à dire avant de payer. */
function Effet({ reputation, moyenne, nuit }: VuePublicite) {
  return nuit
    ? <p className="alerte">Votre réputation est de {part(100 * reputation)}, sous la moyenne de {part(100 * moyenne)} : plus on vous connaît, plus vous perdez de clients. Évitez d’abord les ruptures, et agrandissez pour gagner en qualité.</p>
    : <p className="discret">Votre réputation est de {part(100 * reputation)}, pour une moyenne de {part(100 * moyenne)} : plus on vous connaît, plus vous attirez de clients.</p>
}

/** Le budget se saisit en euros, et part en centimes. */
function Budget({ ville, publicite: { budget, maximum }, notoriete, onPublicite }: { ville: string; publicite: VuePublicite; notoriete: number; onPublicite: (budget: number) => void }) {
  const [saisie, setSaisie] = useState(() => budget ? String(budget / 100) : '')
  const voulu = Math.round(Number(saisie) * 100)
  const possible = voulu > 0 && voulu <= maximum
  const { offre, refus } = usePrevision(ville, voulu, possible, notoriete)
  return (
    <form className="commande" onSubmit={(e) => { e.preventDefault(); if (possible) onPublicite(voulu) }}>
      <label className="quantite"><span>Publicité, en euros par jour <small className="discret">({euros(maximum)} au plus)</small></span>
        <input type="number" inputMode="decimal" min={0.01} max={maximum / 100} step="any" value={saisie} onChange={(e) => setSaisie(e.target.value)} /></label>
      {refus && <p className="alerte" role="alert">Refusé : {refus}.</p>}
      {offre && <Prevision offre={offre} />}
      <button type="submit" className="principal" disabled={!possible || voulu === budget}>{budget > 0 ? 'Changer le budget' : 'Faire de la publicité'}</button>
      {budget > 0 && <button type="button" onClick={() => onPublicite(0)}>Arrêter la publicité</button>}
    </form>
  )
}

/** Ce que donnerait un budget tenu chaque jour. Le serveur le calcule. */
export function Prevision({ offre: { part, jours, alors, aTerme } }: { offre: VueOffrePublicite }) {
  return (
    <>
      <dl>
        <dt>Votre notoriété aujourd’hui</dt><dd>{pourcent(part)}</dd>
        <dt>Dans {duree(jours)}</dt><dd>{pourcent(alors)}</dd>
        <dt>Au bout du compte</dt><dd>{pourcent(aTerme)}</dd>
      </dl>
      <p className="discret">Doubler le budget ne double pas l’effet. Sans publicité, on vous oublie peu à peu.</p>
    </>
  )
}

/** Demande au serveur ce que donnerait ce budget. Une réponse en retard sur la saisie est oubliée. */
function usePrevision(ville: string, budget: number, possible: boolean, notoriete: number): { offre: VueOffrePublicite | null; refus: string } {
  const [recu, setRecu] = useState<{ budget: number; offre: VueOffrePublicite | null; refus: string } | null>(null)
  useEffect(() => {
    if (!possible) return
    let la = true
    lirePublicite({ ville, budget }).then((offre) => { if (la) setRecu({ budget, offre, refus: '' }) }, (e: Error) => { if (la) setRecu({ budget, offre: null, refus: e.message }) })
    return () => { la = false }
  }, [ville, budget, possible, notoriete]) // elle part de la notoriété du jour
  return possible && recu?.budget === budget ? recu : { offre: null, refus: '' }
}
