# 0029 : la notoriété amplifie la réputation, autour de 50 %

Arriver dans une ville inconnue ne coûtait rien de plus, et rien d'autre que le prix ne prenait des clients. Chaque maison a maintenant une notoriété par ville,
que la publicité fait monter.

- **Elle n'attire pas par elle-même.** L'attrait gagne `3 × notoriété × (réputation − 50 %)` : au-dessus de 50 %, être connu attire, en dessous, il fait fuir. Un
  bonus à part aurait pu cacher un mauvais produit, ce que la demande voulait éviter.
- **La moyenne est fixe, à 50 %.** C'est déjà la qualité moyenne des règles. Celle des maisons de la ville changerait sans que le joueur sache pourquoi, et rendrait
  la publicité inutile à qui est seul. Celle du départ, 30 %, aurait fait de la publicité un gain pour presque tout le monde.
- **Le gain plafonne deux fois** : par le budget, `4 % × budget / (budget + 1 € pour 1 000 habitants)`, et parce que seuls ceux qui ne connaissent pas encore la maison
  s'ajoutent. L'oubli est une part de la notoriété, 1,5 % par jour : elle ne passe jamais sous zéro, et chaque budget a un niveau qu'il finit par atteindre.
- **Le budget suit les habitants.** Le même effet coûte plus cher à Paris qu'à Tours.
- **Une maison est connue de 20 % des habitants là où elle vend au début**, dans une partie neuve comme dans une partie reprise. Plus, la reprise changerait d'un coup
  toutes les parts de marché.
- **Les notoriétés sont dans la ville, avec le budget.** Le choix des clients les lit sans chercher ailleurs. Le budget d'un concurrent ne quitte pas le serveur.
- **C'est une dépense de la ville, sans produit.** La partager entre les rayons aurait inventé un lien qui n'existe pas : elle va dans « Non attribué » (0021).
- **Un concurrent dépense 3 % de ce que lui achète chaque ville**, et rien quand sa réputation passe sous 50 %. Cette conduite est en Go, comme ses autres : les
  caractères (0007) la règleront.

Mesuré sur la France, graine 1. Le joueur ne fait rien d'autre :

| | Joueur au jour 365 | Brumeval | Vantour |
| --- | --- | --- | --- |
| sans publicité, comme avant | 395 000 € | 3,3 M€ | 3,8 M€ |
| seuls les concurrents en font | 370 000 € | 2,2 M€ | 2,7 M€ |
| le joueur aussi, 1 € pour 1 000 habitants dès le jour 120, avec 33 % de réputation | 300 000 € | 2,3 M€ | 2,8 M€ |

Et ce que gagne en 300 jours un joueur qui a d'abord agrandi, du jour 300 au jour 600 :

| Budget pour 1 000 habitants | 0 € | 0,25 € | 0,50 € | 1 € | 2 € | 4 € |
| --- | --- | --- | --- | --- | --- | --- |
| niveau 2, 60 % de réputation | 327 000 € | 342 000 € | 340 000 € | 319 000 € | 271 000 € | 164 000 € |
| niveau 3, 70 % de réputation | 269 000 € | 318 000 € | 333 000 € | 328 000 € | 291 000 € | 189 000 € |

Conséquences :
- Le format des parties passe à 21.
- Au niveau 1, la qualité est de 50 % : la réputation ne dépasse pas la moyenne, et la publicité n'y rapporte jamais. Il faut d'abord agrandir et éviter les ruptures.
- Les concurrents sont moins riches de près d'un tiers au bout d'un an : autant de moins à régler en 0007. Brumeval met environ 1,5 million en publicité.
