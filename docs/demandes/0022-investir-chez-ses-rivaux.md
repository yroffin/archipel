# 0022 : investir chez ses rivaux

La première partie de la bourse. Se fait après la 0008 et avant la 0013 ; la seconde est la 0015. Image de référence :
`0022-investir-chez-ses-rivaux.png`, à supprimer avec cette fiche. Elle montre l'allure et la place des choses ; ses chiffres ne sont pas à recopier.

## Pourquoi
La bourse est le quatrième sujet choisi, et le seul absent du jeu. Investir chez les rivaux ne dépend pas de leur force : on peut donc y jouer tôt.
L'argent qui dort trouve un emploi, et l'on apprend à lire un cours avant de risquer sa maison (0015).

## Ce qui change
- Les rivaux sont cotés : 100 000 actions chacun, 40 % à leur fondateur, 60 % au public. Seul le public vend.
- Une maison cotée **publie son résultat, sa caisse et sa dette tous les 90 jours**. Entre deux publications, ses comptes restent secrets.
- **Le cours** rejoint chaque jour de 5 % la valeur d'une action, avec un petit hasard. Cette valeur vient des derniers comptes publiés :
  caisse + bâtiments à la revente + actions des autres − dette + trois ans du dernier résultat, divisés par le nombre d'actions.
- On achète et on vend au public, 5 % d'une maison par jour au plus, avec 1 % de frais. **Chaque pour cent acheté monte le cours de 1,5 %**,
  chaque pour cent vendu le baisse d'autant. Le prix moyen s'affiche avant l'ordre.
- À chaque publication, un rival verse la moitié de son résultat en **dividende**. La part du fondateur reste dans la maison.
- Le joueur n'est pas coté : il ne peut pas émettre d'actions, et personne ne peut le racheter.
- Il ne peut pas encore contrôler un rival : ses achats s'arrêtent à la moitié des actions.

## L'écran
Une page **Bourse**, dans la colonne, sous Banque. Deux vues, et un graphique pour chaque question :

| Vue | Graphique | La question |
| --- | --- | --- |
| Le marché | une courbe par maison, toutes à 100 au départ | qui monte, qui baisse ? |
| Le marché | une barre par maison, coupée par propriétaire, avec un trait à 50 % | qui possède quoi ? |
| Une maison | le cours, et dessous ce que la maison possède par action | est-elle chère ? |
| Une maison | des repères sur la courbe : résultat, émission, gros achat | pourquoi le cours a-t-il bougé ? |
| Une maison | une barre par résultat publié | gagne-t-elle plus qu'avant ? |
| Une maison | les morceaux du cours : résultat, caisse, bâtiments, dette | de quoi est fait ce prix ? |
| Une maison | la courbe du prix selon le nombre d'actions | combien me coûte un gros achat ? |

- Périodes au choix : 30 jours, 90 jours, un an, toute la partie. Le choix vaut pour toutes les courbes de la page.
- Passer sur une courbe montre le jour, le cours et l'événement. Au clavier, comme les courbes des Comptes.
- Un seul axe par graphique. Une maison garde sa couleur partout, et le public est gris.

## Comment
- Les chiffres vont dans `config/bourse.yaml` ; la formule du cours reste en Go. Le serveur envoie les courbes, les morceaux du cours et le devis d'un
  ordre : la page ne calcule rien. Le hasard du cours est à part, comme `SortCommandes`.
- `Monde` garde pour chaque maison ses actions, ses actionnaires, ses publications, et un cours par jour. Au-delà d'un an, un cours par semaine.

## Critères d'acceptation
- [ ] Quand des actions changent de mains, alors le total par maison reste égal au nombre d'actions émises.
- [ ] Quand un achat est gros, alors il fait monter le cours : tout acheter coûte plus que le cours du matin.
- [ ] Quand on achète puis revend les mêmes actions le même jour, alors on perd au moins les frais.
- [ ] Quand les comptes d'un rival changent entre deux publications, alors rien de ce que reçoit la page ne le montre, et son cours n'en dépend pas.
- [ ] Quand un résultat est publié, alors il paraît le même jour sur la courbe, dans les barres et dans le journal.
- [ ] Quand un dividende est versé, alors chaque actionnaire reçoit sa part, et aucun centime n'est perdu ni créé.
- [ ] Quand une maison fait faillite, alors ses actions ne valent plus rien.
- [ ] Quand deux parties ont la même graine et les mêmes ordres, alors les cours sont les mêmes.
- [ ] Quand une partie d'avant cette fiche est reprise, alors le joueur possède toute sa maison, et les rivaux sont cotés à leur prochaine publication.
- [ ] Quand un achat ferait dépasser la moitié des actions, alors il est refusé, et la page dit pourquoi.

À regarder à l'écran : en 1280 × 720 et en 1600 × 900, aucun texte n'en couvre un autre, même avec deux repères à trois jours d'écart.

## Hors sujet
L'entrée en bourse du joueur, l'émission, le contrôle d'un rival et son absorption (0015). La vente à découvert, les options, les obligations, les
chandeliers et les indicateurs techniques.

## À trancher avant de coder
Mesuré sur la France, graine 1, sans ordre du joueur, version 0.20.
- **Placer son argent bat l'emprunt** : avec trois ans de résultat, une action gagne environ 25 % par an, et la banque prête de 6 à 18 %. Avec cinq
  ans, ce serait 16 %. Attendre en achetant des actions ne doit pas devenir la meilleure façon de gagner.
- **Deux cours, c'est peu.** Quelques petites maisons cotées sur la map rendraient le marché plus vivant.
