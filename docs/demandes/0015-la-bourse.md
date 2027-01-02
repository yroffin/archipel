# 0015 : acheter ses rivaux en bourse

La seconde partie de la bourse, après la 0007. La première, la 0022, apporte la page, les cours, les achats et les dividendes.
Image de référence : `0015-la-bourse.png`, à supprimer avec cette fiche. Elle montre l'allure et la place des choses ; ses chiffres ne sont pas à
recopier. La comparaison avec trois autres jeux est dans `docs/PLAN.md`.

## Pourquoi
Aujourd'hui, on ne bat un rival qu'en le ruinant. La bourse ajoute une façon de gagner, et un danger que l'on choisit : lever de l'argent vite, au
risque de perdre sa maison.

## Ce qui change
- Le joueur **entre en bourse quand il le veut**. Il possède alors toute sa maison, et **émet** des actions, une fois par trimestre, un cinquième de
  plus au maximum. L'argent va dans sa caisse, et sa part baisse. Il peut aussi racheter ses actions, qui disparaissent, et verser un dividende.
- Un rival peut acheter des actions du joueur au public. Un avertissement paraît à 20 % et à 35 %. **Tant que le joueur garde la moitié, personne
  ne peut le racheter.**
- **Au-dessus de 50 %**, on contrôle la maison. Elle devient une filiale : elle tourne seule, ne casse plus ses prix face au joueur, et c'est lui qui
  fixe son dividende. Son fondateur accepte alors de vendre, 30 % au-dessus du cours.
- **À partir de 75 %**, le joueur peut l'absorber, en payant le reste des actions au même prix que le fondateur. Bâtiments, caisse et dette sont à lui.

## L'écran
La page Bourse de la 0022 gagne une vue, **Votre maison**, et la maison du joueur entre dans les deux autres. Elle montre le cours, ce que la maison
possède par action, les repères, puis un graphique de plus : les parts de chacun, jour après jour, avec le trait à 50 %. Il répond à « à qui est
ma maison ? ».

## Critères d'acceptation
- [ ] Quand une maison émet des actions, alors sa caisse monte et la part des autres baisse.
- [ ] Quand une maison rachète ses actions, alors elles disparaissent, et la part de chacun des autres monte.
- [ ] Quand le joueur garde au moins la moitié de sa maison, alors aucun rival ne peut dépasser 50 %.
- [ ] Quand le joueur contrôle un rival sans l'absorber, alors la caisse du rival ne se mélange pas à la sienne.
- [ ] Quand le joueur absorbe un rival, alors tous les actionnaires restants sont payés, et tous les bâtiments et les liens sont à lui dès le lendemain.
- [ ] Quand un rival dépasse 50 % du joueur, alors la partie est perdue, et un message dit par qui.
- [ ] Quand une partie d'avant cette fiche est reprise, alors le joueur possède toute sa maison.

À regarder à l'écran : en 1280 × 720 et en 1600 × 900, aucun texte n'en couvre un autre, même avec deux repères à trois jours d'écart.

## Hors sujet
La vente à découvert, les options, les obligations, et un rival qui en absorbe un autre.

## À trancher avant de coder
Mesuré sur la France, graine 1, sans ordre du joueur, version 0.20. À refaire après l'étape 0007.
- **Racheter un rival est hors de portée.** Au bout d'un an, 51 % de Vantour coûtent environ 13 millions, et le joueur en a 0,4. Il faut des rivaux
  moins riches, ou quelques petites maisons cotées sur la map. Elles rendraient aussi le marché plus vivant : trois cours, c'est peu.
- **Un rival avale une maison ouverte dès le jour 90** : 51 % du joueur coûtent 0,8 million, et Vantour en a 1,8. Garder la moitié protège, mais le
  caractère d'un rival (0007) doit dire quand il achète et combien, dans `config/caracteres.yaml`.
- **Émettre rapporte beaucoup** : environ 290 000 € au jour 180, quand la caisse en a 190 000. Régler le cinquième, ou les trois ans de résultat.
- **Perdre sa maison par rachat est sévère.** Une map pourrait fermer la bourse, comme elle choisit déjà ses maisons.
