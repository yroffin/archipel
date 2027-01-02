# 0013 : le joueur change le graphe, pas la map

Le joueur choisit ce qu'il construit, coupe des liens et revend. Mais la map ne change jamais en cours de partie (décision 0004), et les
liens y étaient écrits.

- **La map reste intacte.** `Monde` garde les écarts : `Liens` pour ceux qui se sont ouverts en plus, `Coupes` pour ceux que le joueur a
  coupés, `Revendus` pour ses bâtiments du début qu'il a vendus. Le graphe du jour est la map, plus `Liens`, moins `Coupes`.
- **Une coupe l'emporte toujours**, même sur un lien de la map. Un lien coupé ne se rouvre donc pas seul quand un bâtiment change de produit.
  Vendre un bâtiment efface ses liens et ses coupes : le suivant repart de la map.
- **Un terrain libre est un genre de nœud**, `libre`, comme une ville. La map lui donne sa distance aux villes, qui ne sert que si une boutique
  y est construite.
- **Un terrain revendu redevient ce que dit la map** : libre s'il l'était, fixé sinon. Sinon, acheter puis revendre contournerait l'usage
  fixé. Sur une map à deux niveaux, cela ne vaut plus que pour un gisement (0035).
- **Le prix de revente se calcule** depuis le prix du terrain et le niveau, sans rien enregistrer. Un bâtiment du début n'a pas de prix dans
  la map : `config/batiments.yaml` en donne un par genre.
- **Les liens s'ouvrent seuls pour tout bâtiment construit**, aussi sur un terrain à l'usage fixé. Les bâtiments du début gardent ceux de la
  map, mais le joueur peut ouvrir les autres.
- **Le devis d'une boutique à plusieurs rayons se demande au serveur**, par `GET /api/devis`. La page ne calcule aucune règle, et envoyer
  d'avance le devis de chaque combinaison grossirait trop vite avec les produits.

Conséquences :
- Une partie d'avant le format 8 se lit telle quelle : ces listes y sont vides. Elle garde sa map, donc elle n'a pas de terrain libre.
- Un bâtiment de plus se relie à toute la maison dans sa ville : il remplit plus de réserves d'un coup, et vide plus vite la caisse.
- Si `config/batiments.yaml` change, la revente des bâtiments déjà agrandis change aussi.
- Quand les rivaux achèteront des terrains (0007), les liens ouverts seuls devront exister pour eux aussi.
