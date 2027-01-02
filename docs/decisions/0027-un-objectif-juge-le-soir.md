# 0027 : un objectif jugé le soir, et un bilan qui arrête le temps

Une partie ne finissait que par une faillite. Une map peut maintenant donner un objectif et une échéance.

- **L'objectif est dans la map.** Une partie garde sa copie (0004) : celles déjà commencées restent libres, sans rien convertir.
- **Il est jugé à la fin de `Journee`, jamais par un ordre.** La victoire a ainsi un jour, et ne dépend pas de l'instant où le joueur clique.
- **L'échéance est un jour trop tard, comme celle d'une commande** (0020) : « avant le jour 365 » compte jusqu'au soir du 364.
- **La caisse se compte moins la dette.** L'argent emprunté y entre aussitôt : sinon, emprunter la veille de l'échéance ferait gagner sans rien avoir gagné. *Depuis la
  décision 0032, ce que le public a mis dans la maison se déduit aussi.*
- **Une part de marché ne compte que les clients servis.** Une boutique vide à un centime attire du monde : la compter rendrait l'objectif trop facile.
- **Le temps s'arrête dans `application`, pas dans le domaine.** `MondeVivant` n'avance plus tant que le bilan attend, même au milieu de plusieurs jours dus.
  `Journee`, elle, continue : les essais qui simulent un an n'ont pas de bilan à fermer. Une faillite reste dans le domaine, car plus rien ne la suit.
- **Le chiffre du jour est gardé avec l'issue.** Le bilan et la page « Partie » disent où en était le joueur ce jour-là, pas où il en est depuis.

Conséquences :
- Le format des parties passe à 19. Une partie du format 18 est libre, et ses commandes déjà livrées ne sont pas comptées.
- Sur la France, graine 1, qui attend sans rien faire finit loin du million, même en empruntant tout ce que prête la banque le jour 360 : un test le garde.
- Une maison absorbée en bourse (0015) devra compter comme hors jeu pour `dernier_debout`. *C'est le cas depuis la décision 0032.*
