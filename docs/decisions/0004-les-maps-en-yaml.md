# 0004 : les maps en YAML

Une map est un fichier de `cartes/` : maisons, nœuds, liens, et ce qui apparaît en cours de partie.

- Les fichiers sont relus à chaque nouvelle partie. Le programme en embarque une copie ; ceux du dossier passent devant.
- Une map est vérifiée en entier avant de jouer, et toutes ses erreurs sont montrées d'un coup.
- Une partie garde sa copie de la map : modifier un fichier ne change pas une partie en cours.
- Les positions sont facultatives. Le calcul des places compte aussi les nœuds à venir : rien ne bouge quand ils apparaissent.
