# 0011 : lancer la grande industrie

## Pourquoi
Les gisements de l'étape 0004 servent leur propre ville. Avec le transport (0009), des matières vraiment rares donnent une raison de traverser
la carte, et des produits chers donneront une raison d'emprunter (0014).

## Ce qui change
- Trois matières à extraire de plus : le pétrole, le minerai de fer et le lithium. Chacune n'existe que dans quelques villes.
- Trois produits à transformer : l'acier (fer, gaz), le plastique (pétrole) et la batterie (lithium, acier).
- Trois produits vendus :

| Produit vendu | Recette |
| --- | --- |
| Jouet | plastique |
| Outils | acier, planche |
| Lampe | verre, acier, batterie |

## Critères d'acceptation
- [ ] Quand une partie commence sur la France, alors le lithium n'est présent que dans trois villes au plus.
- [ ] Quand l'acier vient d'une autre ville, alors le coût de revient des outils compte son transport.
- [ ] Quand une ville n'a aucun gisement, alors on peut quand même y fabriquer des lampes, avec des matières livrées.
- [ ] Quand un rival tient les trois villes du lithium, alors le joueur peut ouvrir un atelier dans l'une d'elles et s'y fournir en gros (0010).
- [ ] Après `make mesurer` sur la France avec les dix-sept produits vendus, alors un jour prend moins de 10 ms.

## Hors sujet
Le cuivre et l'électrique (0012). La pollution, le nucléaire, la recherche de nouvelles recettes, un cours mondial du pétrole.
