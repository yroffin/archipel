# 0014 : emprunter pour grandir

## Pourquoi
Le joueur ne peut investir que ce qu'il a. Le seul crédit est un découvert caché de 10 000 €, gratuit, qui finit en faillite sans
prévenir. Un emprunt ajoute un vrai pari, et prépare la bourse.

## Ce qui change
- Un écran **Banque** propose un emprunt sur un, deux ou quatre ans, remboursé chaque mois.
- Le montant possible dépend du résultat des 90 derniers jours et de la valeur des bâtiments.
- Le taux monte avec la dette. Il est connu avant de signer et ne change plus ensuite.
- Un découvert coûte désormais des intérêts chaque jour, et le bandeau prévient avant la faillite.
- Les rivaux peuvent emprunter aussi, aux mêmes conditions.

## Critères d'acceptation
- [ ] Quand un emprunt est signé, alors la caisse monte du montant, et l'échéancier est affiché en entier.
- [ ] Quand toutes les échéances sont payées, alors la dette est exactement nulle, au centime près.
- [ ] Quand le joueur rembourse en avance, alors il ne paie pas les intérêts restants.
- [ ] Quand une maison dépasse ce qu'elle peut emprunter, alors la banque refuse et dit pourquoi.
- [ ] Quand la caisse est négative, alors des intérêts sont pris chaque jour et le bandeau dit combien il reste avant la faillite.

## Hors sujet
Plusieurs banques, un taux qui suit l'économie, la saisie d'un bâtiment.
