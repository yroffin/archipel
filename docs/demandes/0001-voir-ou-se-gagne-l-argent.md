# 0001 : voir où se gagne l'argent

## Pourquoi
Le bandeau ne donne que le résultat de la veille, pour toute la maison. Avec 18 bâtiments dans trois villes, rien ne dit lequel perd
de l'argent, ni si la tendance est bonne.

## Ce qui change
- Un bouton **Comptes** ouvre un tableau par ville : ventes, dépenses, résultat des 30 derniers jours. Un clic entre dans la ville.
- Une courbe montre la caisse et le résultat de chaque jour sur un an au plus.
- La fiche d'un bâtiment montre ce qu'il a coûté la veille, et pour une boutique ce qu'elle a encaissé.

## Critères d'acceptation
- [ ] Quand un jour passe, alors la somme des résultats des villes égale la variation de la caisse, hors achats et travaux.
- [ ] Quand le joueur achète ou agrandit, alors ce montant est compté à part, en investissement, et non dans le résultat.
- [ ] Quand la partie dépasse 365 jours, alors seuls les 365 derniers sont gardés.
- [ ] Quand une partie d'avant cette fiche est reprise, alors elle s'ouvre avec un historique vide.
- [ ] Quand la page reçoit son état, alors il ne contient pas les comptes des rivaux.

## Hors sujet
Le détail par produit (il vient avec 0002), l'export, et le bilan d'une maison rivale.
