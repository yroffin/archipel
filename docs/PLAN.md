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
| 0005 | Croiser les chaînes : 32 produits dont 14 vendus, des matières partagées | grande | 0004, 0016 | fait |
| 0017 | Voir d'un coup d'œil ce qui cloche, pourquoi, et où l'on gagne | grande | 0005, 0016 | fait |
| **2. Une partie qui vit** | | | | |
| 0018 | Honorer des commandes : un produit, une date, une prime | moyenne | 0003, 0017 | fait |
| 0019 | Profiter des événements : foire, mode, canicule, panne | petite | 0005, 0017 | fait |
| 0020 | Combler un manque de matière : contrat local ou importation | moyenne | 0004, 0017 | fait |
| 0021 | Savoir quel produit gagne de l'argent, et lequel en perd | petite | 0001, 0020 | fait |
| 0014 | Emprunter pour grandir dès le début | petite | 0001 | fait |
| 0009 | Livrer une autre ville, avec un coût et un délai | grande | 0002 | fait |
| **3. Échanger et industrialiser** | | | | |
| 0010 | Acheter et vendre en gros à un rival | moyenne | 0002 | fait |
| 0011 | Lancer la grande industrie : pétrole, fer, lithium, 41 produits | moyenne | 0005, 0009, 0010 | à faire |
| 0012 | Passer à l'électrique, jusqu'à la voiture : 50 produits | moyenne | 0011 | à faire |
| **4. Conquérir** | | | | |
| 0013 | Se faire connaître dans une ville par la publicité | moyenne | 0002 | à faire |
| 0015 | Acheter ses rivaux en bourse, et risquer de l'être | grande | 0014 | à faire |
| **5. L'argent compte** | | | | |
| 0006 | Agrandir au bon moment, et y gagner | petite | 0001 | à faire |
| 0007 | Affronter des rivaux qui achètent des terrains, chacun son caractère | moyenne | 0003, 0006, 0009, 0013, 0014, 0015 | à faire |
| 0008 | Gagner une partie : un objectif et une échéance | petite | 0018 | à faire |

L'ordre du tableau compte, pas les numéros : ils suivent la date où chaque étape a été écrite.

Le parti pris : la variété d'abord, puis ce qui rend une partie intéressante tout de suite. Commandes et événements donnent quelque chose à
décider chaque semaine ; une mine vide se remplace, mais plus cher ; l'emprunt permet de voir plus grand dès le début ; le transport donne un
sens à la carte. L'équilibre de l'argent, l'expansion des rivaux et les objectifs viennent en dernier. En échange, la partie reste facile
jusque-là : on gagne encore sans rien faire.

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
| Commandes : fréquence, durée, prime, pénalité | `config/commandes.yaml` | fait |
| Événements : sortes, effets, durées | `config/evenements.yaml` | fait |
| Achats et gros : prix, délais, limites | `config/fournisseurs.yaml` | fait |
| Banque : durées, plafond, taux | `config/banque.yaml` | fait |
| Caractères des rivaux | `config/caracteres.yaml` | à créer en 0007 |
| Transport : prix, vitesse | `config/transport.yaml` | fait |
| Publicité, bourse | un fichier par sujet dans `config/` | avec leur étape |

Restent en Go : le choix des clients, la qualité, la réputation, le cours d'une action. Chaque fichier est vérifié en entier au démarrage,
avec des erreurs claires.

**Plus tard, sans étape prévue** : recherche, villes qui grandissent quand elles sont bien servies.

**Écarté**
- La pollution : une critique la juge facile à annuler, et elle n'est pas dans les quatre sujets choisis.
- L'aménagement intérieur des bâtiments, case par case : trop de réglages pour 40 villes.
- La conduite de chaque véhicule, et le multijoueur.

## À surveiller partout
- Un jour de jeu doit rester sous 10 ms. Il en prend 5 depuis l'étape 0009, même avec 22 produits vendus au catalogue ou des routes entre toutes les villes
  du départ.
- Presque toutes les étapes changent `Monde` : nouveau `format`, conversion, puis `make temoin`.
- Les montants des demandes sont des propositions de départ, à régler en jouant.

## La comparaison avec les deux jeux

À jour de `develop` (9376240, version 0.13), après les étapes 0000 à 0005, 0016, 0017, 0019 et 0020. Un numéro renvoie à une étape du plan.

| Sujet | Capitalism Plus (1996) | Rise of Industry (2019) | Pignon sur rue aujourd'hui | Où l'on en est |
| --- | --- | --- | --- | --- |
| Chaînes | fermes, mines, usines, magasins | plus de 150 produits, chaînes longues | 32 produits dont 14 vendus, deux transformations au plus | en partie ; suite en 0011, 0012 |
| Matières du sol | des réserves qui s'épuisent | des gisements finis, qui donnent ensuite quatre fois moins ; infinis en option | sable, argile et gaz, des gisements qui se vident | acquis (0004) ; pétrole, fer et lithium en 0011 |
| Acheter hors de chez soi | des ports importent, parfois sans garantie de durée | non vérifié | contrat avec un producteur de la ville, ou importation | acquis (0020), pour les matières premières |
| Voir les chaînes | un guide des fabrications, en schémas | non vérifié | tous les produits en 3D, et ce qu'il reste à ouvrir | acquis (0016) |
| Rayons | quatre produits par magasin | chaque commerce d'une ville demande huit produits | un à quatre produits par boutique | acquis (0002) |
| Prix | libre ; le client juge prix, qualité et marque | prix mondial selon l'offre ; on ne peut pas casser les prix | libre ; prix, qualité, réputation, distance | acquis |
| Construire | libre, sur un terrain à acheter | libre, avec un permis par région | terrains libres ou à l'usage fixé ; changer de produit, revendre | acquis (0003), mais seulement sur les terrains de la map |
| Comptes | rapports par produit, entreprise et ville | budget par mois, et résultat par produit | par ville et par produit sur 30 jours, pour la maison sur un an ; coût réel et marge par produit | acquis (0001, 0020, 0021) |
| Rivaux | actifs, agressivité réglable | nombre réglable ; gênants ou non, les critiques divergent | baissent leurs prix, agrandissent, vendent leur excédent en gros | en retard, 0007 |
| But | scénarios avec objectifs, et bac à sable | carrière, scénarios et bac à sable | aucun, on s'arrête à la faillite | en retard, 0008 |
| Transport | payé, compris dans le coût du produit | camion, train, bateau, dirigeable, payés au trajet | gratuit dans une ville ; entre deux villes, payé selon la distance et la taille, avec un délai | acquis (0009), sans choix du véhicule |
| Achats entre entreprises | oui, et vente réservée à soi | commerce avec les villes | oui, dans une même ville, et vente réservée à soi | acquis (0010) ; les rivaux achètent peu avant 0007 |
| Publicité et marque | médias, notoriété, fidélité, trois stratégies | relations avec les villes | une réputation commune à toute la maison | en retard, 0013 |
| Emprunt | oui, à taux variable | oui, trois prêts au plus | oui, à taux fixe, sur un à quatre ans ; un découvert de 2 000 € au plus, payant | acquis (0014), pour le joueur seul |
| Bourse | émission, rachat, dividende, prise de contrôle | rachat hostile possible | non | en retard, 0015 |
| Recherche | de 6 mois à 10 ans, produits nouveaux | arbre de technologies | le niveau améliore la qualité | plus tard |
| Contrats de vente | un accord de prix, sans délai ni pénalité | une offre tous les 2 à 6 mois par ville, avec délai ; un échec coûte un quart de la prime | non | en retard, 0018 : c'est la prochaine étape |
| Événements | émeutes, maladies, découvertes | événements économiques | foire, mode, canicule, panne | acquis (0019) |
| Villes | réglages par ville | grandissent si elles sont bien servies | population fixe | plus tard |
| Éditeur de map | oui | éditeur de scénarios : villes, ressources, commerces | fichier YAML | acquis, sans écran d'édition |
| Pollution | absente du manuel | oui | non | écarté |

Ce que l'on en retient :
- **Produire et se fournir se comparent aux deux autres jeux, avec moins de produits.** On choisit quoi vendre, où construire, d'où vient la matière,
  et combien la payer quand elle manque.
- **Le monde bouge, mais ne demande encore rien au joueur.** Les événements s'attendent ou s'ignorent. Les commandes (0018) seront la première
  chose à accepter ou à refuser, et à tenir.
- **Le plus gros retard reste ce qui résiste au joueur** : des rivaux qui s'étendent et un but à atteindre. C'est la dernière vague, par choix.
- **On sait enfin ce que rapporte chaque produit** (0021), comme dans les deux autres jeux : ses ventes, son coût réel et sa part des frais.

## Ce que montrent les chiffres
Mesuré le 2027-01-02 après l'étape 0020 (9376240), sur la map de France, graine 1, aux prix de départ. Les achats se font à Tours. La ligne avec un emprunt date de l'étape 0014.

| Le joueur… | Au jour 120 | Au bout d'un an |
| --- | --- | --- |
| ne fait rien | 123 000 € | 12 000 → 401 000 € |
| ouvre la vaisselle le premier jour, avec ses gisements | 143 000 € | 482 000 € |
| ouvre la vaisselle le premier jour, en important tout | 126 000 € | 428 000 € |
| ouvre la carafe le premier jour, avec ses gisements | faillite au jour 6 | |
| emprunte 5 000 € sur un an et ouvre la carafe le premier jour, avec ses gisements | 159 000 € | 542 000 € |
| ouvre la carafe le premier jour, en important tout | 145 000 € | 511 000 € |
| ouvre la carafe au jour 60, avec ses gisements | 130 000 € | 515 000 € |
| ouvre la carafe au jour 60, en important tout | 124 000 € | 491 000 € |
| achète la chaîne du vin le premier jour | faillite au jour 7 | |
| achète la chaîne de la brioche le premier jour | faillite au jour 8 | |
| achète la chaîne du vin au jour 30 | 101 000 € | 367 000 € |
| passe tout au niveau 2 au jour 60 | faillite au jour 61 | |

- **Importer ouvre une vraie voie** : sans acheter de gisement, une chaîne trop chère au départ devient possible dès le premier jour. La
  carafe importée gagne 110 000 € de plus que l'attente, mais la caisse passe brièvement à 741 € de découvert. À date égale, avoir ses
  gisements rapporte davantage : 24 000 € de plus en dix mois.
- **Emprunter permet de voir grand tout de suite** (0014) : 5 000 € suffisent à passer le cap des réserves de la carafe, pour 243 € d'intérêts. C'est la
  meilleure des ouvertures essayées ici.
- **Attendre rapporte toujours beaucoup** : la caisse est multipliée par 33 en un an, sans un seul ordre. Les événements n'y changent rien : de
  395 000 à 415 000 € selon la graine, sur quatre graines.
- **Grandir trop tôt ruine encore**, parce que remplir des réserves neuves coûte souvent plus que la caisse. Depuis l'étape 0003, la fiche
  prévient avant l'achat.
- **Tout agrandir d'un coup ruine aussi**, même avec 54 000 € en caisse. C'est l'étape 0006.
- **Les rivaux dorment sur leur argent** : 1,9 et 2,6 millions d'euros au bout d'un an, et 731 terrains toujours à vendre. C'est l'étape 0007.

Limite : une seule graine, sauf pour l'attente, et un joueur robot très simple, qui ne change jamais ses prix. Les tendances
sont nettes, les montants exacts ne
le sont pas.

## Sources
- Capitalism Plus : [Wikipédia](https://en.wikipedia.org/wiki/Capitalism_(video_game)), [GOG](https://www.gog.com/en/game/capitalism_plus),
  [GameSpot](https://www.gamespot.com/pc/strategy/capitalismplus/review.html), et le
  [manuel de Capitalism](https://discmaster.textfiles.com/file/22564/GAMBLERCD27B.BIN/Manual/cap.pdf), le jeu de 1995 qu'il prolonge :
  transport, réserves, guide des fabrications, accord de prix, ports et rapports
  viennent de lui.
- Rise of Industry : [Steam](https://store.steampowered.com/app/671440/Rise_of_Industry/),
  [Wikipédia](https://en.wikipedia.org/wiki/Rise_of_Industry), [PC Gamer](https://www.pcgamer.com/uk/rise-of-industry-review),
  [Wccftech](https://wccftech.com/review/rise-of-industry-business-before-pleasure/),
  [Select Button](https://selectbutton.com/reviews/rise-of-industry-review) pour le budget, les modes et les rivaux,
  les [notes de version](https://www.gogdb.org/product/1259329786/releasenotes) pour l'éditeur et les ressources infinies,
  [les commerces](https://riseofindustry.fandom.com/wiki/Shops) et un [guide](https://gridworksguides.com/guides/rise-of-industry-build-guide.html)
  pour les contrats et les gisements.
- « Non vérifié » veut dire que ces pages n'en parlent pas assez, pas que la fonction n'existe pas.
