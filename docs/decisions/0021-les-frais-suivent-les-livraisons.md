# 0021 : les frais suivent les livraisons du jour

Le joueur veut savoir ce que chaque produit a vraiment rapporté. Le coût d'un stock est déjà connu (décision 0019) ; il fallait dire à qui vont les
frais d'un puits ou d'une ferme qui servent plusieurs produits.

- **Les frais d'un bâtiment vont aux produits vendus qu'il a servis dans la journée, selon les quantités.** Ce qui part vers un ingrédient suit, le
  même jour, les livraisons de l'atelier qui le fait : les frais d'un puits passent par le verre pour arriver à la carafe. Une moyenne sur le mois,
  ou un partage selon les ventes, aurait demandé d'expliquer au joueur un chiffre qu'aucun écran ne montre.
- **Le reste d'une division va au dernier produit servi.** Aucun centime ne se perd.
- **« Non attribué » est calculé, pas déduit du total** : les frais de ce qui n'a rien livré, et le travail et les achats du jour moins le coût de ce
  qui s'est vendu. Les tests peuvent donc vérifier que la somme est celle de la ville, et que ce reste est bien ce qui entre en réserve.
- **Une commande compte le jour où elle est payée**, comme ses ventes (décision 0020). `Commande.Valeur` garde d'ici là ce qu'a coûté ce qui est livré,
  sinon le produit paraîtrait en perte pendant toute la livraison. Les frais, eux, comptent le jour même. Une pénalité va dans les frais de son produit.
- **Le détail vit dans `CompteDeVille.Produits`**, jour par jour pendant 30 jours : un bâtiment vendu ou transformé depuis ne change pas le passé.
- **Un produit qui n'a rien vendu en 30 jours n'a pas de ligne** : ce qu'il a coûté est dans « Non attribué ».

Conséquences :
- Le format des parties passe à 14. Les journées d'avant n'ont pas ce détail et ne sont pas estimées : la vue commence le jour de la reprise, et le dit.
  Seul ce qu'une commande en cours avait déjà reçu est estimé, au coût du catalogue.
- Pendant le premier mois d'une partie reprise, la vue par produit couvre moins de jours que la vue par ville : leurs totaux diffèrent.
- Ouvrir une chaîne creuse « Non attribué » le temps de remplir ses réserves, et non le résultat du nouveau produit.
