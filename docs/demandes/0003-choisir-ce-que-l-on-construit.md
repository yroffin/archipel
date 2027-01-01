# 0003 : choisir ce que l'on construit

## Pourquoi
Un terrain à vendre a déjà son usage : ferme de blé, atelier ou boutique de pain. Le joueur choisit où, jamais quoi. Et une erreur est
définitive, car rien ne se ferme ni ne se revend.

## Ce qui change
- Un terrain peut être libre : le joueur choisit le genre du bâtiment, puis son produit.
- Le nouveau bâtiment se relie seul aux siens, dans la même ville, quand l'un a besoin de l'autre. Le joueur peut couper ou rétablir un lien.
- Un bâtiment peut changer de produit : il s'arrête 10 jours et perd son stock.
- Un bâtiment peut être vendu pour la moitié de ce qu'il a coûté, travaux compris. Son terrain revient en vente.

## Critères d'acceptation
- [ ] Quand le joueur construit un atelier de brioche près de ses fermes de blé et de lait, alors les deux liens s'ouvrent.
- [ ] Quand il coupe un lien, alors rien n'y circule dès le lendemain, et le choix est gardé dans la partie.
- [ ] Quand il revend, alors la moitié du coût revient en caisse, le stock est perdu et le terrain est de nouveau libre.
- [ ] Quand il propose un genre et un produit incompatibles, alors l'ordre est refusé et rien n'est payé.
- [ ] Quand une map décrit un terrain avec son usage, comme aujourd'hui, alors il reste fixé.

## Hors sujet
Les achats de terrain par les rivaux : ils viennent avec 0007. Poser un bâtiment n'importe où sur la carte, et des prix de terrain qui varient.

## À trancher avant de coder
La map ne change jamais en cours de partie, et les liens y sont écrits. Les liens ouverts par le joueur devront vivre dans `Monde` :
c'est une nouvelle décision.
