import { useEffect, useRef, useState } from 'react'
import type { Famille } from '../api/contrat'
import { ordres, useDirect } from '../api/direct'
import { Vue } from '../rendu/vue'
import { Bandeau } from './Bandeau'
import { Cartes } from './Cartes'
import { Comptes } from './Comptes'
import { Fiche } from './Fiche'
import { FicheTerrain } from './FicheTerrain'
import { FicheVille } from './FicheVille'
import { Marche } from './Marche'
import { Pays } from './Pays'
import { Produits } from './Produits'

export function Jeu() {
  const [entree, setEntree] = useState('') // la ville où l'on est entré, vide sur la carte
  const { etat, relie } = useDirect(entree)
  const [choisi, setChoisi] = useState<string | null>(null)
  const [menu, setMenu] = useState<'cartes' | 'comptes' | null>(null)
  const [produits, setProduits] = useState(false) // la page des produits remplace la vue du commerce
  const [produit, setProduit] = useState<string | null>(null)
  const [famille, setFamille] = useState<Famille | null>(null) // la même sur tous les écrans, et d'une ville à l'autre
  const boutonProduits = useRef<HTMLButtonElement>(null)
  const [refus, setRefus] = useState('')
  const surLaCarte = etat?.niveaux === 2 && etat.ville === ''
  const aller = (ville: string) => { setProduits(false); setChoisi(null); setEntree(ville) }
  const clic = useRef<(id: string | null) => void>(setChoisi)
  useEffect(() => { clic.current = surLaCarte ? (id) => { if (id) aller(id) } : setChoisi })
  const toile = useRef<HTMLCanvasElement>(null)
  const vue = useRef<Vue | null>(null)

  useEffect(() => {
    if (!toile.current) return
    const nouvelle = new Vue(toile.current, (id) => clic.current(id))
    vue.current = nouvelle
    return () => { nouvelle.liberer(); vue.current = null }
  }, [])
  useEffect(() => {
    if (!produits) return
    vue.current?.arreter()
    return () => vue.current?.reprendre()
  }, [produits])
  useEffect(() => { if (etat && !produits) vue.current?.montrer(etat, choisi) }, [etat, choisi, produits])

  useEffect(() => {
    const touche = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      if (menu) setMenu(null)
      else if (produits) {
        setProduits(false)
        boutonProduits.current?.focus() // le clavier ne se perd pas avec la page
      }
      else if (choisi) setChoisi(null)
      else setEntree('')
    }
    addEventListener('keydown', touche)
    return () => removeEventListener('keydown', touche)
  }, [menu, choisi, produits])

  const donner = (ordre: Promise<void>) => { ordre.then(() => setRefus(''), (e: Error) => setRefus(e.message)) }
  const joueur = etat?.maisons.find((m) => m.joueur)
  const maison = etat?.maisons.find((m) => m.batiments.some((b) => b.id === choisi))
  const batiment = maison?.batiments.find((b) => b.id === choisi)
  const ville = etat?.villes.find((v) => v.id === choisi)
  const terrain = etat?.terrains.find((t) => t.id === choisi)

  return (
    <>
      <canvas ref={toile} className="vue" hidden={produits} aria-label="Le graphe du commerce en 3D" />
      {etat && joueur && <>
        <Bandeau etat={etat} maison={joueur} produits={produits} boutonProduits={boutonProduits} onProduits={() => setProduits(!produits)} onVitesse={(vitesse) => donner(ordres.vitesse({ vitesse }))} onComptes={() => setMenu('comptes')} onCartes={() => setMenu('cartes')} />
        {produits ? <Produits etat={etat} choisi={produit} famille={famille} onChoisir={setProduit} onFamille={setFamille} /> : <>
          {surLaCarte
            ? <Pays villes={etat.villes} onEntrer={aller} />
            : <Marche maisons={etat.maisons} villes={etat.villes} terrains={etat.terrains} famille={famille} onFamille={setFamille} choisi={choisi} onChoisir={setChoisi} onRetour={etat.ville ? () => aller('') : undefined} />}
          {maison && batiment && (
            <Fiche key={batiment.id} maison={maison} batiment={batiment} onFermer={() => setChoisi(null)}
              onPrix={(produit, prix) => donner(ordres.prix({ batiment: batiment.id, produit, prix }))}
              onAgrandir={() => donner(ordres.travaux({ batiment: batiment.id }))}
              onRayon={(produit, ouvert) => donner(ordres.rayon({ batiment: batiment.id, produit, ouvert }))}
              onProduit={(produit) => donner(ordres.produit({ batiment: batiment.id, produit }))}
              onLien={(de, a, ouvert) => donner(ordres.lien({ de, a, ouvert }))}
              onPriorite={(a) => donner(ordres.priorite({ de: batiment.id, a }))}
              onVendre={() => donner(ordres.vente({ batiment: batiment.id }))} />
          )}
          {terrain && (
            <FicheTerrain key={terrain.id} terrain={terrain} onFermer={() => setChoisi(null)}
              onConstruire={(genre, produits) => donner(terrain.genre === 'libre' ? ordres.construction({ noeud: terrain.id, genre, produits }) : ordres.achat({ noeud: terrain.id }))} />
          )}
          {ville && <FicheVille ville={ville} famille={famille} onFamille={setFamille} onFermer={() => setChoisi(null)} />}
          <section className="panneau journal">
            <h2>Journal</h2>
            <ul>{etat.journal.map((e, i) => <li key={etat.journal.length - i}><span className="discret">Jour {e.jour}</span> {e.texte}</li>)}</ul>
          </section>
        </>}
      </>}
      {etat?.finie && (
        <div className="panneau message fin" role="alertdialog" aria-label="Fin de la partie">
          <h2>Votre maison a fait faillite</h2>
          <p>Elle aura tenu {etat.jour} jours.</p>
          <button type="button" className="principal" onClick={() => setMenu('cartes')}>Nouvelle partie</button>
        </div>
      )}
      {menu === 'comptes' && joueur?.comptes && <Comptes bilan={joueur.comptes.bilan} onFermer={() => setMenu(null)} onEntrer={(id) => { setMenu(null); aller(id) }} />}
      {menu === 'cartes' && <Cartes onFermer={() => setMenu(null)} onChoisir={(carte) => { setMenu(null); aller(''); donner(ordres.recommencer({ carte })) }} />}
      {!relie && <p className="panneau message" role="status">Connexion au serveur du jeu…</p>}
      {relie && refus && <p className="panneau message alerte" role="alert">Refusé : {refus}.</p>}
      {relie && !refus && etat?.jour === 1 && etat.vitesse === 0 && !menu && !produits && <p className="panneau message">Le temps est en pause. Choisissez ×1 en haut à droite pour ouvrir boutique.</p>}
    </>
  )
}
