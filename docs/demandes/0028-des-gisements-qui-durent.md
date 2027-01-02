# 0028 : des gisements qui durent

## Pourquoi
Un gisement de la France contient de 60 000 à 140 000 unités. C'est de huit mois à un an et demi au niveau 1, mais trois fois moins au niveau 3 : plus on joue bien, plus vite on ferme.
À Tours, le puits de gaz est l'un des plus petits, et il n'y en a qu'un. Dans un essai, un joueur qui agrandit ce qui est trop petit le vide au jour 187. Quand il ferme, tout ce qui
en dépend s'arrête.

## Ce qui change
- **Quatre fois plus de matière.** Un réglage, `richesse: 400`, en pourcentage de ce que dit la map, vaut pour tous les gisements qui ont une fin.
- **Un gisement épuisé ne ferme plus.** Il donne encore 25 % de ce que ferait son bâtiment, sans fin : `filon: 25`. Ses frais ne changent pas.
- **Il s'agrandit toujours**, et se vend ou s'achète toujours : son filon n'est pas perdu.
- La fiche du site et celle du terrain disent ce qui reste, puis ce que le filon donnera chaque jour. L'état « vide » devient « épuisé ».
- L'alerte et le journal préviennent toujours 90 jours avant, et disent de combien la production va baisser. « Se fournir ailleurs » propose alors ce qui manquera.
- Les deux chiffres sont dans `config/gisements.yaml`. Ils valent aussitôt pour une partie en cours : la map dit toujours ce que contient le sol, et le réglage le multiplie à la lecture.

## Critères d'acceptation
- [ ] Quand un gisement de 60 000 unités a la richesse de 400 %, alors il en donne 240 000 avant de baisser.
- [ ] Quand il est épuisé, alors le site reste ouvert et sort chaque jour 25 % de sa capacité, à son niveau du moment.
- [ ] Quand on agrandit un site épuisé, alors son filon augmente d'autant.
- [ ] Quand on reprend une partie où un site avait fermé, alors il rouvre avec ce que la richesse lui rend, et un terrain vidé revient en vente.
- [ ] Quand un gisement est sans fin, alors rien ne change pour lui.
- [ ] Quand il reste moins de 90 jours, alors l'alerte donne ce que le filon laissera chaque jour, et le manque pour l'atelier qui en dépend.
- [ ] Quand une commande demande un produit fait avec cette matière, alors elle compte le filon, et reste possible à livrer.

## Hors sujet
Chercher de nouveaux gisements, des gisements qui finissent chez les concurrents, des prix qui montent quand la matière devient rare.

## Pour coder
- `Monde.Gisements` garde ce qui a été sorti, sans changer. Ce qui reste devient `gisement × richesse − extrait`, jamais moins de zéro : tout passe déjà par `Monde.Reste`.
- L'état `Vide` ne ferme plus rien. Chercher ses lectures : agrandir, frais, terrains, alertes, fiches. La décision 0014 est à compléter.
- À faire après la 0027, qui change la façon de retrouver le nœud d'un bâtiment.

## Mesures
Essai sur une copie de la version 0.28, map de France, graine 1. Le joueur emprunte 5 000 €, fait des carafes dès le premier jour, puis de la vaisselle, et les livre au Mans et à Angers.
« Actif » agrandit en plus chaque mois ce qui est trop petit, et signe un contrat local quand une matière manque.

| | Gaz épuisé, prudent | Gaz épuisé, actif | Caisse au bout d'un an, actif | Caisse au bout de trois ans, actif |
| --- | --- | --- | --- | --- |
| aujourd'hui | jour 275 | jour 186 | 292 000 € | 515 000 € |
| le filon seul | jour 275 | jour 186 | 422 000 € | 1 550 000 € |
| quatre fois plus, sans filon | jour 995 | jour 433 | 661 000 € | 1 017 000 € |
| **quatre fois plus, et le filon** | jour 995 | jour 432 | 657 000 € | 1 852 000 € |
| trois fois plus, et le filon | jour 755 | jour 352 | 655 000 € | 1 704 000 € |

Avec les deux, un site de Tours passe la première année entière, même agrandi, et un atelier ne s'arrête plus d'un coup.
