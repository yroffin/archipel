import { type ReactNode, useEffect, useState } from 'react'
import type { Etat, VueBourse, VueCotee } from '../api/contrat'
import { lireBourse } from '../api/direct'
import { bouger, centime, court, euros, evolution, gain, nombre, part } from '../textes'
import { Cotee } from './Cotee'
import { Evolution, valeurA } from './Evolution'
import { Proprietaires } from './Proprietaires'

interface Props { etat: Etat; cotee: string | null; onVoir: (maison: string | null) => void; onEchanger: (maison: string, actions: number) => void }

/** Ce que couvrent les courbes, en jours. 0 est toute la partie. */
const PERIODES = [[30, '30 jours'], [90, '90 jours'], [360, 'Un an'], [0, 'Toute la partie']] as const

/** La page de la bourse. Ses courbes sont trop lourdes pour le direct : elle les redemande à chaque journée et après chaque ordre. */
export function Bourse({ etat, cotee, onVoir, onEchanger }: Props) {
  const [jours, setJours] = useState<number>(360)
  const [bourse, setBourse] = useState<VueBourse | null>(null)
  const [erreur, setErreur] = useState('')
  useEffect(() => {
    let la = true
    lireBourse(jours).then((b) => { if (la) { setBourse(b); setErreur('') } }, (e: Error) => { if (la) setErreur(e.message) })
    return () => { la = false }
  }, [etat, jours])
  if (erreur && !bourse) return <p className="panneau message alerte" role="alert">La bourse manque : {erreur}.</p>
  if (!bourse) return null
  const maison = bourse.maisons.find((m) => m.id === cotee)
  const periodes = <Periodes jours={jours} onChoisir={setJours} />
  return (
    <main className="page-bourse" aria-label="Bourse">
      {bourse.maisons.length === 0 ? <Fermee bourse={bourse} />
        : maison ? <Cotee key={maison.id} maison={maison} bourse={bourse} caisse={etat.maisons.find((m) => m.joueur)?.comptes?.tresorerie ?? 0} periodes={periodes} onRetour={() => onVoir(null)} onEchanger={(n) => onEchanger(maison.id, n)} />
        : <Marche bourse={bourse} caisseVisee={etat.objectif?.but === 'caisse' && !etat.objectif.issue} periodes={periodes} onVoir={onVoir} />}
    </main>
  )
}

function Periodes({ jours, onChoisir }: { jours: number; onChoisir: (jours: number) => void }) {
  return <div className="periodes" role="group" aria-label="Ce que montrent les courbes">{PERIODES.map(([n, nom]) => <button key={n} type="button" aria-pressed={n === jours} onClick={() => onChoisir(n)}>{nom}</button>)}</div>
}

/** Avant la première publication, il n'y a rien à échanger. */
export function Fermee({ bourse: { avenir, regles } }: { bourse: VueBourse }) {
  if (avenir.length === 0) return <section className="carte"><h2>La bourse est vide</h2><p>Aucune autre maison ne peut y entrer dans cette partie.</p></section>
  return (
    <section className="carte attente">
      <h2>La bourse n’est pas encore ouverte</h2>
      <p>Une maison y entre le jour où elle publie son premier résultat. Ensuite, elle en publie un tous les {nombre(regles.publication)} jours.</p>
      <Avenir avenir={avenir} />
      <p className="discret">Vous pourrez alors acheter jusqu’à {nombre(regles.plafond)} % de chacune, et toucher votre part de ses dividendes.</p>
    </section>
  )
}

const Avenir = ({ avenir }: Pick<VueBourse, 'avenir'>) => <ul className="avenir">{avenir.map((a) => <li key={a.nom}><i className={`puce ${a.teinte}`} />{a.nom} <span className="discret">au jour {nombre(a.jour)}</span></li>)}</ul>

/** Le marché : qui monte, qui possède quoi, et ce que valent les actions du joueur. */
export function Marche({ bourse, caisseVisee = false, periodes, onVoir }: { bourse: VueBourse; caisseVisee?: boolean | undefined; periodes: ReactNode; onVoir: (maison: string) => void }) {
  const { jour, jours, maisons, avenir, nouvelles, portefeuille: p, regles } = bourse
  const debut = Math.min(...maisons.map((m) => m.courbe[0]?.jour ?? jour))
  const dire = (j: number) => [`Jour ${nombre(j)}`, ...maisons.flatMap((m) => { const c = valeurA(m.courbe, j); return c ? `${m.nom} ${nombre(c.indice)} (${centime(c.cours)})` : [] }),
    ...maisons.flatMap((m) => m.reperes.filter((r) => r.jour === j).map((r) => `${m.nom} : ${minuscule(bouger(r))}`))].join(' · ')
  return (
    <div className="page-marche">
      <section className="carte tendances" aria-label="Qui monte, qui baisse">
        <header><div><h2>Qui monte, qui baisse</h2><p className="discret">Les cours ramenés à 100 {jours === 0 || jour - debut < jours ? 'à leur entrée en bourse' : `il y a ${nombre(jours)} jours`} : on compare des évolutions, pas des prix.</p></div>{periodes}</header>
        <Evolution nom="Les cours, de 100 au départ" graduation={nombre} dire={dire}
          series={maisons.map((m) => ({ nom: m.nom, teinte: m.teinte, points: m.courbe.map((c) => ({ jour: c.jour, valeur: c.indice })), bout: m.faillite ? 'en faillite' : evolution(m.periode) }))} />
      </section>
      <section className="carte" aria-label="Qui possède quoi">
        <h2>Qui possède quoi</h2>
        {maisons.map((m) => <div key={m.id} className="possede"><p>{m.nom}</p><Proprietaires maison={m} /></div>)}
        <Legende maisons={maisons} />
        <p className="discret">Le trait marque la moitié : personne ne vous laisse en avoir plus. Les fondateurs ne vendent pas.</p>
        <p>Votre maison n’est pas cotée : elle est toute à vous.</p>
      </section>
      <section className="carte" aria-label="Les maisons cotées">
        <h2>Les maisons cotées</h2>
        <div className="large"><table className="offres">
          <thead><tr><th>Maison</th><th>Cours</th><th>30 jours</th><th>90 jours</th><th>Toute la maison</th><th>Dernier résultat</th><th>Dividende sur un an</th><th>Vous en avez</th><th>Gain sur vos actions</th></tr></thead>
          <tbody>{maisons.map((m) => (
            <tr key={m.id}>
              <td><i className={`puce ${m.teinte}`} /><button type="button" className="lien" onClick={() => onVoir(m.id)}>{m.nom}</button>{m.faillite && <small className="alerte">en faillite</small>}</td>
              <td>{centime(m.cours)}</td><Ecart valeur={m.mois} /><Ecart valeur={m.trimestre} /><td>{court(m.valeur)}</td>
              <td>{court(m.resultats.at(-1)?.resultat ?? 0)}</td><td>{centime(m.dividende)}</td><td>{m.joueur.actions > 0 ? part(m.joueur.part) : '—'}</td>
              <td className={(m.gain ?? 0) < 0 ? 'alerte' : ''}>{m.gain === null ? '—' : gain(m.gain)}</td>
            </tr>
          ))}</tbody>
        </table></div>
        {avenir.length > 0 && <><h3>Bientôt en bourse</h3><Avenir avenir={avenir} /></>}
        <h3>Ce qui a fait bouger les cours</h3>
        <ul className="secousses">{nouvelles.map((n) => (
          <li key={`${n.nom} ${n.jour} ${n.sorte}`}><span className="discret">Jour {nombre(n.jour)}</span><span><i className={`puce ${n.teinte}`} />{n.nom} : {minuscule(bouger(n))}</span><strong>{n.effet === null ? '' : evolution(n.effet)}</strong></li>
        ))}</ul>
      </section>
      <section className="carte" aria-label="Vos actions des autres">
        <h2>Vos actions des autres</h2>
        {p.gain === null ? <p>Vous n’en avez pas encore. Choisissez une maison pour en acheter.</p> : <>
          <p className="grand">{euros(p.valeur)}</p>
          <p><strong className={p.gain < 0 ? 'alerte' : ''}>{evolution(p.gain)}</strong> depuis l’achat, dividendes compris</p>
          <dl>
            <dt>Payées, avec les frais</dt><dd>{euros(p.paye)}</dd>
            <dt>{p.hausse < 0 ? 'Baisse du cours' : 'Hausse du cours'}</dt><dd>{gain(p.hausse)}</dd>
            <dt>Dividendes reçus</dt><dd>{gain(p.dividendes)}</dd>
          </dl>
          {caisseVisee && <p className="discret">Votre objectif compte l’argent en caisse : pour qu’elles y servent, il faudra les vendre.</p>}
        </>}
        {p.prochaine !== null && <p className="discret">Prochain résultat publié au jour {nombre(p.prochaine)}. S’il est positif, {nombre(regles.dividende)} % en sont versés en dividende.</p>}
      </section>
    </div>
  )
}

const minuscule = (s: string) => s.charAt(0).toLocaleLowerCase('fr') + s.slice(1)

const Ecart = ({ valeur }: { valeur: number | null }) => <td className={(valeur ?? 0) < 0 ? 'alerte' : ''}>{evolution(valeur)}</td>

function Legende({ maisons }: { maisons: readonly VueCotee[] }) {
  return <p className="legendes discret"><span>{maisons.map((m) => <i key={m.id} className={`puce ${m.teinte}`} />)}Fondateur</span><span><i className="puce joueur" />Vous</span><span><i className="puce public" />Public</span></p>
}
