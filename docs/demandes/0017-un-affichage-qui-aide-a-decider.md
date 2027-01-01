# 0017 : un affichage qui aide à décider

Se fait après la 0005 et avant la 0006, malgré son numéro. Image de référence : `0017-un-affichage-qui-aide-a-decider.png`, à supprimer
avec cette fiche. Elle montre l'allure et la place des choses ; ses chiffres ne sont pas à recopier.

## Pourquoi
Les menus et les informations ont grandi étape par étape, et tout y a la même importance. À Angers, au jour 41 :
- le panneau de gauche est trois fois plus haut que sa place, avec 22 boutons, dont 14 pour des terrains que la vue montre déjà ;
- le jeu dit « 2 alertes », sans dire lesquelles ni quoi faire, et le journal garde à l'écran des nouvelles vieilles de six jours ;
- la fiche d'une ville a un tableau par produit vendu, soit jusqu'à 14 avec la 0005 ;
- « Nouvelle partie » a le même poids que « Comptes », et rien n'attend les objectifs, la banque et la bourse (0008, 0014, 0015).

## Ce qui change
**Le cadre**
- Une colonne sombre à gauche mène aux pages : Carte, Produits, Comptes, Journal, et tout en bas Partie, avec « Nouvelle partie » et la
  version. Une page future y ajoute son bouton.
- Une barre sombre en haut dit où l'on est (« France › Angers », et « France » y ramène), puis la caisse avec sa courbe, le résultat d'hier,
  la réputation, le jour et les vitesses. L'avertissement avant la faillite y reste.
- Comptes et Journal s'ouvrent à droite, à la place de la fiche : jamais deux panneaux l'un sur l'autre.

**À gauche, un seul panneau, qui se replie**
- **À régler** : les problèmes en cours, le plus grave d'abord, avec leur cause chiffrée (« Fournil du Marché : 500 par jour, pour 758
  demandés »). Un clic mène au bâtiment en cause. Sur la carte, seulement les ruptures et les matières qui manquent, toutes villes réunies.
- En ville, **Vos chaînes** : une ligne par produit vendu, de la matière à la boutique, avec l'état de chaque maillon. Un clic ouvre le
  bâtiment ; s'ils sont plusieurs, il en montre la liste. Dessous, les terrains à vendre, repliés.
- Sur la carte, **Vos villes**, avec la part et le résultat de 30 jours, puis un champ pour aller dans une autre ville par son nom.

**À droite, des fiches dans le même ordre** : le nom, la cause s'il y a un problème, trois chiffres, puis des onglets.
- Un bâtiment : Rayons ou Production, Liens, Bâtiment (agrandir, changer de produit, vendre).
- Le curseur de prix porte deux repères : le coût de revient, et le prix du concurrent le moins cher de la ville.
- Une ville : un seul tableau, une ligne par produit, avec la part de chacun, votre prix et celui du concurrent le moins cher. Un produit que
  personne ne vend est signalé. Le filtre par famille de la 0005 est repris. Un clic sur une ligne montre le détail par boutique.

**Partout** : les centimes disparaissent à partir de 100 €, et une alerte a une forme en plus de sa couleur.

## Comment
- La vue 3D, la page Produits et leurs fichiers de `rendu/` ne changent pas. Seules leurs marges, dans `index.css`, suivent le nouveau cadre.
- Le serveur envoie la liste des alertes, avec la ville, le bâtiment en cause et les deux chiffres : la page ne calcule aucune règle. Puis
  `make contrat`. `Monde` ne change pas.
- Les couleurs nouvelles vont dans `theme.css`. Les icônes sont dessinées dans le code.

## Critères d'acceptation
- [ ] Quand une boutique manque de pain parce que son fournil ne suit pas, alors **À régler** nomme le fournil, avec ce qu'il produit et ce qui
  est demandé, et un clic ouvre sa fiche.
- [ ] Quand un problème cesse, alors sa ligne disparaît au jour suivant.
- [ ] Quand une rupture touche deux boutiques de la même ville pour le même produit, alors elle ne prend qu'une ligne.
- [ ] Quand rien ne va mal, alors **À régler** le dit en une ligne.
- [ ] Quand deux chaînes partagent un bâtiment, alors il apparaît dans les deux, avec le même état.
- [ ] Quand une ville a 14 produits demandés, alors sa fiche les montre tous sans défiler, en 1600 × 900.
- [ ] Quand on déplace le prix, alors rien n'est envoyé avant « Afficher », et le bouton dit le nouveau prix.
- [ ] Quand aucun concurrent ne vend le produit dans la ville, alors le curseur n'a que le repère du coût.
- [ ] Quand un montant vaut 99,50 €, alors il garde ses centimes ; quand il vaut 32 370,20 €, alors on lit « 32 370 € ».
- [ ] Quand on ouvre les Comptes avec une fiche ouverte, alors ils la remplacent, et Échap la fait revenir.
- [ ] Quand on n'utilise que le clavier, alors on atteint chaque bâtiment, chaque terrain, chaque ville et chaque page.
- [ ] Chaque ordre possible avant cette fiche l'est encore : prix, rayon, produit, lien, travaux, achat, construction, vente, nouvelle partie.

À regarder à l'écran : en 1280 × 720 et en 1600 × 900, aucun panneau n'en couvre un autre. Sur un téléphone, la colonne passe en bas et un seul
panneau s'ouvre à la fois.

## Hors sujet
- La 3D de la carte, des villes et des produits, y compris les noms posés sur la vue.
- Les pages Banque, Bourse et objectifs : elles viennent avec leur étape.
- Des conseils automatiques (« agrandissez ») : l'affichage dit la cause, le joueur décide. Un thème sombre, le son.
