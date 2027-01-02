import type { EtatBatiment, Frein, Souci, Famille, Genre, NomDeZone, Regard, VueAchat, VueAlea, VueAlerte, VueAmont, VueFournisseur, VueMaillon, VueNouvelle, VueObjectif, VueRoute } from './api/contrat'

const entier = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 0 })
const precis = new Intl.NumberFormat('fr-FR', { minimumFractionDigits: 2, maximumFractionDigits: 2 })
const fin = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 2 })
const taux = new Intl.NumberFormat('fr-FR', { style: 'percent', maximumFractionDigits: 0 })

export const nombre = (n: number) => entier.format(n)
/** Ce qu'une ville veut : souvent moins d'une unité par jour. Le serveur a déjà arrondi. */
export const besoin = (n: number) => fin.format(n)
export const pourcent = (n: number) => taux.format(n)
/** Un montant, comme dans le journal : les centimes disparaissent à partir de 100 €. */
export const euros = (centimes: number) => `${(Math.abs(centimes) < 10_000 ? precis : entier).format(centimes / 100)} €`
/** Un montant d'un compte que l'on peut refaire : toujours au centime. */
export const centime = (centimes: number) => `${precis.format(centimes / 100)} €`
/** Un résultat : un gain porte son signe, lui aussi. */
export const gain = (centimes: number) => `${centimes > 0 ? '+ ' : ''}${euros(centimes)}`

/** Une grosse somme, là où la place manque. */
export const court = (centimes: number) => {
  const e = centimes / 100
  return Math.abs(e) >= 1_000_000 ? `${fin.format(e / 1_000_000)} M€` : Math.abs(e) >= 10_000 ? `${entier.format(e / 1_000)} k€` : euros(centimes)
}
const dixieme = new Intl.NumberFormat('fr-FR', { maximumFractionDigits: 1 })
/** Une part, déjà en pourcentage. */
export const part = (p: number) => `${dixieme.format(p)} %`
/** Une évolution, déjà en pourcentage. Les dixièmes disparaissent à partir de 100 %. Rien à comparer : un tiret. */
export const evolution = (p: number | null) => p === null ? '—' : `${p > 0 ? '+ ' : ''}${Math.abs(p) < 100 ? part(p) : `${nombre(p)} %`}`

/** Les jours que couvrent des comptes, et pourquoi ils sont moins nombreux quand une partie a commencé avant eux. */
export const periode = ({ jours, depuis }: { jours: number; depuis?: number | null }) =>
  `${jours > 1 ? `Les ${nombre(jours)} derniers jours` : 'Le dernier jour'}${depuis ? ` : ces comptes commencent au jour ${nombre(depuis)}` : ''}`

const pluriel = (n: number, mot: string) => `${nombre(n)} ${mot}${n > 1 ? 's' : ''}`
/** « de pain », « d’argile » */
const de = (nom: string) => /^[aeiouyàâéèêîôûœ]/i.test(nom) ? `d’${nom.toLocaleLowerCase('fr')}` : `de ${nom.toLocaleLowerCase('fr')}`
/** « à Angers », « au Mans », « aux Sables » */
export const a = (ville: string) => ville.startsWith('Le ') ? `au ${ville.slice(3)}` : ville.startsWith('Les ') ? `aux ${ville.slice(4)}` : `à ${ville}`
/** « d’Angers », « du Mans », « des Sables » */
export const du = (ville: string) => ville.startsWith('Le ') ? `du ${ville.slice(3)}` : ville.startsWith('Les ') ? `des ${ville.slice(4)}` : /^[aeiouyàâéèêîôû]/i.test(ville) ? `d’${ville}` : `de ${ville}`

/** Ce qui fait perdre des clients, du travail ou une commande. Le reste ne fait que gêner. */
export const estGrave = (souci: Souci) => souci === 'retard' || souci === 'rupture' || souci === 'matiere'

/** Un problème en cours : ce qui ne va pas, puis sa cause, chiffrée. */
export function dire(alerte: VueAlerte): { titre: string; cause: string } {
  const { souci, produit, nom, fait, voulu, fournisseurs, parRoute, enGros, suffit, commande, filon, atelier, manquera } = alerte
  const qui = fournisseurs > 1 ? `${nom} et ${pluriel(fournisseurs - 1, 'autre')}` : nom
  switch (souci) {
    case 'retard': return { titre: `Commande ${de(produit)} en retard`, cause: fournisseurs === 0 ? `Aucun atelier n’en fait ici, il en faudrait ${nombre(voulu)} par jour` : `${qui} : ${nombre(fait)} par jour, il en faudrait ${nombre(voulu)}` }
    case 'taille': return { titre: `${nom} trop petite`, cause: `${nombre(fait)} ventes par jour au plus, pour ${pluriel(voulu, 'client')}` }
    case 'epuise': return { titre: `Bientôt moins ${de(produit)}`, cause: `${nom} : encore ${duree(voulu)} à ${nombre(fait)} par jour, puis ${nombre(filon)}${manquera > 0 ? `. Il en manquera ${nombre(manquera)} par jour pour ${atelier}` : ''}` }
    case 'trop': return { titre: `Trop ${de(produit)}`, cause: `${nom} : ${nombre(fait)} en réserve, ${pluriel(voulu, 'vendu')} par jour` }
  }
  const titre = souci === 'rupture' ? `Plus ${de(produit)}` : `Manque ${de(produit)}`
  if (fournisseurs === 0 && parRoute) return { titre, cause: fait > 0 ? `${nom} : ${nombre(fait)} par jour venus d’ailleurs, pour ${pluriel(voulu, 'demandé')}` : `${nom} : rien n’est arrivé par la route hier` }
  if (fournisseurs === 0 && enGros) return { titre, cause: fait > 0 ? `${nom} : ${nombre(fait)} par jour achetés à d’autres, pour ${pluriel(voulu, 'demandé')}` : `${nom} : son fournisseur en gros n’a rien livré hier` }
  if (fournisseurs === 0 && fait > 0 && souci === 'matiere') return { titre, cause: `${nom} : ${nombre(fait)} par jour achetés ailleurs, pour ${pluriel(voulu, 'demandé')}` }
  if (fournisseurs === 0) return { titre, cause: `${nom} : aucun bâtiment relié n’en livre` }
  return { titre, cause: `${qui} : ${nombre(fait)} par jour, pour ${pluriel(voulu, 'demandé')}${commande > 0 ? `. Une commande en a pris ${nombre(commande)}` : ''}${suffit ? '. Les réserves se remplissent' : ''}` }
}

/** Une matière qui manque plus haut dans la chaîne d'un atelier. */
export const remonter = ({ produit, nom, nomVille }: VueAmont): { titre: string; cause: string } =>
  ({ titre: `Manque ${de(produit)} plus haut dans la chaîne`, cause: `${nom}${nomVille ? `, ${a(nomVille)},` : ''} ne peut plus travailler` })

/** Un événement : son nom, ce qu'il change, et jusqu'à quand. */
export function raconter({ sorte, nomVille, famille, produit, effet, debut, fin, commence, jours }: VueAlea, carte: boolean): { titre: string; effet: string; quand: string } {
  const noms = { foire: 'Foire', mode: `Mode : ${produit.toLocaleLowerCase('fr')}`, canicule: 'Canicule', panne: 'Panne' }
  const ecart = `${nombre(Math.abs(effet))} % de ${effet < 0 ? 'moins' : 'plus'}`
  const demande = effet === 100 ? 'la demande double' : `la demande ${effet < 0 ? 'baisse' : 'monte'} de ${nombre(Math.abs(effet))} %`
  return {
    titre: `${noms[sorte]}${carte && nomVille ? ` ${a(nomVille)}` : ''}`,
    effet: {
      foire: `${famille ? familles[famille] : ''} : ${demande}`,
      mode: `Partout, ${demande}`,
      canicule: `Les fermes récoltent ${ecart}`,
      panne: effet === -100 ? 'Les extractions sont arrêtées' : `Les extractions sortent ${ecart}`,
    }[sorte],
    quand: commence ? `jusqu’au jour ${nombre(fin)}${jours > 0 ? ` (encore ${pluriel(jours, 'jour')})` : ' (dernier jour)'}` : `du jour ${nombre(debut)} au jour ${nombre(fin)} (dans ${pluriel(jours, 'jour')})`,
  }
}

/** Ce que dit un maillon d'une chaîne, en deux mots. */
export function rythme({ genre, batiments, etat, fait, vides, parRoute, enGros }: VueMaillon): string {
  if (batiments.length === 0 && parRoute) return 'par la route'
  if (batiments.length === 0 && enGros) return 'en gros'
  if (batiments.length === 0) return 'à ouvrir'
  if (vides > 0) return `${nombre(vides)} vide${vides > 1 ? 's' : ''}`
  switch (etat) {
    case 'manque': return 'à court'
    case 'sature': return batiments.length > 1 ? 'trop petites' : 'trop petite'
    case 'plein': return genre === 'boutique' ? `${nombre(fait)} / j` : 'plein'
    case 'arret': return 'fermé'
    case 'epuise': return 'épuisé'
    case 'panne': return 'en panne'
    case 'marche': return `${nombre(fait)} / j`
  }
}

type Bati = Exclude<Genre, 'ville' | 'libre'>
export const genres: Record<Genre, string> = { ferme: 'Ferme', extraction: 'Extraction', atelier: 'Atelier', boutique: 'Boutique', ville: 'Centre-ville', libre: 'Libre' }

/** Les zones d'une ville, du centre vers dehors. */
export const zones: Record<NomDeZone, string> = { '': 'Hors de la ville', centre: 'Centre', faubourgs: 'Faubourgs', campagne: 'Campagne' }

/** Ce qui est pris d'une ville, et ce qu'elle accepte. */
export const occuper = ({ prises, limite }: { prises: number; limite: number }) => `${pluriel(prises, 'place')} ${prises > 1 ? 'prises' : 'prise'} sur ${nombre(limite)}`

/** Les familles de ce qui se vend, dans l'ordre des écrans. */
export const familles: Record<Famille, string> = { alimentation: 'Alimentation', maison: 'Maison', habillement: 'Habillement', loisirs: 'Loisirs', equipement: 'Équipement' }

/** Ce que les clients d'un produit regardent. */
export const regards: Record<Regard, string> = { prix: 'Ses clients regardent surtout le prix.', qualite: 'Ses clients regardent surtout la qualité.' }

const etats: Record<Bati, Record<Exclude<EtatBatiment, 'epuise' | 'panne'>, string>> = {
  ferme: { marche: 'La récolte suit son cours.', manque: 'La récolte manque.', plein: 'Les greniers sont pleins : l’atelier n’absorbe pas toute la récolte.', sature: 'La ferme est débordée.', arret: 'La ferme est fermée : elle change de produit.' },
  extraction: { marche: 'L’extraction suit son cours, quel que soit le temps.', manque: 'Il n’y a rien à extraire.', plein: 'Les réserves sont pleines : l’atelier n’absorbe pas tout ce qui sort.', sature: 'Le site est débordé.', arret: 'Le site est fermé.' },
  atelier: { marche: 'Les fours tournent à plein.', manque: 'Il manque des matières.', plein: 'Les réserves sont pleines : la boutique ne vend pas assez.', sature: 'L’atelier est débordé.', arret: 'L’atelier est fermé : il change de produit.' },
  boutique: { marche: 'Tous les clients sont servis.', manque: 'Rupture : des clients repartent sans rien, l’atelier ne suit pas.', plein: 'Les rayons sont pleins.', sature: 'Trop de clients : la boutique est trop petite.', arret: 'La boutique est fermée.' },
}
/** L'état d'un bâtiment. Un atelier arrêté dit quelles matières lui manquent. */
export function explication(genre: Genre, etat: EtatBatiment, manques: readonly string[] = []): string {
  if (etat === 'epuise') return 'Le gisement est épuisé : il n’en sort plus qu’un filon, chaque jour et sans fin. Ses frais ne changent pas.'
  if (etat === 'panne') return `Un événement arrête ${genre === 'extraction' ? 'le site' : 'le travail'}. Ses frais continuent${genre === 'extraction' ? ', mais son gisement ne baisse pas' : ''}.`
  return manques.length ? `Il manque des matières : ${manques.join(', ').toLocaleLowerCase('fr')}.` : etats[genre as Bati][etat]
}

/** Ce qui bride un bâtiment, et ce qu'agrandir y changera. */
export function brider(boutique: boolean, frein: Frein): string {
  switch (frein) {
    case 'place': return boutique ? 'Elle est trop petite pour ses clients. Agrandir en servira davantage si ses fournisseurs suivent, mais n’en amènera pas d’autres.' : 'Il travaille à plein, et tout ce qu’il fait trouve preneur. Agrandir lui en fera faire davantage, si tout le reste de sa chaîne suit.'
    case 'clients': return boutique ? 'Elle sert déjà tous ses clients, et peut en servir plus. Agrandir n’amènera pas de clients par lui-même.' : 'On lui prend moins qu’il ne peut faire. Agrandir améliore sa qualité, mais n’amènera pas de clients par lui-même.'
    case 'matieres': return boutique ? 'C’est la marchandise qui lui manque, pas la place. Agrandir n’amènera ni marchandise ni clients par lui-même.' : 'Ce sont les matières qui lui manquent, pas la place. Agrandir n’en amènera pas par lui-même.'
    case 'arret': return 'Il est à l’arrêt : ce n’est pas une question de taille. Agrandir ne le fera pas rouvrir plus tôt.'
    case 'inconnu': return 'Il n’a pas encore travaillé à cette taille. Attendez demain pour savoir ce qui le bride.'
  }
}

/** Où en est un achat, ligne par ligne. */
export function suivre({ voie, parJour, prix, fin, jours, reconduit, arretee, arrivee, enRoute }: VueAchat): string[] {
  if (voie === 'contrat') return [`${nombre(parJour)} par jour à ${euros(prix)}, encore ${pluriel(jours, 'jour')}`, `${reconduit ? 'Reconduit tout seul' : 'Finit'} le jour ${nombre(fin)}`]
  const route = enRoute > 0 ? `${nombre(enRoute)} en route, prochaine arrivée le jour ${nombre(arrivee)}` : 'Rien en route : vos bâtiments suffisent, ou la commande part demain'
  return [arretee ? 'Arrêtée : ce qui est en route arrive' : `Jusqu’à ${nombre(parJour)} par jour, à ${euros(prix)} cette semaine`, route]
}

/** Où en est une route, ligne par ligne. */
export function cheminer({ km, jours, parJour, parUnite, revient, parti, cout, enRoute, arrivee, fermee, bloquee }: VueRoute): string[] {
  const hier = parti > 0 ? `Hier : ${pluriel(parti, 'parti')}, ${euros(cout)} de transport` : 'Rien n’est parti hier. Si cela dure, sa ville prend tout, ou la place manque à l’arrivée'
  return [
    `Transport : ${euros(parUnite)} par unité livrée, qui revient alors à ${euros(revient)}`,
    fermee ? 'Fermée : ce qui est en route arrive' : `Jusqu’à ${nombre(parJour)} par jour, ${nombre(km)} km en ${duree(jours)}`,
    ...(bloquee || (fermee && parti === 0) ? [] : [hier]),
    enRoute > 0 ? `${nombre(enRoute)} en route, prochaine arrivée le jour ${nombre(arrivee)}` : 'Rien en route',
  ]
}

/** Où en est un achat en gros, ligne par ligne. */
export function recevoir({ offre, parJour, recu, paye, bloque }: VueFournisseur): string[] {
  const hier = recu > 0 ? `Hier : ${pluriel(recu, 'reçu')}, pour ${euros(paye)}` : 'Rien reçu hier. Si cela dure, vos bâtiments suffisent, ou il n’a plus d’excédent'
  return [`Jusqu’à ${nombre(parJour)} par jour, à ${euros(offre.prix)}`, ...(bloque && recu === 0 ? [] : [hier])]
}

/** Ce que perd un bâtiment qui se vend ou change de produit. */
export function solder({ du, enRoute }: { du: number; enRoute: number }): string {
  return `${du > 0 ? ` Ses contrats se paient jusqu’au bout, tout de suite : ${euros(du)}.` : ''}${enRoute > 0 ? ` Ce qui est en route, ${pluriel(enRoute, 'unité')}, est perdu.` : ''}`
}

/** Où en est un objectif : « 394 000 € sur 1 000 000 € », « 3 sur 5 villes ». */
export function avancer({ but, fait, voulu }: Pick<VueObjectif, 'but' | 'fait' | 'voulu'>): string {
  if (but === 'caisse') return `${euros(fait)} sur ${euros(voulu)}`
  if (but === 'dernier_debout') return `${nombre(fait)} sur ${nombre(voulu)} ${voulu > 1 ? 'rivaux' : 'rival'} hors jeu`
  return `${nombre(fait)} sur ${pluriel(voulu, but === 'commandes' ? 'commande' : 'ville')}`
}

/** Un nombre de jours. */
export function duree(jours: number): string {
  return jours < 1 ? 'moins d’un jour' : `${nombre(jours)} jour${jours > 1 ? 's' : ''}`
}

/** Ce qui a fait bouger un cours, en peu de mots : la phrase se pose aussi sur une courbe. */
export function bouger({ sorte, par, actions, montant, jours }: VueNouvelle): string {
  switch (sorte) {
    case 'entree': return `Entrée en bourse, ${court(montant)} en ${nombre(jours)} jours`
    case 'resultat': return `Résultat publié : ${court(montant)} en ${nombre(jours)} jours`
    case 'achat': return `${par ? `${par} achète` : 'Vous achetez'} ${pluriel(actions, 'action')}`
    case 'vente': return `${par ? `${par} vend` : 'Vous vendez'} ${pluriel(actions, 'action')}`
    case 'emission': return `Vous émettez ${pluriel(actions, 'action')}`
    case 'rachat': return `Vous rachetez ${pluriel(actions, 'action')}`
    case 'faillite': return 'Faillite'
  }
}
