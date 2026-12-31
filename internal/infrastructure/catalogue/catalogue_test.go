package catalogue

import (
	"testing"

	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/domaine"
)

func TestLeFichierDuJeu(t *testing.T) {
	c, err := Lire(config.Produits)
	if err != nil {
		t.Fatal(err)
	}
	if cout := c.Cout("pain"); cout != domaine.Ecus(5) {
		t.Errorf("le pain coûte %v", cout)
	}
}

func TestFichiersRefuses(t *testing.T) {
	for _, source := range []string{"", "produits: []", "produits:\n  - { id: ble, nom: Blé, travial: 2 }", "produits:\n  - { id: ble, nom: Blé, travail: 2 }"} {
		if _, err := Lire([]byte(source)); err == nil {
			t.Errorf("accepté : %q", source)
		}
	}
}
