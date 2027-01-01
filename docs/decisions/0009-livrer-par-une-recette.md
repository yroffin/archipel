# 0009 : livrer par une recette

Chaque changement est joué avant d'arriver en production. Le circuit est celui d'imperika.

- Deux branches durables : `develop` va en recette, `main` en production.
- GitHub Actions contrôle chaque demande de fusion et chaque push, puis construit l'image.
- Un push sur `develop` publie `develop-<heure UTC>-<sha>` et `sources-<empreinte>` sur GHCR.
- Un push sur `main` attend un accord dans l'environnement `production`, puis donne `main-<heure UTC>-<sha>` à cette même image. Elle n'est
  reconstruite que si ses sources ne sont jamais passées par `develop`.
- GitHub ne touche pas au cluster : c'est lui qui surveille GHCR.

Conséquences :
- **Le jeu n'a pas de comptes.** Quiconque l'atteint joue la même partie et peut la remplacer. Hébergé, il reste sur un réseau privé, ou
  derrière un proxy qui demande une identité.
- La partie est dans le volume `/donnees`, à sauvegarder. La recette et la production ont chacune la leur.
- Une seule instance par partie, avec la stratégie `Recreate` : la base est verrouillée, une seconde refuserait de démarrer.
- Les environnements GitHub `recette` et `production`, la branche `develop` et le déploiement dans le cluster sont à créer à la main. Sans
  relecteur réglé sur `production`, un push sur `main` publie l'image sans rien demander.
