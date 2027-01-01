# 0012 : passer à l'électrique

## Pourquoi
C'est le sommet de l'arbre : des produits très chers, au bout de longues chaînes. Ils récompensent un joueur qui a su extraire, transporter
et acheter en gros, et donnent un vrai but à une longue partie.

## Ce qui change
- Une dernière matière à extraire, le minerai de cuivre.
- Trois produits à transformer : le câble (cuivre, plastique), le moteur (acier, câble) et le circuit (câble, verre).
- Cinq produits vendus :

| Produit vendu | Recette |
| --- | --- |
| Radio | circuit, plastique |
| Téléphone | circuit, batterie, verre |
| Réfrigérateur | acier, moteur, gaz |
| Vélo électrique | acier, moteur, batterie |
| Voiture électrique | acier, moteur, batterie, circuit |

- La fiche d'un atelier montre le coût de revient étape par étape, pour voir où passe l'argent dans une longue chaîne.

## Critères d'acceptation
- [ ] Quand une matière manque au début de la chaîne de la voiture, alors la fiche de l'atelier final nomme cette matière.
- [ ] Quand le coût de revient est détaillé, alors la somme des étapes égale le total, au centime près.
- [ ] Quand une petite ville veut moins d'une voiture par jour, alors la demande s'accumule au lieu d'être arrondie à zéro.
- [ ] Quand le catalogue est lu, alors il contient 50 produits, dont 22 vendus, et aucune matière ne reste sans usage.
- [ ] Après `make mesurer` sur la France avec les vingt-deux produits vendus, alors un jour prend moins de 10 ms.

## Hors sujet
La recherche, les modèles successifs d'un même produit, les bornes de recharge.
