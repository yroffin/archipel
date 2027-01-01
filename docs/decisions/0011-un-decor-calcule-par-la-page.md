# 0011 : le décor d'une ville est calculé par la page

Une ville était un plateau vide avec une grille. Elle a maintenant des rues, des maisons, des champs et des collines, dessinés dans le code.

- Le serveur ne sait rien du décor : il ne compte dans aucune règle, et l'envoyer ou l'enregistrer ne servirait à personne.
- Le hasard du décor part de l'id de la ville. Une ville garde le sien, sans rien enregistrer. Ce hasard n'est pas celui du jeu, `Tirer`.
- Les maisons et les arbres sont choisis sans regarder les bâtiments, puis ceux qui gênent sont retirés. Un bâtiment de plus en efface donc
  quelques-uns et n'en déplace aucun.
- Un chemin passe sous chaque lien, et des champs entourent chaque ferme : une map différente donne un décor différent, sans rien régler.
- Les couleurs sont plus pâles que celles des bâtiments, et rien ne pousse sous un nom : le jeu se lit d'abord.
- Chaque sorte d'objet est un seul `InstancedMesh` : des milliers d'arbres et de maisons, une dizaine de dessins par image.
- Le décor est refait en entier quand on construit, et seulement là. C'est plus simple que de retirer des objets un par un.

Limite : il ne dit rien du vrai lieu. Brest n'a pas la mer, ni Grenoble ses montagnes.
