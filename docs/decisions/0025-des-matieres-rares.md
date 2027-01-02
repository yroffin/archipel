# 0025 : des matières rares

Le transport (0023) et le gros (0024) n'avaient pas encore de vraie raison d'être : chaque matière s'achetait partout. Le pétrole, le minerai de fer et le lithium
n'existent que dans quelques villes.

- **`rare` est une propriété du produit**, dans `config/produits.yaml`. Aucun id n'est dans le code : le cuivre ne demandera qu'une ligne.
- **Un contrat local demande un gisement dans la ville.** La décision 0019 donnait un producteur à toute ville, pour toute matière : du lithium livré partout dès
  le lendemain aurait vidé la rareté de son sens. Le gisement peut être à un concurrent, à vendre ou déjà vide : le producteur est un indépendant, qui a le
  sien. Cela se lit dans la map, sans rien garder dans la partie.
- **L'importation reste ouverte partout**, au double du prix. Une ville peut ainsi toujours commander un produit que le joueur ne fait pas encore (0020), et
  une partie commencée sur une autre map n'est pas privée des nouveaux produits.
- **Le sable, l'argile et le gaz gardent leurs producteurs** : changer leur règle aurait touché les parties en cours et les maps sans gisement.
- **Sur la France, les villes du lithium ont aussi du fer.** Un concurrent n'ouvre pas de route avant l'étape 0007 : il lui faut toute la chaîne de la lampe au
  même endroit. Dans chaque ville d'une matière rare, les deux concurrents l'exploitent, et un gisement limité est à vendre. Le joueur choisit entre
  extraire et acheter en gros.

La distance où une route coûte autant que l'importation dit ce qui mérite de voyager : 200 km pour le fer, 300 pour le pétrole, 1 000 pour le lithium. Au-delà, mieux
vaut fondre l'acier près de la mine et l'expédier.

Mesuré sur la France, graine 1, en ouvrant la chaîne à Tours au jour 60, sans emprunt :

| Le joueur… | Au bout d'un an |
| --- | --- |
| ne fait rien | 398 000 € |
| fait des outils, en important tout | 487 000 € |
| fait des jouets, en important le pétrole | 503 000 € |
| fait de même, avec le forage de Troyes et une route | 513 000 € |
| fait des lampes, en important tout | 537 000 € |
| fait de même, avec le lithium et le fer de Clermont-Ferrand | 541 000 € |

Conséquences :
- Le format des parties ne change pas. Une partie en cours garde sa map, sans ces gisements : elle a les nouveaux produits, mais leurs matières rares viennent
  toutes de l'étranger.
- Dans ces parties-là, aucun concurrent ne vend de jouets, d'outils ni de lampes.
