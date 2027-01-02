import { useCallback, useEffect, useRef, useState } from 'react'
import type { VueAchat, VueDetails, VueMatiere, VueOffreAchat, Voie } from '../api/contrat'
import { lireOffre } from '../api/direct'
import { duree, euros, nombre, suivre } from '../textes'

interface Props {
  batiment: string
  details: VueDetails
  /** Le nom de celle que l'on vient chercher, vide sinon. */
  matiere: string
  onFournir: (produit: string, voie: Voie, parJour: number) => void
  /** Dit si un contrat repart tout seul à sa fin. */
  onReconduire: (produit: string, reconduit: boolean) => void
}

const voies: Record<Voie, string> = { contrat: 'Contrat local', importation: 'Importation' }

/** Ce qu'un atelier achète ailleurs que chez vous, et de quoi acheter plus. */
export function Ailleurs({ batiment, details: { matieres, manques }, matiere, onFournir, onReconduire }: Props) {
  const [ouvert, setOuvert] = useState(() => matiere !== '' || matieres.some((m) => manques.includes(m.nom) && m.achats.length === 0))
  const ici = useRef<HTMLDetailsElement>(null)
  const amener = useRef(matiere !== '') // une fois : ensuite, c'est le joueur qui fait défiler
  const arriver = useCallback(() => {
    if (!amener.current) return
    amener.current = false
    ici.current?.scrollIntoView({ block: 'start' })
    ici.current?.querySelector('summary')?.focus({ preventScroll: true })
  }, [])
  if (matieres.length === 0) return null
  const achats = matieres.flatMap((m) => m.achats.map((a) => ({ m, a })))
  return (
    <section>
      {achats.length > 0 && <>
        <h3>Acheté ailleurs</h3>
        <ul className="achats">{achats.map(({ m, a }) => <Achat key={`${m.id} ${a.voie}`} matiere={m} achat={a} onFournir={onFournir} onReconduire={onReconduire} />)}</ul>
      </>}
      <details ref={ici} open={ouvert} onToggle={(e) => setOuvert(e.currentTarget.open)}>
        <summary>Se fournir ailleurs</summary>
        {ouvert && <Commande batiment={batiment} matieres={matieres} voulue={matiere || manques[0] || ''} onPret={arriver} onFournir={(...achat) => { setOuvert(false); onFournir(...achat) }} />}
      </details>
    </section>
  )
}

/** Un achat en cours : ce qu'il coûte, jusqu'à quand, et ce qui s'est perdu. */
function Achat({ matiere: { id, nom }, achat, onFournir, onReconduire }: { matiere: VueMatiere; achat: VueAchat } & Pick<Props, 'onFournir' | 'onReconduire'>) {
  const { voie, perdu, bloquee, arretee, reconduit } = achat
  return (
    <li>
      <strong>{nom} : {voies[voie].toLocaleLowerCase('fr')}</strong>
      {suivre(achat).map((ligne) => <p key={ligne}>{ligne}</p>)}
      {perdu > 0 && <p className="alerte">La réserve était pleine hier : {nombre(perdu)} payés et perdus.</p>}
      {bloquee && <p className="alerte">La caisse ne suffit pas : rien n’est parti hier.</p>}
      {voie === 'contrat' && <button type="button" onClick={() => onReconduire(id, !reconduit)}>{reconduit ? 'Ne pas reconduire' : 'Reconduire'}</button>}
      {voie === 'importation' && !arretee && <button type="button" onClick={() => onFournir(id, 'importation', 0)}>Arrêter l’importation</button>}
    </li>
  )
}

/** Le choix d'une matière, d'un vendeur et d'une quantité. Rien ne s'achète sans avoir vu le prix et la marge. */
function Commande({ batiment, matieres, voulue, onPret, onFournir }: { batiment: string; matieres: readonly VueMatiere[]; voulue: string; onPret: () => void; onFournir: Props['onFournir'] }) {
  const [choisie, setChoisie] = useState(() => matieres.find((m) => m.nom === voulue)?.id ?? matieres[0]?.id)
  const [preferee, setPreferee] = useState<Voie>('contrat')
  const [saisie, setSaisie] = useState<string | null>(null) // tant que rien n'est saisi, la quantité suit le vendeur
  const m = matieres.find((x) => x.id === choisie) ?? matieres[0]!
  const signe = m.achats.some((a) => a.voie === 'contrat'), contrat = !signe && m.offre > 0
  const voie = contrat ? preferee : 'importation'
  const besoin = m.manque || m.consommation // rien ne manque : il vient remplacer ce qui lui est livré
  const defaut = voie === 'contrat' ? Math.min(m.offre, besoin) : besoin
  const parJour = saisie === null ? defaut : Number(saisie)
  const { offre, refus, aJour } = useOffre(batiment, m, voie, parJour)
  const pret = offre !== null || refus !== ''
  useEffect(() => { if (pret) onPret() }, [pret, onPret]) // pas avant : la commande n'a pas encore sa hauteur
  const change = voie === 'importation' && m.achats.some((a) => a.voie === voie && !a.arretee)
  return (
    <form className="commande" onSubmit={(e) => { e.preventDefault(); if (offre && aJour) onFournir(m.id, voie, parJour) }}>
      {matieres.length > 1 && (
        <select aria-label="Matière" value={m.id} onChange={(e) => { setChoisie(e.target.value); setSaisie(null) }}>
          {matieres.map((x) => <option key={x.id} value={x.id}>{x.nom}</option>)}
        </select>
      )}
      <div className="choix" role="group" aria-label="Vendeur">
        {(['contrat', 'importation'] as const).map((v) => <button key={v} type="button" aria-pressed={v === voie} disabled={v === 'contrat' && !contrat} onClick={() => { setPreferee(v); setSaisie(null) }}>{voies[v]}</button>)}
      </div>
      {signe ? <p className="discret">Votre contrat court encore.</p> : !contrat && <p className="discret">{m.produite ? 'Le producteur de la ville n’a plus rien à offrir.' : 'Aucun gisement dans cette ville, donc aucun producteur : faites-en venir par une route, ou de l’étranger.'}</p>}
      <p className="discret">{voie === 'contrat'
        ? `Un producteur de la ville livre dès demain, ${nombre(m.offre)} par jour au plus. Pendant ${duree(m.duree)}, tout se paie, même ce qui ne tient pas en réserve. Il se reconduit ensuite tout seul, au prix du jour ; « Ne pas reconduire » l’arrête à la fin de la période en cours.`
        : `La première livraison arrive ${duree(m.delai)} après la commande. Seul ce que vos bâtiments ne livrent pas part, et se paie au départ. Le prix change chaque semaine ; vous arrêtez quand vous voulez.`}</p>
      <label className="quantite"><span>Par jour <small className="discret">(il en faut {nombre(m.consommation)}{m.livre > 0 && `, vous en livrez ${nombre(m.livre)}`})</small></span>
        <input type="number" inputMode="numeric" min={1} max={voie === 'contrat' ? m.offre : undefined} step={1} value={saisie ?? defaut} onChange={(e) => setSaisie(e.target.value)} /></label>
      {refus && <p className="alerte" role="alert">Refusé : {refus}.</p>}
      {offre && <Chiffres offre={offre} voie={voie} jours={m.duree} />}
      <button type="submit" className="principal" disabled={!offre || !aJour}>{voie === 'contrat' ? `Signer pour ${duree(m.duree)}` : change ? 'Changer la quantité' : 'Commander'}</button>
    </form>
  )
}

/** Ce que donnerait l'achat. Tous les montants viennent du serveur. */
export function Chiffres({ offre: { prix, parJour, engagement, produit, cout, coutActuel, marge, margeActuelle, surplus }, voie, jours }: { offre: VueOffreAchat; voie: Voie; jours: number }) {
  const nom = produit.toLocaleLowerCase('fr')
  return (
    <>
      <dl>
        <dt>Prix d’une unité</dt><dd>{euros(prix)}</dd>
        <dt>Par jour{engagement === 0 && ', au plus'}</dt><dd>{euros(parJour)}</dd>
        {engagement > 0 && <><dt>En tout, sur {duree(jours)}</dt><dd>{euros(engagement)}</dd></>}
        <dt>Coût de revient : {nom}</dt><dd><Devient avant={coutActuel} apres={cout} /></dd>
        {marge !== null && margeActuelle !== null && <><dt>Marge : {nom}</dt><dd className={marge < 0 ? 'alerte' : ''}><Devient avant={margeActuelle} apres={marge} /></dd></>}
      </dl>
      {surplus > 0 && (voie === 'contrat'
        ? <p className="alerte">C’est {nombre(surplus)} de trop par jour tant que vos bâtiments livrent autant : payés, et perdus quand la réserve est pleine.</p>
        : <p className="discret">Tant que vos bâtiments livrent autant, il en partira {nombre(surplus)} de moins par jour.</p>)}
      {marge !== null && marge < 0 && <p className="alerte">À votre prix, vous vendriez à perte.</p>}
    </>
  )
}

const Devient = ({ avant, apres }: { avant: number; apres: number }) => avant === apres ? euros(apres) : <><small>{euros(avant)} → </small>{euros(apres)}</>

/** Demande au serveur ce que donnerait ce choix. Une réponse en retard sur le choix est oubliée ; en l'attendant, la précédente reste, sans pouvoir servir. */
function useOffre(batiment: string, { id, prixImport, offre: reste }: VueMatiere, voie: Voie, parJour: number): { offre: VueOffreAchat | null; refus: string; aJour: boolean } {
  const possible = Number.isInteger(parJour) && parJour > 0
  const cle = `${batiment} ${id} ${voie} ${parJour} ${prixImport} ${reste}`
  const [recu, setRecu] = useState<{ cle: string; offre: VueOffreAchat | null; refus: string } | null>(null)
  useEffect(() => {
    if (!possible) return
    let la = true
    lireOffre({ batiment, produit: id, voie, parJour }).then((offre) => { if (la) setRecu({ cle, offre, refus: '' }) }, (e: Error) => { if (la) setRecu({ cle, offre: null, refus: e.message }) })
    return () => { la = false }
  }, [batiment, id, voie, parJour, possible, cle])
  return possible && recu ? { ...recu, aJour: recu.cle === cle } : { offre: null, refus: '', aJour: false }
}
