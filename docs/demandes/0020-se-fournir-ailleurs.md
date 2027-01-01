# 0020 : se fournir ailleurs

## Pourquoi
Quand un gisement se vide, toute la chaîne s'arrête : il n'y a parfois aucun autre site à vendre dans la ville. Et une ville sans sable
n'aura jamais de carafes. Le joueur doit pouvoir combler un manque en payant plus cher, le temps de trouver mieux ou pour de bon.

## Ce qui change
- Un atelier peut acheter une matière première qui lui manque, de deux façons :

| | Contrat local | Importation |
| --- | --- | --- |
| Vendeur | un producteur indépendant de la ville | l'étranger |
| Prix, face au coût de revient | 50 % de plus, fixé à la signature | deux fois plus, et il varie de 15 % au plus chaque semaine |
| Première livraison | le lendemain | 10 jours après la commande |
| Quantité par jour | limitée : environ la moitié de ce qu'un atelier de niveau 1 consomme | libre |
| Engagement | 60 jours, tout est payé, même ce qui ne tient pas en réserve | aucun : on arrête quand on veut, ce qui est en route arrive |

- Le joueur choisit la quantité par jour. Avant de valider, il voit le prix par unité, et ce que devient la marge du produit vendu.
- Ses propres fermes et extractions passent d'abord. Un achat ne fait que compléter.
- **À régler** propose « Se fournir ailleurs » quand une matière manque, et quand un gisement a moins de 90 jours devant lui.
- La fiche de l'atelier montre ses achats en cours : quantité, prix, date de fin ou de prochaine arrivée. Un contrat prévient 7 jours avant sa
  fin, et se renouvelle d'un clic au prix du jour.
- Les Comptes montrent ces achats à part, pour voir ce que coûte une mine vide.
- Les prix, les délais et les limites sont dans `config/fournisseurs.yaml`.

## Critères d'acceptation
- [ ] Quand un puits est vide et qu'un contrat de gaz est signé, alors l'atelier reçoit son gaz dès le lendemain, au prix signé.
- [ ] Quand une importation est commandée, alors rien n'arrive avant 10 jours, puis la quantité choisie arrive chaque jour.
- [ ] Quand le puits du joueur suffit, alors l'importation du jour est réduite d'autant, et il ne paie que ce qui part.
- [ ] Quand la réserve est pleine, alors un contrat est payé quand même, et la fiche le dit.
- [ ] Quand la quantité demandée dépasse ce qu'offre le producteur local, alors le contrat est refusé et rien n'est payé.
- [ ] Quand la caisse ne couvre pas une importation, alors rien ne part et le journal le dit.
- [ ] Quand une partie est enregistrée puis rechargée, alors ce qui est en route n'est ni perdu ni doublé, et les contrats continuent.
- [ ] Quand l'atelier est vendu ou change de produit, alors son importation s'arrête, et ce qui reste dû de son contrat est payé et annoncé avant.
- [ ] Quand le coût de revient d'un produit est affiché, alors il compte le prix vraiment payé pour ses matières.
- [ ] Quand une panne arrête les extractions de la ville (0019), alors les contrats et les importations continuent.
- [ ] Quand deux parties ont la même graine et les mêmes ordres, alors les prix d'importation sont les mêmes.

## Hors sujet
Acheter à un rival ou lui vendre (0010), un produit déjà transformé, vendre à l'étranger, la monnaie et les droits de douane, les achats des
rivaux (0007), rompre un contrat.

## Tranché
- Sans nœud ni lien : la proposition ci-dessous est retenue.
- Le coût de revient suit les prix vraiment payés aux deux endroits : dans la boutique, pour ce qu'elle a en rayon, et sur la page Produits, en
  moyenne sur les stocks du joueur.

## Ce qui était à trancher
- « Tout ce qui circule passe par un lien » (`AGENTS.md`) : un vendeur extérieur n'a pas de nœud. Proposition : un achat vit dans `Monde` et
  arrive directement à l'atelier, sans nœud ni lien. C'est une décision à écrire.
- Le producteur local est indépendant, et non un rival : dans les trois villes de départ, aucun rival n'extrait de gaz, de sable ni d'argile.
