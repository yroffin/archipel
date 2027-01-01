# 0014 : emprunter pour grandir

## Pourquoi
Le joueur ne peut investir que ce qu'il a. Le seul crédit est un découvert de 2 000 €, gratuit, qui finit en faillite. Un emprunt ajoute un vrai pari, et prépare la bourse.

## Ce qui change
- Un écran **Banque** propose un emprunt sur un, deux ou quatre ans, remboursé chaque mois.
- Le montant possible dépend du résultat des 90 derniers jours et de la valeur des bâtiments. Un petit emprunt est possible dès le premier
  jour : aujourd'hui, ouvrir la chaîne de la carafe ce jour-là mène à la faillite au jour 6.
- Le taux monte avec la dette. Il est connu avant de signer et ne change plus ensuite.
- Un découvert coûte désormais des intérêts chaque jour.

## Critères d'acceptation
- [ ] Quand un emprunt est signé, alors la caisse monte du montant, et l'échéancier est affiché en entier.
- [ ] Quand toutes les échéances sont payées, alors la dette est exactement nulle, au centime près.
- [ ] Quand le joueur rembourse en avance, alors il ne paie pas les intérêts restants.
- [ ] Quand une maison dépasse ce qu'elle peut emprunter, alors la banque refuse et dit pourquoi.
- [ ] Quand la caisse est négative, alors des intérêts sont pris chaque jour, et comptés dans les dépenses.

## Hors sujet
Les emprunts des rivaux, qui ne savent pas encore quoi en faire (0007). Plusieurs banques, un taux qui suit l'économie, la saisie d'un bâtiment.
