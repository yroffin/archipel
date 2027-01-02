# Les règles du jeu aujourd'hui

## Une journée
1. Les nœuds de la map prévus ce jour apparaissent, et les événements du jour commencent ou finissent. Puis les stocks suivent les liens,
   dans la limite de la place : trois jours de travail. Ce que les villes ont commandé part avant tout le reste. Un nœud qui en livre plusieurs partage également, sauf si le joueur a choisi un
   atelier à livrer d'abord. Les routes de chaque maison livrent alors ce qui arrive et prennent ce qui reste. Ce que ses ateliers achètent ailleurs arrive ensuite.
   Une fois chaque maison servie par les siens, ce qui se vend en gros passe d'une maison à l'autre, et se paie aussitôt.
2. Les fermes récoltent, de 80 à 120 % de leur capacité selon la météo, et davantage sur une bonne terre. Les extractions sortent toute la leur, par tous les temps, tant que
   leur gisement n'est pas épuisé, et un filon ensuite. Les ateliers fabriquent avec ce qu'ils ont.
3. Dans chaque centre-ville, et pour chaque produit, les clients choisissent une boutique ou n'achètent rien. Puis la publicité du jour se paie, et chaque
   notoriété monte ou baisse : elle compte dès le lendemain.
4. La banque prend les échéances du jour, puis les intérêts d'une caisse négative. Les concurrents décident, puis une maison à plus de 2 000 euros de découvert
   fait faillite. Les maisons cotées publient leur résultat quand c'est le jour, et les cours de la bourse bougent. Puis les concurrents dont c'est le jour achètent des
   actions du joueur. L'objectif de la map, s'il y en a un, est jugé en dernier.

Un jour dure 2 secondes à la vitesse ×1.

## Les produits
| Produit | Famille | Recette | Prix habituel | Coût de revient | Besoin | Les clients regardent |
| --- | --- | --- | --- | --- | --- | --- |
| Pain | alimentation | 2 blés | 1,60 € | 1,00 € | 35 | le prix |
| Fromage | alimentation | 2 laits | 3,40 € | 2,00 € | 8 | le prix |
| Brioche | alimentation | 1 blé, 1 lait | 2,80 € | 1,50 € | 8 | le prix |
| Vin | alimentation | 2 raisins | 5,50 € | 3,40 € | 4 | la qualité |
| Confiture | alimentation | 2 fruits, 1 sucre, 1 verre | 9,90 € | 5,90 € | 3 | le prix |
| Biscuit | alimentation | 1 blé, 1 lait, 1 sucre | 3,90 € | 2,20 € | 6 | le prix |
| Soupe | alimentation | 2 légumes, 1 lait | 3,50 € | 2,00 € | 10 | le prix |
| Vaisselle | maison | 2 argiles, 1 gaz | 6,90 € | 3,60 € | 3 | le prix |
| Carafe | maison | 1 verre | 12,50 € | 6,10 € | 2 | la qualité |
| Meuble | maison | 4 planches | 68,00 € | 30,00 € | 1 | la qualité |
| Fauteuil | maison | 2 planches, 2 cuirs | 60,00 € | 30,00 € | 1 | la qualité |
| Manteau | habillement | 2 draps | 55,00 € | 26,00 € | 1 | la qualité |
| Chaussures | habillement | 1 cuir, 1 drap | 36,00 € | 18,00 € | 2 | le prix |
| Livre | loisirs | 2 papiers | 13,00 € | 6,50 € | 2 | la qualité |
| Jouet | loisirs | 1 plastique | 15,00 € | 7,00 € | 2 | le prix |
| Outils | équipement | 2 aciers, 1 planche | 34,00 € | 16,00 € | 1 | le prix |
| Lampe | maison | 1 verre, 1 acier, 1 batterie | 54,00 € | 25,00 € | 1 | la qualité |
| Radio | loisirs | 1 circuit, 1 plastique | 56,00 € | 26,00 € | 1 | le prix |
| Téléphone | équipement | 2 circuits, 1 batterie, 1 verre | 130,00 € | 55,00 € | 0,5 | la qualité |
| Réfrigérateur | maison | 4 aciers, 1 moteur, 2 gaz | 130,00 € | 60,00 € | 0,4 | le prix |
| Vélo électrique | loisirs | 2 aciers, 1 moteur, 1 batterie | 140,00 € | 60,00 € | 0,4 | le prix |
| Voiture électrique | équipement | 12 aciers, 2 moteurs, 10 batteries, 5 circuits | 1 500,00 € | 500,00 € | 0,03 | la qualité |

Douze ingrédients se fabriquent eux-mêmes en atelier : le sucre avec 2 betteraves, le verre avec 2 sables et 1 gaz, le drap avec 2 laines, la
planche avec 2 bois, le papier avec 1 bois, le cuir avec 1 peau, l'acier avec 2 minerais de fer et 1 gaz, le plastique avec 2 pétroles, la batterie
avec 1 lithium et 1 acier, le câble avec 2 minerais de cuivre et 1 plastique, le moteur avec 1 acier et 2 câbles, le circuit avec 1 câble et 1 verre.

Le besoin est celui de 1 000 habitants par jour. Un gros produit demande plus de place et de travail : sa taille divise ce qu'une ferme, une
extraction ou un atelier fait en un jour, et ce que tient un stock.

| Taille | Produits |
| --- | --- |
| 200 | voiture électrique |
| 20 | meuble, réfrigérateur |
| 16 | vélo électrique |
| 10 | manteau, fauteuil |
| 8 | outils, lampe, moteur, radio, téléphone |
| 5 | laine, drap, peau, cuir, chaussures, lithium, batterie |
| 4 | bois, planche, sable, argile, gaz, pétrole, minerai de fer, minerai de cuivre, verre, acier, plastique, câble, circuit, vaisselle, carafe, confiture, livre, jouet |
| 2 | raisin, vin, papier |
| 1 | tous les autres |

Tout cela se règle dans `config/produits.yaml`.

Ce qui se vend a une famille : alimentation, maison, habillement, loisirs ou équipement. Sans elle, le fichier est refusé. Le marché d'une ville, la page des produits et les comptes par produit se filtrent par famille. Le choix vaut pour les trois, et reste d'une
ville à l'autre. Un bouton n'apparaît que si sa famille a quelque chose à montrer.

La page « Produits » montre tout le catalogue sur trois gradins : ce qui vient du sol et des champs, ce qui se transforme encore, ce qui se
vend. Le temps continue. Choisir un produit éclaire tout ce qu'il faut pour le faire, avec les quantités, et ouvre sa fiche : coût de revient,
recette, et pour un produit vendu prix habituel, marge à ce prix et demande. Sa chaîne dit, étape par étape, ce que le joueur produit et le
bâtiment à ouvrir pour le reste. Choisir une famille garde ses produits et tout ce qu'il faut pour les faire. Un gradin de plus de huit
produits les range sur deux rangs, en quinconce, et sur trois au-delà de dix-huit. Un produit compte dès qu'une de ses villes le produit.

## Les événements
| Événement | Où | Effet | Durée | Annoncé |
| --- | --- | --- | --- | --- |
| Foire | une ville | la demande d'une famille double | 10 jours | 7 jours avant |
| Mode | partout | la demande d'un produit monte de 50 % | 30 jours | le jour même |
| Canicule | une ville | les fermes récoltent 40 % de moins | 15 jours | 3 jours avant |
| Panne | une ville | les extractions sont arrêtées | 5 jours | le jour même |

Il en arrive un tous les 15 jours environ, sur toute la map. Une ville n'en a qu'un à la fois, même annoncé, et il n'y a qu'une mode à la fois.
Une mode et une foire se cumulent : la demande triple. Une foire ou une mode porte sur ce qui se vend déjà, et une canicule ou une panne arrive là où il y a des
fermes ou des extractions. Toutes les maisons sont touchées de la même façon, et les concurrents ne préparent rien à l'avance.

Pendant une panne, une extraction paie ses frais, mais son gisement ne baisse pas. Sa fiche dit quand elle reprend. À la fin d'un événement,
tout revient comme avant. Sur une map à un niveau, une canicule ou une panne touche tous les bâtiments.

Le journal les annonce, un fanion marque la ville, et le panneau de gauche dit ce qui change et jusqu'à quand. Un clic mène à la ville, dont le
marché montre la demande habituelle et celle du jour. Tout cela se règle dans `config/evenements.yaml`.

## Les commandes
Une ville où le joueur a un bâtiment lui propose de temps en temps une commande : un produit, une quantité, une date et un montant.

| | |
| --- | --- |
| Fréquence | une offre tous les 6 jours environ, trois au plus en attente |
| Pour répondre | 7 jours |
| Pour livrer | 12 jours, même acceptée le dernier jour ; 10 de plus si le joueur ne fait pas encore ce produit dans la ville |
| Taille | de 30 à 60 % de ce qu'un atelier de niveau 1 fait en 12 jours |
| Livrée à temps | le prix habituel, et 20 % de plus |
| Date manquée | ce qui est livré est payé au prix habituel, et une pénalité de 20 % du montant annoncé est prise |

- **Une offre sur trois environ porte sur un produit que le joueur ne fait pas encore dans cette ville.** Il a toujours de quoi l'ouvrir : assez de
  places, ou de terrains à vendre, pour les ateliers qui manquent, et des matières qui s'y trouvent ou s'achètent ailleurs.
- **Une fois acceptée**, elle prend chaque jour une part égale de ce qui reste, pour finir avec deux jours d'avance : de quoi absorber une panne. Les ateliers de la ville qui
  font ce produit la livrent, chacun selon ce qu'il a. Les boutiques, puis les routes, ont le reste. Elle ne se rend pas. Ne pas répondre à une offre ne coûte rien.
- **Si les ateliers sont trop lents**, au rythme de la veille, elle prend aussi dans leur réserve ce qu'ils n'auront pas le temps de faire, et jusqu'à tout ce qui sort.
- **« Livrer au plus vite »** lui donne tout ce qui sort, jusqu'à la dernière unité. Elle est payée plus tôt, ce qui aide une caisse presque vide. Le joueur peut
  revenir sur ce choix.
- **Elle se livre avant le jour dit** : la dernière livraison est celle de la veille. Elle est payée en une fois, à la dernière unité ou à la date.
- **Une ville n'a qu'une commande à la fois d'un même produit.** Sur une map à un niveau, tous les ateliers du joueur livrent toutes les villes, et cela
  vaut pour toute la map.
- **À partir du quatrième jour**, un concurrent qui fait ce produit dans la ville, et qui a le temps de le livrer, a 10 % de chances par jour de prendre
  l'offre. Il la livre au même rythme que le joueur, et jamais au plus vite.

La page « Commandes » montre les offres et l'avancement, de toutes les villes. Avant d'accepter, on y lit la prime, la pénalité, ce que les ateliers de la
ville ont fait la veille et ce qu'il faudrait livrer chaque jour. Ensuite, on y lit ce qu'elle prendra le lendemain. Le journal raconte chaque offre, qui la prend, et comment elle finit. Tout cela se
règle dans `config/commandes.yaml`.

## Les bâtiments, au niveau 1
| Bâtiment | Capacité par jour | Frais par jour | Agrandir |
| --- | --- | --- | --- |
| Ferme | 1 000 unités de taille 1 | 20 euros | 2 400 euros |
| Extraction | 1 000 unités de taille 1 | 60 euros | 4 200 euros |
| Atelier | 500 unités de taille 1 | 40 euros | 3 600 euros |
| Boutique | 600 ventes | 30 euros | 3 000 euros |

La capacité et le coût du niveau suivant sont multipliés par le niveau. Les frais montent moins vite : chaque niveau ajoute 60 % de ceux du niveau 1. Au
niveau 5, le maximum, un bâtiment fait cinq fois plus pour 3,4 fois les frais, chez un concurrent comme chez le joueur. Ces chiffres sont dans
`config/batiments.yaml`. Chaque niveau ajoute 10 points de savoir-faire, à partir de 50. La qualité d'un produit vient à 60 % de ses
ingrédients et à 40 % de l'atelier.

**Avant d'agrandir, la fiche dit ce qui bride le bâtiment**, d'après la veille :

| Ce qui bride | Une boutique | Une ferme, une extraction ou un atelier |
| --- | --- | --- |
| La place | elle refuse des clients, ou un rayon plein ne tient pas la journée | il travaille à plein, et tout part |
| Les clients | elle les sert tous, et pourrait en servir plus | il lui reste de la marchandise de la veille |
| Les matières | sa marchandise manque | il lui manque un ingrédient |

Agrandir ne règle que le manque de place. Dans les autres cas, comme pendant un arrêt, ou tant que le bâtiment n'a pas travaillé un jour à sa taille, la fiche
prévient, sans interdire.

## Les gisements
Le sable, l'argile, le gaz, le pétrole, le lithium et les minerais de fer et de cuivre ne se cultivent pas : ils sortent d'un gisement, par une extraction. Elle
s'appelle carrière pour le sable et l'argile, puits pour le gaz, forage pour le pétrole, mine pour le fer, le lithium et le cuivre. La map dit où sont les gisements et ce que chacun contient ; sans quantité, il est sans fin.
- **La richesse** : un gisement contient quatre fois ce que dit la map.
- **Ce qui est sorti l'est pour de bon** : un site revendu puis racheté contient ce qui restait. La fiche du site, ou du terrain, le dit.
- **La durée** est ce qui reste, divisé par ce qui est sorti la veille. Un terrain la donne à pleine capacité. Sous 90 jours, le journal
  prévient, une seule fois par gisement, et dit de combien la production baissera. Il se tait si le site sort déjà moins que son filon.
- **Épuisé**, le site reste ouvert et donne encore un filon, chaque jour et sans fin : un quart de ce que son niveau sait extraire. Ses frais ne
  changent pas. L'agrandir augmente son filon. Il se vend, et son terrain revient en vente avec son filon. La fiche du site, ou du terrain, le chiffre
  d'avance.
- **Ces deux nombres** sont dans `config/gisements.yaml`, et valent aussitôt pour une partie en cours.
- Une extraction ne change pas de produit, et ne s'ouvre que sur un gisement.

Sur la France, du gaz est à vendre dans chaque ville, avec de l'argile ou du sable, et les trois dans les villes de départ. Ces gisements
contiennent de 240 000 à 560 000 unités : au niveau 1, de deux ans et demi à plus de six ans de travail. Ceux des concurrents sont sans fin. Leurs
emplacements sont inventés.

**Quatre matières sont rares** : seules quelques villes de France en ont. Chacune de ces villes a un gisement à vendre par matière.

| Matière | Villes | Ce qu'en font les concurrents |
| --- | --- | --- |
| Lithium | Brest, Clermont-Ferrand, Strasbourg | des lampes, et de l'électrique à Brest et à Strasbourg |
| Minerai de fer | les trois mêmes, Cherbourg-en-Cotentin, Metz, Perpignan | des outils dans les trois dernières |
| Pétrole | Avignon, Bordeaux, Brest, Le Havre, Strasbourg, Troyes | des jouets, sauf à Brest et à Strasbourg |
| Minerai de cuivre | Avignon, Brest, Le Havre, Strasbourg | des radios au Havre et à Avignon, des téléphones et des réfrigérateurs à Brest, des vélos et des voitures à Strasbourg |

Ailleurs, elles arrivent par une route ou de l'étranger. Dans ces villes, les concurrents les exploitent, et vendent en gros ce qu'ils ont en trop. Le cuivre
n'y a qu'un exploitant, comme le pétrole de Brest et de Strasbourg.

## Se fournir ailleurs
Un atelier du joueur peut acheter les matières premières de sa recette, mais pas un produit déjà transformé.

| | Contrat local | Importation |
| --- | --- | --- |
| Vendeur | un producteur de la ville | l'étranger |
| Prix, face au coût de revient | 50 % de plus, fixé pour 60 jours | le double, à 15 % près ; il change chaque semaine, le même partout |
| Première livraison | le lendemain | 10 jours après la commande |
| Quantité par jour | la moitié de ce qu'un atelier de niveau 1 consomme, pour tous les ateliers de la ville | libre |
| Engagement | 60 jours, tout est payé ; il se reconduit tout seul | aucun : ce qui est en route arrive |
| Matière rare | seulement dans une ville qui en a un gisement, à n'importe qui et même épuisé | partout |

- **Ce qui vient du joueur passe d'abord.** Une importation ne fait partir que ce qui manque pour travailler un jour à plein, et se paie au départ. Si
  la caisse n'y suffit pas, rien ne part, et le journal le dit.
- **Un contrat se paie même quand la réserve est pleine** : ce qui n'y tient pas est perdu, et la fiche le dit. Il ne se rompt pas.
- **Un contrat se reconduit tout seul** pour 60 jours, le soir de son dernier jour, avec la même quantité et au prix que le producteur propose alors. Si ce prix a
  changé, le journal donne les deux. « Ne pas reconduire » l'arrête à la fin de la période en cours, à tout moment, et « Reconduire » l'annule. Si la caisse est
  négative ce soir-là, le contrat s'arrête, et le journal le dit. 7 jours avant, le journal ne prévient que s'il va finir, ou si une partie vient de se
  perdre faute de place.
- **Vendre l'atelier ou changer son produit** arrête ses importations, perd ce qui est en route, et paie d'un coup ce qui reste dû à ses contrats : au plus les 60 jours en cours.
  La fiche donne ce montant avant de confirmer. Si la caisse n'y suffit pas, c'est refusé.
- **Une panne** arrête les extractions, pas les achats. Ce qui s'achète a la qualité d'une ferme ou d'une extraction de niveau 1.

Avant de valider, la fiche de l'atelier propose la quantité qui manque. Elle donne le prix, ce que deviennent le coût et la marge de ce qu'il
fait si tout sert, et ce qui serait de trop. Elle montre ensuite chaque
achat en cours. Tout cela se règle dans `config/fournisseurs.yaml`. Les concurrents n'achètent rien de cette façon.

**Le coût de revient** compte ce que les matières ont vraiment coûté, et suit chaque stock jusqu'en rayon. Une boutique montre celui de ce
qu'elle a en rayon, et la page Produits la moyenne de tous les stocks du joueur. Sans stock, c'est celui du catalogue.

**L'onglet « Coût » d'un atelier le détaille, étape par étape** : ce qui est allé à chaque matière, puis à chaque transformation, avec sa part du total. Le transport
a sa ligne. Une matière achetée ailleurs, ou un ingrédient pris en gros, compte en une seule étape, à son prix d'achat. La somme des lignes est le coût d'une unité, au
centime près. Tant que l'atelier n'a rien fait, l'onglet donne le coût du catalogue, et le dit.

## Le gros
Une ferme, une extraction ou un atelier met son excédent en vente à un prix de gros, ou le réserve à sa maison. Un atelier ou une boutique se fournit
chez une autre maison, dans la même ville : matières, produits transformés et produits finis. Les boutiques des concurrents achètent aussi au joueur depuis une autre
ville, à 300 km au plus.

- **Les siens passent d'abord**, pour celui qui vend comme pour celui qui achète. L'excédent est ce qui reste après les liens, les commandes et les routes.
  Et seul ce qui manque encore est acheté, dans la limite choisie par jour.
- **L'excédent se partage également entre les bâtiments qui achètent.** Ce qui ne se divise pas reste au vendeur. Une part que l'un ne prend pas va aux autres.
- **Tout se paie à la livraison**, au prix du jour. Si la caisse ne suffit pas, le bâtiment reçoit ce qu'elle peut payer, et sa fiche le dit.
- **Un prix** va jusqu'à trois fois le coût du catalogue, et change quand le vendeur le veut. L'acheteur arrête quand il veut.
- **Un vendeur qui arrête livre encore ses clients 7 jours**. Une offre retirée n'est plus à prendre. D'ici là, son bâtiment ne se vend pas et
  ne change pas de produit. Sans client, il arrête aussitôt.
- **Une faillite arrête tout le jour même**, et le journal le dit.
- **D'une ville à l'autre, l'acheteur paie le transport**, au départ comme la marchandise, au tarif et au délai des routes. Ce qui est parti arrive toujours, même si l'un
  des deux arrête, et la dernière livraison d'un préavis arrive avant sa fin. Le bâtiment qui vend ne se vend pas tant que quelque chose est en route.
- **Le joueur peut exclure une ville où il a une boutique** : aucune boutique d'un concurrent n'y reçoit plus ses produits en gros, d'aucun de ses bâtiments. Celles qui en
  achètent déjà sont livrées encore 7 jours. Les ateliers de cette ville peuvent toujours lui acheter ce qui leur manque.
- **Une offre réservée ne se voit pas**, et un refus ne dit pas pourquoi. Ce que deux concurrents s'échangent se voit sur le plateau, sans quantité.

Le marché d'une ville donne toutes les offres : le vendeur, le prix, la qualité et la quantité. La fiche d'un concurrent qui vend mène à ceux des bâtiments du
joueur qui peuvent s'en servir. « Se fournir en gros », dans la fiche d'un atelier ou d'une boutique, montre la marge avant d'acheter. L'onglet « Vente en gros »
d'une ferme, d'une extraction ou d'un atelier met en vente, propose un prix et nomme les clients. Le prix proposé est celui que demanderait un concurrent, sans
dépasser ce qu'un autre accepte de payer.

Avant de fixer un prix, ce même onglet dit combien de boutiques de concurrents y gagneraient, et dans quelles villes. Cela se déduit des rayons, des prix affichés et des
distances, pas de leurs comptes. Il dit aussi le prix à ne pas dépasser, et le nouveau jour où un gisement du joueur serait vide si ces clients le vidaient plus tôt. Une
boutique qui y gagnerait n'ouvre pas pour autant un rayon le lendemain : chaque concurrent se décide à son rythme. Tout cela se règle dans `config/fournisseurs.yaml`.

**« Revendre ici »** ouvre un rayon dans une boutique du joueur et le fait livrer en gros par un concurrent dès le lendemain, d'un seul ordre : si le rayon ou l'achat
est refusé, rien n'est fait. Ce geste est sur la ligne d'un produit du marché que le joueur ne vend pas, dans la fiche du concurrent et dans « À vendre en gros ». On choisit
le vendeur, le moins cher d'abord sur la ligne du marché, puis la boutique et la quantité. Le prix d'achat, le prix habituel en rayon, la marge et la quantité disponible se
lisent avant. Si aucune boutique de la ville ne peut ouvrir ce rayon, l'écran dit pourquoi pour chacune, y mène, et propose d'en ouvrir une neuve.

## Les routes
Sur une map à deux niveaux, le joueur ouvre une route d'une de ses fermes, extractions ou ateliers vers un de ses bâtiments d'une autre ville qui a besoin
de ce produit, ou qui le vend. Il choisit une quantité par jour, au plus.

| | |
| --- | --- |
| Prix | 0,10 € pour 100 km et une unité de taille 1 ; une vaisselle, de taille 4, coûte quatre fois plus |
| Délai | un jour par tranche de 200 km, même commencée |
| Distance | à vol d'oiseau : 76 km de Tours au Mans, 298 de Tours à Bordeaux, 582 de Tours à Marseille |

- **Sa ville est servie d'abord** : une route prend ce que les liens et les commandes laissent. De plusieurs routes, la plus ancienne se sert en premier.
- **Il ne part que ce qui tiendra à l'arrivée**, en comptant ce qui y est vendu ou consommé chaque jour et ce qui est déjà en route. Le reste ne part pas et
  ne se paie pas. Si la place manque quand même le jour dit, la marchandise attend à la porte.
- **Le transport se paie au départ**, et s'ajoute au coût de revient de ce qui voyage. Si la caisse n'y suffit pas, rien ne part, et le journal le dit.
- **Fermer une route, ou vendre le bâtiment d'où elle part**, arrête les départs ; ce qui roule arrive. Vendre ou transformer celui où elle mène, ou en retirer
  le rayon, perd ce qui roule. La fiche le dit avant de confirmer.

L'onglet « Liens » d'un bâtiment montre ses routes et en ouvre une, après avoir donné le coût du transport et la marge à l'arrivée. Sur la carte, des grains
circulent entre les villes reliées, et un clic sur une route montre ce que coûte chaque unité livrée. Tout cela se règle dans `config/transport.yaml`.
Les concurrents ouvrent aussi des routes, au même prix. Elles ne se voient pas.

## Les bonnes terres
Une map peut donner à une ville un bonus de récolte, produit par produit. Sur la France, les fermes de Bordeaux récoltent 40 % de raisin en plus, celles de
Valence 40 % de fruits, celles d'Orléans 30 % de blé. Il vaut pour toutes les fermes de la ville, celles des concurrents comprises, et ne change
ni les autres produits ni la qualité. Le panneau de gauche de la carte donne la liste, et le marché d'une ville, la fiche d'un terrain et celle d'une ferme le
rappellent. Une partie commencée sur une map sans bonnes terres n'en a pas.

## Les rayons
Une boutique a un à quatre rayons, un par produit, chacun avec son prix. Ils se partagent sa réserve à parts égales. Ensemble, ils ne
vendent pas plus que sa capacité : quand elle est trop petite, chacun sert la même part de ce qu'il pouvait vendre. Un rayon vide
n'empêche pas les autres de vendre.

## Les clients
Une ville veut 35 pains par jour pour 1 000 habitants : 700 pour Port-Sauge et ses 20 000 habitants.
Elle peut vouloir moins d'une unité par jour : 0,6 voiture électrique à Port-Sauge. Ce qui ne fait pas un client entier attend le lendemain, boutique par boutique :
une voiture se vend alors tous les deux ou trois jours, et rien n'est perdu.
Chaque produit a ses clients. L'attrait d'une offre dépend de ce qu'ils regardent :
- surtout le prix : `3 + 2 × qualité + réputation − 3 × prix / prix habituel − 0,25 × (distance − 1)` ;
- surtout la qualité : `1 + 4 × qualité + réputation − 2 × prix / prix habituel − 0,25 × (distance − 1)`.

À qualité moyenne et au prix habituel, les deux se valent. La distance va de la boutique à la ville, en étapes. La part d'une offre est
l'exponentielle de son attrait, divisée par la somme de toutes celles du même produit, plus 1 pour ceux qui n'achètent pas.
La part de marché d'un rayon se compte sur les villes où mène sa boutique.
La réputation est celle de la maison. Elle rejoint lentement la qualité vendue et baisse quand des clients repartent sans rien.
La notoriété, elle, change d'une ville à l'autre, et ajoute à l'attrait `3 × notoriété × (réputation − 50 %)`.

## La notoriété et la publicité
Dans chaque ville, une part des habitants connaît une maison, de 0 à 100 %. **La notoriété amplifie la réputation, bonne ou mauvaise** : au-dessus de 50 % de
réputation, plus on est connu, plus on attire ; en dessous, plus on est connu, plus on perd de clients.

| | |
| --- | --- |
| Au début d'une partie | 20 % là où une maison vend déjà, 0 % ailleurs |
| Sans publicité | elle perd 1,5 % d'elle-même par jour : la moitié en un mois et demi |
| Budget | par ville et par jour, jusqu'à 10 € pour 1 000 habitants |
| Gain par jour | `4 % × budget / (budget + 1 € pour 1 000 habitants)`, de ceux qui ne connaissent pas encore la maison |

- **Doubler le budget ne double pas l'effet** : tenu longtemps, 1 € pour 1 000 habitants mène à 57 % de notoriété, 2 € à 64 %, et 10 € à 71 %.
- **Le joueur en fait dans les villes où il vend.** S'il n'y vend plus rien, sa publicité s'y arrête, et on l'y oublie peu à peu.
- **Si la caisse n'y suffit pas**, la publicité du jour n'a pas lieu, et le journal le dit. Elle reprend dès que la caisse le permet.

Le marché d'une ville montre la notoriété de chaque maison, mais pas le budget des concurrents. Avant de payer, il donne celle que l'on aura dans 30 jours et au bout du
compte, et prévient quand la réputation est sous 50 %. Tout cela se règle dans `config/publicite.yaml`.

## L'objectif
Une map peut donner un objectif et une échéance. Sans lui, la partie est libre, et ne finit que si le joueur fait faillite ou perd sa maison en bourse. Il y en a quatre
sortes :

| But | Ce qu'il faut |
| --- | --- |
| `caisse` | un montant en caisse, moins ce qui reste dû à la banque et ce que le public a mis dans la maison. Des actions n'y comptent pas : il faut les vendre |
| `part_de_marche` | une part des clients d'un produit, dans plusieurs villes le même jour. Ceux qui repartent sans rien ne comptent pas |
| `commandes` | un nombre de commandes livrées à temps, depuis le début de la partie |
| `dernier_debout` | tous les concurrents en faillite, ou absorbés |

- **Il est jugé chaque soir**, à partir du deuxième jour. « Avant le jour 365 » veut dire au plus tard le soir du 364.
- **Atteint, la partie est gagnée** ce jour-là, une seule fois. **À l'échéance, elle est perdue.** Dans les deux cas, le temps s'arrête sur un bilan : où en
  était l'objectif, la caisse, la dette et le résultat des 30 derniers jours.
- **Continuer** ferme ce bilan pour de bon, et rend la vitesse d'avant. La suite est une partie libre : perdre son argent ne reprend pas une victoire.
- **Perdre sa maison passe avant**, par une faillite ou en bourse : la partie est finie, et l'objectif n'est plus jugé.
- **Ce que le public a mis** est ce qu'ont rapporté les émissions, moins les rachats et les dividendes versés. Comme un emprunt, cet argent se dépense, mais ne fait pas
  gagner.

La barre montre l'avancement et les jours qui restent. Le choix d'une map donne son objectif, et la page « Partie » le garde, même fini. La France demande un
million d'euros en caisse avant le jour 365. Les deux autres maps sont libres. Une partie garde la map de son début : commencée sans objectif, elle reste
libre.

## La carte et les villes
Sur une map à deux niveaux, la carte ne montre que les villes : un clic y entre, Échap ou le nom de la map, dans la barre, en sort. Le temps continue
partout. Chaque ville a ses fermes, ses ateliers et ses boutiques, et rien ne circule d'une ville à l'autre, sauf par une route. La caisse et la
réputation d'une maison sont les mêmes partout. Un repère rouge signale une ville où des clients repartent de chez vous sans rien.
Le relief et l'image satellite de la map de France sont un décor, comme les rues, les maisons, les champs et les bois autour des
bâtiments d'une ville : rien de cela ne change le commerce. Seule la distance entre deux villes compte, pour les routes.

## Ce que montre l'écran
La colonne mène à la carte, aux produits, aux commandes, avec le nombre d'offres qui attendent, aux comptes, à la banque, à la bourse, au journal et à la partie. Un signe rouge
sur la bourse dit qu'un concurrent peut prendre la maison. La barre montre où l'on est, l'argent et le temps. À droite,
un seul volet à la fois : une fiche, les commandes, les comptes, la banque, le journal ou la partie. Échap le ferme, et rend la fiche que l'on regardait.
Les produits et la bourse sont des pages entières, qui remplacent la vue.

**À régler** commence par le concurrent qui peut prendre la maison du joueur, s'il y en a un : un clic mène à de quoi se défendre, dans la bourse. Puis il nomme chaque
problème en cours, le bâtiment en cause et deux chiffres. Un clic mène à ce bâtiment. Du plus grave au moins grave :
- **Commande en retard** : au rythme de la veille, et avec ce qui attend en réserve, une commande ne sera pas finie à temps. Un clic mène à l'atelier, ou
  à la ville où l'ouvrir s'il n'y en a pas ;
- **Plus de…** : des clients sont repartis, le rayon est vide. La cause est ce que ses fournisseurs font en un jour, face à la demande, et ce qu'une
  commande leur a pris ;
- **Manque de…** : un atelier n'a pas eu assez d'un ingrédient ;
- **Trop petite** : une boutique a plus de clients qu'elle ne peut en servir ;
- **Bientôt moins de…** : un gisement sera épuisé dans moins de 90 jours, et un atelier qu'il livre n'en achète encore à personne. La cause dit ce que le
  filon laissera chaque jour, et ce qui manquera à cet atelier ;
- **Trop de…** : la réserve d'un atelier est pleine, ses boutiques et ses clients en gros prennent moins qu'il ne fait.

Quand une matière première manque ou va manquer, « Se fournir ailleurs » ouvre l'atelier sur de quoi l'acheter, et propose ce qui manque ou manquera.

**La fiche d'un atelier remonte sa chaîne** : si un atelier dont il dépend, même de loin, ne peut plus travailler, elle nomme la matière qui manque à la source et mène à
l'atelier arrêté, avant même que ses propres réserves ne soient vides. Elle suit les liens, et les routes vers une autre ville.

À gravité égale, ce qui manque le plus passe d'abord. Plusieurs boutiques privées du même produit dans une ville font une seule ligne. Une
ligne disparaît dès que le problème cesse. La carte réunit toutes les villes, et n'y montre que les trois premiers genres.

**Un bâtiment se reconnaît à sa silhouette et à son socle**, qui a la couleur de sa maison :

| Genre | Silhouette | Socle |
| --- | --- | --- |
| Ferme | une grange et un silo | rond |
| Extraction | un chevalement et un hangar | octogone |
| Atelier | un toit en dents de scie et une haute cheminée | hexagone |
| Boutique | un store rayé et un étal | carré |

Sur son toit, on voit ce qu'il fait, ou les un à quatre produits qu'il vend, chez un concurrent aussi. Un produit sans maquette est une caisse. Le nom d'un
concurrent ne s'affiche que si on survole son bâtiment ou si on le choisit. Un terrain à vendre a le socle de ce qu'il permet de construire, et un terrain libre, un triangle. Un
gisement à vendre montre sa matière, posée au sol.

**Vos chaînes**, dans une ville, suit chaque produit que le joueur y vend, de la matière à la boutique, avec l'état de chaque étape. Un bâtiment qui
sert deux produits est dans les deux chaînes. Ce qui vient d'une autre ville y est « par la route », et ce que seule une autre maison livre, « en gros ». **Vos villes**, sur la carte, donne la part du joueur et son résultat sur 30 jours.

**Le marché d'une ville** a une ligne par produit demandé : qui le vend, le prix du joueur et le plus bas des concurrents. Un clic sur la ligne
montre les boutiques. Ce que personne ne vend est signalé. Ce que le joueur ne vend pas et qu'un concurrent a en trop porte son prix de gros, et « Revendre ici ». La notoriété de chaque maison, la publicité du joueur et les offres de gros sont dessous.

**Un prix** se règle face à deux repères : le coût de revient, et le concurrent le moins cher là où mène la boutique. Il ne change qu'avec le
bouton « Afficher ». À partir de 100 euros, un montant s'affiche sans ses centimes, mais le jeu les compte toujours.

## Les comptes
Le résultat d'une journée est ce que les boutiques, les commandes et les ventes en gros encaissent, moins les frais, la production, les achats, en gros ou ailleurs, le transport, la publicité, les pénalités et les intérêts. Un terrain, des travaux ou un contrat soldé sont un
investissement : ils sortent de la caisse, mais sont comptés à part. Une revente s'en déduit. Trois autres sommes sont à part :
- ce qui est emprunté ou rendu à la banque ;
- ce qui est placé en actions, moins ce que les ventes et les dividendes ont rendu, et moins la caisse d'une maison absorbée ;
- ce que le public a mis dans la maison, moins les rachats et les dividendes versés.

Les intérêts ne sont à aucune ville : ils ont leur ligne. La page « Comptes » montre les ventes, les dépenses et le
résultat de chaque ville sur 30 jours, avec la part des dépenses qui vient des achats, du transport et de la publicité, puis la caisse et le résultat de chaque jour sur 365 jours au plus. Un clic entre dans la ville.
Chaque bâtiment montre ce qu'il a dépensé la veille, et une boutique ce qu'elle a encaissé. Une ferme et un atelier n'encaissent que ce qu'ils
vendent en gros : pour le reste, c'est la boutique qui vend. Une commande se compte dans sa ville, mais dans aucun bâtiment. Ce qui part par la route passe, au
coût réel et avec son transport, des dépenses de sa ville à celles de la ville où il va. Sur une map à un niveau, tous les bâtiments sont comptés ensemble. Les comptes des concurrents restent secrets.

**Par produit**, la même page partage ce résultat, sur les mêmes 30 jours, entre les produits vendus, du meilleur au pire :
- **Le coût** est ce qu'a vraiment coûté ce qui est vendu, achats en gros et ailleurs compris.
- **Ce qui est vendu en gros** compte comme le reste, même une matière.
- **Les frais** d'un bâtiment vont aux produits vendus qu'il a servis ce jour-là, selon les quantités. Ceux d'un puits suivent le verre jusqu'à la
  carafe. La pénalité d'une commande manquée va dans les frais de son produit.
- **Une commande** compte le jour où elle est payée, avec le coût de tout ce qui a été livré.
- **Non attribué** réunit le reste : les frais des bâtiments qui n'ont rien livré ou de ce qui ne s'est pas vendu, ce qui est entré en réserve ou en
  est sorti, ce qui est en route, ce qui est perdu, la publicité, et les intérêts de la banque. Avec lui, le total est celui des villes.

Un produit en perte est en rouge, avec un signe. Un produit reste dans la liste 30 jours après sa dernière vente. Le filtre par famille vaut aussi ici,
et cache alors Non attribué et le total. Un clic sur un produit ouvre sa fiche, qui donne son résultat ville par ville. Dans une partie commencée avant
ces comptes, ils commencent au jour de la reprise, et la page le dit.

## La banque
La page « Banque » prête au joueur, sur un, deux ou quatre ans. L'argent arrive aussitôt.

| | |
| --- | --- |
| Montant | 1 000 euros au moins |
| Plafond de la dette | ce que rendrait la vente des bâtiments, plus le résultat des 90 derniers jours s'il est positif |
| Taux par an | de 6 %, presque sans dette, à 18 %, au plafond |
| Remboursement | la même mensualité tous les 30 jours, la première 30 jours après la signature |
| Découvert | 36 % par an, pris chaque jour où la caisse est négative |

- **Avant de signer**, la page donne le taux, la mensualité, les intérêts en tout et la première échéance. Ensuite, ils ne changent plus. La page
  montre tout l'échéancier, et ce qui est déjà payé. On peut avoir plusieurs emprunts.
- **Au-delà du plafond, c'est refusé**, et la page dit combien il reste et d'où vient le plafond. S'il baisse ensuite, rien n'est réclamé.
- **Une mensualité est prise même si la caisse n'y suffit pas** : elle peut mettre à découvert, et le journal le dit.
- **Rembourser en avance** coûte ce qui reste dû et les intérêts des jours passés depuis la dernière échéance, jamais ceux des mois à venir. Il faut
  que la caisse y suffise.
- **Les concurrents suivent les mêmes règles** : même plafond, mêmes taux, même découvert. Leurs emprunts ne se voient que dans la dette qu'ils publient en bourse.

Tout cela se règle dans `config/banque.yaml`.

## La bourse
Un concurrent entre en bourse à son premier résultat publié, 180 jours après son arrivée dans la partie, et le joueur quand il le veut. Une map peut la fermer : personne n'y a alors d'actions.

| | |
| --- | --- |
| Actions | 100 000 par maison à son entrée. Le fondateur d'un concurrent en garde 40 %, et le public a le reste. Le joueur a toutes les siennes |
| Résultat publié | tous les 90 jours, avec la caisse et la dette ; le premier au jour 180 pour un concurrent présent dès le début |
| Démarrage d'un concurrent | ses 90 premiers jours : il remplit ses réserves, et rien n'en compte dans son premier résultat |
| Valeur d'une maison | caisse + bâtiments à la revente + actions des autres − dette + trois ans du dernier résultat publié |
| Dividende | la moitié du résultat publié, s'il est positif. Le joueur choisit celui de sa maison et de ses filiales, de 0 à 100 % |
| Ordres avec le public | 5 % d'une maison par jour au plus, achats et ventes ensemble, et 1 % de frais |
| Émission du joueur | un cinquième d'actions de plus au maximum, une fois tous les 90 jours, et 1 % de frais |

- **Entre deux publications, les comptes d'un concurrent restent secrets.** Son cours n'en dépend pas, et rien à l'écran ne les laisse deviner.
- **Le cours** rejoint chaque jour de 5 % la valeur d'une action, avec un hasard de 1 % au plus dans un sens ou dans l'autre. Une perte publiée ne compte
  pas dans cette valeur : il reste ce que la maison possède.
- **Acheter fait monter le cours** de 1,5 % pour chaque pour cent de la maison, action après action, et vendre le baisse d'autant. La page donne le prix
  moyen, les frais et la part que l'on aura avant de passer l'ordre. Acheter puis revendre aussitôt coûte les frais deux fois.
- **Le dividende** se partage selon les actions, le jour du résultat. Une maison n'en verse pas le jour où elle entre. La part du fondateur reste dans la maison, et
  une maison ne verse jamais plus que sa caisse.
- **Une faillite** ne laisse rien : ses actions ne valent plus rien, et ne s'échangent plus. Celles qu'elle avait du joueur reviennent au public.
- **Un refus dit pourquoi** : ce que le public a encore, les 5 % du jour, la caisse, ou des actions que l'on n'a pas.

### La maison du joueur
Il y entre au cours que donnent sa caisse, ses bâtiments et ses 90 derniers jours. C'est définitif, et sa caisse n'y gagne rien. Avant de le faire, une page dit ce que vaudrait
sa maison, ce que rapporterait la plus grande émission, et ce qu'il risque.

- **Émettre** crée des actions, vendues au public. L'argent va dans sa caisse, le cours baisse, et sa part aussi : de 100 à 83,3 % après une émission d'un cinquième.
- **Racheter** prend des actions au public et les fait disparaître. Sa part monte, et celle de chacun des autres aussi : un rachat qui donnerait plus de la moitié à un
  concurrent est refusé.
- **Les concurrents achètent au public**, chacun selon son caractère, avec les mêmes limites et les mêmes frais que le joueur.
- **Tant que le joueur a la moitié de sa maison, personne ne peut la prendre.** Un avertissement paraît quand un concurrent atteint 20 %, puis 35 %. **Au-dessus de la moitié,
  la partie est perdue**, et l'on dit par qui.

### Prendre une autre maison
- **Au-dessus de la moitié**, elle devient une filiale du joueur. Elle continue seule, avec sa caisse, ses achats et ses emprunts. Elle ne regarde plus les prix du joueur pour
  fixer les siens, et revient au prix habituel là où il est seul face à elle. Elle n'achète plus ses actions. Le joueur choisit son dividende, et son fondateur accepte de
  vendre : 30 % au-dessus du cours, sans frais, sans limite par jour et sans faire bouger le cours.
- **À partir de 75 %**, le joueur peut l'absorber. Il paie toutes les actions des autres au prix du fondateur. Ses bâtiments, leurs liens, ses routes, ses commandes, sa
  caisse et sa dette sont à lui aussitôt, et elle quitte la partie. Ce que les deux maisons s'achetaient en gros passe alors par un lien. Les actions qu'elle avait du joueur
  lui reviennent, mais sa notoriété est perdue.

### La page « Bourse »
- **Le marché** compare les cours, ramenés à 100 au début de la période, montre qui possède quoi, ce que valent les actions du joueur, et ce qui a fait bouger les cours :
  les résultats, et les ordres d'au moins 1 % d'une maison.
- **Une maison** montre son cours, avec ces repères, ce qu'elle possède par action, ses résultats publiés, de quoi est faite sa valeur, et de quoi acheter ou vendre. Pour une
  filiale, elle permet aussi de choisir son dividende, d'acheter à son fondateur et de l'absorber.
- **Votre maison** montre en plus à qui elle est, jour après jour, avec un trait à la moitié, et ce qui manque au concurrent le plus proche de la prendre.

La période choisie, de 30 jours à toute la partie, vaut pour toutes les courbes. Au-delà d'un an, il reste un cours par semaine, et celui de chaque publication.

L'alerte reste à l'écran tant qu'un concurrent a au moins 20 % de la maison du joueur, et que le public a de quoi lui vendre ce qui lui manque. Dans une partie commencée avant
la bourse, les concurrents y entrent 180 jours après la reprise. Tout cela se règle dans `config/bourse.yaml`.

## Construire dans une ville
Sur une map à deux niveaux, le joueur pose ses bâtiments où il veut. En bas d'une ville, un bouton par genre : ferme, atelier ou boutique. Il choisit les produits, puis le
bâtiment suit la souris. Son anneau est vert si la place est bonne, rouge sinon, et la raison s'écrit en bas. Un clic construit, Échap annule. Les flèches et Entrée font
de même quand la vue a le clavier ; d'un doigt, on amène le bâtiment, puis on le touche. Il ouvre aussitôt, sans stock, et se relie seul aux siens.

| Zone | Jusqu'où, depuis le centre | Prix | On y construit |
| --- | --- | --- | --- |
| Centre | 14, et jusqu'à 15,5 dans les plus grandes villes | 3 600 € | une boutique, à distance 1 de ses clients |
| Faubourgs | 22 | 2 400 € | une boutique, à distance 2, ou un atelier |
| Campagne | 34, ou 3 de plus que le bâtiment ou le gisement le plus éloigné | 1 500 € | un atelier ou une ferme |

- **Il faut 5 entre deux bâtiments**, comme entre un bâtiment et le centre-ville ou un gisement.
- **Une extraction reste sur son gisement**, au prix que dit la map.
- **Une ville a 20 places, et une de plus tous les 5 000 habitants**, pour les boutiques et les ateliers de toutes les maisons : 32 à Tours, 67 à Paris. Les fermes et les
  extractions n'y comptent pas. Son marché dit combien sont prises. Pleine, elle n'accepte plus ni boutique ni atelier, mais ce qui s'y trouve reste ouvert et s'agrandit.
- **La limite suit la population, pas les zones** : elles gardent leur taille du premier jour.
- **Les concurrents suivent les mêmes règles.** Ils prennent la place la plus proche du centre pour une boutique, la moins chère pour le reste. Chacun laisse une part des places
  qui étaient libres au départ, et toujours une, et n'ouvre rien dans une ville où une commande attend une réponse.

Tout cela se règle dans `config/placement.yaml`.

## Les terrains
Sur une map à un niveau, on ne construit que sur un terrain à vendre. Sur une map à deux niveaux, il ne reste à vendre que des gisements. Un terrain apparaît à la date écrite
dans la map. Si sa caisse suffit, le joueur y construit un bâtiment, qui ouvre aussitôt,
sans stock. La map fixe l'usage de certains terrains. Les autres sont libres : le joueur choisit le genre, puis un produit pour une ferme ou
un atelier, et de un à quatre pour une boutique. Le prix du terrain ne dépend pas de ce choix. Trois villes a des terrains
libres.
Les concurrents achètent aussi, au même prix, et un terrain vendu n'est plus disponible. Ses liens ne servent alors que son acheteur. Un concurrent laisse toujours au
moins un terrain par ville, et n'achète pas dans une ville où une commande attend une réponse.

Un bâtiment neuf remplit d'abord ses réserves, et cela coûte souvent plus que le terrain. Avant d'acheter ou d'agrandir, la fiche dit ce que
ce remplissage coûtera au plus : la place libre, au coût de revient, tous rayons compris. Elle y ajoute ce qui manque encore aux bâtiments construits, agrandis
ou transformés depuis moins de 10 jours. Si la caisse n'y suffit pas, elle prévient, sans interdire. Quand la caisse est négative, le
bandeau dit combien il reste avant la faillite.

## Changer d'avis
- **Les liens** : un bâtiment que le joueur construit se relie seul aux siens, dans la même ville, quand l'un a besoin de l'autre. Une route, elle, s'ouvre à la main. Sa fiche
  montre tous ses liens possibles, et chacun se coupe ou se rétablit. Un lien coupé ne livre rien dès le lendemain. Il le reste tant que
  les deux bâtiments existent, même si l'un change de produit.
- **Qui est livré d'abord** : quand un bâtiment fournit plusieurs ateliers, sa fiche permet d'en choisir un. Il reçoit ce qu'il lui faut, dans la
  limite de sa place, et les autres se partagent également ce qui reste. Sans choix, chacun reçoit la même part. Le choix s'oublie quand le
  lien est coupé, ou quand l'un des deux bâtiments change de produit ou se vend.
- **Le produit** : une ferme ou un atelier, mais pas une extraction, peut en changer, sans changer de genre. Il perd son stock et ferme 10 jours, pendant lesquels
  il ne reçoit rien et paie ses frais. Ce qu'il achetait en gros s'arrête.
- **Les rayons** : une boutique en ajoute ou en retire un sans fermer, et en garde de un à quatre. Un nouveau rayon est au prix habituel.
  Le stock d'un rayon retiré est perdu, et ses achats en gros s'arrêtent.
- **Vendre** : un bâtiment se revend la moitié de ce qu'il a coûté, terrain et travaux. Son stock est perdu. Sa place redevient libre pour tous, ou son
  terrain revient en vente au même prix, avec l'usage que lui donne la map. Un bâtiment du début vaut le prix de son genre : 1 800 euros pour une ferme,
  3 200 pour une extraction, 2 800 pour un atelier, 2 400 pour une boutique.

## Les concurrents
Chaque maison a un caractère, écrit dans la map. Il règle sa conduite, sans lui donner d'avantage :

| | Prudent | Bâtisseur | Casseur de prix |
| --- | --- | --- | --- |
| Il décide tous les | 42 jours | 28 jours | 35 jours |
| Son prix le plus bas, face au coût de ce qu'il a en rayon | 120 % | 113 % | 110 % |
| La caisse qu'il garde, en jours de dépenses | 8 | 3 | 5 |
| Un achat se rembourse en | 180 jours | 360 jours | 270 jours |
| Terrains, ou places, qu'il laisse dans une ville | 70 % | 50 % | 60 % |
| Ce qu'il accepte de devoir, face au plafond de la banque | rien | 50 % | 25 % |
| Publicité, sur ce que lui achète une ville | 2 % | 4 % | 5 % |
| Ce qu'il voudrait de la maison du joueur, en bourse | rien | 5 % | 60 % |
| Le cours le plus haut qu'il en paie, face à sa valeur publiée | | 100 % | 120 % |

**Ses prix.** Chaque semaine, et pour chaque produit en rayon, un concurrent se place 3 % sous le prix le plus bas
des autres maisons dans les villes où mène sa boutique, sans descendre sous le prix que veut son caractère. Le journal ne raconte que les
changements de prix face au joueur. S'il ne suit pas la demande, il monte le prix de 4 %.

**Ce qu'il ouvre.** Le jour où il décide, il agrandit d'abord les bâtiments trop petits, du moins cher au plus cher, tant que sa caisse le permet. Puis il ouvre ce qui lui
rapporterait le plus, s'il y gagne :
- **Un rayon de plus, ou une chaîne** sur des terrains à vendre ou à des places libres, de la matière à la boutique, en se servant de ce qu'il a déjà en trop. Il n'ouvre jamais une boutique sans de
  quoi la garnir.
- **Une route**, depuis son atelier d'une autre ville, quand elle coûte moins que cette chaîne.

Il ne regarde que ses comptes et ce que tout le monde voit : les parts de marché, les prix en rayon, les terrains et les places. Il va donc d'abord là où les clients sont mal servis. Il emprunte
ce qui lui manque, si son caractère le veut, et n'achète pas de gisement qui finit. Le journal annonce une ouverture ou des travaux dans une ville où le joueur a un bâtiment.
Ailleurs, le nouveau bâtiment se voit sur la carte.

Une fois en bourse, il publie son résultat tous les 90 jours et en verse la moitié à ses actionnaires. Il peut aussi prendre une commande que le joueur laisse attendre.

**Ses actions du joueur.** Si le joueur est en bourse, il en achète au public le jour où il décide, avec ce que sa caisse a de trop, jusqu'à la part que veut son caractère. Il
n'achète pas moins de 1 % à la fois, s'arrête quand le cours dépasse son prix, et ne revend pas.

**Sa publicité.** Chaque semaine encore, il la fixe ville par ville : une part de ce qu'elle lui a acheté la veille, selon son caractère. Ce qui dort dans sa caisse, au-delà de
ce qu'il garde, s'y ajoute, étalé sur 30 jours. Il n'en fait plus nulle part quand sa réputation passe sous
50 %, et n'y met jamais plus que ce que sa caisse peut payer pendant 30 jours.

**Le gros.** Chaque semaine aussi, il vend et achète en gros :
- **Il vend tout ce dont il a trop** : la réserve d'un bâtiment est pleine, et aucun des siens n'en manque. Il en demande 60 % de plus que ce que cela lui a
  coûté, et jamais moins que ce coût. Dès qu'un des siens en manque, il le garde, avec le même préavis que le joueur.
- **Il ouvre des rayons avec les produits du joueur**, le jour où il décide, dans une de ses boutiques à 300 km au plus. Il faut que le prix de gros et le transport lui
  laissent la marge de son caractère, sans dépasser 150 % du coût du catalogue pour le prix. Il ne le fait pas dans une ville où il fabrique lui-même ce produit. Il va d'abord là où
  personne ne vend ce produit, puis là où il gagne le plus. Il ne compte que sur sa part de l'excédent, à égalité avec les autres clients. Comme il n'y a rien à
  construire, ce rayon passe devant son meilleur projet dès qu'il vaut 10 % de celui-ci, ou quand sa caisse ne peut pas payer ce projet.
- **Un rayon ainsi ouvert reste garni ou ferme.** Sans fournisseur, il en cherche un autre, le moins cher, transport compris. S'il n'en trouve pas, il vend ce qui reste, puis
  ferme le rayon.
- **Il achète ce dont il manque**, dans sa ville : un rayon vide, ou un ingrédient qui a arrêté un atelier. Il prend l'offre la moins chère, sans dépasser 150 % du coût du
  catalogue, ni perdre sa marge en rayon. Il lâche un fournisseur devenu trop cher, ou qui ne livre plus rien.

Le journal annonce un nouveau client du joueur, et dit pourquoi un client s'en va : c'est trop cher, le joueur n'en a plus assez, ou le concurrent en fabrique lui-même.

Le journal dit ce qui touche le joueur. Les caractères se règlent dans `config/caracteres.yaml`.

Sur la France, la Régie Brumeval est un bâtisseur, et le Comptoir Vantour un casseur de prix. Deux petites maisons prudentes n'ont qu'une ville chacune, où elles tiennent la
place d'un de ces deux grands : la Maison Aubrelle à Nantes, et les Ateliers Corvaine à Avignon. Au départ, chaque ville a donc deux concurrents, qui y vendent surtout les mêmes
produits ; un produit électrique n'est fait que par l'un des deux. Le pain est partout, les autres changent d'une ville à l'autre.
