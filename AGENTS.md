# Règles

Source unique des règles pour les agents de code. CLAUDE.md ne fait que l'importer.

## Avant de coder
- Lire `docs/regles.md`, les décisions du sujet, et la demande en cours dans `docs/demandes/` s'il y en a une.
- Si une demande contredit une règle ou une décision, le dire et attendre la réponse.
- Si un critère d'acceptation est ambigu, poser la question avant de coder.
- Une demande importante a sa fiche, sur le modèle de `docs/demandes/MODELE.md`. Une petite n'en a pas besoin.
- La demande en cours est la première étape « à faire » de `docs/PLAN.md`, sauf si l'utilisateur en nomme une autre. Ne jamais coder une étape en avance.

## Le jeu
- Tout est en français : code, commentaires, documentation, textes à l'écran. Les identifiants du code n'ont pas d'accent.
- C'est un jeu original : ses noms, ses lieux, ses graphismes et ses textes ne viennent d'aucun autre jeu, même provisoirement.
- Le monde est un graphe : tout ce qui circule entre ses bâtiments passe par un lien, ou par une route entre deux villes (décision 0023) ou un achat en gros entre deux maisons (décision 0024 ; un achat à l'extérieur et une commande n'en ont pas, décisions
  0019 et 0020), et un nœud de plus ne demande pas de toucher à la vue.
- Le serveur décide de tout. La page affiche et envoie des ordres, elle ne calcule aucune règle.
- Les concurrents suivent les mêmes règles que le joueur et ne connaissent que ce qui est public.
- L'argent est en centimes entiers (`Centimes`), jamais en nombre à virgule.
- Même graine et mêmes ordres, même partie : le hasard passe par `Tirer`, et aucune règle ne boucle sur une map.
- Les produits sont dans `config/produits.yaml`, les chiffres des bâtiments dans `config/batiments.yaml`, les événements dans
  `config/evenements.yaml`, les achats et la vente en gros dans `config/fournisseurs.yaml`, les commandes dans `config/commandes.yaml`, la banque dans `config/banque.yaml`, les routes dans `config/transport.yaml`, la bourse dans `config/bourse.yaml`, la publicité dans `config/publicite.yaml`, les caractères des concurrents dans `config/caracteres.yaml`, les zones et les places d'une ville dans `config/placement.yaml`, la richesse des gisements dans `config/gisements.yaml`, chaque map dans un fichier de `cartes/`. L'id d'un produit ne change
  plus : les parties enregistrées s'en servent. Une partie garde sa propre copie de la map.
- Aucun id de nœud ni de maison n'est écrit dans le code : tout vient de la map.

## Les couches, vérifiées par internal/architecture
- `domaine` : bibliothèque standard seulement, sans entrée-sortie ni horloge. `Journee` et les ordres rendent un nouveau monde.
- `application` : n'importe que `domaine`.
- `infrastructure` : tout ce qui touche au réseau, au disque et au temps. `main.go` assemble.

## En codant
- Ne faire que ce qui est demandé. Chaque règle nouvelle et chaque critère d'acceptation ont un test.
- Pendant le travail, ne lancer que les tests du code touché : `go test -run 'NomDuTest' ./internal/domaine`. Tout lancer à la fin.
- Ne jamais retirer, alléger ou sauter un test pour aller plus vite. Affaiblir un contrôle demande une décision (0007).
- `Monde` change de forme : augmenter `format` dans `sqlite.go`, convertir l'ancienne partie, puis `make temoin`. Un témoin de `testdata/`
  ne change plus. La partie d'un joueur n'est jamais jetée.
- Un fichier SQL publié ne change plus : une évolution du schéma est un nouveau fichier numéroté.
- Un type envoyé à la page change : `make contrat`. `contrat.ts` ne se modifie pas à la main.
- Aucune couleur hors de `theme.css`. Rien n'est alloué à chaque image dans `rendu/` ; ce qui se répète est un `InstancedMesh`.
- Un jour de jeu prend moins de 10 ms sur la map de France : `make mesurer` après un changement dans `journee.go`, `ville.go` ou `rival.go`.
- Une image, un son, une police ou des données d'ailleurs : une ligne dans `CREDITS.md`.

## Les secrets (décision 0006)
- Jamais de mot de passe, clé, jeton ou adresse avec identifiants dans un fichier, même pour un test ou un exemple.
- Ne jamais contourner gitleaks (`--no-verify`). Un faux positif s'ajoute à `.gitleaks.toml` par sa valeur, jamais par un fichier entier.

## À la fin
- Mettre à jour `docs/regles.md` si une règle change, `docs/creer-une-map.md` si le format des maps change. Ces documents disent ce que
  le jeu fait, pas son histoire ni son avenir. Un choix technique nouveau est une décision dans `docs/decisions/`.
- Juger l'impact pour le joueur, changer `VERSION` si besoin (décision 0008), et dire pourquoi.
- `make verifier` en entier. S'il échoue, corriger, relancer le test en cause, puis tout. Ne pas rendre le travail avant qu'il passe.
- Un changement à l'écran : dire quoi regarder et comment y arriver. Les tests ne voient pas un jeu laid.

## Git
- Ne jamais commiter, pousser, créer ou changer de branche, ouvrir une demande de fusion ni réécrire l'historique : c'est le rôle de
  l'utilisateur. Lire (`status`, `diff`, `log`) est permis.
- Quand c'est prêt, proposer un message de commit en français, dans un bloc à copier :
  - `<type>(<sujet>): :<gitmoji>: <résumé>`, par exemple `feat(carte): :sparkles: entre dans une ville d'un clic`. Le résumé est au
    présent, en minuscules, sans point final ;
  - puis une ligne sur ce que le changement apporte, et un point par élément notable ;
  - puis la ligne d'attribution que l'agent doit ajouter, s'il en a une.
- Rappeler de supprimer la fiche de `docs/demandes/` avant le commit.

## Pièges connus
- Go change l'ordre d'une map à chaque boucle : dans le domaine, la même graine donnerait deux parties. On peut y chercher, pas la parcourir.
- `web/dist/` doit exister pour que Go compile : il garde un `.gitkeep`, que la construction remet.
- Three.js change à chaque version : vérifier celle installée (`web/node_modules/@types/three`), pas sa mémoire. `three` et `@types/three`
  vont ensemble.
- Après `setMatrixAt` sur un maillage déjà montré, mettre `instanceMatrix.needsUpdate`, sinon rien ne bouge.
- Une partie n'a qu'un serveur : le second s'arrête au démarrage. Pour essayer à côté, `-adresse 127.0.0.1:8099 -partie` et un autre fichier.
- Une page reçoit seulement le plateau qu'elle regarde : ce qu'elle doit savoir d'une autre ville vient du résumé de `VueVille`.
- `cartes/france.yaml` et ses deux images sont écrits par `make carte-france` : changer l'outil, pas les fichiers.
