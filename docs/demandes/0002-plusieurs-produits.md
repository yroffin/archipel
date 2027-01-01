# 0002 : vendre plusieurs produits

## Pourquoi
Tout le monde vend du pain : chaque ville pose la même question. Les chaînes et le choix de ce que l'on met en rayon sont le cœur des deux
jeux comparés. `config/produits.yaml` accepte déjà d'autres recettes, mais une boutique n'a qu'un produit.

## Ce qui change
- Quatre chaînes de plus, de longueurs différentes :

| Produit | Recette | Intérêt |
| --- | --- | --- |
| Fromage | lait | court, bonne marge |
| Brioche | blé, lait | partage les matières du pain et du fromage |
| Vin | raisin | la qualité compte plus que le prix |
| Manteau | laine → drap → manteau | deux ateliers, cher, peu de clients |

- Une boutique a jusqu'à quatre rayons, chacun avec son prix. Ils se partagent sa capacité.
- Chaque produit dit si ses clients regardent surtout le prix ou la qualité.
- La fiche d'une boutique montre un rayon par ligne ; celle d'une ville montre la concurrence produit par produit.
- Sur la France, les bâtiments des rivaux et les terrains se répartissent entre les cinq chaînes : chaque produit a de la concurrence. Cela se
  règle dans `outils/france`, pas à la main.
- Les chiffres des bâtiments (capacité, frais, travaux, niveau maximal) passent de `batiment.go` à `config/batiments.yaml`. Les
  régler ne demandera plus de toucher au code.
- Un jour se calcule plus vite : chaque ville retrouve ses boutiques sans relire tous les bâtiments du pays, produit par produit.
- Les prix deviennent crédibles en euros : un pain à 8 € ne l'est pas. Les prix, les coûts et les frais changent ensemble, pour garder le même
  équilibre.

## Critères d'acceptation
- [ ] Quand une boutique vend deux produits, alors leurs ventes ensemble ne dépassent pas sa capacité.
- [ ] Quand un produit manque en rayon, alors les autres se vendent normalement.
- [ ] Quand une ferme de lait livre deux ateliers, alors le partage suit la règle actuelle des liens.
- [ ] Quand la qualité du vin et celle du pain montent d'autant, alors la part du vin augmente davantage.
- [ ] Quand une partie d'avant cette fiche est reprise, alors chaque boutique garde son pain et son stock, et les prix
  comme les caisses sont convertis à la nouvelle échelle.
- [ ] Quand une boutique de la map n'a qu'un `produit`, alors elle se lit encore.
- [ ] Quand une partie commence sur la France, alors chacun des cinq produits est vendu par au moins un rival.
- [ ] Quand `config/batiments.yaml` a un genre absent ou un montant négatif, alors le jeu refuse de démarrer et dit pourquoi.
- [ ] Après `make mesurer` sur la France avec les cinq chaînes, alors un jour prend moins de 10 ms, et moins de 10 ms encore avec 22 produits
  vendus dans le catalogue.

## Hors sujet
Les saisons, la péremption, les mines.
