# 0031 : les concurrents s'étendent, chacun selon son caractère

Les concurrents gardaient des millions sans rien en faire, et 750 terrains restaient à vendre en France. Ils achètent désormais, ouvrent des routes et empruntent, avec les
ordres, les prix et les refus du joueur.

- **Un caractère ne donne aucun avantage.** Il règle quand une maison décide, ce qu'elle garde, ce qu'elle accepte de devoir et jusqu'où elle baisse ses prix.
  `config/caracteres.yaml` en a trois ; la map dit celui de chaque maison, et sans lui elle est prudente. Les parties d'avant gardent donc des concurrents prudents.
- **Une décision compare tout ce qui est possible** : un rayon de plus, une chaîne sur place, une route. Elle garde ce qui rapporte le plus pendant le temps que son caractère
  lui laisse, une fois remboursé. Elle ne lit que ses propres comptes et ce que tout le monde voit : parts, prix en rayon, terrains.
- **Rien ne s'ouvre à moitié.** Le projet va de la matière à la boutique, avec ce que la maison a déjà en trop. S'il manque un maillon, il n'y a pas de projet.
- **Une route remplace une chaîne possible sur place, quand elle livre pour moins cher.** Sans cette limite, une maison livrait d'un seul atelier des
  villes qui ne peuvent pas faire ce produit : en décidant tous les sept jours, elles finissaient l'année avec 6,4 et 3,5 millions, au lieu de 5,7 et 2,2 (graine 1).
- **Le lien d'une map vaut pour qui possède ses deux bouts.** Un terrain vendu à un concurrent garde les liens écrits vers les bâtiments du joueur, mais ils ne livrent plus
  rien ; ceux de sa maison s'ouvrent comme pour le joueur. S'il revient en vente, les liens de la map resservent.
- **Le joueur garde de quoi jouer.** Un concurrent laisse une part des terrains de chaque ville, et toujours un ; sur une map à deux niveaux, c'est une part de ses places (0035). Il n'achète rien dans une ville où une commande attend une
  réponse : elle doit rester possible à livrer. Il laisse les gisements qui finissent, qu'il ne saurait pas remplacer.
- **Ce qui dort part en publicité**, sans dépasser le budget qu'une ville peut voir. La demande laissait ce choix ouvert : agrandir et acheter ne suffisaient pas à
  dépenser leur argent.
- **Il n'agrandit que ce que sa taille bride** (0030), au lieu de son bâtiment le plus petit.
- **Ses routes et ses emprunts ne se montrent pas** : ce sont ses comptes. La bourse publie sa dette tous les 90 jours.

Mesuré sur la France, sans ordre du joueur, graines 1 à 4 :

| | Avant | Après |
| --- | --- | --- |
| Caisse de Brumeval au jour 365 | de 3,1 à 4,0 millions | de 1,3 à 1,4 million |
| Caisse de Vantour au jour 365 | de 3,7 à 4,6 millions | de 0,9 à 1,4 million |
| Caisse du joueur au jour 365 | de 369 000 à 384 000 € | de 292 000 à 310 000 € |
| Terrains à vendre, sur 750 | 750 | de 680 à 686 au bout d'un an, de 579 à 593 au bout de trois |
| Un jour de jeu | 4 à 5 ms | 4 à 5 ms, et environ 20 ms le jour où un concurrent décide |

Décider plus souvent enrichit : à sept jours, Brumeval finit l'année avec plus de 5 millions. Le bâtisseur décide donc tous les 28 jours, le casseur de prix tous les 35.

Conséquences :
- **Passé la première année, ils s'enrichissent plus qu'avant** : de 16 à 20 millions pour Brumeval au bout de trois ans, contre 7 pour la graine 1. Ce qu'ils ont ouvert rapporte, et
  ils ont moins à acheter. À regarder avant les rachats (0015). *La décision 0032 les laisse s'enrichir, et protège le joueur autrement.*
- Une petite map leur laisse peu de place : sur Trois villes, un concurrent prudent n'achète rien, car il laisse 70 % des terrains.
- L'historique des comptes d'un concurrent, sur 90 jours, entre dans la partie enregistrée : la banque en a besoin.
