// Package cartes embarque les maps du jeu. Une map est un fichier YAML de ce dossier : voir docs/creer-une-map.md.
package cartes

import "embed"

// Fichiers contient toutes les maps.
//
//go:embed *.yaml
var Fichiers embed.FS
