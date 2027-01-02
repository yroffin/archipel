# 0025 : des villes qui grandissent

## Pourquoi
Une ville garde la même population toute la partie. Ouvrir un produit que personne n'y vend rapporte des ventes, mais ne change rien autour. À Tours, 18 des 22 produits
vendus dans le jeu n'ont aucun vendeur au départ.

## Ce qui change
- Une ville compte ses **produits bien servis** : ceux dont au moins la moitié des clients ont été servis sur les 30 derniers jours, toutes maisons réunies.
- Chaque produit bien servi de plus qu'au départ lui promet 5 % d'habitants ; chaque produit de moins lui en retire autant. Elle va de 90 à 150 % de sa taille de départ.
- Elle rejoint cette taille peu à peu : tous les 30 jours, 2 % de sa population de départ au plus.
- La demande et le coût de la publicité suivent, puisqu'ils se comptent par habitant. Les concurrents en profitent comme le joueur.
- Le marché d'une ville montre ses habitants, leur évolution depuis le départ, « 5 produits bien servis, 4 au départ » et la taille qu'elle vise.
- Chaque produit y dit s'il est bien servi, ou ce qui lui manque pour l'être. Un terrain ou un rayon qui ajouterait un produit absent rappelle ce que la ville y gagnerait.
- Le nombre de places de la ville suit aussi sa population (0027). Aucun bâtiment ne ferme quand elle rétrécit.
- Le journal annonce quand une ville où le joueur vend passe un palier de 10 %.
- Les chiffres sont dans `config/villes.yaml` : `par_produit: 5`, `par_mois: 2`, `seuil: 50`, `minimum: 90`, `maximum: 150`.

Le nombre de départ est celui des produits que la map met en rayon dans la ville le premier jour, avant tout ordre du joueur. Une ville qui n'a rien en rayon part de zéro.

## Critères d'acceptation
- [ ] Quand un produit que personne ne vendait est bien servi pendant 30 jours, alors la ville gagne des habitants, et elle demande plus de tous les produits.
- [ ] Quand ce produit disparaît des rayons, alors la ville revient peu à peu vers sa taille de départ.
- [ ] Quand une ville grandit, alors elle ne gagne jamais plus de 2 % de sa taille de départ en 30 jours, ni 50 % en tout.
- [ ] Quand le joueur ouvre un produit le premier jour, alors il compte comme un produit de plus.
- [ ] Quand une foire double la demande et qu'un produit est alors mal servi, alors la ville compte les clients sur la demande habituelle : elle n'est pas punie.
- [ ] Quand la France tourne un an sans ordre du joueur, alors Tours et Le Mans gardent leur taille à 2 % près, et aucune ville ne passe sous 90 %.
- [ ] Quand on reprend une partie d'avant, alors chaque ville garde sa population, et part des produits en rayon ce jour-là.
- [ ] Quand la France tourne un an, alors un jour de jeu reste sous 10 ms.

## Hors sujet
Construire des quartiers, des impôts, des habitants riches ou pauvres, de nouvelles villes. Dessiner plus de maisons quand la ville grandit : à voir ensuite.

## Mesures
Essai sur une copie du jeu, avec ces chiffres. Un « joueur varié » ouvre la carafe le premier jour, puis la brioche, la vaisselle et la soupe à Tours entre les jours 60 et 90.

| | Sans la règle | Avec |
| --- | --- | --- |
| qui ne fait rien, au bout d'un an | 294 000 € | 296 000 € |
| joueur varié, au bout d'un an | 522 000 € | 530 000 € |
| joueur varié, au bout de trois ans | 1 069 000 € | 1 127 000 € |
| habitants de toute la France, au bout d'un an et de trois ans | | +2 %, +8 % |

Essayée et abandonnée : une règle sur la part de toute la demande qui est servie, en valeur. Les villes perdaient presque toutes des habitants, et un produit de plus n'y
changeait rien.

À surveiller : les concurrents en profitent plus que le joueur, car ils sont partout. Sur la graine 1, la Régie Brumeval finit la troisième année avec 18 millions au lieu de 14.
