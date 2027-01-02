# 0007 : affronter des rivaux qui s'étendent

## Pourquoi
Les concurrents ne savent que changer leurs prix et agrandir. Après un an sur la France, ils gardent 4,0 et 4,7 millions d'euros, et les
750 terrains sont toujours à vendre. Le joueur s'enrichit sans rien faire.

## Ce qui change
- Un concurrent achète des terrains, au même prix que le joueur. Un terrain vendu n'est plus disponible.
- Chaque maison a un caractère, écrit dans la map : `prudent`, `batisseur` ou `casseur_de_prix`. Il règle son rythme d'achat, sa marge
  minimale et la caisse qu'elle garde.
- Le journal annonce une ouverture dans une ville où le joueur est présent. Ailleurs, la carte suffit.
- Un rival vise d'abord les villes où les clients sont mal servis, d'après ce que tout le monde peut voir.
- Un rival ouvre aussi des routes (0009) et emprunte (0014), aux mêmes conditions que le joueur. Son caractère règle aussi sa publicité (0013).
- Les chiffres de chaque caractère sont dans `config/caracteres.yaml`.

## Critères d'acceptation
- [ ] Quand un rival a la caisse voulue et qu'un terrain lui convient, alors il l'achète, et le terrain disparaît de la vente.
- [ ] Quand il achète, alors il choisit la chaîne entière, ou un maillon qui complète une chaîne existante : jamais une boutique sans atelier.
- [ ] Quand les comptes privés du joueur changent mais pas ce qui est public, alors la décision du rival ne change pas.
- [ ] Quand deux parties ont la même graine et les mêmes ordres, alors les rivaux achètent les mêmes terrains les mêmes jours.
- [ ] Quand il achète un terrain libre, alors il choisit le produit sur ce qui est public, et ne fait pas toujours du pain.
- [ ] Quand un rival y gagne sur le coût livré, alors il peut ouvrir une route, au même prix que le joueur.
- [ ] Quand un rival emprunte, alors il ne dépasse pas ce que la banque accorderait au joueur avec les mêmes comptes.
- [ ] Quand la France tourne trois ans sans ordre du joueur, alors il reste un terrain à vendre dans chaque ville, et aucun rival ne fait faillite.
- [ ] Quand la France tourne un an, alors la caisse de chaque rival a au moins baissé de moitié face à ce qu'elle était avant cette étape.
- [ ] Quand la map ne donne pas de caractère, alors la maison est `prudent`.
- [ ] Quand la France tourne un an sans ordre du joueur, alors sa part de marché a baissé dans ses villes de départ.

## Hors sujet
Le rachat d'une maison (0015), les alliances, un réglage de difficulté.

## À trancher avant de coder
- Les 750 terrains de la France ne coûtent que 1,9 million en tout, et les deux rivaux ont 8,7 millions. Acheter ne suffira donc pas à dépenser leur
  argent. Pistes : agrandir davantage, maintenant que cela rapporte (0006), et faire plus de publicité (0013). À mesurer avant de choisir.
- Dans la map, les liens d'un terrain à vendre supposent que le joueur en sera propriétaire. Il faudra une décision sur ce que deviennent
  ces liens quand un rival achète. `docs/regles.md` et `docs/creer-une-map.md` changent aussi.
