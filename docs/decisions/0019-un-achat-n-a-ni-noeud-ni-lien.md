# 0019 : un achat n'a ni nœud ni lien

Un atelier peut acheter une matière à un producteur de la ville ou à l'étranger. Ce vendeur n'est à personne, ne se choisit pas sur la map, et
n'a rien à montrer.

- **Un achat vit dans `Monde.Achats`** et arrive droit dans la réserve de l'atelier. « Tout ce qui circule passe par un lien » vaut entre les
  bâtiments du graphe. Un nœud pour l'étranger aurait demandé un lien vers chaque atelier, et changé toutes les maps.
- **Toute ville a un producteur pour chaque matière.** *Depuis la décision 0025, une matière rare en demande un gisement dans la ville.*
- **Il passe après les liens** : les bâtiments du joueur livrent d'abord, puis le contrat, puis ce qui arrive de l'étranger.
- **Une importation se paie au départ**, pour ce que l'atelier consomme, moins ce qu'il a reçu la veille de ses fournisseurs et de son contrat. Ce
  qui est en route est donc toujours payé, et il n'en part jamais plus que la réserve n'en prendra.
- **Le prix d'une importation se calcule** : il se tire de la graine, de la matière et de la semaine. Rien n'en est gardé, et il ne touche ni à
  `Hasard`, ni à `Sort` (décision 0018). Acheter ne change donc pas le temps qu'il fait.
- **Un contrat garde son prix et son dernier jour** : changer `config/fournisseurs.yaml` ne touche que les suivants, et les périodes suivantes.
- **Un contrat se reconduit tout seul**, sans changer de quantité ; sinon, ce serait une façon de le rompre. *Jusqu'à la version 0.30, il se renouvelait à la main dans
  ses 7 derniers jours : 3 secondes à la vitesse ×5, et un atelier arrêté si on les manquait.* `Achat.Reconduit` le dit. Il est faux dans une partie d'avant le
  format 27 : personne n'y a accepté d'être engagé plus loin.
- **La caisse se juge le soir** du dernier jour, ventes encaissées : c'est celle que le joueur voit. Le matin, les achats du jour la creusent toujours.
- **Le journal se tait quand rien ne change** : une ligne tous les 60 jours par matière cacherait celles qui demandent une décision.
- **Solder un contrat est un investissement**, comme un terrain : l'ordre se donne entre deux journées, et le résultat du jour n'en dit rien.
- **Chaque stock connaît ce qu'il a coûté** (`Stock.Valeur`), et le passe à ce qui en est fait. Le reste d'une division va à ce qui part en
  dernier : aucun centime ne se perd. Le rival, lui, fixe ses prix sur le coût du catalogue, puisqu'il n'achète rien. *Depuis la décision 0024, il
  achète en gros et compte son coût réel.*
- **Le catalogue de la page Produits ne change toujours pas.** Les coûts réels viennent avec l'état, et seulement là où ils en diffèrent.

Conséquences :
- Le format des parties passe à 12. Les stocks d'une partie plus ancienne sont estimés au coût du catalogue, qui était le leur.
- L'alerte d'une matière qui manque propose d'acheter, et un gisement qui s'épuise a la sienne : c'est la demande qu'attendait la décision 0017.
- Les rivaux n'achètent rien. L'étape 0007 pourra leur ouvrir les mêmes ordres.
