# Plan : où va Pignon sur rue

La vision du jeu et l'ordre des travaux. `docs/regles.md` dit ce que le jeu fait aujourd'hui ; ce document dit où il va. Il guide, il
n'autorise pas à coder d'avance : une étape commence quand sa demande est dans `docs/demandes/`.

## La vision
Diriger une maison de commerce sur une carte de France, et passer de quelques boutiques de pain à un groupe coté en bourse, face à des
rivaux qui jouent le même jeu. On y joue seul, dans son navigateur.

Quatre plaisirs, et chaque étape doit en servir au moins un :
- **Produire** : monter une chaîne, trouver ce qui la bride, la faire grandir.
- **Commercer** : fixer ses prix, choisir ses villes, acheter et vendre au bon endroit.
- **Rivaliser** : affronter des concurrents qui s'étendent et ripostent.
- **Spéculer** : emprunter, entrer en bourse, racheter un rival ou se faire racheter.

Ce qui tranche en cas de doute :
- **Un choix compte** : attendre sans rien faire ne doit pas être la meilleure façon de gagner.
- **On comprend pourquoi** : le jeu montre ce qui bloque et ce que rapporte une décision.
- **Peu de réglages** : avec 40 villes, ce qui demande un geste par bâtiment et par jour est de trop.
- **Un jeu original** : on reprend des mécaniques du genre, jamais des noms, des textes ou des images d'un autre jeu.

## Le plan

| Étape | Ce que le joueur pourra faire | Taille | Dépend de | État |
| --- | --- | --- | --- | --- |
| **Avant de commencer** | | | | |
| 0000 | Jouer sous un nom définitif, et compter en euros | petite | | fait |
| **1. Des chaînes variées** | | | | |
| 0001 | Voir quelle ville et quel bâtiment rapportent ou perdent | petite | 0000 | fait |
| 0002 | Vendre plusieurs produits par boutique, avec de nouvelles chaînes | grande | 0001 | fait |
| 0003 | Choisir ce que l'on construit, changer de produit, revendre | moyenne | 0002 | fait |
| 0004 | Extraire sable, argile et gaz, et en faire de la vaisselle et des carafes | moyenne | 0002, 0003 | fait |
| 0016 | Voir les produits et leurs chaînes en 3D, et ce qu'il manque pour en vendre | moyenne | 0004 | fait |
| 0005 | Croiser les chaînes : 32 produits dont 14 vendus, des matières partagées | grande | 0004, 0016 | à faire |
| **2. L'argent compte** | | | | |
| 0006 | Agrandir au bon moment, et y gagner | petite | 0001 | à faire |
| 0007 | Affronter des rivaux qui achètent des terrains, chacun son caractère | moyenne | 0002, 0003, 0006 | à faire |
| 0008 | Gagner une partie : un objectif et une échéance | petite | 0007 | à faire |
| **3. Échanger et industrialiser** | | | | |
| 0009 | Livrer une autre ville, avec un coût et un délai | grande | 0002, 0007 | à faire |
| 0010 | Acheter et vendre en gros à un rival | moyenne | 0002, 0007 | à faire |
| 0011 | Lancer la grande industrie : pétrole, fer, lithium, 41 produits | moyenne | 0005, 0009, 0010 | à faire |
| 0012 | Passer à l'électrique, jusqu'à la voiture : 50 produits | moyenne | 0011 | à faire |
| **4. La finance** | | | | |
| 0013 | Se faire connaître dans une ville par la publicité | moyenne | 0002, 0007 | à faire |
| 0014 | Emprunter pour grandir | petite | 0007 | à faire |
| 0015 | Acheter ses rivaux en bourse, et risquer de l'être | grande | 0007, 0014 | à faire |

Le parti pris : la variété d'abord. Avec un seul produit, il n'y a presque rien à décider, et tout réglage de l'argent ou des rivaux fait
sur le pain serait à refaire ensuite. En échange, l'argent reste trop facile pendant la première vague. La finance vient en dernier : une
bourse posée sur une économie trop facile ne servirait à rien.

À chaque étape : copier sa demande dans `docs/demandes/`, la livrer, puis changer son état ici. Après chaque vague, jouer une vraie partie
avant de continuer : la suite peut changer.

## Les chaînes de produits
Le jeu est parti d'une seule chaîne : blé → pain. Elle grandit en cinq paliers, jusqu'à 50 produits en comptant tout, de
la matière à l'objet vendu. Chaque palier a une raison nouvelle de choisir. L'arbre complet est dans [`CHAINES.md`](CHAINES.md).

| Palier | Étape | Produits | dont vendus | Ce qui s'ajoute | Ce que cela change |
| --- | --- | --- | --- | --- | --- |
| Au départ | | 2 | 1 | pain | |
| Varier | 0002 | 10 | 5 | fromage, brioche, vin, manteau | quoi mettre en rayon |
| Extraire | 0004 | 16 | 7 | sable, argile, gaz : vaisselle, carafe | où se trouve la matière, et combien il en reste |
| Croiser | 0005 | 32 | 14 | confiture, biscuit, soupe, meuble, fauteuil, chaussures, livre | à qui donner une matière rare |
| Industrialiser | 0011 | 41 | 17 | pétrole, fer, lithium : jouet, outils, lampe | d'où faire venir les matières |
| Électrifier | 0012 | 50 | 22 | cuivre : radio, téléphone, réfrigérateur, vélo et voiture électriques | jusqu'où monter une longue chaîne |

Rise of Industry a plus de 150 produits, mais une critique trouve ses chaînes trop semblables. Cinquante suffisent pour de longues chaînes,
à condition que chacun pose une question différente.

## Ce qui va en YAML
Les listes et les chiffres sont en YAML, les règles en Go. Une formule dans un fichier de réglages serait un second langage, sans tests.

| Données | Fichier | État |
| --- | --- | --- |
| Produits, recettes, prix habituels, besoins | `config/produits.yaml` | fait |
| Maps : maisons, nœuds, liens, gisements, puis objectifs | `cartes/*.yaml` | fait, à compléter en 0008 |
| Bâtiments : capacité, frais, travaux, niveau maximal | `config/batiments.yaml` | fait |
| Caractères des rivaux | `config/caracteres.yaml` | à créer en 0007 |
| Transport, publicité, banque, bourse | un fichier par sujet dans `config/` | avec leur étape |

Restent en Go : le choix des clients, la qualité, la réputation, le cours d'une action. Chaque fichier est vérifié en entier au démarrage,
avec des erreurs claires.

**Plus tard, sans étape prévue** : recherche, contrats à délai, événements, villes qui grandissent quand elles sont bien servies.

**Écarté**
- La pollution : une critique la juge facile à annuler, et elle n'est pas dans les quatre sujets choisis.
- L'aménagement intérieur des bâtiments, case par case : trop de réglages pour 40 villes.
- La conduite de chaque véhicule, et le multijoueur.

## À surveiller partout
- Un jour de jeu doit rester sous 10 ms. Il en prend 2 depuis l'étape 0002, même avec 22 produits vendus au catalogue.
- Presque toutes les étapes changent `Monde` : nouveau `format`, conversion, puis `make temoin`.
- Les montants des demandes sont des propositions de départ, à régler en jouant.

## La comparaison avec les deux jeux

Faite le 2027-01-01 sur `develop` (b0aed55), avant l'étape 0001. Un numéro renvoie à une étape du plan.

| Sujet | Capitalism Plus (1996) | Rise of Industry (2019) | Pignon sur rue aujourd'hui | Choix |
| --- | --- | --- | --- | --- |
| Chaînes | fermes, mines, usines, magasins | plus de 150 produits, chaînes longues | une chaîne : blé, pain | 0002, 0004, 0005, 0011, 0012 |
| Rayons | quatre produits par magasin | chaque commerce d'une ville demande huit produits | un produit par boutique | 0002 |
| Prix | libre ; le client juge prix, qualité et marque | prix mondial selon l'offre ; on ne peut pas casser les prix | libre ; prix, qualité, réputation, distance | acquis |
| Construire | libre, sur un terrain à acheter | libre, avec un permis par région | terrains à l'usage fixé par la map | 0003 |
| Achats entre entreprises | oui, et vente réservée à soi | commerce avec les villes | non | 0010 |
| Transport | non vérifié | camion, train, bateau, dirigeable, payés au trajet | gratuit, dans une seule ville | 0009 |
| Rivaux | actifs, agressivité réglable | présents, mais peu gênants | baissent leurs prix, n'achètent rien | 0007 |
| But | scénarios avec objectifs, et bac à sable | fabriquer un produit final, surtout un bac à sable | aucun, on s'arrête à la faillite | 0008 |
| Comptes | rapports par produit, entreprise et ville | non vérifié | la veille seulement, pour toute la maison | 0001 |
| Publicité et marque | médias, notoriété, fidélité, trois stratégies | relations avec les villes | une réputation commune à toute la maison | 0013 |
| Emprunt | oui, à taux variable | oui, trois prêts au plus | non, mais 2 000 € de découvert | 0014 |
| Bourse | émission, rachat, dividende, prise de contrôle | rachat hostile possible | non | 0015 |
| Recherche | de 6 mois à 10 ans, produits nouveaux | arbre de technologies | le niveau améliore la qualité | plus tard |
| Contrats | non vérifié | oui, avec délai et pénalité | non | plus tard |
| Événements | émeutes, maladies, découvertes | événements économiques | la météo des récoltes | plus tard |
| Villes | réglages par ville | grandissent si elles sont bien servies | population fixe | plus tard |
| Éditeur de map | oui | non vérifié | fichier YAML | acquis |
| Pollution | non vérifié | oui | non | écarté |

## Ce que montrent les chiffres
Mesuré le 2027-01-01 après l'étape 0002 (c5bb3ae), sur la map de France, graine 1, aux prix de départ.

| Le joueur… | Résultat |
| --- | --- |
| ne fait rien pendant un an | 12 000 → 402 000 € |
| passe tout au niveau 2 à partir du jour 60 | faillite au jour 64 |
| achète la chaîne du vin le premier jour | faillite au jour 7 |
| achète la chaîne de la brioche le premier jour | 132 000 € au jour 120, contre 122 000 € sans rien acheter |
| achète la chaîne du vin au jour 30 | 102 000 € au jour 120 |

- **L'attente est toujours récompensée** : la caisse est multipliée par 33 en un an, sans un seul ordre.
- **Grandir est dangereux sans le dire** : remplir des réserves neuves coûte souvent plus que la caisse. Même sans rien acheter, elle passe de
  12 000 à 6 400 € dans les quinze premiers jours. D'où l'avertissement ajouté à l'étape 0003.
- **Les rivaux dorment sur leur argent** : 2,9 et 3,6 millions d'euros au bout d'un an, et 532 terrains toujours libres. C'est l'étape 0007.

Limite : une seule graine, et un joueur robot très simple, qui ne change jamais ses prix. Les tendances sont nettes, les montants exacts ne
le sont pas.

## Sources
- Capitalism Plus : [Wikipédia](https://en.wikipedia.org/wiki/Capitalism_(video_game)), [GOG](https://www.gog.com/en/game/capitalism_plus),
  [GameSpot](https://www.gamespot.com/pc/strategy/capitalismplus/review.html), et le
  [manuel de Capitalism](https://discmaster.textfiles.com/file/22564/GAMBLERCD27B.BIN/Manual/cap.pdf), le jeu de 1995 qu'il prolonge.
- Rise of Industry : [Steam](https://store.steampowered.com/app/671440/Rise_of_Industry/),
  [Wikipédia](https://en.wikipedia.org/wiki/Rise_of_Industry), [PC Gamer](https://www.pcgamer.com/uk/rise-of-industry-review),
  [Wccftech](https://wccftech.com/review/rise-of-industry-business-before-pleasure/),
  [les commerces](https://riseofindustry.fandom.com/wiki/Shops) et un [guide](https://gridworksguides.com/guides/rise-of-industry-build-guide.html).
- « Non vérifié » veut dire que ces pages n'en parlent pas assez, pas que la fonction n'existe pas.
