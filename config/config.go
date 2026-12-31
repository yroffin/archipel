// Package config embarque les fichiers de réglage du jeu.
package config

import _ "embed"

// Produits décrit les matières, les produits finis et leurs recettes.
//
//go:embed produits.yaml
var Produits []byte
