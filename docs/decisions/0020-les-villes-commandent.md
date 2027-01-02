# 0020 : une commande n'a ni nœud ni lien, et son propre hasard

Une ville commande une quantité d'un produit, pour une date. Celui qui l'accepte la livre avant ses boutiques.
*Depuis la décision 0033, elle ne leur prend chaque jour que ce qu'il faut pour finir à temps.*

- **`Monde.SortCommandes` est un troisième état de tirage**, à côté de ceux de la météo et des événements (décision 0018). Accepter une commande ou
  la laisser passer ne change donc ni le temps qu'il fait, ni les foires. Il part aussi de la graine, et passe par `Tirer`.
- **Une commande vit dans `Monde.Commandes`.** Ce qui part sort droit de la réserve de l'atelier, sans passer par une boutique ni par un lien, comme
  un achat y entre (décision 0019). Un lien de chaque atelier vers le centre-ville aurait changé toutes les maps.
- **Une ville n'a qu'une commande à la fois d'un même produit**, prise ou non, chez le joueur ou chez un concurrent. Un atelier n'a donc jamais à
  choisir entre deux, et aucun réglage de plus n'est nécessaire.
- **Une offre est toujours possible.** Sa taille se compte en journées d'un atelier de niveau 1, et ses jours de livraison à partir du dernier jour où
  on peut l'accepter. Un produit nouveau n'est proposé que s'il y a la place d'ouvrir les ateliers qui manquent, et il laisse le temps d'une
  importation. Un test joue un an sur la France, et livre chaque offre.
- **Elle garde ses montants et ses dates** : changer `config/commandes.yaml` ne touche que les suivantes.
- **Elle se paie en une fois**, à la dernière unité ou à la date. C'est une vente, et la pénalité une dépense : elles comptent dans le résultat de la
  ville, mais dans aucun bâtiment.
- **Un concurrent qui prend une offre la livre vraiment**, avec les mêmes règles : ses boutiques reçoivent moins pendant ce temps. Il ne prend que ce
  que la capacité de ses ateliers permet de finir à temps.
- **Le retard est une alerte comme les autres** (décision 0017) : il se calcule à chaque état envoyé, avec le rythme de la veille et ce qui attend en
  réserve. Il coûte une somme connue : il passe devant, et la carte le montre aussi.

Conséquences :
- Le format des parties passe à 13. Une partie plus ancienne reçoit ce hasard à la lecture, et aucune offre n'attend.
- Sur une map à un niveau, les bâtiments ne sont à aucune ville : tous les ateliers du joueur livrent toutes les villes, et il n'y a qu'une commande d'un
  produit à la fois sur toute la map.
- Mesuré sur la France, un an, trois graines : un robot qui accepte tout ce qu'il fabrique déjà finit avec 19 à 33 % de caisse en plus, et ses commandes
  font de 14 à 20 % de ses ventes.
