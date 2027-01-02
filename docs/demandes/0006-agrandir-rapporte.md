# 0006 : agrandir au bon moment rapporte

## Pourquoi
Agrandir multiplie les frais par le niveau et agrandit les réserves à remplir, alors que les clients n'augmentent pas. Sur la France, un
joueur qui passe tout au niveau 2 à partir du jour 60 fait faillite au jour 61.

## Ce qui change
- Un grand bâtiment coûte moins cher par unité : chaque niveau ajoute 60 % des frais du niveau 1, au lieu de 100 %.
- Avant de payer, la fiche dit ce qui bride le bâtiment : pas assez de clients, de matières ou de place.
- Si la taille n'est pas en cause, le bouton **Agrandir** reste possible, avec un avertissement.

## Critères d'acceptation
- [ ] Quand un bâtiment passe au niveau 5, alors ses frais valent 3,4 fois ceux du niveau 1, pour une capacité cinq fois plus grande.
- [ ] Quand une boutique refuse des clients chaque jour faute de taille, et que son atelier suit, alors l'agrandir augmente son résultat.
- [ ] Quand une boutique vend moins que sa capacité, alors la fiche prévient qu'agrandir n'amènera pas de clients par lui-même.
- [ ] Quand un concurrent agrandit, alors les mêmes frais s'appliquent à lui.
- [ ] Quand la France tourne un an sans ordre du joueur, alors aucun concurrent ne fait faillite.

## Hors sujet
Réduire un bâtiment. Changer les frais du niveau 1 : essayé à +50 % avant les cinq chaînes, un des deux rivaux faisait
faillite et l'autre restait seul.
