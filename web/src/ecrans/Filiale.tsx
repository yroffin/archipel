import { useState } from 'react'
import type { VueBourse, VueControle, VueCotee } from '../api/contrat'
import { centime, euros, nombre } from '../textes'
import { Confirmer } from './Confirmer'
import { Ordre } from './Ordre'

/** Ce que l'on fait de la bourse. Chaque ordre part au serveur, qui peut le refuser. */
export interface OrdresDeBourse {
  /** Achète des actions au public, ou lui en vend si le nombre est négatif. Sur sa propre maison, c'est un rachat ou une émission. */
  echanger: (maison: string, actions: number) => void
  /** Achète au fondateur d'une filiale. */
  acheterAuFondateur: (maison: string, actions: number) => void
  /** Fixe ce que verse sa maison ou une filiale, en pourcentage du résultat. */
  verser: (maison: string, pourcentage: number) => void
  absorber: (maison: string) => void
  /** Met sa maison en bourse. */
  entrer: () => void
}

interface Props { maison: VueCotee; controle: VueControle; bourse: VueBourse; caisse: number; ordres: OrdresDeBourse }

/** Une maison que l'on contrôle : elle continue seule, et l'on décide de son dividende, puis de l'absorber. */
export function Filiale({ maison: m, controle, bourse, caisse, ordres }: Props) {
  const { regles } = bourse, aPayer = controle.absorption
  return (
    <section className="carte filiale" aria-label="Votre filiale">
      <h2>{m.nom} est votre filiale</h2>
      <p className="discret">Vous en avez plus de la moitié. Elle continue seule, avec sa caisse à elle, et ne casse plus ses prix face à vous.</p>
      <div className="volets">
        <div>
          <h3>Son dividende</h3>
          <Dividende maison={m} onVerser={(p) => ordres.verser(m.id, p)} />
        </div>
        <div>
          <h3>Acheter à son fondateur</h3>
          <p className="discret">Il vend {nombre(regles.prime)} % au-dessus du cours, autant que vous voulez le même jour.</p>
          <Ordre maison={m} bourse={bourse} caisse={caisse} sens={['fondateur']} onPasser={(n) => ordres.acheterAuFondateur(m.id, n)} />
        </div>
        <div>
          <h3>L’absorber</h3>
          <p>Vous payez toutes les actions des autres au prix de son fondateur : <strong>{euros(aPayer)}</strong>.</p>
          <p className="discret">Ses bâtiments, leurs liens, sa caisse et sa dette sont alors à vous, et elle quitte la partie.</p>
          {controle.refus
            ? <><button type="button" disabled>Absorber {m.nom}</button><p className="discret">{controle.refus.charAt(0).toLocaleUpperCase('fr')}{controle.refus.slice(1)}.</p></>
            : <Confirmer libelle={`Absorber ${m.nom}`} onOui={() => ordres.absorber(m.id)}>Vous payez {euros(aPayer)}. C’est définitif.</Confirmer>}
        </div>
      </div>
    </section>
  )
}

/** La part du résultat que verse une maison. Elle ne part au serveur qu'avec le bouton. */
export function Dividende({ maison: { vous, versement, resultats, prochaine }, onVerser }: { maison: VueCotee; onVerser: (pourcentage: number) => void }) {
  const [choisi, setChoisi] = useState(versement)
  const dernier = resultats.at(-1)?.dividende ?? 0
  return (
    <form className="versement" onSubmit={(e) => { e.preventDefault(); onVerser(choisi) }}>
      <label className="quantite"><span>Dividende</span><output>{nombre(choisi)} % du résultat</output>
        <input type="range" aria-label="La part du résultat versée en dividende" min={0} max={100} step={5} value={choisi} aria-valuetext={`${nombre(choisi)} % du résultat`} onChange={(e) => setChoisi(Number(e.target.value))} /></label>
      <p className="discret">{dernier > 0 && `${centime(dernier)} par action la dernière fois. `}{vous ? 'Ce qui va aux autres quitte votre caisse, votre part y reste.' : 'Chaque actionnaire en reçoit sa part, et vous la vôtre.'} Versé au prochain résultat, s’il est positif : jour {nombre(prochaine)}.</p>
      <button type="submit" disabled={choisi === versement}>{choisi === versement ? `${nombre(versement)} % aujourd’hui` : `Verser ${nombre(choisi)} %`}</button>
    </form>
  )
}
