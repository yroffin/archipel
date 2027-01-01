# 0015 : une seconde scène, pour les produits

Les recettes ne se voyaient nulle part. Une page montre le catalogue en 3D, à la place de la vue du commerce.

- **Le catalogue a sa route**, `/api/produits`, avec les coûts et les marges déjà calculés. Il ne change pas en cours de partie : la page le
  demande en s'ouvrant, et il ne voyage pas avec chaque journée.
- **L'état dit ce que le joueur produit et vend**, dans toutes ses villes (`fabriques` et `enRayon`). Sur une map à deux niveaux, la carte ne
  reçoit aucun bâtiment : la page ne pouvait pas le savoir.
- **La page range les produits elle-même**, comme le décor (0011) : le rangement ne compte dans aucune règle. Il essaie de déplacer chaque
  produit et garde ce qui croise le moins de liens. Rien n'est tiré au sort.
- **La scène a sa propre toile**, créée à l'ouverture et rendue à la fermeture avec ses formes, ses matières et son contexte : un navigateur
  n'accorde qu'une quinzaine de contextes 3D. La vue du commerce s'arrête pendant ce temps, mais garde les siens : y revenir est immédiat.
- **Elle ne dessine que si quelque chose bouge.** Rien n'y est animé, et une page ouverte ne fait pas tourner la carte graphique.
- **Les noms sont de vrais boutons HTML**, que la scène déplace : nets à toute taille, et le clavier les parcourt.
- **Les maquettes sont écrites dans le code**, une fonction par id de produit. Un id inconnu donne une caisse en bois.

Limites :
- Trois gradins : un produit à transformer fait à partir d'un autre se place à côté de lui, et leur lien reste dans le même gradin.
- On ne passe pas derrière les gradins : le plus haut cacherait les autres.
