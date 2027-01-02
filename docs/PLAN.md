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
| 0011 | Lancer la grande industrie : pétrole, fer, lithium, 41 produits | moyenne | 0005, 0009, 0010 | fait |
| 0012 | Passer à l'électrique, jusqu'à la voiture : 50 produits | moyenne | 0011 | fait |
| **4. Affronter et gagner** | | | | |
| 0008 | Gagner une partie : un objectif et une échéance | petite | 0018 | fait |
| 0022 | Investir chez ses rivaux : cours, graphiques, dividendes | moyenne | 0014 | fait |
| 0013 | Se faire connaître dans une ville par la publicité | moyenne | 0002 | fait |
| 0006 | Agrandir au bon moment, et y gagner | petite | 0001 | fait |
| 0007 | Affronter des rivaux qui achètent des terrains, chacun son caractère | moyenne | 0003, 0006, 0009, 0013, 0014 | fait |
| 0015 | Acheter ses rivaux en bourse, et risquer de l'être | grande | 0007, 0022 | fait |
| **5. Régler après avoir joué** | | | | |
| 0023 | Gagner en bourse parce qu'on choisit bien, pas parce qu'on est entré le premier | petite | 0015 | fait |
| 0024 | Honorer une commande sans vider ses boutiques | petite | 0018 | fait |
| **6. Des villes vivantes** | | | | |
| 0026 | Reconnaître un bâtiment d'un coup d'œil, et voir ses produits sur son toit | moyenne | 0016 | fait |
| 0027 | Poser ses bâtiments où l'on veut, dans une ville à sa taille | grande | 0007, 0026 | fait |
| 0028 | Compter sur ses gisements : plus riches, et jamais tout à fait vides | petite | 0004, 0027 | fait |
| 0029 | Signer un contrat local qui se reconduit tout seul | petite | 0020 | fait |
| 0030 | Revendre les produits d'un rival en un geste | petite | 0010, 0017 | fait |
| 0031 | Vendre sa production aux rivaux, jusque dans les villes voisines | moyenne | 0007, 0009, 0010, 0028 | fait |
| 0025 | Faire grandir une ville en lui apportant ce qui lui manque | moyenne | 0023, 0024, 0027 | à faire |
| 0032 | Racheter la boutique d'un rival | moyenne | 0015, 0025, 0027, 0030 | à faire |

L'ordre du tableau compte, pas les numéros : ils suivent la date où chaque étape a été écrite.

Le parti pris : la variété d'abord, puis ce qui rend une partie intéressante tout de suite. Commandes et événements donnent quelque chose à
décider chaque semaine ; une mine vide se remplace, mais plus cher ; l'emprunt permet de voir plus grand dès le début ; le transport donne un
sens à la carte. La dernière vague donne un but, ouvre la bourse pour investir, puis donne des adversaires. Les rachats la terminent : tant que les
rivaux dorment sur des millions, ils rachèteraient le joueur sans effort. La cinquième corrige ce que montre une année de jeu, avant toute nouveauté.
La sixième rend les villes lisibles, laisse y choisir sa place, puis donne une raison d'y apporter ce que personne n'y vend.
Les étapes 0028 et 0029 viennent de parties jouées : les gisements se vidaient trop vite, et un contrat se renouvelait à la main.
Les étapes 0030 et 0031 font commercer avec les rivaux pour de bon. Revendre leurs produits tient en un geste (0030), et ils ouvrent des rayons avec ceux du joueur (0031).
L'étape 0032 vient en dernier : tant que les villes ont de la place, une boutique neuve rapporte plus qu'une boutique rachetée.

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
| Maps : maisons, nœuds, liens, gisements, objectif | `cartes/*.yaml` | fait |
| Bâtiments : capacité, frais, travaux, niveau maximal | `config/batiments.yaml` | fait |
| Commandes : fréquence, durée, prime, pénalité | `config/commandes.yaml` | fait |
| Événements : sortes, effets, durées | `config/evenements.yaml` | fait |
| Achats, gros et rachat d'une boutique (0032) : prix, délais, limites | `config/fournisseurs.yaml` | fait |
| Gisements : richesse, filon | `config/gisements.yaml` | fait |
| Banque : durées, plafond, taux | `config/banque.yaml` | fait |
| Caractères des rivaux : rythme, marge, réserve, dette, publicité, achats en bourse | `config/caracteres.yaml` | fait |
| Transport : prix, vitesse | `config/transport.yaml` | fait |
| Bourse : cours, ordres, dividende, émission, absorption, alertes | `config/bourse.yaml` | fait |
| Publicité : gain, oubli, effet, plus grand budget | `config/publicite.yaml` | fait |
| Villes : habitants gagnés par produit, rythme, limites | `config/villes.yaml` | à créer en 0025 |
| Placement : zones, prix du sol, écart, places par habitant | `config/placement.yaml` | fait |

Restent en Go : le choix des clients, la qualité, la réputation, le cours d'une action. Chaque fichier est vérifié en entier au démarrage,
avec des erreurs claires.

**Plus tard, sans étape prévue** : d'autres façons de gagner et un réglage de difficulté, recherche.

**Écarté**
- La pollution : une critique la juge facile à annuler, et elle n'est pas dans les quatre sujets choisis.
- L'aménagement intérieur des bâtiments, case par case : trop de réglages pour 40 villes.
- La conduite de chaque véhicule, et le multijoueur.

## À surveiller partout
- Un jour de jeu doit rester sous 10 ms. Il en prend 4 à 5 depuis l'étape 0009, même avec 22 produits vendus au catalogue ou des routes entre toutes les villes
  du départ. Le jour où un rival décide, un sur quinze, en prend environ 20 depuis l'étape 0007. La bourse du joueur (0015) ajoute environ 5 %, et 15 % quand il a absorbé les deux
  grands rivaux.
- Presque toutes les étapes changent `Monde` : nouveau `format`, conversion, puis `make temoin`.
- Les montants des demandes sont des propositions de départ, à régler en jouant.

## La comparaison avec les deux jeux

À jour de la version 0.29 (fffe38e), une fois livrées les cinq premières vagues et le placement libre. Un numéro renvoie à une étape du plan.

| Sujet | Capitalism Plus (1996) | Rise of Industry (2019) | Pignon sur rue aujourd'hui | Où l'on en est |
| --- | --- | --- | --- | --- |
| Chaînes | fermes, mines, usines, magasins | plus de 150 produits, chaînes longues | 50 produits dont 22 vendus, jusqu'à quatre transformations d'affilée | acquis (0012), avec moins de produits |
| Matières du sol | des réserves qui s'épuisent | des gisements finis, qui donnent ensuite quatre fois moins ; infinis en option | sept matières et des gisements finis, qui donnent ensuite quatre fois moins ; pétrole, fer, lithium et cuivre dans quelques villes seulement | acquis (0004, 0011, 0012, 0028) |
| Acheter hors de chez soi | des ports importent, parfois sans garantie de durée | non vérifié | contrat avec un producteur de la ville, ou importation | acquis (0020), pour les matières premières |
| Voir les chaînes | un guide des fabrications, en schémas | non vérifié | tous les produits en 3D, et ce qu'il reste à ouvrir | acquis (0016) |
| Rayons | quatre produits par magasin | chaque commerce d'une ville demande huit produits | un à quatre produits par boutique | acquis (0002) |
| Prix | libre ; le client juge prix, qualité et marque | prix mondial selon l'offre ; on ne peut pas casser les prix | libre ; prix, qualité, réputation, distance | acquis |
| Construire | libre, sur un terrain à acheter | libre, avec un permis par région | libre, dans trois zones autour du centre ; changer de produit, revendre | acquis (0003) ; placement libre dans chaque ville de France (0027) |
| Comptes | rapports par produit, entreprise et ville | budget par mois, et résultat par produit | par ville et par produit sur 30 jours, pour la maison sur un an ; coût réel et marge par produit | acquis (0001, 0020, 0021) |
| Rivaux | actifs, agressivité réglable | nombre réglable ; gênants ou non, les critiques divergent | achètent des terrains et des actions du joueur, ouvrent des chaînes et des routes, empruntent ; trois caractères | acquis (0007, 0015), sans réglage de difficulté |
| But | scénarios avec objectifs, et bac à sable | carrière, scénarios et bac à sable | un objectif et une échéance par map, ou une partie libre | acquis (0008), mais une seule map a un objectif, la France |
| Transport | payé, compris dans le coût du produit | camion, train, bateau, dirigeable, payés au trajet | gratuit dans une ville ; entre deux villes, payé selon la distance et la taille, avec un délai | acquis (0009), sans choix du véhicule |
| Atouts d'un lieu | climat et pluie propres à chaque culture | non vérifié | de bonnes terres, produit par produit, dans 35 villes de France | acquis (0009) |
| Achats entre entreprises | oui, et vente réservée à soi | commerce avec les villes | oui, dans une même ville, et jusqu'à 300 km pour les boutiques des rivaux ; vente réservée à soi, ou refusée dans une ville | acquis (0010, 0030, 0031) |
| Publicité et marque | médias, notoriété, fidélité, trois stratégies | relations avec les villes | une notoriété par ville, qui amplifie la réputation de la maison ; un budget par ville | acquis (0013), sans choix du média ni marque par produit |
| Emprunt | oui, à taux variable | oui, trois prêts au plus | oui, à taux fixe, sur un à quatre ans ; un découvert de 2 000 € au plus, payant | acquis (0014), pour les rivaux aussi (0007) |
| Bourse | émission, rachat, dividende, prise de contrôle | rachat hostile possible | émission, rachat, dividende, prise de contrôle et absorption ; le joueur peut perdre sa maison | acquis (0022, 0015) ; détail ci-dessous |
| Recherche | de 6 mois à 10 ans, produits nouveaux | arbre de technologies | le niveau améliore la qualité | plus tard |
| Contrats de vente | un accord de prix, sans délai ni pénalité | une offre tous les 2 à 6 mois par ville, avec délai ; un échec coûte un quart de la prime | une offre tous les 6 jours, 12 jours pour livrer, 20 % de prime ou de pénalité | acquis (0018) |
| Événements | émeutes, maladies, découvertes | événements économiques | foire, mode, canicule, panne | acquis (0019) |
| Villes | réglages par ville | grandissent si elles sont bien servies | population fixe | prévu, 0025 |
| Éditeur de map | oui | éditeur de scénarios : villes, ressources, commerces | fichier YAML | acquis, sans écran d'édition |
| Pollution | absente du manuel | oui | non | écarté |

Ce que l'on en retient :
- **Gérer sa maison se compare aux deux autres jeux.** Les 50 produits prévus sont là. Produire, se fournir, transporter, emprunter, vendre en gros
  et lire ses comptes sont acquis. Il y a moins de produits que dans Rise of Industry, mais des chaînes aussi longues et des matières rares.
- **La rivalité est acquise aussi.** Les rivaux prennent au joueur des clients par la publicité (0013), des terrains (0007), et sa maison s'il en vend plus de la moitié (0015).
- **La bourse va plus loin que dans les deux jeux** pour ce que l'on y lit : raison de chaque mouvement, détail du cours, part de chacun jour après jour. Placer
  sa caisse sans rien gérer n'y suffit plus pour gagner (0023).
- **Ce qui manque n'est plus une mécanique, mais des raisons de rejouer** : une seule map a un but, et les rivaux n'ont pas de réglage de difficulté. Les deux autres
  jeux ont une série de scénarios. Les villes qui grandissent sont prévues (0025) ; la recherche et un écran pour créer une map
  restent sans étape.

### La bourse, avec un troisième jeu
Offworld Trading Company (2016) est ajouté ici seulement : la bourse y est la façon de gagner, et son auteur a raconté ce qui n'a pas marché.

| Sujet | Capitalism Plus (1996) | Offworld Trading Company (2016) | Pignon sur rue (0022 et 0015) |
| --- | --- | --- | --- |
| Le cours | fixé par le marché ; bénéfice et valeur comptable par action affichés | caisse, stocks et bâtiments, moins la dette ; on peut en voir le détail | comptes publiés et trois ans de résultat, détail affiché |
| Courbes | le cours sur 30 jours, 30 mois ou 30 ans | non vérifié | cours, ce que la maison possède et raisons sur la même courbe ; parts de la maison du joueur jour après jour |
| Acheter | au public, 5 % par opération ; offre plus chère aux autres actionnaires | dix actions par maison ; chacune achetée fait monter le cours | au public, 5 % par jour ; chaque achat fait monter le cours |
| Lever de l'argent | émission, plafonnée par le résultat de l'année et la date de la précédente | non vérifié | émission, un cinquième par trimestre |
| Se défendre | racheter ses actions, qui disparaissent | acheter ses propres actions | garder la moitié, ou racheter ses actions |
| Contrôler | plus de 50 % | plus de la moitié : la maison devient une filiale qui tourne seule | plus de 50 % : une filiale qui tourne seule |
| Absorber | plus de 75 % | non : essayé, puis abandonné | dès 75 %, en payant le reste |

- **De Capitalism Plus** : les deux seuils, l'émission, le rachat, le dividende, et le camembert des actionnaires, ici en barres pour comparer les maisons.
- **D'Offworld Trading Company** : la filiale. Hériter de tous les bâtiments d'un coup rendait la partie ingérable ; ici, un rival en a plus de 500.
- **Ce que nous ajoutons** : la raison de chaque mouvement sur la courbe, et la part du joueur jour après jour.
- Regardés aussi : Capitalism Lab, la suite de Capitalism, pour ses nouvelles à côté des cours et le gain de chaque placement ; et Wall Street Raider, le plus
  complet (vente à découvert, options), trop technique ici.

## Ce que montrent les chiffres
Mesuré le 2027-01-02 sur la version 0.26 (2c2dfa1), map de France, graine 1, aux prix de départ. Les achats se font à Tours. L'objectif est un million d'euros
avant le jour 365, dette et émissions déduites.

| Le joueur… | Au jour 120 | Au bout d'un an |
| --- | --- | --- |
| ne fait rien | 88 000 € | 12 000 → 294 000 € |
| n'achète rien, mais accepte toutes les commandes qu'il sait faire | 145 000 € | 469 000 € |
| ouvre la vaisselle le premier jour, avec ses gisements | faillite au jour 10 | |
| ouvre la vaisselle le premier jour, en important tout | 94 000 € | 328 000 € |
| ouvre la carafe le premier jour, avec ses gisements | faillite au jour 6 | |
| ouvre la carafe le premier jour, en important tout | faillite au jour 12 | |
| ouvre la carafe au jour 60, avec ses gisements | 96 000 € | 411 000 € |
| emprunte 5 000 € et ouvre la vaisselle le premier jour, avec ses gisements | 115 000 € | 382 000 € |
| emprunte 5 000 € et ouvre la carafe le premier jour, avec ses gisements | 131 000 € | 449 000 € |
| fait de même, et la livre au Mans et à Angers dès le jour 30 | 137 000 € | 425 000 € |
| fait de même, et accepte aussi les commandes dès le jour 30 | 160 000 € | 557 000 € |
| ouvre sa propre chaîne de manteaux au jour 60 | 75 000 € | 302 000 € |
| ouvre à Tours, au jour 60, une boutique garnie en gros : manteau, fromage, vin | 98 000 € | 370 000 € |
| fait de même à Angers au jour 90 et au Mans au jour 120 | 98 000 € | 450 000 € |
| agrandit chaque mois, dès le jour 60, ce que la fiche dit trop petit | 74 000 € | 301 000 € |
| passe tout au niveau 2 au jour 60 | faillite au jour 61 | |
| réunit emprunt, carafe, routes, commandes et ces trois boutiques | 178 000 € | 699 000 € |
| ne gère rien, place sa caisse chez Brumeval dès le jour 91, et vend à partir du jour 340 | 23 000 € | **1 035 000 €** |

- **La bourse gagne la partie à elle seule.** C'était le plus gros défaut, corrigé depuis par l'étape 0023. Selon la graine, l'action de Brumeval passe de 11 ou 12 € au jour 95 à 90 ou 120 €
  au jour 365, parce qu'elle entre en bourse sur ses plus mauvais mois. Ajouter l'emprunt et les émissions menait à plus de 2 millions.
- **Jouer rapporte plus du double d'attendre**, et l'écart s'est creusé : tout réunir donne de 688 000 à 725 000 € sur quatre graines, contre 294 000 à 312 000 € sans rien
  faire. Le million demande plus que ce joueur robot : l'objectif est bien placé, une fois la bourse réglée.
- **Le départ est redevenu dur.** Les rivaux font de la publicité dès le début, et la caisse descend à 5 200 €. Ouvrir la vaisselle le premier jour ruine sur trois graines
  sur quatre, et la carafe importée sur les quatre. Avec un emprunt de 5 000 €, les deux passent toujours avec leurs propres gisements.
- **Agrandir ne rapporte presque plus** : de −1 à +3 % face à l'attente sur quatre graines, contre 14 à 17 % avant que les rivaux s'étendent (0007).
- **Les commandes restent la meilleure affaire** : de 30 à 60 % de plus qu'attendre, 160 acceptées et aucune manquée sur quatre graines. Elles vidaient les boutiques sans
  raison, ce que l'étape 0024 a corrigé.
- **Revendre en gros rapporte moins qu'avant**, mais toujours plus que produire soi-même un manteau : 156 000 € de plus pour trois boutiques, et 93 000 avec
  `gros.prix` à 160 au lieu de 130, dans `config/fournisseurs.yaml`. C'est le réglage depuis l'étape 0030.
- **Les rivaux jouent enfin** : ils achètent environ 70 des 750 terrains la première année, et finissent avec 1,2 à 1,4 million chacun. Ils redeviennent très riches ensuite : Brumeval
  a de 16 à 20 millions au bout de trois ans (décision 0031).
- **Une petite maison est à la portée du joueur** : sans rien faire d'autre, il contrôle Corvaine vers le jour 200. Les deux grandes ne le sont qu'en profitant du
  défaut de la bourse.
- **Trois émissions ne présentent aucun danger** : de 515 000 à 591 000 € sans intérêts (décision 0032). Elles ne comptent pas dans l'objectif, mais ce qu'elles permettent
  d'acheter, oui.

Limite : une graine par ligne, sauf quand le texte dit quatre, et un joueur robot très simple, qui ne change jamais ses prix. Les tendances sont nettes, les montants exacts ne le
sont pas. Les voitures et les radios, mesurées dans la décision 0026, ne l'ont pas été depuis que les rivaux s'étendent.

## Sources
- Capitalism Plus : [Wikipédia](https://en.wikipedia.org/wiki/Capitalism_(video_game)), [GOG](https://www.gog.com/en/game/capitalism_plus),
  [GameSpot](https://www.gamespot.com/pc/strategy/capitalismplus/review.html), et le
  [manuel de Capitalism](https://discmaster.textfiles.com/file/22564/GAMBLERCD27B.BIN/Manual/cap.pdf), le jeu de 1995 qu'il prolonge :
  transport, réserves, guide des fabrications, accord de prix, ports, climat et
  rapports viennent de lui.
- Rise of Industry : [Steam](https://store.steampowered.com/app/671440/Rise_of_Industry/),
  [Wikipédia](https://en.wikipedia.org/wiki/Rise_of_Industry), [PC Gamer](https://www.pcgamer.com/uk/rise-of-industry-review),
  [Wccftech](https://wccftech.com/review/rise-of-industry-business-before-pleasure/),
  [Select Button](https://selectbutton.com/reviews/rise-of-industry-review) pour le budget, les modes et les rivaux,
  les [notes de version](https://www.gogdb.org/product/1259329786/releasenotes) pour l'éditeur et les ressources infinies,
  [les commerces](https://riseofindustry.fandom.com/wiki/Shops) et un [guide](https://gridworksguides.com/guides/rise-of-industry-build-guide.html)
  pour les contrats et les gisements.
- Bourse : la [leçon sur la bourse](https://discmaster.textfiles.com/view/21186/Excalibur_51_cd.bin/cap/tutorial/t_stock.tut) livrée avec Capitalism ;
  Offworld Trading Company par [son auteur](https://www.designer-notes.com/otc-designer-notes-17-stock-market/) et par
  [son éditeur](https://www.stardock.com/games/article/474117/a-look-at-debt-share-prices-and-bond-ratings) ; Capitalism Lab, pour
  [l'écran](https://www.capitalismlab.com/?p=403) et [les filiales](https://www.capitalismlab.com/?p=10414) ;
  [Wall Street Raider](https://store.steampowered.com/app/3525620/Wall_Street_Raider/).
- « Non vérifié » veut dire que ces pages n'en parlent pas assez, pas que la fonction n'existe pas.
