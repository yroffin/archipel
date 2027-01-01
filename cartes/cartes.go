// Package cartes embarque les maps du jeu et leurs images. Une map est un fichier YAML de ce dossier : voir docs/creer-une-map.md.
package cartes

import "embed"

// Fichiers contient toutes les maps, et les images de leur relief.
//
//go:embed *.yaml *.png *.jpg
var Fichiers embed.FS
