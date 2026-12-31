// Package architecture vérifie les couches et la pureté des règles sur les fichiers source.
package architecture

import (
	"go/ast"
	"go/importer"
	"go/parser"
	"go/token"
	"go/types"
	"io/fs"
	"os"
	"path/filepath"
	"slices"
	"strconv"
	"strings"
	"testing"
	"testing/fstest"
)

const module = "github.com/yroffin/archipel/"

// dehors est interdit au domaine et aux cas d'usage : ils décident, sans lire, écrire ni tirer au sort.
var dehors = []string{"net", "net/http", "os", "os/exec", "io", "io/fs", "database/sql", "embed", "syscall", "log", "log/slog",
	"math/rand", "math/rand/v2", "crypto/rand"}

// horloge donne l'heure réelle, qui doit venir de l'appelant.
var horloge = []string{"Now", "Since", "Until", "Sleep", "Tick", "After", "AfterFunc", "NewTimer", "NewTicker"}

// violations liste ce que les fichiers de internal/, hors tests, n'ont pas le droit de faire.
func violations(src fs.FS) ([]string, error) {
	var out []string
	err := fs.WalkDir(src, "internal", func(file string, d fs.DirEntry, err error) error {
		if err != nil || d.IsDir() || !strings.HasSuffix(file, ".go") || strings.HasSuffix(file, "_test.go") {
			return err
		}
		brut, err := fs.ReadFile(src, file)
		if err != nil {
			return err
		}
		lu, err := parser.ParseFile(token.NewFileSet(), file, brut, 0)
		if err != nil {
			return err
		}
		couche := strings.Split(file, "/")[1]
		for _, spec := range lu.Imports {
			name, err := strconv.Unquote(spec.Path.Value)
			if err != nil {
				return err
			}
			if !permis(couche, name) {
				out = append(out, file+" importe "+name)
			}
		}
		if couche != "infrastructure" {
			ast.Inspect(lu, func(n ast.Node) bool {
				if s, ok := n.(*ast.SelectorExpr); ok {
					if pkg, ok := s.X.(*ast.Ident); ok && pkg.Name == "time" && slices.Contains(horloge, s.Sel.Name) {
						out = append(out, file+" appelle time."+s.Sel.Name)
					}
				}
				return true
			})
		}
		return nil
	})
	return out, err
}

func permis(couche, name string) bool {
	ours := strings.HasPrefix(name, module)
	pure := !strings.Contains(strings.Split(name, "/")[0], ".") && !slices.Contains(dehors, name)
	switch couche {
	case "domaine":
		return pure && name != "maps" // ses fonctions suivent l'ordre de la map, qui change à chaque fois
	case "application":
		return pure || name == module+"internal/domaine"
	case "infrastructure":
		return !ours || strings.HasPrefix(name, module+"internal/")
	}
	return false // aucun autre paquet sous internal/
}

func TestCouches(t *testing.T) {
	trouvees, err := violations(os.DirFS("../.."))
	if err != nil {
		t.Fatal(err)
	}
	for _, v := range trouvees {
		t.Error(v)
	}
}

func TestLaVerificationVoitLesFautes(t *testing.T) {
	for file, body := range map[string]string{
		"internal/domaine/a.go":             `import _ "example.com/quelque/chose"`,
		"internal/domaine/b.go":             `import _ "net/http"`,
		"internal/domaine/c.go":             `import _ "math/rand/v2"`,
		"internal/domaine/d.go":             `import _ "maps"`,
		"internal/domaine/e.go":             "import \"time\"\nvar x = time.Now()",
		"internal/application/f.go":         `import _ "` + module + `internal/infrastructure/api"`,
		"internal/application/g.go":         "import \"time\"\nvar x = time.Tick(1)",
		"internal/helpers/h.go":             `import _ "strings"`,
		"internal/infrastructure/lock/i.go": `import _ "` + module + `migrations"`,
	} {
		trouvees, err := violations(fstest.MapFS{file: {Data: []byte("package x\n" + body)}})
		if err != nil {
			t.Fatal(err)
		}
		if len(trouvees) != 1 {
			t.Errorf("%s : %s n'a pas été vu (%v)", file, body, trouvees)
		}
	}
}

// bouclesSurMap liste les boucles sur une map : Go en change l'ordre à chaque fois, et la même graine donnerait deux parties.
func bouclesSurMap(files map[string]string) ([]string, error) {
	set := token.NewFileSet()
	var lu []*ast.File
	for name, source := range files {
		file, err := parser.ParseFile(set, name, source, 0)
		if err != nil {
			return nil, err
		}
		lu = append(lu, file)
	}
	info := &types.Info{Types: map[ast.Expr]types.TypeAndValue{}}
	if _, err := (&types.Config{Importer: importer.ForCompiler(set, "source", nil)}).Check("domaine", set, lu, info); err != nil {
		return nil, err
	}
	var out []string
	for _, file := range lu {
		ast.Inspect(file, func(n ast.Node) bool {
			if loop, ok := n.(*ast.RangeStmt); ok {
				if _, isMap := info.TypeOf(loop.X).Underlying().(*types.Map); isMap {
					out = append(out, set.Position(loop.Pos()).String())
				}
			}
			return true
		})
	}
	return out, nil
}

func TestAucuneRegleNeBoucleSurUneMap(t *testing.T) {
	paths, err := filepath.Glob("../domaine/*.go")
	if err != nil {
		t.Fatal(err)
	}
	files := map[string]string{}
	for _, path := range paths {
		if strings.HasSuffix(path, "_test.go") {
			continue
		}
		brut, err := os.ReadFile(path)
		if err != nil {
			t.Fatal(err)
		}
		files[path] = string(brut)
	}
	if len(files) == 0 {
		t.Fatal("aucun fichier lu")
	}
	trouvees, err := bouclesSurMap(files)
	if err != nil {
		t.Fatal(err)
	}
	for _, at := range trouvees {
		t.Errorf("%s : boucle sur une map dans le domaine", at)
	}
	vues, err := bouclesSurMap(map[string]string{"a.go": "package domaine\nfunc f(m map[int]int) { for range m {}; for range []int{} {} }"})
	if err != nil || len(vues) != 1 {
		t.Errorf("la vérification a vu %v, %v", vues, err)
	}
}
