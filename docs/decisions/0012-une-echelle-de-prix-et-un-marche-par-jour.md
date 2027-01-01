# 0012 : une échelle de prix, et un marché par jour

Les boutiques vendent plusieurs produits, et un pain à 8 € n'était pas crédible.

- **Tous les montants sont divisés par 5** : le pain passe à 1,60 €. Un seul facteur garde l'équilibre des parties en cours, et tombe juste
  au centime. Les parties d'avant le format 7 sont converties : caisses, comptes, prix, terrains à venir. Les lignes déjà écrites du journal
  gardent leurs anciens montants.
- **Le besoin en pain n'a pas bougé.** Une partie en cours ne vend que du pain : le baisser pour faire place aux autres produits l'aurait
  ruinée. Ce sont les villes de la nouvelle map de France qui ont moins d'habitants.
- **Un produit a une taille.** Sans elle, un atelier coud autant de manteaux qu'il cuit de pains, et remplir ses réserves ruine n'importe qui.
- **Le marché est construit une fois par jour** : les étals de chaque ville, rangés par produit. Il n'est ni gardé ni enregistré, car il
  se déduit du monde. Un jour sur la France passe de 6,3 ms à 1,7 ms (3,1 ms sur une machine chargée).
- **Le catalogue réunit les produits et les bâtiments**, et se passe aux règles comme avant : le domaine ne lit toujours aucun fichier.

Limite : une map écrite par un joueur avant ce changement a des montants cinq fois trop grands. Elle se lit, mais il faut diviser par 5
`tresorerie` et `a_vendre`.
