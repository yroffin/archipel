# 0031 : des rivaux qui achètent au joueur

## Pourquoi
Le joueur peut mettre son excédent en vente depuis l'étape 0010, mais presque personne ne l'achète. Mesuré sur un an : 3 500 à 10 700 € de ventes en tout, du lait et du pain, et plus aucun
client à la fin. Rien n'a changé avec la version 0.29 : 3 300 €. Un rival n'achète que pour dépanner un rayon vide ou un atelier à court, dans la même ville. Il n'ouvre jamais un rayon pour un produit qu'il ne fabrique pas :
une carafe du joueur n'a donc aucun acheteur.

## Ce qui change
- **Un rival ouvre un rayon avec les produits du joueur.** À chacune de ses décisions, il compare avec ses autres projets, selon son caractère et sa marge habituelle.
- **Dans la même ville ou dans une ville proche**, à 300 km au plus. L'acheteur paie le transport, au tarif et au délai de l'étape 0009.
- **Il commence là où personne ne vend ce produit.** Il ne prend que l'excédent, comme aujourd'hui : les bâtiments du joueur sont servis d'abord.
- **Le prix décide.** L'écran de vente dit, pour le prix choisi, combien de boutiques rivales y gagneraient et dans quelles villes, sans rien dire de leurs comptes.
- **Le joueur reste libre** : il peut réserver un produit à sa maison, ou refuser de vendre dans une ville où il a une boutique.
- **Le journal** annonce un nouveau client, un client perdu et pourquoi : trop cher, plus assez de produits, ou il en fabrique lui-même.
- **Avant de manquer** : si vendre en gros vide un gisement plus tôt, l'écran de vente donne la nouvelle date.

## Critères d'acceptation
- [ ] Quand le joueur vend des carafes en gros à un prix qui laisse sa marge à un rival, alors une de ses boutiques en ouvre un rayon à l'une de ses décisions.
- [ ] Quand le prix est trop haut, alors aucun rival n'en ouvre, et l'écran dit le prix à ne pas dépasser.
- [ ] Quand l'acheteur est dans une autre ville, alors il paie le transport, et la livraison prend le délai de la route.
- [ ] Quand le joueur a exclu une ville, alors aucun rival n'y vend ses produits achetés en gros.
- [ ] Quand l'excédent baisse, alors les boutiques du joueur sont servies avant les clients en gros.
- [ ] Quand le joueur retire son offre, alors ses clients sont livrés pendant le préavis, puis ferment le rayon ou changent de fournisseur.
- [ ] Quand la même graine reçoit les mêmes ordres, alors la partie est la même.
- [ ] Quand on joue un an sans rien vendre en gros, alors la caisse du joueur finit à 5 % près comme avant cette étape.

## Hors sujet
Un contrat à durée fixe entre maisons, des rivaux qui se vendent entre eux d'une ville à l'autre, un prix négocié.

## Pour coder
Un projet de plus dans `expansion.go`, à côté des ouvertures et des routes. `choisirEnGros` garde le dépannage. Le gros sort de la ville : `SeFournir` refuse aujourd'hui une autre ville,
et la décision sur le gros est à compléter. Le jour où un rival décide prend déjà 20 ms : le mesurer. Nouveau `format` si les villes exclues vont dans `Monde`.

## Mesures
Essai sur la France, version 0.28, graine 1, carafe et sa chaîne au niveau 2 dès le jour 80, prix de gros à 130 % du coût, deux boutiques rivales dans deux villes proches, transport non compté.
- **Au jour 200, le joueur a 244 000 € au lieu de 205 000**, avec 1 140 € de ventes en gros par jour.
- **Vers le jour 205, son sable est épuisé.** Toute la chaîne s'arrête, et il finit l'année à 351 000 € au lieu de 411 000. Cette étape n'a donc de sens qu'**après la 0028**.
- Agrandir sans avoir ces clients coûte aussi : 411 000 € au lieu de 453 000 sans agrandir.
