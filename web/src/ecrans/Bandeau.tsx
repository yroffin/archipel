import type { Etat, VueMaison, VueObjectif } from '../api/contrat'
import { avancer, duree, euros, gain, nombre, pourcent } from '../textes'
import { Icone } from './Icones'

interface Props {
  etat: Etat
  maison: VueMaison
  /** La page qui remplace la vue, et ce que l'on y regarde. */
  page?: { nom: string; detail?: string | undefined; onRetour: () => void } | null
  onVitesse: (vitesse: number) => void
  onCarte: () => void
}

/** Ce que montre la petite courbe de la caisse, en jours. */
const COURBE = 60

/** La barre du haut : où l'on est, l'argent, et le temps. */
export function Bandeau({ etat, maison: { comptes }, page = null, onVitesse, onCarte }: Props) {
  const ville = etat.ville ? etat.villes.find((v) => v.id === etat.ville)?.nom : undefined
  return (
    <header className="bandeau">
      {page ? <Chemin de={page.nom} vers={page.detail} onRetour={page.onRetour} /> : <Chemin de={etat.carte} vers={ville} onRetour={onCarte} />}
      <dl>
        {comptes && <>
          <div><dt>Caisse</dt><dd className={comptes.tresorerie < 0 ? 'perte' : ''}>{euros(comptes.tresorerie)}</dd></div>
          <Courbe valeurs={comptes.bilan.caisses.slice(-COURBE)} />
          {comptes.avantFaillite !== null && <div className="menace"><dt>Avant la faillite</dt><dd>il reste {euros(comptes.avantFaillite)}</dd></div>}
          <div><dt>Résultat d’hier</dt><dd className={comptes.ventes < comptes.depenses ? 'perte' : ''}>{gain(comptes.ventes - comptes.depenses)}</dd></div>
          <div><dt>Réputation</dt><dd>{pourcent(comptes.reputation)}</dd></div>
        </>}
        {etat.objectif && !etat.objectif.issue && <But objectif={etat.objectif} />}
        <div><dt>Jour</dt><dd>{nombre(etat.jour)}</dd></div>
      </dl>
      <div className="vitesses" role="group" aria-label="Vitesse du temps">
        {etat.vitesses.map((v) => (
          <button key={v} type="button" aria-pressed={v === etat.vitesse} aria-label={v === 0 ? 'Pause' : undefined} disabled={etat.finie || etat.objectif?.issue?.bilan} onClick={() => onVitesse(v)}>{v === 0 ? <Icone nom="pause" /> : `×${v}`}</button>
        ))}
      </div>
    </header>
  )
}

/** Où l'on est. Le premier nom ramène d'où l'on vient. */
function Chemin({ de, vers, onRetour }: { de: string; vers: string | undefined; onRetour: () => void }) {
  return <p className="chemin">{vers ? <><button type="button" onClick={onRetour}>{de}</button> › <strong>{vers}</strong></> : <strong>{de}</strong>}</p>
}

/** Ce qu'il faut réussir, tant que cela se joue. La phrase entière est dans la page « Partie ». */
function But({ objectif }: { objectif: VueObjectif }) {
  const { texte, fait, voulu, jours } = objectif
  return (
    <div className="but" title={`Objectif : ${texte}`}>
      <dt><span>Objectif : </span>{jours > 0 ? `encore ${duree(jours)}` : 'échéance demain'}</dt>
      <dd>{avancer(objectif)}</dd>
      <dd className="jauge" aria-hidden="true"><i style={{ width: `${Math.min(100, Math.max(0, 100 * fait / voulu))}%` }} /></dd>
    </div>
  )
}

/** La tendance de la caisse, sans chiffres : les comptes les donnent. */
function Courbe({ valeurs }: { valeurs: readonly number[] }) {
  if (valeurs.length < 2) return null
  const haut = Math.max(...valeurs), bas = Math.min(...valeurs)
  return (
    <svg className="tendance" viewBox={`0 0 ${valeurs.length - 1} 20`} preserveAspectRatio="none" aria-hidden="true">
      <polyline points={valeurs.map((v, i) => `${i},${(19 - 18 * (v - bas) / (haut - bas || 1)).toFixed(1)}`).join(' ')} />
    </svg>
  )
}
