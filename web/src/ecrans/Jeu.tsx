import { useEffect, useRef, useState } from 'react'
import { ordres, useDirect } from '../api/direct'
import { Vue } from '../rendu/vue'
import { Bandeau } from './Bandeau'
import { Fiche } from './Fiche'
import { Marche } from './Marche'

export function Jeu() {
  const { etat, relie } = useDirect()
  const [choisi, setChoisi] = useState<string | null>('joueur-boutique')
  const [refus, setRefus] = useState('')
  const toile = useRef<HTMLCanvasElement>(null)
  const vue = useRef<Vue | null>(null)

  useEffect(() => {
    if (!toile.current) return
    const nouvelle = new Vue(toile.current, setChoisi)
    vue.current = nouvelle
    return () => { nouvelle.liberer(); vue.current = null }
  }, [])
  useEffect(() => { if (etat) vue.current?.montrer(etat, choisi) }, [etat, choisi])

  const donner = (ordre: Promise<void>) => { ordre.then(() => setRefus(''), (e: Error) => setRefus(e.message)) }
  const joueur = etat?.maisons.find((m) => m.joueur)
  const maison = etat?.maisons.find((m) => m.batiments.some((b) => b.id === choisi))
  const batiment = maison?.batiments.find((b) => b.id === choisi)

  return (
    <>
      <canvas ref={toile} className="vue" aria-label="L’île de Port-Sauge en 3D" />
      {etat && joueur && <>
        <Bandeau etat={etat} maison={joueur} onVitesse={(vitesse) => donner(ordres.vitesse({ vitesse }))} />
        <Marche maisons={etat.maisons} choisi={choisi} onChoisir={setChoisi} />
        {maison && batiment && (
          <Fiche key={batiment.id} maison={maison} batiment={batiment} onFermer={() => setChoisi(null)}
            onPrix={(prix) => donner(ordres.prix({ batiment: batiment.id, prix }))}
            onAgrandir={() => donner(ordres.travaux({ batiment: batiment.id }))} />
        )}
        <section className="panneau journal">
          <h2>Journal</h2>
          <ul>{etat.journal.map((e, i) => <li key={etat.journal.length - i}><span className="discret">Jour {e.jour}</span> {e.texte}</li>)}</ul>
        </section>
      </>}
      {etat?.finie && (
        <div className="panneau message fin" role="alertdialog" aria-label="Fin de la partie">
          <h2>Votre maison a fait faillite</h2>
          <p>Elle aura tenu {etat.jour} jours.</p>
          <button type="button" className="principal" onClick={() => donner(ordres.recommencer())}>Nouvelle partie</button>
        </div>
      )}
      {!relie && <p className="panneau message" role="status">Connexion au serveur du jeu…</p>}
      {relie && refus && <p className="panneau message alerte" role="alert">Refusé : {refus}.</p>}
      {relie && !refus && etat?.jour === 1 && etat.vitesse === 0 && <p className="panneau message">Le temps est en pause. Choisissez ×1 en haut à droite pour ouvrir boutique.</p>}
    </>
  )
}
