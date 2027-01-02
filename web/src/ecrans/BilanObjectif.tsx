import type { VueComptes, VueIssue, VueObjectif } from '../api/contrat'
import { avancer, euros, gain, nombre } from '../textes'

interface Props {
  objectif: VueObjectif
  issue: VueIssue
  comptes: VueComptes
  dette: number
  onContinuer: () => void
  onNouvelle: () => void
}

/** La fin de l'objectif, réussi ou non. Le temps attend que l'on choisisse la suite. */
export function BilanObjectif({ objectif, issue, comptes: { tresorerie, bilan }, dette, onContinuer, onNouvelle }: Props) {
  const resultat = bilan.total.resultat
  return (
    <div className="panneau message fin bilan" role="alertdialog" aria-labelledby="bilan-titre" aria-describedby="bilan-objectif">
      <h2 id="bilan-titre">{issue.gagnee ? 'Partie gagnée' : 'Partie perdue'}</h2>
      <p id="bilan-objectif">{issue.gagnee ? `Objectif atteint le jour ${nombre(issue.jour)}` : 'L’échéance est passée'} : {objectif.texte}.</p>
      <span className="jauge" aria-hidden="true"><i style={{ width: `${Math.min(100, Math.max(0, 100 * objectif.fait / objectif.voulu))}%` }} /></span>
      <dl>
        <div><dt>Objectif</dt><dd>{avancer(objectif)}</dd></div>
        <div><dt>Caisse</dt><dd>{euros(tresorerie)}</dd></div>
        <div><dt>Dette à la banque</dt><dd>{euros(dette)}</dd></div>
        {objectif.apport > 0 && <div><dt>Reçu du public, non compté</dt><dd>{euros(objectif.apport)}</dd></div>}
        <div><dt>Résultat sur {nombre(bilan.jours)} jour{bilan.jours > 1 ? 's' : ''}</dt><dd className={resultat < 0 ? 'perdu' : ''}>{gain(resultat)}</dd></div>
      </dl>
      <p className="discret">Le temps est arrêté. La partie peut continuer, sans objectif.</p>
      <div className="choix">
        <button type="button" className="principal" autoFocus onClick={onContinuer}>Continuer</button>
        <button type="button" onClick={onNouvelle}>Nouvelle partie</button>
      </div>
    </div>
  )
}
