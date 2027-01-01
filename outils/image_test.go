package outils

import (
	"go/parser"
	"go/token"
	"os"
	"slices"
	"strconv"
	"strings"
	"testing"
)

// L'image se construit avec ce que .dockerignore laisse passer : tout ce que main.go importe doit y être.
func TestLImageRecoitCeQuIlLuiFaut(t *testing.T) {
	ignores, err := os.ReadFile("../.dockerignore")
	if err != nil {
		t.Fatal(err)
	}
	lignes := strings.Split(string(ignores), "\n")
	programme, err := parser.ParseFile(token.NewFileSet(), "../main.go", nil, parser.ImportsOnly)
	if err != nil {
		t.Fatal(err)
	}
	voulus := []string{"!go.mod", "!go.sum", "!main.go"}
	for _, i := range programme.Imports {
		chemin, _ := strconv.Unquote(i.Path.Value)
		if dossier, notre := strings.CutPrefix(chemin, "github.com/yroffin/archipel/"); notre {
			dossier, _, _ = strings.Cut(dossier, "/")
			voulus = append(voulus, "!"+dossier+"/")
		}
	}
	if len(voulus) < 6 {
		t.Fatalf("imports mal lus : %v", voulus)
	}
	for _, v := range voulus {
		if !slices.Contains(lignes, v) {
			t.Errorf(".dockerignore oublie %s", v)
		}
	}
	if !slices.Contains(lignes, "*") {
		t.Error(".dockerignore doit tout refuser d'abord : une partie ou un .env partirait dans l'image")
	}
}
