import { useEffect, useState } from 'react'
import type { VueBanque, VueEmprunt, VueOffreEmprunt } from '../api/contrat'
import { lireEmprunt } from '../api/direct'
import { euros, nombre } from '../textes'
import { Confirmer } from './Confirmer'
import { Volet } from './Volet'

interface Props {
  banque: VueBanque
  onEmprunter: (montant: number, ans: number) => void
  onRembourser: (numero: number) => void
  onFermer: () => void
}

/** Ce que l'on doit, ce que l'on peut encore emprunter et pourquoi, puis chaque emprunt avec toutes ses échéances. */
export function Banque({ banque, onEmprunter, onRembourser, onFermer }: Props) {
  const { dette, libre, plafond, revente, resultat, jours, partRevente, partResultat, decouvert, emprunts } = banque
  return (
    <Volet nom="Banque" titre="Banque" detail="Emprunter pour grandir" onFermer={onFermer}>
      <dl className="montants">
        <div><dt>Vous devez</dt><dd>{euros(dette)}</dd></div>
        <div><dt>Encore possible</dt><dd>{euros(libre)}</dd></div>
      </dl>
      <p className="discret">Vous pouvez devoir {euros(plafond)} en tout : {part(partRevente)}la revente de vos bâtiments ({euros(revente)}) et {part(partResultat)}votre résultat des {nombre(jours)} derniers jours ({euros(resultat)}{resultat < 0 && ', une perte ne retire rien'}).</p>
      <section aria-label="Nouvel emprunt">
        <h3>Nouvel emprunt</h3>
        <Demande banque={banque} onEmprunter={onEmprunter} />
      </section>
      {emprunts.map((e) => <Emprunt key={e.numero} emprunt={e} onRembourser={onRembourser} />)}
      <p className="discret">Une caisse négative coûte {decouvert} par an, pris chaque jour. Une mensualité est prise même quand la caisse n’y suffit pas.</p>
    </Volet>
  )
}

const part = (pourcentage: number) => pourcentage === 100 ? '' : `${nombre(pourcentage)} % de `
const annees = (ans: number) => `${nombre(ans)} an${ans > 1 ? 's' : ''}`

/** Le choix d'un montant et d'une durée. Rien ne se signe sans avoir vu le taux et la mensualité. */
function Demande({ banque, onEmprunter }: Pick<Props, 'banque' | 'onEmprunter'>) {
  const { durees, minimum, libre } = banque
  const [saisie, setSaisie] = useState(() => String(minimum / 100))
  const [ans, setAns] = useState(durees[0] ?? 1)
  const montant = Math.round(Number(saisie) * 100)
  const { offre, refus, aJour } = useOffre(banque, montant, ans)
  return (
    <form className="commande" onSubmit={(e) => { e.preventDefault(); if (offre && aJour) onEmprunter(montant, ans) }}>
      <label className="quantite"><span>Montant, en euros</span>
        <input type="number" inputMode="numeric" min={minimum / 100} max={Math.max(minimum, libre) / 100} step="any" value={saisie} onChange={(e) => setSaisie(e.target.value)} /></label>
      <div className="choix" role="group" aria-label="Durée">
        {durees.map((d) => <button key={d} type="button" aria-pressed={d === ans} onClick={() => setAns(d)}>{annees(d)}</button>)}
      </div>
      {refus && <p className="alerte" role="alert">Refusé : {refus}.</p>}
      {offre && <Chiffres offre={offre} />}
      <button type="submit" className="principal" disabled={!offre || !aJour}>{offre ? `Emprunter ${euros(montant)}` : 'Emprunter'}</button>
    </form>
  )
}

/** Ce que donnerait l'emprunt. Tous les montants viennent du serveur. */
export function Chiffres({ offre: { taux, mois, mensualite, interets, premiere } }: { offre: VueOffreEmprunt }) {
  return (
    <>
      <dl>
        <dt>Taux par an</dt><dd>{taux}</dd>
        <dt>Chaque mois, {nombre(mois)} fois</dt><dd>{euros(mensualite)}</dd>
        <dt>Intérêts en tout</dt><dd>{euros(interets)}</dd>
        <dt>Première échéance</dt><dd>jour {nombre(premiere)}</dd>
      </dl>
      <p className="discret">Le taux monte avec ce que vous devez. Une fois signé, il ne change plus.</p>
    </>
  )
}

function Emprunt({ emprunt, onRembourser }: { emprunt: VueEmprunt; onRembourser: Props['onRembourser'] }) {
  const { numero, montant, taux, mensualite, reste, payees, echeances, solde, epargne, peutSolder } = emprunt
  return (
    <section aria-label={`Emprunt de ${euros(montant)}`}>
      <h3>Emprunt de {euros(montant)}</h3>
      <dl>
        <dt>Reste dû</dt><dd>{euros(reste)}</dd>
        <dt>Chaque mois, à {taux} par an</dt><dd>{euros(mensualite)}</dd>
      </dl>
      <details open>
        <summary>Échéancier <span className="discret">{nombre(payees)} sur {nombre(echeances.length)} payée{payees > 1 ? 's' : ''}</span></summary>
        <table className="offres echeancier">
          <thead><tr><th>Jour</th><th>À payer</th><th>Intérêts</th><th>Capital</th><th>Reste dû</th></tr></thead>
          <tbody>{echeances.map((x, i) => (
            <tr key={x.jour} className={i < payees ? 'payee' : ''}>
              <td>{nombre(x.jour)}{i < payees && <span className="cache"> payée</span>}</td><td>{euros(x.montant)}</td><td>{euros(x.interets)}</td><td>{euros(x.capital)}</td><td>{euros(x.reste)}</td>
            </tr>
          ))}</tbody>
        </table>
      </details>
      {peutSolder
        ? <Confirmer libelle="Rembourser en avance" onOui={() => onRembourser(numero)}>Vous payez {euros(solde)} aujourd’hui, et vous évitez {euros(epargne)} d’intérêts.</Confirmer>
        : <p className="discret">Rembourser en avance coûterait {euros(solde)} : la caisse n’y suffit pas.</p>}
    </section>
  )
}

/** Demande au serveur ce que donnerait cet emprunt. Une réponse en retard sur le choix est oubliée ; en l'attendant, la précédente reste, sans pouvoir servir. */
function useOffre({ dette, plafond }: VueBanque, montant: number, ans: number): { offre: VueOffreEmprunt | null; refus: string; aJour: boolean } {
  const possible = Number.isSafeInteger(montant) && montant > 0
  const cle = `${montant} ${ans} ${dette} ${plafond}` // le taux dépend de la dette et du plafond, qui change chaque jour
  const [recu, setRecu] = useState<{ cle: string; offre: VueOffreEmprunt | null; refus: string } | null>(null)
  useEffect(() => {
    if (!possible) return
    let la = true
    lireEmprunt({ montant, ans }).then((offre) => { if (la) setRecu({ cle, offre, refus: '' }) }, (e: Error) => { if (la) setRecu({ cle, offre: null, refus: e.message }) })
    return () => { la = false }
  }, [montant, ans, possible, cle])
  return possible && recu ? { ...recu, aJour: recu.cle === cle } : { offre: null, refus: '', aJour: false }
}
