import { useEffect, useState } from 'react'
import type { DemandePrix, DemandeTravaux, DemandeVitesse, Etat } from './contrat'

/** Suit la partie. Le navigateur reprend lui-même le direct quand il est coupé. */
export function useDirect(): { etat: Etat | null; relie: boolean } {
  const [etat, setEtat] = useState<Etat | null>(null)
  const [relie, setRelie] = useState(false)
  useEffect(() => {
    const source = new EventSource('/api/direct')
    source.onopen = () => setRelie(true)
    source.onerror = () => setRelie(false)
    source.onmessage = (message: MessageEvent<string>) => setEtat(JSON.parse(message.data) as Etat)
    return () => source.close()
  }, [])
  return { etat, relie }
}

/** Envoie un ordre. Un refus lève une erreur, avec le message du serveur. */
async function envoyer(chemin: string, corps: object): Promise<void> {
  const reponse = await fetch(`/api/${chemin}`, { method: 'POST', headers: { 'Content-Type': 'application/json' }, body: JSON.stringify(corps) })
  if (reponse.ok) return
  const refus = await reponse.json().catch(() => null) as { message?: string } | null
  throw new Error(refus?.message ?? 'le serveur ne répond pas')
}

export const ordres = {
  prix: (demande: DemandePrix) => envoyer('prix', demande),
  travaux: (demande: DemandeTravaux) => envoyer('travaux', demande),
  vitesse: (demande: DemandeVitesse) => envoyer('vitesse', demande),
  recommencer: () => envoyer('recommencer', {}),
}
