// Package web embarque la page construite : le programme porte toujours celle qui lui correspond.
package web

import (
	"embed"
	"io/fs"
)

//go:embed all:dist
var fichiers embed.FS

// Pages rend les fichiers construits par `npm run build`.
func Pages() (fs.FS, error) { return fs.Sub(fichiers, "dist") }
