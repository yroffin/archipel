# 0016 : une priorité se règle chez le fournisseur

Une matière sert maintenant à plusieurs ateliers, et le joueur doit pouvoir dire lequel passe d'abord.

- **Le choix se fait dans la fiche du bâtiment qui livre**, pas par produit ni par ville. C'est lui qui partage son stock, et deux fermes de la
  même matière peuvent servir deux ateliers différents.
- **Un seul atelier passe devant**, les autres restent à égalité. Un ordre complet demanderait un réglage de plus à chaque atelier ouvert, et
  le plan demande peu de réglages.
- **`Monde.Priorites` est une liste de liens**, au plus un par fournisseur, comme `Liens` et `Coupes` (0013). Ce n'est pas une map : rien n'y
  dépend d'un ordre de parcours.
- **Une priorité ne survit pas à son lien.** Le couper, changer de produit ou vendre l'efface : un choix oublié ne doit pas ressortir des
  mois plus tard.
- **Seuls les ateliers comptent.** Un atelier qui livre plusieurs boutiques partage toujours également.

Conséquences :
- Le format des parties passe à 10. Une partie plus ancienne se lit telle quelle, sans priorité.
- Un atelier prioritaire remplit d'abord ses réserves, jusqu'à trois jours de travail : les autres peuvent ne rien recevoir entre-temps.
- Les concurrents n'ont pas de priorité : ils partagent également. Leur en donner relève de l'étape 0007.
