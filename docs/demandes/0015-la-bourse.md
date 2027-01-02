# 0015 : acheter ses rivaux en bourse

## Pourquoi
C'est le quatrième sujet choisi, et le seul absent du jeu. Aujourd'hui, on ne bat un rival qu'en le ruinant. Dans Capitalism Plus, la
bourse est une façon de gagner à part entière, et aussi un danger.

## Ce qui change
- Chaque maison a 100 000 actions, dont une part appartient à son fondateur. Le reste est à vendre au public.
- Le cours suit la valeur de la maison et son résultat des 90 derniers jours, avec un peu de hasard. Il bouge une fois par jour.
- Le joueur achète et vend des actions, en émet de nouvelles, et verse un dividende.
- Au-dessus de 50 %, il contrôle le rival : il peut l'absorber, avec ses bâtiments, sa caisse et sa dette.
- Un rival peut faire la même chose au joueur. Un avertissement paraît à 20 % et à 35 %.
- Un écran **Bourse** montre les cours sur un an et qui possède quoi.

## Critères d'acceptation
- [ ] Quand des actions changent de mains, alors le total par maison reste égal au nombre d'actions émises.
- [ ] Quand un achat est gros, alors il fait monter le cours : tout acheter coûte plus que le cours du matin.
- [ ] Quand une maison émet des actions, alors sa caisse monte et la part des autres baisse.
- [ ] Quand un dividende est versé, alors chaque actionnaire reçoit sa part, et aucun centime n'est perdu ni créé.
- [ ] Quand le joueur absorbe un rival, alors tous les bâtiments et les liens sont à lui dès le lendemain.
- [ ] Quand un rival dépasse 50 % du joueur, alors la partie est perdue, et un message dit par qui.
- [ ] Quand une maison fait faillite, alors ses actions ne valent plus rien.
- [ ] Quand une partie d'avant cette fiche est reprise, alors chaque fondateur possède toute sa maison.

## Hors sujet
La vente à découvert, les obligations, et un rival qui en absorbe un autre.

## À trancher avant de coder
- Le caractère d'un rival (0007) règle quand il achète des actions, et combien. Ses chiffres vont dans `config/caracteres.yaml`.
- Un rival bien plus riche que le joueur ne doit pas l'absorber dès l'ouverture de la bourse : mesurer leurs caisses après l'étape 0007.
- Le cours s'appuie sur des comptes que le jeu garde secrets. Une maison cotée publierait un résultat par trimestre : c'est une décision.
- Perdre sa maison par rachat est sévère. Une map pourrait fermer la bourse, comme elle choisit déjà ses maisons.
