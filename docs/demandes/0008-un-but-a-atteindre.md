# 0008 : gagner une partie

## Pourquoi
Une partie ne finit que par la faillite. C'est aussi ce que PC Gamer reproche à Rise of Industry : on finit par ne plus savoir pourquoi
on joue. Capitalism Plus répond par des scénarios avec un objectif et une limite de temps.

## Ce qui change
- Une map peut donner un objectif et une échéance, par exemple : 30 % du pain de cinq villes avant le jour 730.
- Le bandeau montre l'avancement et les jours restants.
- À la réussite ou à l'échéance, un bilan s'affiche, et le joueur peut continuer sans objectif.
- Sans objectif dans la map, rien ne change : c'est une partie libre.
- La France reçoit le premier objectif : un million d'euros en caisse avant le jour 365. Un joueur qui ne fait rien en a 395 000 ce jour-là, et le
  meilleur joueur robot essayé 885 000. Une partie déjà commencée garde sa map, donc elle reste libre.

Quatre sortes pour commencer : `caisse`, `part_de_marche` (un produit, un nombre de villes), `commandes` (un nombre de
commandes honorées, 0018) et `dernier_debout` (tous les rivaux hors jeu, ruinés, ou absorbés quand la bourse existera, 0015).

## Critères d'acceptation
- [ ] Quand l'objectif est atteint avant l'échéance, alors la partie est gagnée ce jour-là, une seule fois.
- [ ] Quand l'échéance passe sans réussite, alors la partie est perdue, et le joueur peut continuer.
- [ ] Quand le joueur continue après le bilan, alors celui-ci ne revient plus, même après avoir rechargé la page.
- [ ] Quand un objectif cite un produit inconnu ou plus de villes que la map n'en a, alors la map est refusée avec une erreur claire.
- [ ] Quand une map n'a pas d'objectif, alors elle se joue comme avant.

## Hors sujet
Un classement entre parties, plusieurs objectifs à la fois, des maps qui s'enchaînent.
