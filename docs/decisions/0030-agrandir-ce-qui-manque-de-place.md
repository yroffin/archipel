# 0030 : un grand bâtiment coûte moins cher, et dit ce qui le bride

Agrandir multipliait les frais autant que la capacité, sans amener de clients : le joueur y perdait presque toujours, et rien ne lui disait quand cela valait la peine.

- **Chaque niveau ajoute 60 % des frais du niveau 1.** Le pourcentage est dans la fiche de chaque genre, à côté de ses autres chiffres (`frais_par_niveau`), et il est
  obligatoire : oublié, il rendrait les niveaux gratuits. Les frais du niveau 1 ne bougent pas.
- **Ce qui bride se lit dans l'état de la veille** (`frein.go`), comme les alertes (0017). `Monde` ne change pas, et les parties en cours en profitent aussitôt.
- **Un producteur est limité par ses clients dès qu'il lui reste de la marchandise de la veille.** Sa réserve se remplit en des semaines quand il ne fait qu'un peu trop :
  attendre qu'elle soit pleine l'aurait dit trop petit pendant tout ce temps.
- **Un rayon vidé alors qu'il était plein manque de place, pas de marchandise** : sa part de la réserve ne tient pas une journée.
- **Juste après des travaux, la fiche dit qu'elle ne sait pas.** La veille parle de l'ancienne taille, et pousserait à agrandir deux fois de suite.
- **Le bouton reste possible** : agrandir un atelier améliore sa qualité, ce qui peut valoir la dépense (0029).

Mesuré sur la France, du jour 1 au jour 365, graines 1 à 4 :

| Le joueur… | Avant | Après |
| --- | --- | --- |
| ne fait rien | de 369 000 à 384 000 € | inchangé |
| passe tout au niveau 2 au jour 60 | faillite au jour 61 ou 62 | faillite au jour 61 ou 62 |
| passe tout au niveau 2 au jour 120 | de 257 000 à 298 000 € | de 310 000 à 351 000 € |
| agrandit chaque mois, dès le jour 60, ce que la fiche dit trop petit | non mesuré | de 424 000 à 438 000 € |

Conséquences :
- Tout agrandir au jour 60 ruine toujours : ce sont les réserves à remplir qui vident la caisse, pas les frais. Le devis des travaux en prévient.
- Les concurrents, qui ont beaucoup de grands bâtiments, finissent l'année avec environ 0,9 million de plus chacun : de 3,1 à 4,6 millions. C'est à régler en 0007.
