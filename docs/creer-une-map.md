# Créer une map

1. Copier `cartes/deux-rives.yaml` sous un autre nom, par exemple `cartes/ma-map.yaml`.
2. Le modifier.
3. Dans le jeu, cliquer sur **Nouvelle partie** : la map est dans la liste. Rien n'est à reconstruire ni à relancer.

S'il y a des erreurs, la liste les montre toutes. Corriger le fichier, puis cliquer sur **Relire les fichiers**.
Une partie en cours garde la map avec laquelle elle a commencé.

## Un exemple complet

```yaml
nom: Le petit port
description: Une ville, un rival, et un phare à conquérir.

maisons:
  - { id: moi, nom: Ma maison, joueur: true, tresorerie: 4000 }
  - { id: rival, nom: Les Frères Corbin, tresorerie: 4000 }

noeuds:
  - { id: port, genre: ville, nom: Le Port, habitants: 15000 }

  - { id: ma-ferme, genre: ferme, maison: moi, produit: ble }
  - { id: mon-atelier, genre: atelier, maison: moi, produit: pain }
  - { id: ma-boutique, genre: boutique, maison: moi, produit: pain }

  - { id: sa-ferme, genre: ferme, maison: rival, produit: ble }
  - { id: son-atelier, genre: atelier, maison: rival, produit: pain }
  - { id: sa-boutique, genre: boutique, maison: rival, produit: pain }

  # Le jour 10, une ville sort de terre, et un terrain est à vendre à côté.
  - { id: phare, genre: ville, nom: Le Phare, habitants: 8000, apparait: 10 }
  - { id: boutique-phare, genre: boutique, nom: Boutique du phare, produit: pain, apparait: 10, a_vendre: 2400 }

liens:
  - { de: ma-ferme, a: mon-atelier }
  - { de: mon-atelier, a: ma-boutique }
  - { de: mon-atelier, a: boutique-phare }
  - { de: sa-ferme, a: son-atelier }
  - { de: son-atelier, a: sa-boutique }
  - { de: ma-boutique, a: port, distance: 1 }
  - { de: sa-boutique, a: port, distance: 1 }
  - { de: sa-boutique, a: phare, distance: 3 }
  - { de: boutique-phare, a: phare, distance: 1 }
```

## Les maisons

| Champ | |
| --- | --- |
| `id` | un nom court et unique |
| `nom` | affiché dans le jeu |
| `joueur` | `true` pour la vôtre, une seule par map |
| `tresorerie` | en euros |
| `caractere` | celui d'un concurrent : `prudent`, `batisseur` ou `casseur_de_prix`. Sans lui, il est prudent. La vôtre n'en a pas |

Le caractère règle le rythme des achats, les prix, la dette et la publicité d'un concurrent, et ce qu'il achète de votre maison en bourse. Les chiffres sont dans
`config/caracteres.yaml`.

Cinq maisons au plus. Un pain vaut 1,60 € : avec 4 000 €, une maison remplit les réserves d'une chaîne de pain. Une chaîne plus longue ou
plus chère en demande davantage.

## L'objectif

Facultatif : sans lui, la partie est libre. Une map en a un seul, toujours avec une `echeance`, le jour où il est trop tard.

```yaml
objectif: { but: caisse, montant: 1000000, echeance: 365 }
```

| `but` | Ce qu'il faut | Ses champs |
| --- | --- | --- |
| `caisse` | avoir ce montant en caisse, sans la dette à la banque ni l'argent reçu en vendant des actions de sa maison | `montant`, en euros |
| `part_de_marche` | servir cette part des clients d'un produit, dans ce nombre de villes le même jour | `produit`, `part` de 1 à 99 %, `villes` |
| `commandes` | livrer ce nombre de commandes à temps | `nombre` |
| `dernier_debout` | voir tous les rivaux en faillite, ou les absorber | aucun |

Par exemple, 30 % du pain de cinq villes avant le jour 730 :

```yaml
objectif: { but: part_de_marche, produit: pain, part: 30, villes: 5, echeance: 730 }
```

Seules comptent les villes qui apparaissent avant l'échéance : en demander davantage est une erreur. Avant de choisir un montant, jouer sans rien faire
jusqu'à l'échéance : l'objectif doit être bien au-dessus.

## La bourse

Elle est ouverte, sauf si la map le refuse :

```yaml
bourse: false
```

Aucune maison n'a alors d'actions : on ne peut ni acheter un rival, ni perdre sa maison autrement que par une faillite.

Pour qu'un rival soit à la portée du joueur, lui donner une seule ville, peu de caisse et un caractère prudent. Celui qui part avec beaucoup d'argent et de villes vaut vite
plusieurs millions d'euros.

## Les nœuds

| Champ | |
| --- | --- |
| `id` | un nom court et unique, qui ne commence pas par `pose:` |
| `genre` | `ferme`, `extraction`, `atelier`, `boutique`, `ville`, ou `libre` pour un terrain dont le joueur choisit l'usage |
| `nom` | facultatif, sauf pour une ville |
| `maison` | à qui est le bâtiment ; pas pour une ville ni un terrain à vendre |
| `produit` | ce qu'il produit ou vend : un id de `config/produits.yaml` |
| `produits` | pour une boutique qui a plusieurs rayons, à la place de `produit` : `[pain, fromage]`, quatre au plus |
| `gisement` | pour une extraction, ce que contient son sol, en unités, avant la richesse ; sans lui, il est sans fin |
| `ville` | la ville où est le bâtiment, pour une map à deux niveaux |
| `habitants` | pour une ville |
| `recoltes` | pour une ville d'une map à deux niveaux, ce que ses fermes récoltent mieux, de 1 à 100 % : `{ raisin: 30, ble: 20 }` |
| `niveau` | de 1 à 5, facultatif |
| `position` | `[x, z]`, facultatif : sans elle, le jeu place le nœud. `z` grandit vers le bas de l'écran. Laisser 5 entre deux nœuds |

## Les gisements

Une matière qui a un `site` dans `config/produits.yaml`, comme le sable, l'argile, le gaz ou le fer, ne vient que d'une `extraction`, jamais d'une
`ferme`. Une extraction est à une maison, ou à vendre. Sans `nom`, elle prend celui du site : Carrière, Puits, Forage ou Mine.

```yaml
  - { id: ma-carriere, genre: extraction, maison: moi, produit: argile, gisement: 90000 }
  - { id: puits, genre: extraction, produit: gaz, a_vendre: 3200 }   # sans fin
```

Le jeu multiplie cette quantité par la `richesse` de `config/gisements.yaml`, 400 % aujourd'hui. Au niveau 1, un site en sort 250 unités par jour : 90 000 durent
quatre ans. Épuisé, il en donne encore un quart, sans fin. Un concurrent ne sait pas remplacer ce qui lui manque alors, et n'achète pas de gisement qui finisse : lui
en donner un grand, ou sans fin.

Le pétrole, le fer, le lithium et le cuivre sont marqués `rare` dans le même fichier. Un producteur n'en vend sous contrat que dans une ville où la map met une
`extraction` de cette matière. Partout ailleurs, il faut une route ou l'étranger. Un concurrent n'ouvre pas de route pour se fournir : lui donner toute sa chaîne dans
la même ville.

## Une map à deux niveaux

Avec beaucoup de villes, donner à chaque bâtiment sa `ville`. Le jeu montre alors une carte avec les villes seules, et un clic
entre dans l'une d'elles :

```yaml
  - { id: port, genre: ville, nom: Le Port, habitants: 15000, position: [-20, 0] }
  - { id: ma-ferme, ville: port, genre: ferme, maison: moi, produit: ble }
```

- Si un bâtiment a une ville, tous en ont une, et un lien reste dans sa ville. Chaque maison peut ouvrir des routes payantes entre ses villes.
- `echelle` est le nombre de kilomètres par unité de position entre deux villes, 8 sans elle. Elle décide du prix et de la durée des routes : avec
  `echelle: 5`, deux villes placées à 40 unités l'une de l'autre sont à 200 km.
- La `position` d'un bâtiment se compte depuis le centre de sa ville. Sans elle, les boutiques entourent le centre, puis viennent
  les ateliers, les fermes et les extractions : déclarer les chaînes dans le même ordre les met chacune sur un rayon.
- **On y construit où l'on veut** : seules les `extraction` ont besoin d'un `a_vendre`. Un autre terrain à vendre n'y sert à rien, et son sol est libre.
  Les zones et le nombre de places viennent de `config/placement.yaml`. Poser les boutiques du début au centre, à moins de 14, les ateliers entre 14 et 22, et
  les fermes au-delà.
- `fond` dessine des terres sous les villes. C'est une liste de contours, chacun une liste de points `[x, z]` :

```yaml
fond:
  - [[-40, -20], [30, -25], [35, 20], [-30, 25]]
```

- `relief` met ces terres en relief, sous une image. Il est facultatif, et demande un `fond` :

```yaml
relief: { altitudes: ma-map-altitudes.png, image: ma-map.jpg, cadre: [-45, -30, 40, 30], hauteur: 3 }
```

| Champ | |
| --- | --- |
| `altitudes` | une image en gris, à côté de la map : noir au niveau de la mer, blanc au sommet. L'altitude est le carré du gris : un gris moyen est au quart de la hauteur. Chaque pixel est un point du terrain, 500 de large suffisent |
| `image` | ce que l'on voit du ciel, en `.jpg` ou `.png`. Ce qui dépasse du `fond` est coupé |
| `cadre` | le rectangle que couvrent les deux images : `[ouest, nord, est, sud]`, dans les unités des positions |
| `hauteur` | celle du blanc, jusqu'à 6 |

Laisser le terrain plat à moins de 3 unités d'une ville, sinon son socle s'enfonce. Une image qui vient d'ailleurs a sa ligne dans
`CREDITS.md`. Une partie en cours relit les images : les garder tant qu'elle dure.

`cartes/france.yaml` est écrite par `make carte-france`, avec ses deux images, depuis des données ouvertes. Pour la régler, par exemple :
`make carte-france ARGS="-villes 50 -ecart 50 -boutiques 8 -depart Lyon,Grenoble"`.

## Faire apparaître un nœud

- **À une date** : `apparait: 30` le fait arriver le jour 30. Cela marche pour tous les genres : une ville, ou toute la chaîne
  d'un nouveau concurrent, nœud par nœud.
- **Par achat**, sur une map à un niveau, ou pour une extraction : `a_vendre: 3000` en fait un terrain, que le joueur ou un concurrent peut construire pour 3 000 euros. Avec `apparait`, il est
  en vente à partir de ce jour.
  Les liens écrits vers ce terrain ne servent que si les deux bouts sont à la même maison. Un concurrent qui l'achète relie le bâtiment aux siens.
  Il laisse une part des terrains de chaque ville, et toujours un : avec moins de quatre terrains, un concurrent prudent n'en prend aucun.
  Le joueur peut aussi revendre ses bâtiments : le terrain revient en vente tel que la map le décrit.
- **Au choix du joueur**, sur une map à un niveau : un terrain `libre` n'a ni `produit`, ni `niveau`, ni `maison`. Il lui faut un prix, et un lien avec sa
  `distance` vers au moins une ville, qui servira si l'on y construit une boutique. Aucun autre lien : il se relie seul. Un nom qui
  commence par « Terrain » suit le choix : « Terrain du Canal » devient « Atelier du Canal ».

```yaml
  - { id: canal, genre: libre, nom: Terrain du Canal, a_vendre: 2400 }
  # et dans les liens :
  - { de: canal, a: port, distance: 1 }
```

Sur une map à deux niveaux, un bâtiment n'apparaît pas avant sa ville. Ses liens s'ouvrent quand les deux bouts sont là.

## Les liens

`de` et `a` sont des id de nœuds, dans le sens où va la marchandise. De la boutique à la ville, ajouter `distance` : 1 est la
porte à côté, et chaque étape de plus fait perdre des clients.
