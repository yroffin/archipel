# Les règles du jeu aujourd'hui

## Une journée
1. Les nœuds de la map prévus ce jour apparaissent. Puis les stocks suivent les liens, dans la limite de la place : trois
   jours de travail. Un nœud qui en livre plusieurs partage également.
2. Les fermes récoltent, de 80 à 120 % de leur capacité selon la météo. Les ateliers fabriquent avec ce qu'ils ont.
3. Dans chaque centre-ville, et pour chaque produit, les clients choisissent une boutique ou n'achètent rien.
4. Le rival décide, puis une maison à plus de 2 000 euros de dette fait faillite.

Un jour dure 2 secondes à la vitesse ×1.

## Les produits
| Produit | Recette | Prix habituel | Coût de revient | Besoin | Les clients regardent |
| --- | --- | --- | --- | --- | --- |
| Pain | 2 blés | 1,60 € | 1,00 € | 35 | le prix |
| Fromage | 2 laits | 3,40 € | 2,00 € | 8 | le prix |
| Brioche | 1 blé, 1 lait | 2,80 € | 1,50 € | 8 | le prix |
| Vin | 2 raisins | 5,50 € | 3,40 € | 4 | la qualité |
| Manteau | 2 draps, de 2 laines chacun | 55,00 € | 26,00 € | 1 | la qualité |

Le besoin est celui de 1 000 habitants par jour. Un gros produit demande plus de place et de travail : sa taille divise ce qu'une ferme ou
un atelier fabrique en un jour, et ce que tient un stock. Elle est de 2 pour le raisin et le vin, de 5 pour la laine et le drap, de 10 pour
le manteau, et de 1 pour le reste. Tout cela se règle dans `config/produits.yaml`.

## Les bâtiments, au niveau 1
| Bâtiment | Capacité par jour | Frais par jour | Agrandir |
| --- | --- | --- | --- |
| Ferme | 1 000 unités de taille 1 | 20 euros | 2 400 euros |
| Atelier | 500 unités de taille 1 | 40 euros | 3 600 euros |
| Boutique | 600 ventes | 30 euros | 3 000 euros |

La capacité, les frais et le coût du niveau suivant sont multipliés par le niveau. Le niveau maximal est 5. Ces chiffres sont dans
`config/batiments.yaml`. Chaque niveau ajoute 10 points de savoir-faire, à partir de 50. La qualité d'un produit vient à 60 % de ses
ingrédients et à 40 % de l'atelier.

## Les rayons
Une boutique a un à quatre rayons, un par produit, chacun avec son prix. Ils se partagent sa réserve à parts égales. Ensemble, ils ne
vendent pas plus que sa capacité : quand elle est trop petite, chacun sert la même part de ce qu'il pouvait vendre. Un rayon vide
n'empêche pas les autres de vendre.

## Les clients
Une ville veut 35 pains par jour pour 1 000 habitants : 700 pour Port-Sauge et ses 20 000 habitants.
Chaque produit a ses clients. L'attrait d'une offre dépend de ce qu'ils regardent :
- surtout le prix : `3 + 2 × qualité + réputation − 3 × prix / prix habituel − 0,25 × (distance − 1)` ;
- surtout la qualité : `1 + 4 × qualité + réputation − 2 × prix / prix habituel − 0,25 × (distance − 1)`.

À qualité moyenne et au prix habituel, les deux se valent. La distance va de la boutique à la ville, en étapes. La part d'une offre est
l'exponentielle de son attrait, divisée par la somme de toutes celles du même produit, plus 1 pour ceux qui n'achètent pas.
La part de marché d'un rayon se compte sur les villes où mène sa boutique.
La réputation est celle de la maison. Elle rejoint lentement la qualité vendue et baisse quand des clients repartent sans rien.

## La carte et les villes
Sur une map à deux niveaux, la carte ne montre que les villes : un clic y entre, Échap ou « La carte » en sort. Le temps continue
partout. Chaque ville a ses fermes, ses ateliers et ses boutiques, et rien ne circule d'une ville à l'autre. La caisse et la
réputation d'une maison sont les mêmes partout. Un repère rouge signale une ville où des clients repartent de chez vous sans rien.
Le relief et l'image satellite de la map de France sont un décor, comme les rues, les maisons, les champs et les bois autour des
bâtiments d'une ville : rien de cela ne change le commerce.

## Les comptes
Le résultat d'une journée est ce que les boutiques encaissent, moins les frais et la production. Un terrain ou des travaux sont un
investissement : ils sortent de la caisse, mais sont comptés à part. Le bouton « Comptes » montre les ventes, les dépenses et le
résultat de chaque ville sur 30 jours, puis la caisse et le résultat de chaque jour sur 365 jours au plus. Un clic entre dans la ville.
Chaque bâtiment montre ce qu'il a dépensé la veille, et une boutique ce qu'elle a encaissé. Une ferme et un atelier n'encaissent rien :
c'est la boutique qui vend. Sur une map à un niveau, tous les bâtiments sont comptés ensemble. Les comptes des concurrents restent secrets.

## Les terrains
Un terrain à vendre apparaît à la date écrite dans la map. Le joueur y construit en un clic, si sa caisse suffit : le bâtiment
ouvre aussitôt, sans stock. Les concurrents n'achètent pas de terrain : leurs nœuds arrivent à une date fixe.

## Les concurrents
Ils suivent tous la même conduite. Chaque semaine, et pour chaque produit en rayon, un concurrent se place 3 % sous le prix le plus bas
des autres maisons dans les villes où mène sa boutique, sans descendre sous 115 % de son coût de revient. Le journal ne raconte que les
changements de prix face au joueur. S'il ne suit pas la demande, il monte le prix de 4 %. Chaque mois, si une boutique est freinée
et sa caisse suffisante, il agrandit son bâtiment le plus petit.

Sur la France, les deux concurrents vendent les mêmes produits dans une même ville. Le pain est partout, les autres changent d'une ville à
l'autre, et les terrains offrent d'abord ce que personne n'y vend.
