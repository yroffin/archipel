# 0036 : des rivaux qui vendent les produits du joueur

Depuis la décision 0024, un rival n'achetait au joueur que pour se dépanner, dans sa ville, un produit qu'il vendait déjà. Presque personne n'achetait. Maintenant, un rival ouvre
un rayon pour vendre ce que le joueur a en trop, jusqu'à 300 km.

## Ce qui a été choisi
- **C'est un projet de plus dans `expansion.go`**, chiffré comme les autres : ce qu'il rapporte pendant le temps que lui laisse le caractère, moins ce qu'il coûte. L'ancien
  dépannage reste à sa place, chaque semaine.
- **Il passe devant dès qu'il vaut 10 % du meilleur projet** (`gros.seuil`). À valeur égale exigée, une chaîne neuve gagne presque toujours, et le joueur n'aurait eu aucun client. Mais
  ce rayon ne coûte que trois jours de stock et n'a rien à construire. Sous ce seuil, il sert encore quand le meilleur projet est trop cher pour la caisse.
- **L'acheteur paie tout au départ**, la marchandise et le transport. Le joueur est payé le jour même, et n'a pas de dette à suivre. C'est un `Negoce` avec une distance et des envois,
  pas une route : une route relie deux bâtiments d'une même maison (0023).
- **Seuls les rivaux achètent de loin.** Le joueur, lui, achète en gros dans la ville, et les rivaux entre eux aussi.
- **Exclure une ville vaut pour toute la maison, et pour les boutiques seulement.** Le but est de ne pas se faire concurrence avec ses propres produits. Un atelier qui achète une matière
  ne prend pas de clients au joueur.
- **Un rayon garde qu'il a été ouvert pour revendre** (`Rayon.Achete`). C'est ce qui permet de le fermer quand il reste vide, sans toucher aux rayons que le rival garnit lui-même.
- **L'écran et les rivaux font le même calcul**, `etude.debouches`. Le prix à ne pas dépasser est donc exact au centime, et ne vient que de ce qui est public.
- **Ce calcul se demande à part**, par `GET /api/gros`. Il étudie les quatre rivaux, en moins de 20 ms : trop pour le refaire chaque jour pour chaque bâtiment. Le prix conseillé peut donc
  dépasser de peu le prix à ne pas dépasser ; un bouton met alors le bon.

## Le seuil, mesuré
Sur la France, graine 1, au jour 330. Le joueur ouvre le produit à Tours au jour 60 et vend son excédent à 135 % du coût du catalogue :

| Seuil | Clients du fromage | du vin | de la carafe | du manteau | Caisse des deux grands rivaux, avec le fromage |
| --- | --- | --- | --- | --- | --- |
| 50 et 25 | aucun | aucun | 4 | 4 | 1,30 et 1,35 M€ |
| 10 | 1 | 1 | 4 | 6 | 1,49 et 1,32 M€ |
| 0, toujours devant | 17 | 17 | 19 | 19 | 0,60 et 0,68 M€ |

À 0, les rivaux ne construisent plus rien et leur caisse est divisée par deux. À 10, sur huit produits et les graines 2 et 3, chaque produit que le joueur avait en trop a trouvé
preneur, de 10 à 108 jours après sa mise en vente.

## Conséquences
- **Vendre en gros complète, sans faire gagner la partie** : de 4 000 à 12 000 € de plus sur l'année pour la plupart des produits, environ 68 000 € pour le fromage, que la
  fromagerie faisait bien au-delà de ce que vendaient ses boutiques.
  Le vin et le manteau y perdent, parce que leurs matières importées coûtent plus que le catalogue : l'écran prévient quand le prix est sous le coût réel.
- **Qui ne vend rien en gros a exactement la même partie qu'avant**, au centime près, chez lui et chez ses rivaux, sur quatre graines.
- Le format des parties passe à 28. Une partie d'avant reprend sans ville exclue, et sans rien en route.
- Le jour où un rival décide prend 2 % de plus. Les autres jours ne changent pas.
