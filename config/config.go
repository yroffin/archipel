// Package config embarque les fichiers de réglage du jeu.
package config

import _ "embed"

// Produits décrit les matières, les produits finis et leurs recettes.
//
//go:embed produits.yaml
var Produits []byte

// Batiments donne les chiffres de chaque genre de bâtiment.
//
//go:embed batiments.yaml
var Batiments []byte

// Evenements dit ce qui peut arriver, et à quel rythme.
//
//go:embed evenements.yaml
var Evenements []byte

// Fournisseurs donne les prix et les délais de ce qui s'achète ailleurs.
//
//go:embed fournisseurs.yaml
var Fournisseurs []byte

// Commandes dit ce que les villes commandent, à quel rythme et à quel prix.
//
//go:embed commandes.yaml
var Commandes []byte

// Banque dit ce qui se prête, et à quel taux.
//
//go:embed banque.yaml
var Banque []byte

// Transport dit ce que coûte une route entre deux villes, et le temps qu'elle prend.
//
//go:embed transport.yaml
var Transport []byte

// Bourse dit comment se fixe le cours d'un concurrent, et ce que l'on peut en acheter.
//
//go:embed bourse.yaml
var Bourse []byte

// Publicite dit comment une maison se fait connaître d'une ville, et ce que cela change.
//
//go:embed publicite.yaml
var Publicite []byte

// Caracteres dit comment se conduit chaque sorte de concurrent.
//
//go:embed caracteres.yaml
var Caracteres []byte

// Placement dit où l'on construit dans une ville, et combien de bâtiments elle accepte.
//
//go:embed placement.yaml
var Placement []byte

// Gisements dit ce que contient le sol, et ce qu'il donne encore une fois épuisé.
//
//go:embed gisements.yaml
var Gisements []byte
