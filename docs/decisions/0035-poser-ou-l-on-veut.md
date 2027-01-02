# 0035 : poser où l'on veut, et non sur les terrains de la map

Sur la France, on ne construisait que sur 750 terrains écrits dans la map. Ni la place ni la taille d'une ville ne comptaient : toute boutique était à distance 1, et Paris
n'acceptait pas plus de bâtiments que Lorient.

## Sur une map à deux niveaux
- **La place remplace `a_vendre`**, sauf pour une extraction, qui reste sur son gisement. Trois zones autour du centre fixent le prix, les genres permis et la distance
  d'une boutique à ses clients. Les autres terrains de la map ne se vendent plus, et leur sol est libre. Un bâtiment vendu libère sa place, avec son terrain : la règle
  « un terrain revendu redevient ce que dit la map » (0013) ne vaut plus que pour un gisement.
- **Une map à un niveau garde ses terrains.** Ses villes se partagent un seul plateau, où des zones autour de chacune se couperaient.
- **Une ville a un nombre de places** pour les boutiques et les ateliers, qui suit ses habitants. Passer au-dessus de la limite ne ferme rien. Les zones, elles, ne
  dépendent que de la map : une boutique ne change pas de distance parce que sa ville grandit.

## Comment c'est fait
- **Un bâtiment posé vit dans `Monde.Poses`**, avec son id, son nom, sa place, son prix et sa distance. La map ne change pas (0004). `Monde.Noeud` rend un bâtiment, qu'il
  vienne de la map ou d'une pose, et `Monde.Plateaux` dit dans quelle ville est chacun : plus rien ne cherche un bâtiment dans la map seule.
- **Un id posé commence par `pose:`**, ce qu'une map n'a pas le droit de faire, et ne resert jamais. Une place vendue s'oublie quand plus aucune route n'en arrive.
- **Une place s'arrondit au dixième** : la même à l'écran et dans la partie enregistrée.
- **La page demande son verdict au serveur** pour la place sous la souris, par `GET /api/placement`, et l'ordre refait le même calcul. Une seule question part à la fois,
  toujours pour la dernière place, et un clic attend le verdict de la sienne.
- **Un concurrent essaie les places dans un ordre fixe**, du centre vers dehors, une couronne tous les 0,5, avec l'angle d'or entre deux essais. Rien n'est tiré au hasard : la
  même partie donne les mêmes places. Il prend la zone la moins chère, ou la plus proche du centre pour une boutique.
- **La part de terrains qu'il laisse (0031) est devenue une part des places libres au premier jour.** Il en laisse toujours une, et n'ouvre rien dans une ville où une commande attend
  une réponse.

## Les chiffres
- **Le centre fait 14, les faubourgs 22, la campagne 34**, et non 12, 20 et 30 comme prévu d'abord. Avec 12, il ne restait que 6 places de boutique au centre de Tours, pour 17
  places libres dans la ville, et davantage quand elle grandira. Avec 14, il en reste 14.
- **Ils ne peuvent guère grandir plus** : les ateliers du début sont à 15,9 du centre et les fermes à 22,9, et chacun doit rester dans sa zone.
- **Le centre gagne une unité tous les 100 000 habitants au-delà de 60 000**, jusqu'à 15,5.
- **La campagne va 3 plus loin que le bâtiment ou le gisement le plus éloigné.**

Sur la France, sans aucun ordre du joueur, caisse au bout de trois ans, pour deux graines :

| | Terrains de la map | Places libres |
| --- | --- | --- |
| Joueur | de 0,90 à 0,93 M€ | 0,90 M€ |
| Régie Brumeval | de 14,0 à 19,1 M€ | de 8,0 à 11,6 M€ |
| Comptoir Vantour | de 8,3 à 8,6 M€ | de 5,2 à 5,6 M€ |
| Ateliers Corvaine | de 7,2 à 8,7 M€ | de 6,0 à 6,6 M€ |

Les rayons de 12 et de 14 donnent les mêmes caisses : les concurrents ne remplissent aucune zone. Ils posent de 209 à 236 bâtiments en trois ans, dont 14 à 16 boutiques, toutes au
centre. Aucune maison ne fait faillite.

## Conséquences
- Une partie d'avant garde ses bâtiments où ils sont. Ses terrains sans gisement disparaissent, et laissent leur sol libre.
- Les deux grands concurrents gagnent moins à trois ans, et restent loin devant le joueur qui ne fait rien.
- `cartes/france.yaml` garde ses terrains, que plus rien ne lit : les retirer déplacerait les bâtiments du début, placés après eux.
- Un jour où rien ne se décide prend environ 1,5 ms de plus.
