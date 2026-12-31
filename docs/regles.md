# Les règles du jeu aujourd'hui

## Une journée
1. Chaque maison livre ses stocks au maillon suivant, dans la limite de la place : trois jours de travail.
2. Les fermes récoltent, de 80 à 120 % de leur capacité selon la météo. Les ateliers fabriquent avec ce qu'ils ont.
3. Les clients choisissent une boutique, ou n'achètent rien.
4. Le rival décide, puis une maison à plus de 10 000 écus de dette fait faillite.

Un jour dure 2 secondes à la vitesse ×1.

## Les bâtiments, au niveau 1
| Bâtiment | Capacité par jour | Frais par jour | Agrandir |
| --- | --- | --- | --- |
| Ferme | 1 000 blés | 100 écus | 12 000 écus |
| Atelier | 500 pains | 200 écus | 18 000 écus |
| Boutique | 600 ventes | 150 écus | 15 000 écus |

La capacité, les frais et le coût du niveau suivant sont multipliés par le niveau. Le niveau maximal est 5. Chaque niveau
ajoute 10 points de savoir-faire, à partir de 50. La qualité du pain vient à 60 % du blé et à 40 % de l'atelier.

## Les clients
L'île veut 1 400 pains par jour. L'attrait d'une offre est `3 + 2 × qualité + réputation − 3 × prix / prix habituel`. Sa part est
l'exponentielle de son attrait, divisée par la somme de toutes, plus 1 pour ceux qui n'achètent pas.
La réputation rejoint lentement la qualité vendue et baisse quand des clients repartent sans rien.

## La Régie Brumeval
Chaque semaine, elle se place 3 % sous le prix le plus bas des autres, sans descendre sous 115 % de son coût de revient. Si elle
ne suit pas la demande, elle monte ses prix de 4 %. Chaque mois, si sa boutique est freinée et sa caisse suffisante, elle agrandit
son bâtiment le plus petit.
