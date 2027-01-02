# 0027 : poser ses bâtiments où l'on veut

## Pourquoi
On ne construit que sur les terrains écrits dans la map, 14 à Tours, dont la plupart ont déjà leur usage. La place ne compte pas : sur la France, les 531 liens vers une ville ont tous
une distance de 1. La taille d'une ville non plus : Paris, 236 000 habitants, a 23 places pour des boutiques et des ateliers, autant que Lorient, qui en a 39 000.

## Ce qui change
**Placer.** Un bouton par genre, en bas de la vue d'une ville. On choisit le genre, puis les produits, et le bâtiment suit la souris. L'anneau est vert si la place est bonne, rouge
sinon, avec la raison. Un clic le construit, Échap annule. Il faut 5 unités entre deux bâtiments, comme aujourd'hui.

**Trois zones, visibles pendant le placement** :

| Zone | Jusqu'où | Terrain | On y construit |
| --- | --- | --- | --- |
| Centre | 12 unités, et jusqu'à 15,5 dans les plus grandes villes | 3 600 € | une boutique, à distance 1 |
| Faubourgs | 20 | 2 400 € | une boutique, à distance 2, ou un atelier |
| Campagne | 30, ou 3 de plus que le bâtiment le plus éloigné | 1 500 € | un atelier ou une ferme |

**Une extraction reste sur son gisement**, au prix que dit la map.

**Une limite selon les habitants.** Une ville a 20 places, et une de plus tous les 5 000 habitants, pour les boutiques et les ateliers de toutes les maisons. Tours en a 32, dont 15 prises
au départ ; Paris 67, dont 12. Les fermes et les extractions n'y comptent pas. Le marché d'une ville et le placement affichent « 15 places prises sur 32 ».

**Quand la population change (0025)**, la limite suit : Tours passe à 38 places si elle grandit de moitié, à 30 si elle perd 10 %. Aucun bâtiment ne ferme jamais. Une ville
au-dessus de sa limite n'en accepte simplement plus, et agrandir reste permis. Les zones, elles, gardent la taille du premier jour : une boutique ne change pas de distance.

**Les concurrents** suivent les mêmes règles. La part de terrains qu'ils laissent devient une part des places libres au départ : 50 % pour un bâtisseur. Ils prennent la place permise la plus
proche du centre pour une boutique, la moins chère pour le reste.

Les chiffres sont dans `config/placement.yaml`.

## Critères d'acceptation
- [ ] Quand le joueur pose une boutique à une place permise, alors elle ouvre là, se relie seule aux siens, et il paie le prix de la zone.
- [ ] Quand la place est trop près d'un bâtiment, hors de la bonne zone ou hors de la ville, alors le serveur refuse et dit pourquoi, et l'anneau était rouge avant le clic.
- [ ] Quand une boutique ouvre dans les faubourgs, alors ses clients la comptent à distance 2.
- [ ] Quand une ville est à sa limite, alors personne n'y ouvre de boutique ni d'atelier, mais on peut y ouvrir une ferme, une extraction, et agrandir.
- [ ] Quand une ville passe sous le nombre de ses bâtiments, alors aucun ne ferme.
- [ ] Quand un bâtiment est vendu, alors sa place redevient libre pour tous.
- [ ] Quand une commande porte sur un produit que le joueur ne fait pas, alors il reste assez de places pour l'ouvrir.
- [ ] Quand on reprend une partie d'avant, alors chaque bâtiment garde sa place, et les terrains sans gisement laissent leur sol libre.
- [ ] Quand une map n'a qu'un niveau, alors elle garde ses terrains.
- [ ] Quand la même graine reçoit les mêmes ordres, alors la partie est la même, places des concurrents comprises.
- [ ] Quand la France tourne un an, alors un jour reste sous 10 ms, et le jour où un concurrent décide sous 25 ms.

## Hors sujet
Déplacer un bâtiment, faire payer la longueur d'un lien dans une ville, tracer des rues, placer librement sur Trois villes et Deux rives, l'effet d'une boutique sur sa voisine.

## Pour coder
- **La map ne change toujours pas** (décisions 0004 et 0013). Un bâtiment posé a son id, sa ville, sa place et son prix dans `Monde` : nouveau `format`, conversion, témoin.
- **Le vrai travail est là** : 41 lignes de Go lisent `Carte.Noeud` ou `Carte.Noeuds`, dans 17 fichiers. Un bâtiment posé n'y est pas. Commencer par une seule fonction qui donne le nœud
  d'un bâtiment, qu'il vienne de la map ou de `Monde`.
- La page ne calcule pas la règle : elle demande au serveur le verdict et le prix d'une place, comme elle demande un devis.
- Un concurrent essaie des places dans un ordre fixe, jamais au hasard.
- Une décision est à écrire : le placement libre, et ce qui remplace `a_vendre` sur une map à deux niveaux.

## Mesures
Quatre graines, map de France, joueur qui ne donne aucun ordre ; seule la distance de ses boutiques de départ change.

| Distance de ses boutiques | Caisse au bout d'un an |
| --- | --- |
| 1, comme aujourd'hui | de 294 000 à 312 000 € |
| 2 | de 213 000 à 241 000 €, soit 27 % de moins |
| 3 | faillite au jour 10 ou 11 |

- **Le centre vaut donc bien plus que 1 200 € d'écart.** C'est la place qui le rend rare : il tient de 11 à 15 bâtiments à Tours, dont 7 boutiques déjà là.
- **À distance 3, une boutique ruine** : voilà pourquoi la campagne n'en accepte pas.
- **Les bâtiments du début respectent déjà les zones** : toutes les boutiques sont à 8,9 du centre, tous les ateliers à 15,9 ou plus, toutes les fermes à 22,9 ou plus. Rien ne bouge.
- **Toutes les villes ont de la marge** : au moins 8 places libres au départ, à Avignon et à Bourges. Huit villes en ont moins qu'avec les terrains d'aujourd'hui, 4 de moins au pire.

**Pas encore mesuré** : ce que les concurrents feront de la place en plus. La France passe de 1 121 à 1 346 places, surtout dans les grandes villes. À simuler sur un an et trois ans avant
de figer les chiffres, avec la caisse de chacun.
