# 0032 : racheter un rival, et risquer sa maison

On ne battait un concurrent qu'en le ruinant. Le joueur peut maintenant l'acheter en bourse, et y faire entrer sa propre maison : il lève de l'argent, au risque de la perdre.

- **Plus de la moitié donne une maison, au joueur comme à un concurrent.** Avec la moitié exacte de la sienne, le joueur ne peut pas la perdre. Un rachat qui ferait passer un
  concurrent au-dessus est refusé : en faisant disparaître des actions, le joueur aurait perdu par son propre ordre.
- **Le caractère dit qui achète les actions du joueur, combien et à quel prix** (`convoite` et `offre`). Le prudent n'en veut pas, le bâtisseur place un peu d'argent, le casseur de
  prix veut la maison. Aucun ne touche à la caisse qu'il garde, ni ne lit autre chose que les comptes publiés.
- **L'argent du public ne fait pas gagner.** Un objectif de caisse le déduit, comme une dette : sinon, vendre sa maison la veille de l'échéance suffirait. Un rachat et un
  dividende le rendent.
- **Le cours tient compte d'une émission le soir même.** Tout le monde en connaît le montant. Attendre la publication suivante aurait fait baisser le cours sans raison, et un
  concurrent aurait acheté au rabais.
- **Une filiale tourne seule.** Un grand concurrent a plus de 500 bâtiments : les recevoir d'un coup rendrait la partie ingérable. Le joueur choisit son dividende, et elle ne lui
  fait plus la guerre des prix.
- **Une absorption se paie en une fois, au prix du fondateur.** Les liens et les routes restent. Ce que les deux maisons s'achetaient en gros devient un lien : le joueur
  s'achèterait à lui-même. La notoriété se perd, car c'est celle d'un nom (0029).
- **Une maison disparue ne garde pas d'actions du joueur.** Absorbée, elle les lui rend. En faillite, elles vont au public : personne n'aurait plus pu les racheter.
- **La France gagne deux petites maisons, et garde ses deux grands.** Les rendre moins riches aurait défait l'équilibre de la décision 0031. Chaque petite tient une seule ville,
  avec les bâtiments et l'argent qu'y avait un grand. Peu de villes conviennent : ailleurs, elle se ruine, ou devient un géant à Paris.
- **Une map peut fermer la bourse** (`bourse: false`), pour une partie où personne ne peut prendre la maison du joueur.
- **L'alerte ne reste à l'écran que si le danger est réel** : un concurrent a au moins 20 % de la maison, et le public a de quoi lui vendre ce qui lui manque. Le journal, lui,
  annonce une fois chaque seuil passé.

Mesuré sur la France, graines 1 à 4, sans ordre du joueur, en milliers d'euros. La moitié d'une maison est comptée au cours du jour : l'acheter coûte environ 1,6 fois plus, car
chaque achat fait monter le cours.

| Jour | Caisse du joueur | Ce que lui rapporterait une émission | Moitié d'Aubrelle | de Corvaine | de Brumeval | de Vantour |
| --- | --- | --- | --- | --- | --- | --- |
| 90 | 61 à 76 | 115 à 149 | 98 à 156 | 127 à 140 | 542 à 580 | 857 à 1 114 |
| 180 | 140 à 155 | 189 à 210 | 93 à 146 | 126 à 141 | 658 à 696 | 921 à 1 197 |
| 364 | 293 à 311 | 206 à 224 | 27 à 33 | 184 à 238 | 4 382 à 5 977 | 3 472 à 4 152 |
| 720 | 580 à 598 | 221 à 263 | 24 à 44 | 4 214 à 11 303 | 14 820 à 16 854 | 7 815 à 11 939 |

Et quand il émet tout ce qu'il peut, tous les 90 jours à partir du jour 90, puis attend le jour 720 :

| Émissions | Reçu du public | Il garde | Ce qui arrive |
| --- | --- | --- | --- |
| trois | de 515 000 à 591 000 € | 57,9 % | rien : la moitié le protège |
| quatre | de 806 000 à 909 000 € | 48,2 % | Vantour s'arrête entre 45,8 et 47,6 % : le public n'a presque plus rien à vendre |
| cinq | de 1,16 à 1,28 million | 40,2 % | Vantour prend la maison au jour 560 ou 595, 110 jours au moins après la cinquième |

Conséquences :
- Le format des parties passe à 23. Une partie du format 22 garde tout, et le joueur y a toute sa maison. Sa copie de la map n'a pas les deux petites maisons, mais les caractères
  valent aussitôt : s'il entre en bourse, le casseur de prix achètera ses actions.
- **Émettre trois fois est sans danger et sans intérêts**, pour plus d'un demi-million. À surveiller : `emission`, dans `config/bourse.yaml`, règle ce que cela rapporte.
- Les deux grands restent hors de portée. Corvaine se prend la première année : ensuite, elle grandit comme eux. Aubrelle perd contre Vantour à Nantes, et reste bon marché.
- Une map peut avoir cinq maisons, avec une cinquième couleur.
- Un jour de jeu prend environ 5 % de plus. Après l'absorption des deux grands, qui donne plus de 1 000 bâtiments au joueur, il en prend environ 15 % de plus, et reste sous 10 ms.
