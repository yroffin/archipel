# 0023 : des routes payantes entre les villes

La décision 0005 gardait chaque lien dans sa ville, et annonçait une règle à part pour le transport. La voici. Un lien reste gratuit, immédiat et dans
sa ville. Une route relie deux bâtiments du joueur dans deux villes, coûte, et prend du temps.

- **La distance vient des places des villes et d'une échelle.** `echelle` donne les kilomètres par unité de position. Sans elle, c'est celle de la France,
  8 : les parties déjà commencées ont des routes sans rien changer à leur map. La décision 0003 disait que la géographie ne sert à aucune règle : elle
  sert maintenant à celle-ci, et à elle seule. Écrire une distance par paire de villes aurait demandé 780 lignes pour la France.
- **La ville passe d'abord.** Les routes partent après les liens et les commandes, et prennent ce qui reste, la plus ancienne en premier. Ouvrir une route
  ne peut donc pas vider les rayons d'à côté.
- **Il ne part que ce qui tiendra à l'arrivée** : la place libre, plus ce qui sortira pendant le voyage au rythme de la veille, moins ce qui arrive d'ici
  là. Si le rythme baisse, ce qui arrive attend à la porte. Rien n'est perdu sur la route.
- **Le transport se paie au départ, et entre dans la valeur de ce qui voyage.** Le coût de revient en rayon compte donc la route. Si la caisse n'y suffit
  pas, rien ne part, comme pour une importation.
- **Dans les comptes, la marchandise change de ville au départ, à son coût réel**, et le transport va à la ville qui reçoit. Autrement, celle qui produit
  paraîtrait en perte et celle qui vend gagnerait sans rien payer. Le total de la maison ne change pas, et chaque ville reste la somme de ses produits
  (décision 0021).
- **Fermer une route ou vendre son départ laisse arriver ce qui roule.** Vendre ou transformer l'arrivée le perd, comme pour une importation (0019).
- **Une bonne terre est un bonus de la ville**, pas de chaque ferme : un seul endroit à lire, et un terrain libre en profite. Il vaut pour toutes les
  maisons. Il ne change que la quantité récoltée. Celles de la France suivent la réputation de chaque région ; leurs chiffres sont inventés.
- **Dans le code, une route est un `Trajet`** : `Route` y désigne déjà le chemin d'une boutique à sa ville.

Le prix, 0,10 € pour 100 km et une unité de taille 1, a été réglé en simulant 120 jours sur la France, graine 1, sans événement. Une boutique de Bordeaux
servie en fromage depuis Tours, à 298 km, en vend 300 par jour et paie 89 € de transport. À ce volume, une étable et une fromagerie sur place
coûtent 60 € de frais par jour : produire là-bas devient moins cher au-delà de 200 km environ, une fois les bâtiments payés. Une matière voyage moins
bien que le produit fini : à 200 km, le transport ajoute la
moitié au coût du blé, et un dixième à celui d'un fromage.

Conséquences :
- Le format des parties passe à 16. Une partie d'avant reprend sans route.
- Une partie garde sa copie de la map : les bonnes terres de la France n'existent que dans une partie nouvelle.
- Les concurrents n'ouvrent pas de route avant l'étape 0007.
