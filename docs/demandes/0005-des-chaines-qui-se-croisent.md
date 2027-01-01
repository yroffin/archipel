# 0005 : des chaînes qui se croisent

## Pourquoi
Jusqu'ici, les chaînes sont courtes et presque indépendantes. Le choix devient intéressant quand une même matière sert à plusieurs
produits : le verre ira-t-il aux carafes ou aux pots de confiture ?

## Ce qui change
- Sept produits vendus de plus, qui réunissent cultures et extraction :

| Produit vendu | Recette | Intérêt |
| --- | --- | --- |
| Confiture | fruit, sucre, verre | se dispute le verre avec la carafe, et le sucre avec le biscuit |
| Biscuit | blé, lait, sucre | réunit trois cultures |
| Soupe | légume, lait | simple, tous les jours |
| Meuble | bois → planche → meuble | cher, lent, peu de clients |
| Fauteuil | planche, cuir | se dispute la planche avec le meuble |
| Chaussures | peau → cuir ; cuir, drap | se dispute le drap avec le manteau |
| Livre | bois → papier → livre | se dispute le bois avec la planche |

- Le sucre vient de la betterave.
- Chaque produit vendu a une famille : alimentation, maison, habillement, loisirs ou équipement. Les écrans se filtrent par famille, car
  une liste de 14 produits, puis de 22, ne se lit plus d'un coup d'œil.
- Un écran **Chaînes** dessine les recettes, de la matière au produit vendu. Il montre ce que le joueur possède déjà et ce qui manque.
- Quand une matière sert à plusieurs ateliers, le joueur choisit lequel passe d'abord.

## Critères d'acceptation
- [ ] Quand le sucre manque et que la confiture est prioritaire, alors le biscuit ne reçoit que ce qui reste.
- [ ] Quand aucune priorité n'est donnée, alors le partage reste égal, comme aujourd'hui.
- [ ] Quand un atelier a trois ingrédients et qu'un seul manque, alors il s'arrête et la fiche nomme celui qui manque.
- [ ] Quand un produit est ajouté dans `config/produits.yaml`, alors l'écran **Chaînes** le montre sans changer le code de la page.
- [ ] Quand le joueur choisit une famille, alors la fiche d'une ville ne montre que ses produits.
- [ ] Quand un produit vendu n'a pas de famille, alors `config/produits.yaml` est refusé avec une erreur claire.
- [ ] Après `make mesurer` sur la France avec les quatorze produits vendus, alors un jour prend moins de 10 ms.

## Hors sujet
Des boutiques réservées à une famille. La grande industrie (0011), une recette au choix pour un même produit, la péremption.
