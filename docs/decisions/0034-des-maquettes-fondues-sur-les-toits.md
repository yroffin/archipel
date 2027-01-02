# 0034 : des maquettes fondues sur les toits

Les produits se voient sur les toits, avec les maquettes de la page Produits (0015). Posées telles quelles, elles auraient presque doublé le nombre de dessins par image : une
maquette a jusqu'à une trentaine de pièces, et chacune se dessine deux fois, avec son ombre.

- **Une maquette est fondue en une seule forme**, et chaque point porte la couleur de sa pièce (`fondre.ts`). Un `InstancedMesh` par produit la répète sur tous les toits de la
  ville et sur les gisements à vendre. Un produit de plus coûte deux dessins, quel que soit le nombre de bâtiments.
- **Les bâtiments, les terrains et le centre-ville sont fondus aussi.** C'est là que se gagne le plus.
- **Elles ont moins de facettes que sur la page Produits** : `maquette()` prend une finesse. Il n'y a toujours qu'un modèle par produit.
- **La souris ne vise pas les maquettes**, mais une boîte invisible à leur place : chercher dans des milliers de facettes à chaque mouvement serait trop long.
- **Le serveur envoie les ids des produits**, chez les concurrents aussi. Leurs noms étaient déjà publics.

Mesuré sur Tours au jour 35, en 1600 × 1000, en pause, avec une GeForce GTX 1060 :

| | Avant | Après |
| --- | --- | --- |
| Dessins par image | 733 | 291 |
| Triangles par image | 245 000 | 465 000 |
| Images par seconde, sans limite | 221 et 234 | 358 et 360 |

Limites :
- Les maquettes fondues perdent leurs reflets : une seule matière mate les peint toutes.
- Il y a presque deux fois plus de triangles. Une carte graphique intégrée n'a pas été mesurée.
- Une forme se prépare la première fois qu'une ville la montre, en une dizaine de millisecondes, puis reste en mémoire : 6 Mo si l'on a vu tous les produits.
