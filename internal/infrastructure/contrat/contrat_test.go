package contrat

import (
	"os"
	"strings"
	"testing"
)

const fichier = "../../../web/src/api/contrat.ts"

func TestLeContratEstAJour(t *testing.T) {
	attendu, err := TypeScript()
	if err != nil {
		t.Fatal(err)
	}
	if os.Getenv("ECRIRE_CONTRAT") != "" {
		if err := os.WriteFile(fichier, []byte(attendu), 0o644); err != nil {
			t.Fatal(err)
		}
	}
	lu, err := os.ReadFile(fichier)
	if err != nil {
		t.Fatal(err)
	}
	if strings.ReplaceAll(string(lu), "\r\n", "\n") != attendu { // git peut changer les fins de ligne sous Windows
		t.Error("web/src/api/contrat.ts n'est plus à jour : lancer `make contrat`")
	}
}
