# 0026 : une demande et un coût qui ne perdent rien

Une voiture se vend moins d'une fois par jour dans une petite ville, et sa chaîne compte quatre transformations d'affilée. Arrondir la demande la rendait invendable ; un coût en un seul
chiffre ne disait pas où va l'argent.

- **La demande est un nombre à virgule, et le reste attend.** `besoin` accepte 0,03. Chaque jour, une boutique reçoit un nombre entier de clients, au plus proche, et
  sa route vers la ville garde l'écart, de -0,5 à 0,5. Sur la durée, elle a exactement sa part. Le reste est sur la route, et non dans la ville : deux boutiques
  qui se partagent une demi-voiture en vendent chacune une de temps en temps. Tirer le client au sort donnait la même moyenne, mais changeait le hasard de toutes les
  parties. Seul l'argent doit rester entier.
- **Un stock garde ce qu'a vraiment coûté chaque étape.** Refaire le calcul à partir du catalogue aurait été plus simple, mais faux dès qu'une matière est importée ou
  achetée en gros. Les étapes suivent la marchandise comme son coût, jusque sur les routes. La somme est exacte : ce que l'arrondi laisse va d'une étape à l'autre, sans
  se perdre. Chez les concurrents, rien n'est gardé : personne ne le voit.
- **Ce qui manque se cherche à la source.** La fiche remonte les liens et les routes, et ne nomme que la cause : un atelier à court parce qu'un autre s'est arrêté avant
  lui n'en est pas une. Rien n'est gardé dans la partie, tout se lit dans l'état du jour (0017).
- **Un seul concurrent fait de l'électrique par ville.** À deux, ils cassaient les prix jusqu'à ne plus payer leurs chaînes : l'un des deux faisait faillite vers le jour 900.
  Il sert ses ateliers communs à plusieurs chaînes, et l'outil de la map leur donne la taille qu'il faut.

Mesuré sur la France, graine 1, en ouvrant la chaîne à Tours et à Angers, sans emprunt et en important toutes les matières :

| Le joueur… | Au bout d'un an |
| --- | --- |
| ne fait rien | 395 000 € |
| fait des voitures dès le jour 90, pour Tours | 515 000 € |
| fait des radios dès le jour 60, pour Tours | 545 000 € |
| fait de même, et les livre à Angers et au Mans | 623 000 € |
| fait des voitures, et les livre à Angers et au Mans | 631 000 € |

Conséquences :
- Le format des parties passe à 18. Une partie du format 17 repart sans reste de client, et ce qu'elle a en réserve compte en une seule étape jusqu'à ce qu'il soit remplacé.
- Une partie en cours garde sa map : elle a les nouveaux produits, mais son cuivre vient de l'étranger, et aucun concurrent n'y fait d'électrique.
- Les concurrents sont bien plus riches : 4,0 et 4,7 millions au bout d'un an, 10,3 et 12,1 au bout de trois. C'est à régler avec l'étape 0007.
- Un jour de jeu prend 3,8 ms sur la France, avec 22 produits vendus.
