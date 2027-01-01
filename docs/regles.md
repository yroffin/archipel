# Les règles du jeu aujourd'hui

## Une journée
1. Les nœuds de la map prévus ce jour apparaissent. Puis les stocks suivent les liens, dans la limite de la place : trois
   jours de travail. Un nœud qui en livre plusieurs partage également.
2. Les fermes récoltent, de 80 à 120 % de leur capacité selon la météo. Les ateliers fabriquent avec ce qu'ils ont.
3. Dans chaque centre-ville, les clients choisissent une boutique, ou n'achètent rien.
4. Le rival décide, puis une maison à plus de 10 000 euros de dette fait faillite.

Un jour dure 2 secondes à la vitesse ×1.

## Les bâtiments, au niveau 1
| Bâtiment | Capacité par jour | Frais par jour | Agrandir |
| --- | --- | --- | --- |
| Ferme | 1 000 blés | 100 euros | 12 000 euros |
| Atelier | 500 pains | 200 euros | 18 000 euros |
| Boutique | 600 ventes | 150 euros | 15 000 euros |

La capacité, les frais et le coût du niveau suivant sont multipliés par le niveau. Le niveau maximal est 5. Chaque niveau
ajoute 10 points de savoir-faire, à partir de 50. La qualité du pain vient à 60 % du blé et à 40 % de l'atelier.

## Les clients
Une ville veut 35 pains par jour pour 1 000 habitants : 700 pour Port-Sauge et ses 20 000 habitants.
L'attrait d'une offre est `3 + 2 × qualité + réputation − 3 × prix / prix habituel − 0,25 × (distance − 1)`.
La distance va de la boutique à la ville, en étapes. Sa part est
l'exponentielle de son attrait, divisée par la somme de toutes, plus 1 pour ceux qui n'achètent pas.
La part de marché d'une boutique se compte sur les villes où elle mène.
La réputation rejoint lentement la qualité vendue et baisse quand des clients repartent sans rien.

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
Ils suivent tous la même conduite. Chaque semaine, un concurrent place chacune de ses boutiques 3 % sous le prix le plus bas des
autres maisons dans les villes où elle mène, sans descendre sous 115 % de son coût de revient. Le journal ne raconte que les
changements de prix face au joueur. S'il ne suit pas la demande, il monte ses prix de 4 %. Chaque mois, si sa boutique est freinée
et sa caisse suffisante, il agrandit son bâtiment le plus petit.
