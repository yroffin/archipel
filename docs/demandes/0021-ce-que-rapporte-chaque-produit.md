# 0021 : ce que rapporte chaque produit

## Pourquoi
Avec quatorze produits vendus, le joueur voit ce que rapporte chaque ville et la marge de chaque produit, mais pas ce qu'un produit a
vraiment rapporté. Une belle marge peut cacher une chaîne qui perd de l'argent, parce que ses bâtiments coûtent plus que ses ventes.
Capitalism Plus et Rise of Industry donnent tous deux ce résultat.

## Ce qui change
- La page **Comptes** a deux vues, **Par ville** et **Par produit**, sur les mêmes 30 jours. Le filtre par famille vaut aussi ici.
- Chaque produit vendu a une ligne, du meilleur résultat au pire :

| Produit | Vendus | Ventes | Coût de ce qui est vendu | Frais | Résultat |
| --- | --- | --- | --- | --- | --- |
| Pain | 7 300 | 11 680 € | 7 300 € | 2 700 € | 1 680 € |
| Carafe | 600 | 7 500 € | 3 660 € | 4 200 € | −360 € |

- **Le coût** est celui que le stock a vraiment coûté, achats ailleurs compris (0020).
- **Les frais** d'un bâtiment vont aux produits vendus qu'il a servis ce jour-là, selon les quantités. Un puits qui sert la vaisselle et la
  carafe partage les siens entre les deux.
- Une dernière ligne, **Non attribué**, réunit ce qui ne revient à aucun produit : un bâtiment à l'arrêt, ce qui est entré en réserve ou en est
  sorti, une matière perdue. Le total est celui de la vue par ville.
- Un clic sur un produit ouvre sa fiche, qui montre aussi son résultat, ville par ville.
- Un produit en perte sur 30 jours est signalé par la couleur et par un signe.

## Critères d'acceptation
- [ ] Quand on additionne les produits et **Non attribué**, alors le total est celui de la vue par ville, au centime près.
- [ ] Quand une boutique vend deux produits, alors ses frais se partagent selon les quantités vendues, et aucun centime n'est perdu.
- [ ] Quand une ferme de blé sert le pain et la brioche, alors chacun porte sa part des frais, selon ce qu'il a reçu.
- [ ] Quand une matière est importée, alors le résultat du produit baisse de ce qu'elle a coûté en plus.
- [ ] Quand un bâtiment n'a rien livré de la journée, alors ses frais vont dans **Non attribué**.
- [ ] Quand un produit n'est plus vendu, alors il reste dans la liste tant que ses ventes ont moins de 30 jours.
- [ ] Quand une partie d'avant cette fiche est reprise, alors la vue commence au jour de la reprise et le dit, sans rien inventer.
- [ ] Après `make mesurer` sur la France, alors un jour prend moins de 10 ms.

## Hors sujet
Le résultat par produit des rivaux, qui reste secret, un historique de plus de 30 jours, des conseils automatiques, un export.

## À trancher avant de coder
- Les chiffres de l'exemple sont inventés.
- La règle de partage des frais est un choix : une décision doit la dire. Proposition : les frais remontent la chaîne avec les quantités
  livrées dans la journée, et le reste d'une division va au dernier produit.
