# 0003 : choisir ce que l'on construit

## Pourquoi
Un terrain à vendre a déjà son usage et son produit, et les rayons d'une boutique sont fixés par la map. Le joueur choisit où, jamais quoi.
Et une erreur est définitive, car rien ne se ferme ni ne se revend.

Elle peut même être fatale sans prévenir. Un nouveau bâtiment remplit d'abord ses réserves, trois jours de travail, et cela vide la caisse.
Sur la France, acheter la chaîne du vin le premier jour mène à la faillite au jour 7.

## Ce qui change
- Un terrain peut être libre : le joueur choisit le genre du bâtiment, puis son produit.
- Le nouveau bâtiment se relie seul aux siens, dans la même ville, quand l'un a besoin de l'autre. Le joueur peut couper ou rétablir un lien.
- Un bâtiment peut changer de produit : il s'arrête 10 jours et perd son stock.
- Une boutique peut ajouter ou retirer un rayon, jusqu'à quatre. Le stock d'un rayon retiré est perdu.
- Un bâtiment peut être vendu pour la moitié de ce qu'il a coûté, travaux compris. Son terrain revient en vente.
- Avant d'acheter ou d'agrandir, la fiche dit ce que coûtera le remplissage des réserves. Si la caisse n'y suffit pas, elle prévient, sans
  interdire.
- Quand la caisse est négative, le bandeau dit combien il reste avant la faillite.
- Sur la France, une partie des terrains devient libre.

## Critères d'acceptation
- [ ] Quand le joueur construit un atelier de brioche près de ses fermes de blé et de lait, alors les deux liens s'ouvrent.
- [ ] Quand il coupe un lien, alors rien n'y circule dès le lendemain, et le choix est gardé dans la partie.
- [ ] Quand il revend, alors la moitié du coût revient en caisse, le stock est perdu et le terrain est de nouveau libre.
- [ ] Quand il ajoute du fromage à une boutique reliée à sa fromagerie, alors le rayon se remplit dès le lendemain.
- [ ] Quand il ajoute un cinquième rayon, ou retire le dernier, alors l'ordre est refusé.
- [ ] Quand le prix d'un terrain et le remplissage dépassent la caisse, alors la fiche prévient, et l'achat reste possible.
- [ ] Quand la caisse passe sous zéro, alors le bandeau montre ce qui reste avant la faillite.
- [ ] Quand il propose un genre et un produit incompatibles, alors l'ordre est refusé et rien n'est payé.
- [ ] Quand une map décrit un terrain avec son usage, comme aujourd'hui, alors il reste fixé.

## Hors sujet
Les achats de terrain par les rivaux : ils viennent avec 0007. Poser un bâtiment n'importe où sur la carte, et des prix de terrain qui varient.

## À trancher avant de coder
La map ne change jamais en cours de partie, et les liens y sont écrits. Les liens ouverts par le joueur devront vivre dans `Monde` :
c'est une nouvelle décision.
