import { Fragment, useState } from 'react'
import type { Etat, VueAlerte, VueChaine, VueMaison, VueMenace, VueTerrain, VueVille } from '../api/contrat'
import { a, dire, du, estGrave, euros, genres, nombre, part, rythme } from '../textes'
import { Evenements } from './Evenements'
import { Icone } from './Icones'
import { BonnesTerres } from './Recoltes'
import { ListeDesRoutes } from './Routes'
import { Pays } from './Pays'

interface Props {
  etat: Etat
  choisi: string | null
  /** Ouvre une fiche, et de quoi y acheter une matière si elle est donnée. */
  onChoisir: (id: string, matiere?: string) => void
  /** Entre dans une ville, et y ouvre la fiche d'un bâtiment s'il est donné. */
  onEntrer: (ville: string, batiment?: string, matiere?: string) => void
  /** Montre la maison du joueur en bourse, quand un rival peut la prendre. */
  onDefendre: () => void
}

/** Le seul panneau de gauche : ce qui demande une décision, puis ce que l'on a ici. Il se replie. */
export function Gauche({ etat, choisi, onChoisir, onEntrer, onDefendre }: Props) {
  const [replie, setReplie] = useState(false)
  const carte = etat.niveaux === 2 && etat.ville === ''
  const joueur = etat.maisons.find((m) => m.joueur), rivaux = etat.maisons.filter((m) => !m.joueur)
  const n = etat.alertes.length + (etat.menace ? 1 : 0)
  const titre = etat.ville ? 'À régler ici' : 'À régler'
  if (replie) return <button type="button" className="panneau deplier" aria-expanded={false} onClick={() => setReplie(false)}><Icone nom="deplier" />{titre} <span className="compte">{nombre(n)}</span></button>
  return (
    <section className="panneau gauche" aria-label={carte ? 'Vos villes' : 'Votre commerce ici'}>
      <header>
        <h2>{titre}</h2>
        <span className="compte">{nombre(n)}</span>
        <button type="button" className="fermer" aria-expanded aria-label="Replier" title="Replier" onClick={() => setReplie(true)}><Icone nom="replier" /></button>
      </header>
      <ARegler alertes={etat.alertes} menace={etat.menace} carte={carte} onDefendre={onDefendre} onVoir={(x) => carte ? onEntrer(x.ville, x.batiment) : onChoisir(x.batiment)}
        onAilleurs={(x) => carte ? onEntrer(x.ville, x.ailleurs, x.produit) : onChoisir(x.ailleurs, x.produit)} />
      <Evenements evenements={etat.evenements} ville={etat.ville} carte={carte} onVoir={(ville) => carte ? onEntrer(ville, ville) : onChoisir(ville)} />
      {carte
        ? <><Pays villes={etat.villes} comptes={joueur?.comptes?.bilan.villes ?? []} jours={joueur?.comptes?.bilan.jours ?? 0} onEntrer={onEntrer} />
          <ListeDesRoutes routes={etat.routes} choisi={choisi} onChoisir={onChoisir} />
          <BonnesTerres villes={etat.villes} onEntrer={onEntrer} /></>
        : <>
          {joueur && <Chaines chaines={etat.chaines} maison={joueur} choisi={choisi} onChoisir={onChoisir} />}
          <Marches villes={etat.villes} choisi={choisi} onChoisir={onChoisir} />
          <Terrains titre={etat.placement ? 'Gisements à vendre' : 'Terrains à vendre'} terrains={etat.terrains} choisi={choisi} onChoisir={onChoisir} />
          <Concurrents maisons={rivaux} choisi={choisi} onChoisir={onChoisir} />
        </>}
    </section>
  )
}

/** Au-delà, le reste attend derrière un clic : les plus graves viennent d'abord. */
const MONTREES = 5

/** Les problèmes en cours, et d'abord un rival qui peut prendre la maison. Un clic mène au bâtiment en cause, un autre à l'atelier qui peut acheter ce qui manque. */
export function ARegler({ alertes, menace = null, carte, onVoir, onAilleurs, onDefendre }: { alertes: readonly VueAlerte[]; menace?: VueMenace | null; carte: boolean; onVoir: (alerte: VueAlerte) => void; onAilleurs: (alerte: VueAlerte) => void; onDefendre: () => void }) {
  if (alertes.length === 0 && !menace) return <p className="calme">Rien à régler : tout suit son cours.</p>
  const liste = (montrees: readonly VueAlerte[]) => (
    <ul className="alertes">
      {montrees.map((x) => {
        const { titre, cause } = dire(x)
        return (
          <li key={`${x.souci} ${x.ville} ${x.batiment} ${x.produit}`}>
            <button type="button" onClick={() => onVoir(x)}>
              <Forme grave={estGrave(x.souci)} />
              <strong>{titre}{carte && ` ${a(x.nomVille)}`}</strong>
              <span className="discret">{cause}</span>
            </button>
            {x.ailleurs && <button type="button" className="lien" onClick={() => onAilleurs(x)}>Se fournir ailleurs</button>}
          </li>
        )
      })}
    </ul>
  )
  const reste = alertes.length - MONTREES
  return (
    <>
      {menace && (
        <ul className="alertes">
          <li><button type="button" onClick={onDefendre}>
            <Forme grave />
            <strong>{menace.nom} peut prendre votre maison</strong>
            <span className="discret">Sa part : {part(menace.part)}. Voir comment vous défendre</span>
          </button></li>
        </ul>
      )}
      {alertes.length > 0 && liste(alertes.slice(0, MONTREES))}
      {reste > 0 && <details><summary>{reste > 1 ? `${nombre(reste)} autres problèmes` : '1 autre problème'}</summary>{liste(alertes.slice(MONTREES))}</details>}
    </>
  )
}

/** Un rond quand on perd des clients, du travail ou une commande, un carré pour le reste : la couleur ne dit pas tout. */
export function Forme({ grave }: { grave: boolean }) {
  return <span className={`forme ${grave ? 'grave' : 'gene'}`} role="img" aria-label={grave ? 'Grave' : 'Gênant'} />
}

const ennuis = { manque: true, sature: true, panne: true, arret: false, epuise: false, plein: false, marche: null } as const

/** Une ligne par produit vendu, de la matière à la boutique. Un maillon ouvre son bâtiment, ou la liste s'ils sont plusieurs. */
export function Chaines({ chaines, maison, choisi, onChoisir }: { chaines: readonly VueChaine[]; maison: VueMaison; choisi: string | null; onChoisir: (id: string) => void }) {
  const [ouvert, setOuvert] = useState('')
  if (chaines.length === 0) return null
  return (
    <section className="chaines" aria-label="Vos chaînes">
      <h3>Vos chaînes</h3>
      {chaines.map((c) => (
        <div key={c.nom} role="group" aria-label={c.nom || 'Sans débouché'}>
          <h4>{c.nom || 'Sans débouché'}</h4>
          <div className="maillons">
            {c.maillons.map((m, i) => {
              const cle = `${c.nom} ${i}`, plusieurs = m.batiments.length > 1, absent = m.batiments.length === 0, grave = ennuis[m.etat]
              const nom = m.genre === 'boutique' ? (plusieurs ? 'Boutiques' : 'Boutique') : m.nom
              return (
                <Fragment key={cle}>
                  {i > 0 && c.nom && <span className="vers" aria-hidden="true">›</span>}
                  <button type="button" className={`maillon ${absent ? (m.parRoute || m.enGros ? 'venu' : 'absent') : m.etat}`} disabled={absent} title={genres[m.genre]} aria-pressed={choisi !== null && m.batiments.includes(choisi)}
                    aria-expanded={plusieurs ? ouvert === cle : undefined} onClick={() => plusieurs ? setOuvert(ouvert === cle ? '' : cle) : onChoisir(m.batiments[0]!)}>
                    <span>{nom}</span>
                    <small>{!absent && grave !== null && <Forme grave={grave} />}{rythme(m)}</small>
                  </button>
                </Fragment>
              )
            })}
          </div>
          {c.maillons.map((m, i) => ouvert === `${c.nom} ${i}` && m.batiments.length > 1 && (
            <ul key={i} className="lieux">
              {m.batiments.map((id) => <li key={id}><button type="button" className="lien" aria-pressed={id === choisi} onClick={() => onChoisir(id)}>{maison.batiments.find((b) => b.id === id)?.nom}</button></li>)}
            </ul>
          ))}
        </div>
      ))}
    </section>
  )
}

/** Les centres-villes d'ici : leur marché, d'un clic. */
function Marches({ villes, choisi, onChoisir }: { villes: readonly VueVille[]; choisi: string | null; onChoisir: (id: string) => void }) {
  return (
    <section className="lieux" aria-label="Les centres-villes">
      {villes.map((v) => <button key={v.id} type="button" className="lien" aria-pressed={v.id === choisi} onClick={() => onChoisir(v.id)}>Le marché {du(v.nom)}</button>)}
    </section>
  )
}

/** Là où l'on choisit sa place, il ne reste à vendre que des gisements. */
function Terrains({ titre, terrains, choisi, onChoisir }: { titre: string; terrains: readonly VueTerrain[]; choisi: string | null; onChoisir: (id: string) => void }) {
  if (terrains.length === 0) return null
  return (
    <details>
      <summary>{titre} <span className="discret">{nombre(terrains.length)}, dès {euros(Math.min(...terrains.map((t) => t.prix)))}</span></summary>
      <ul className="lieux">
        {terrains.map((t) => <li key={t.id}><button type="button" className="lien" aria-pressed={t.id === choisi} onClick={() => onChoisir(t.id)}>{t.nom}</button> <span className="discret">{euros(t.prix)}</span></li>)}
      </ul>
    </details>
  )
}

/** Un accès au clavier à ce que la vue montre des autres. */
function Concurrents({ maisons, choisi, onChoisir }: { maisons: readonly VueMaison[]; choisi: string | null; onChoisir: (id: string) => void }) {
  const n = maisons.reduce((total, m) => total + m.batiments.length, 0)
  if (n === 0) return null
  return (
    <details>
      <summary>Chez les concurrents <span className="discret">{nombre(n)}</span></summary>
      {maisons.map((m) => m.batiments.length > 0 && (
        <ul key={m.id} className="lieux" aria-label={m.nom}>
          {m.batiments.map((b) => <li key={b.id}><span><span className={`puce ${m.teinte}`} /><button type="button" className="lien" title={m.nom} aria-pressed={b.id === choisi} onClick={() => onChoisir(b.id)}>{b.nom}</button></span></li>)}
        </ul>
      ))}
    </details>
  )
}
