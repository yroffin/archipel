# 0032 : racheter la boutique d'un rival

## Pourquoi
Un bâtiment de concurrent ne s'achète pas. Le seul moyen est de prendre toute sa maison en bourse (0015). Racheter une boutique, c'est en avoir une déjà agrandie et garnie, et
un concurrent de moins sur ses rayons.

**Ce n'est pas pressé.** Depuis le placement libre (0027), la place ne manque pas : Tours a 15 places prises sur 32 au départ, et autant un an plus tard. Une boutique neuve
rapporte alors plus qu'une boutique rachetée. Cette étape passe donc après la 0025, à reprendre si les villes se remplissent.

## Ce qui change
- **« Proposer un rachat »** sur la fiche d'une boutique rivale. Le rival donne son prix, ou dit pourquoi il refuse. Le prix tient 7 jours.
- **Son prix** : le terrain et les travaux, le stock, et 30 jours de ce que la boutique lui rapporte, les 30 derniers. Il n'est jamais sous le terrain, les travaux et le stock.
- **Il refuse** si c'est sa dernière boutique dans la ville, s'il en a déjà vendu une depuis 30 jours, à n'importe qui, ou si elle a été achetée ou agrandie depuis 30 jours.
- **Ce qui vient avec** : la place, le niveau, les rayons, leurs prix et le stock. La notoriété reste au rival : les clients jugent désormais la maison du joueur.
- **Ses fournisseurs** : les ateliers de l'ancien propriétaire continuent de livrer, en gros et à leur prix de gros, tant que le joueur ne change rien. Les liens et les routes du rival vers
  cette boutique s'arrêtent, et ceux du joueur s'ouvrent comme pour une boutique neuve.
- **Avant de payer**, l'écran compare avec une boutique neuve dans la même ville : prix, places restantes, et ce que coûteront les produits en gros.
- **Le rival réinvestit l'argent** selon son caractère. Il peut rouvrir ailleurs dans la ville.

## Critères d'acceptation
- [ ] Quand le joueur propose un rachat, alors il lit un prix ou un refus avec sa raison, et rien n'est payé avant qu'il accepte.
- [ ] Quand il accepte, alors la boutique est à lui le jour même avec son niveau, ses rayons et son stock, et le rival reçoit l'argent.
- [ ] Quand un atelier du rival la livrait, alors il continue en gros, et la fiche montre le nouveau prix d'achat.
- [ ] Quand un rayon n'a plus de fournisseur, alors l'écran le dit avant l'achat.
- [ ] Quand c'est la dernière boutique du rival dans la ville, alors il refuse.
- [ ] Quand le joueur rachète puis revend aussitôt, alors il perd de l'argent.
- [ ] Quand la limite de places de la ville est atteinte, alors le rachat reste possible : le nombre de bâtiments ne change pas.
- [ ] Quand le joueur contrôle ce rival (0015), alors le prix et les refus sont les mêmes.
- [ ] Quand on joue un an en rachetant une boutique par mois, alors on ne finit pas plus riche qu'en ouvrant le même nombre de boutiques neuves garnies en gros.

## Hors sujet
- **Fermes, ateliers et extractions.** Ils nourrissent les autres bâtiments du rival : en vendre un casse sa chaîne. Et un gisement de rival ne s'épuise pas aujourd'hui : le joueur aurait
  une mine sans fond.
- Un rival qui propose de racheter une boutique du joueur, les enchères, la négociation.

## Pour coder
`reunir`, dans `controle.go`, fait déjà passer des bâtiments d'une maison à l'autre : en tirer ce qui vaut pour un seul. Un bâtiment posé garde sa ligne dans `Monde.Poses`. Les chiffres (30 et 7) vont dans `config/fournisseurs.yaml`. Il
faut garder 30 jours de résultat par boutique : nouveau `format`, conversion, témoin. Une décision est à écrire : ce qu'un rival accepte de vendre.

## Mesures
Essai sur la France, version 0.29, graine 1, au jour 120, avec le prix de gros à 160 (0030). L'effet est celui sur la caisse un an plus tard, **avant d'avoir payé** le rachat ou le
terrain. La boutique rachetée est livrée en gros par l'ancien propriétaire ; la neuve est au centre, à 3 600 €, et garnie en gros de ce que la ville propose.

| Boutique | Prix avec la règle | Effet du rachat | Effet d'une boutique neuve |
| --- | --- | --- | --- |
| Tours, niveau 1 | environ 11 000 € | + 52 000 € | + 93 000 € |
| Angers, niveau 2 | environ 31 000 € | + 18 000 € | + 55 000 € |
| Lyon, niveau 2 | environ 9 000 € | + 15 000 € | + 14 000 € |
| Paris, niveau 3 | environ 43 000 € | − 97 000 € | − 98 000 € |

- **Au seul prix du terrain et des travaux, ce serait donné** à Tours : 2 400 € pour 52 000 en un an. Avec 90 jours de résultat au lieu de 30, plus aucun rachat ne vaudrait le coup à Angers
  ou à Lyon.
- **À Paris, le joueur y perd** dans les deux cas. L'écran doit le laisser voir avant l'achat.
- Le joueur de l'essai ne change jamais ses prix, et une seule graine a été essayée.
