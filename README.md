# Archipel & Compagnie

Un jeu de gestion en 3D dans le navigateur : vous dirigez une maison de commerce dans un archipel imaginaire, face à des
concurrents gérés par l'ordinateur. Le nom est provisoire.

**État** : un premier prototype. Une île, Port-Sauge ; la chaîne du pain, de la ferme à la boutique ; un prix à fixer, des
bâtiments à agrandir, et un rival, la Régie Brumeval, qui casse les prix.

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
- Elle est dans `donnees/partie.db`. Supprimer ce fichier, serveur arrêté, recommence à zéro.
- `-adresse` et `-partie` changent l'adresse d'écoute et le fichier. Il n'y a pas de compte : ne pas ouvrir le jeu sur Internet.

## Développer

```sh
make dev        # http://localhost:5173, tout se recharge à chaque modification
make contrat    # après un changement de type envoyé à la page
make verifier   # avant chaque commit
```

## Structure

```
main.go              <- assemblage
config/produits.yaml <- matières, recettes, prix habituels, besoins de l'île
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
docs/                <- règles du jeu et décisions
```

La structure et plusieurs outils viennent d'[imperika](https://github.com/yroffin/imperika). Le module Go s'appelle
`github.com/yroffin/archipel` : à changer si le dépôt porte un autre nom.
