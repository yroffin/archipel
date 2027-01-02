import { useCallback, useEffect, useRef, useState } from 'react'
import type { Famille } from '../api/contrat'
import { ordres, useDirect } from '../api/direct'
import { Vue } from '../rendu/vue'
import { Bandeau } from './Bandeau'
import { Banque } from './Banque'
import { Bourse } from './Bourse'
import { BilanObjectif } from './BilanObjectif'
import { Cartes } from './Cartes'
import { Colonne } from './Colonne'
import { Commandes } from './Commandes'
import { Comptes } from './Comptes'
import { Fiche } from './Fiche'
import { FicheTerrain } from './FicheTerrain'
import { FicheVille } from './FicheVille'
import { Fin } from './Fin'
import { Gauche } from './Gauche'
import { Journal } from './Journal'
import { aller, basculer, basculerBourse, basculerProduits, choisir, choisirProduit, DEPART, echapper, type Projet, projeter, versLaCarte, voirCotee, voirProduit } from './navigation'
import { Partie } from './Partie'
import { BarrePoser, FichePoser, usePlacement } from './Poser'
import { cleDeRoute, type Expedier, FicheRoute } from './Routes'
import { Produits } from './Produits'
import type { Gestes } from './Revendre'

export function Jeu() {
  const [navigation, naviguer] = useState(DEPART)
  const { ville: entree, choisi, matiere, venues, volet, projet, produits, produit, bourse, cotee } = navigation
  const entiere = produits || bourse // une page qui remplace la vue
  const { etat, relie } = useDirect(entree)
  const [cartes, setCartes] = useState(false) // le choix d'une nouvelle partie
  const [famille, setFamille] = useState<Famille | null>(null) // la même sur tous les écrans, et d'une ville à l'autre
  const [refus, setRefus] = useState('')
  const bouton = useRef<HTMLButtonElement | null>(null) // celui de la page ouverte
  const surLaCarte = etat?.niveaux === 2 && etat.ville === ''
  const entrer = (ville: string, batiment?: string, matiere?: string) => naviguer((n) => aller(n, ville, batiment, matiere))
  const ouvrir = (id: string | null, matiere?: string) => naviguer((n) => choisir(n, id, matiere))
  const ouvrirProduit = useCallback((id: string | null) => naviguer((n) => choisirProduit(n, id)), []) // la vitrine se referait avec une autre
  const clic = useRef<(id: string | null) => void>(ouvrir)
  useEffect(() => { clic.current = surLaCarte ? (id) => id && !etat.routes.some((r) => cleDeRoute(r) === id) ? entrer(id) : ouvrir(id) : ouvrir })
  const toile = useRef<HTMLCanvasElement>(null)
  const vue = useRef<Vue | null>(null)

  useEffect(() => {
    if (!toile.current) return
    const nouvelle = new Vue(toile.current, (id) => clic.current(id))
    vue.current = nouvelle
    return () => { nouvelle.liberer(); vue.current = null }
  }, [])
  useEffect(() => {
    if (!entiere) return
    vue.current?.arreter()
    return () => vue.current?.reprendre()
  }, [entiere])
  useEffect(() => { if (etat && !entiere) vue.current?.montrer(etat, choisi) }, [etat, choisi, entiere])
  const placement = etat?.ville === entree && !entiere ? etat.placement : null // en arrivant, l'état est encore celui d'où l'on vient
  const preparer = (voulu: Projet | null) => naviguer((n) => projeter(n, voulu))
  const verdict = usePlacement(vue, entree, projet, placement, (lieu) => { if (projet) donner(ordres.placement({ ville: entree, ...projet, ...lieu }).then(() => preparer(null))) })

  useEffect(() => {
    const touche = (e: KeyboardEvent) => {
      if (e.key !== 'Escape') return
      if (cartes) return setCartes(false)
      if (volet || entiere) bouton.current?.focus() // le clavier ne se perd pas avec la page
      naviguer(echapper)
    }
    addEventListener('keydown', touche)
    return () => removeEventListener('keydown', touche)
  }, [cartes, volet, entiere])

  const donner = (ordre: Promise<void>) => { ordre.then(() => setRefus(''), (e: Error) => setRefus(e.message)) }
  const fermerVolet = () => { bouton.current?.focus(); naviguer((n) => ({ ...n, volet: null })) }
  const joueur = etat?.maisons.find((m) => m.joueur)
  const maison = etat?.maisons.find((m) => m.batiments.some((b) => b.id === choisi))
  const batiment = maison?.batiments.find((b) => b.id === choisi)
  const expedier: Expedier = (de, a, parJour) => donner(ordres.route({ de, a, parJour }))
  const ville = etat?.villes.find((v) => v.id === choisi)
  const terrain = etat?.terrains.find((t) => t.id === choisi)
  const offres = etat?.villes.find((v) => v.gros.some((o) => o.batiment === choisi))?.gros ?? []
  const revendre: Gestes['onRevendre'] = (de, a, parJour) => donner(ordres.rayonEnGros({ de, a, parJour }))
  const aBatir = etat?.terrains.find((t) => t.usages.some((u) => u.genre === 'boutique')) // là où l'on ne choisit pas sa place, une boutique neuve prend un terrain à vendre
  const poserBoutique = placement ? (produit: string) => preparer({ genre: 'boutique', produits: [produit] }) : aBatir ? () => ouvrir(aBatir.id) : null

  return (
    <>
      <Colonne navigation={navigation} offres={etat?.commandes.filter((c) => !c.acceptee).length} menace={etat?.menace != null} dernier={(b) => { if (b) bouton.current = b }} onCarte={() => naviguer(versLaCarte)} onProduits={() => naviguer(basculerProduits)} onBourse={() => naviguer(basculerBourse)} onVolet={(v) => naviguer((n) => basculer(n, v))} />
      <canvas ref={toile} className="vue" tabIndex={projet ? 0 : undefined} hidden={entiere} aria-label="Le graphe du commerce en 3D" />
      {etat && joueur && <>
        <Bandeau etat={etat} maison={joueur} page={bourse ? { nom: 'Bourse', detail: etat.maisons.find((m) => m.id === cotee)?.nom, onRetour: () => naviguer((n) => voirCotee(n, null)) } : null} onVitesse={(vitesse) => donner(ordres.vitesse({ vitesse }))} onCarte={() => entrer('')} />
        {produits
          ? <Produits etat={etat} bilan={joueur.comptes?.bilan.parProduit} choisi={produit} famille={famille} couvert={volet !== null} onChoisir={ouvrirProduit} onFamille={setFamille} />
          : bourse
          ? <Bourse etat={etat} cotee={cotee} onVoir={(id) => naviguer((n) => voirCotee(n, id))} ordres={{
              echanger: (maison, actions) => donner(ordres.actions({ maison, actions })),
              acheterAuFondateur: (maison, actions) => donner(ordres.fondateur({ maison, actions })),
              verser: (maison, pourcentage) => donner(ordres.dividende({ maison, pourcentage })),
              absorber: (maison) => donner(ordres.absorption({ maison })),
              entrer: () => donner(ordres.entree()),
            }} />
          : <Gauche etat={etat} choisi={choisi} onChoisir={ouvrir} onEntrer={entrer} onDefendre={() => naviguer((n) => voirCotee(n, joueur.id))} />}
        {volet === 'commandes' && <Commandes commandes={etat.commandes} onAccepter={(numero) => donner(ordres.commande({ numero }))} onRythme={(numero, vite) => donner(ordres.rythme({ numero, vite }))} onVoir={entrer} onPoser={(ou, produit) => naviguer((n) => projeter(aller(n, ou), { genre: 'atelier', produits: [produit] }))} onFermer={fermerVolet} />}
        {volet === 'comptes' && joueur.comptes && <Comptes bilan={joueur.comptes.bilan} famille={famille} onFamille={setFamille} onProduit={(id) => naviguer((n) => voirProduit(n, id))} onFermer={fermerVolet} onEntrer={entrer} />}
        {volet === 'banque' && <Banque banque={etat.banque} onEmprunter={(montant, ans) => donner(ordres.emprunt({ montant, ans }))} onRembourser={(numero) => donner(ordres.remboursement({ numero }))} onFermer={fermerVolet} />}
        {volet === 'journal' && <Journal journal={etat.journal} onFermer={fermerVolet} />}
        {volet === 'partie' && <Partie etat={etat} onNouvelle={() => setCartes(true)} onFermer={fermerVolet} />}
        {placement && <BarrePoser placement={placement} ville={etat.villes.find((v) => v.id === etat.ville)} projet={projet} verdict={verdict} onProjet={preparer} />}
        {placement && projet && <FichePoser placement={placement} projet={projet} verdict={verdict} onProjet={preparer} />}
        {!volet && !entiere && <>
          {maison && batiment && (
            <Fiche key={`${batiment.id} ${venues}`} maison={maison} batiment={batiment} matiere={matiere} jour={etat.jour} routes={etat.niveaux === 2 ? etat.routes : null} onRoute={expedier} offre={offres.find((o) => o.batiment === batiment.id)} offres={offres} onRevendre={revendre} onPoser={poserBoutique} acheteurs={joueur.batiments.filter((b) => b.details?.fournisseurs.some((f) => f.offre.batiment === batiment.id))} alertes={etat.alertes} evenements={etat.evenements} onChoisir={ouvrir} onFermer={() => ouvrir(null)}
              onPrix={(produit, prix) => donner(ordres.prix({ batiment: batiment.id, produit, prix }))}
              onAgrandir={() => donner(ordres.travaux({ batiment: batiment.id }))}
              onRayon={(produit, ouvert) => donner(ordres.rayon({ batiment: batiment.id, produit, ouvert }))}
              onProduit={(produit) => donner(ordres.produit({ batiment: batiment.id, produit }))}
              onLien={(de, a, ouvert) => donner(ordres.lien({ de, a, ouvert }))}
              onPriorite={(a) => donner(ordres.priorite({ de: batiment.id, a }))}
              onFournir={(produit, voie, parJour) => donner(ordres.fourniture({ batiment: batiment.id, produit, voie, parJour }))}
              onReconduire={(produit, reconduit) => donner(ordres.reconduction({ batiment: batiment.id, produit, reconduit }))}
              onNegoce={(de, a, parJour) => donner(ordres.negoce({ de, a, parJour }))}
              onGros={(prix) => donner(ordres.gros({ batiment: batiment.id, prix }))}
              onExclure={(ville, exclue) => donner(ordres.exclusion({ ville, exclue }))}
              onVendre={() => donner(ordres.vente({ batiment: batiment.id }))} />
          )}
          {surLaCarte && choisi && <FicheRoute key={choisi} routes={etat.routes.filter((r) => cleDeRoute(r) === choisi)} onRoute={expedier} onEntrer={entrer} onFermer={() => ouvrir(null)} />}
          {terrain && (
            <FicheTerrain key={terrain.id} terrain={terrain} onFermer={() => ouvrir(null)}
              onConstruire={(genre, produits) => donner(terrain.genre === 'libre' ? ordres.construction({ noeud: terrain.id, genre, produits }) : ordres.achat({ noeud: terrain.id }))} />
          )}
          {ville && !surLaCarte && <FicheVille key={ville.id} ville={ville} evenements={etat.evenements} maisons={etat.maisons.filter((m) => !m.absorbee)} famille={famille} onFamille={setFamille} onChoisir={ouvrir} onRevendre={revendre} onPoser={poserBoutique} onPublicite={(budget) => donner(ordres.publicite({ ville: ville.id, budget }))} onFermer={() => ouvrir(null)} />}
        </>}
      </>}
      {etat?.objectif?.issue?.bilan && joueur?.comptes && !etat.finie && <BilanObjectif objectif={etat.objectif} issue={etat.objectif.issue} comptes={joueur.comptes} dette={etat.banque.dette} onContinuer={() => donner(ordres.suite())} onNouvelle={() => setCartes(true)} />}
      {etat?.finie && <Fin etat={etat} onNouvelle={() => setCartes(true)} />}
      {cartes && <Cartes onFermer={() => setCartes(false)} onChoisir={(carte) => { setCartes(false); entrer(''); donner(ordres.recommencer({ carte })) }} />}
      {!relie && <p className="panneau message" role="status">Connexion au serveur du jeu…</p>}
      {relie && refus && <p className="panneau message alerte" role="alert">Refusé : {refus}.</p>}
      {relie && !refus && etat?.jour === 1 && etat.vitesse === 0 && !cartes && !entiere && !volet && <p className="panneau message">Le temps est en pause. Choisissez ×1 en haut à droite pour ouvrir boutique.</p>}
    </>
  )
}
