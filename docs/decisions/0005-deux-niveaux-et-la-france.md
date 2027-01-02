# 0005 : deux niveaux, et la France en données ouvertes

Une map peut avoir deux niveaux : la carte, avec les villes seulement, et le plateau de chaque ville, avec ses bâtiments. À 400
nœuds sur un seul plateau, on ne lisait plus ni les noms ni la concurrence.

- La décision 0003 tient toujours : le jeu est un graphe. La géographie place les villes et dessine un fond, sans aucune règle.
- Le champ `ville` d'un bâtiment crée les deux niveaux. Sans lui, la map s'ouvre comme avant.
- Un lien reste dans sa ville. Le transport entre villes sera une règle à part, avec son coût. *Cette règle existe depuis la décision 0023, qui se sert aussi
  de la géographie pour mesurer les distances.*
- Une page ne reçoit que le plateau qu'elle regarde : environ 16 Ko au lieu de 120.
- Les concurrents fixent leurs prix ville par ville : une promotion à Lille ne change rien à Marseille.
- `cartes/france.yaml` est écrit par `make carte-france`. Le jeu n'appelle jamais Internet.
- 40 villes à 60 km au moins l'une de l'autre : c'est le plus petit compte rond qui couvre les 13 régions.
- Les populations du jeu sont resserrées par une racine carrée, pour que dix boutiques conviennent à Paris comme à Lorient.

Sources : communes de l'INSEE par geo.api.gouv.fr (Licence Ouverte), contour de Natural Earth (domaine public). Les contours
d'Eurostat ont été écartés : leur usage commercial est interdit.
