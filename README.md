# Pignon sur rue

Un jeu de gestion en 3D dans le navigateur : vous dirigez une maison de commerce en France, face à des concurrents
gérés par l'ordinateur.

**État** : un premier prototype. Un graphe en 3D : des fermes, des carrières, des puits et des mines, des ateliers, des boutiques et des centres-villes, décrits dans
un fichier YAML par map, avec des nœuds qui apparaissent en cours de partie ; vingt-deux chaînes de produits, de la matière à la boutique ; des prix à fixer, des
bâtiments à agrandir, et des rivaux qui cassent les prix. La map « France » a deux niveaux : la carte avec 40 villes, puis chaque ville
avec ses 10 boutiques.

## Jouer

Il faut Go 1.27 et Node 22.

```sh
make installer
make jouer      # http://localhost:8080
```

Sans `make`, sous Windows par exemple :

```sh
cd web
npm ci
npm run build
cd ..
go run .
```

- Le temps n'avance que si la page est ouverte. La partie est enregistrée toutes les 10 secondes et à l'arrêt.
- Elle est dans `donnees/partie.db`. **Nouvelle partie** recommence sur la map choisie.
- Les maps sont dans `cartes/` : voir [créer une map](docs/creer-une-map.md).
- `-adresse`, `-partie` et `-cartes` changent l'adresse d'écoute, le fichier de la partie et le dossier des maps. Il n'y a pas de compte : ne pas ouvrir le jeu sur Internet, sauf derrière un proxy qui demande une identité.

## Développer

```sh
make dev        # http://localhost:5173, tout se recharge à chaque modification
make contrat    # après un changement de type envoyé à la page
make verifier   # avant chaque commit
make failles    # les failles connues des bibliothèques
make mesurer    # le temps d'un jour de jeu
make image      # le conteneur, comme la CI le construit
make carte-france # réécrit la map de France et ses images, avec Internet
```

`make installer` pose aussi le contrôle des secrets avant chaque commit. Il lui faut [pre-commit](https://pre-commit.com).

Les règles de travail sont dans [AGENTS.md](AGENTS.md), et une nouvelle demande part de [ce modèle](docs/demandes/MODELE.md).

## Livrer

`develop` publie une image pour la recette, `main` la même image pour la production : voir
[la décision 0009](docs/decisions/0009-livrer-par-une-recette.md). Avec Docker, sur son ordinateur : `docker compose up --build`.

## Structure

```
main.go              <- assemblage
config/              <- produits.yaml : matières, recettes, prix, besoins ; batiments.yaml : capacités, frais, travaux ; evenements.yaml : foires, pannes ; fournisseurs.yaml : contrats, importations, vente en gros ; commandes.yaml : commandes des villes ; banque.yaml : emprunts, découvert ; transport.yaml : routes entre villes ; bourse.yaml : cours, ordres, dividendes, émissions, prises de contrôle ; publicite.yaml : notoriété, budgets ; caracteres.yaml : conduite des concurrents ; gisements.yaml : richesse du sol, filon
cartes/*.yaml        <- une map par fichier : maisons, nœuds, liens
outils/france/       <- écrit cartes/france.yaml depuis des données ouvertes
internal/
  domaine/           <- le monde et ses règles, sans entrée-sortie, sans horloge
  application/       <- la partie en cours, ce que reçoit la page
  infrastructure/    <- horloge, api, sqlite, catalogue, contrat TypeScript
  architecture/      <- test qui fait respecter les couches
web/src/
  api/               <- liaison en direct, contrat.ts (généré)
  rendu/             <- Three.js, ne connaît pas React
  ecrans/            <- React
  theme.css          <- toutes les couleurs, 3D comprise
outils/              <- version, et contrôles de l'image et des crédits
docs/                <- règles du jeu, décisions, demandes en cours
```

Le module Go s'appelle `github.com/yroffin/archipel` : à changer si le dépôt porte un autre nom.

## Crédits

La map de France vient de données ouvertes : voir [CREDITS.md](CREDITS.md).
