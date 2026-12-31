# Règles

Source unique des règles pour les agents de code. CLAUDE.md ne fait que l'importer.

## Le jeu
- Tout est en français : code, commentaires, documentation, textes à l'écran. Les identifiants du code n'ont pas d'accent.
- C'est un jeu original : ses noms, ses lieux, ses graphismes et ses textes ne viennent d'aucun autre jeu, même provisoirement.
- Le serveur décide de tout. La page affiche et envoie des ordres, elle ne calcule aucune règle.
- Les concurrents suivent les mêmes règles que le joueur et ne connaissent que ce qui est public.
- L'argent est en centimes entiers (`Centimes`), jamais en nombre à virgule.
- Même graine et mêmes ordres, même partie : le hasard passe par `Tirer`, et aucune règle ne boucle sur une map.
- Les produits sont dans `config/produits.yaml`. Un id publié ne change plus : les parties enregistrées s'en servent.

## Les couches, vérifiées par internal/architecture
- `domaine` : bibliothèque standard seulement, sans entrée-sortie ni horloge. `Journee` et les ordres rendent un nouveau monde.
- `application` : n'importe que `domaine`.
- `infrastructure` : tout ce qui touche au réseau, au disque et au temps. `main.go` assemble.

## En codant
- Ne faire que ce qui est demandé. Chaque règle nouvelle a un test.
- `Monde` change de forme : augmenter `format` dans `sqlite.go` et convertir l'ancienne partie, avec un test.
- Un fichier SQL publié ne change plus : une évolution du schéma est un nouveau fichier numéroté.
- Un type envoyé à la page change : `make contrat`. `contrat.ts` ne se modifie pas à la main.
- Aucune couleur hors de `theme.css`. Rien n'est alloué à chaque image dans `rendu/` ; ce qui se répète est un `InstancedMesh`.
- À la fin : mettre à jour `docs/regles.md` si une règle change, puis `make verifier`.
