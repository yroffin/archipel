# 0007 : des contrôles qui ne s'affaiblissent pas

Une règle seulement écrite s'oublie. Celles qui comptent sont vérifiées par `make verifier`, et affaiblir un contrôle demande une
nouvelle décision.

- **Couches** : `internal/architecture` refuse un import interdit, l'heure réelle ou le hasard hors de l'infrastructure, et une boucle
  sur une map dans le domaine. Il prouve sur de faux fichiers qu'il voit ces fautes.
- **Page** : un test refuse une couleur hors de `theme.css` et React dans `rendu/`. Le contrat TypeScript vient des types Go.
- **Parties enregistrées** : `internal/infrastructure/sqlite/testdata/` garde une partie par format, et un test les reprend toutes. Un
  nouveau format sans partie témoin fait échouer le test ; `make temoin` l'écrit. Un témoin ne change plus.
- **Œuvres des autres** : un test refuse ce qui n'est pas dans `CREDITS.md`, ou dont la licence interdit un usage.
- **Temps** : un jour de jeu prend moins de 10 ms sur la map de France, entre 1,6 et 3,1 ms selon la charge de la machine le 1er janvier 2027. `make mesurer` le mesure, avec les
  produits du jeu puis avec 22 produits vendus. Ce n'est
  pas un test : le résultat dépend trop de la machine.
- **Failles** : `make failles` cherche celles des bibliothèques. La CI le montre sans bloquer la livraison.

Limite : ces contrôles lisent le code, pas l'intention. Une règle du jeu écrite dans une route ou dans la page leur échappe.
