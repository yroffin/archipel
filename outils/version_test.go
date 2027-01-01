// Package outils vérifie ce qui entoure le jeu : sa version, son image, ses sources.
package outils

import (
	"os"
	"os/exec"
	"path/filepath"
	"strings"
	"testing"
)

// depot est un dépôt jetable, avec une copie de version.sh.
type depot struct {
	t       *testing.T
	dossier string
}

func nouveauDepot(t *testing.T, version string) depot {
	t.Helper()
	d := depot{t, t.TempDir()}
	script, err := os.ReadFile("version.sh")
	if err != nil {
		t.Fatal(err)
	}
	if err := os.Mkdir(filepath.Join(d.dossier, "outils"), 0o755); err != nil {
		t.Fatal(err)
	}
	d.ecrire("outils/version.sh", string(script))
	d.ecrire("VERSION", version)
	return d
}

func (d depot) ecrire(nom, contenu string) {
	d.t.Helper()
	if err := os.WriteFile(filepath.Join(d.dossier, nom), []byte(contenu), 0o755); err != nil {
		d.t.Fatal(err)
	}
}

func (d depot) lancer(nom string, args ...string) (string, error) {
	cmd := exec.Command(nom, args...)
	cmd.Dir = d.dossier
	// Rien des réglages de l'utilisateur, ni du hook qui lancerait les tests.
	cmd.Env = []string{"PATH=" + os.Getenv("PATH"), "HOME=" + d.dossier, "GIT_CONFIG_NOSYSTEM=1",
		"GIT_CEILING_DIRECTORIES=" + filepath.Dir(d.dossier), "GIT_AUTHOR_NAME=essai", "GIT_AUTHOR_EMAIL=essai@example.com",
		"GIT_COMMITTER_NAME=essai", "GIT_COMMITTER_EMAIL=essai@example.com"}
	sortie, err := cmd.CombinedOutput()
	return strings.TrimSpace(string(sortie)), err
}

func (d depot) git(args ...string) {
	d.t.Helper()
	if sortie, err := d.lancer("git", args...); err != nil {
		d.t.Fatalf("git %v : %v\n%s", args, err, sortie)
	}
}

func (d depot) commiter() {
	d.t.Helper()
	d.git("add", "-A")
	d.git("commit", "-q", "--allow-empty", "-m", "essai")
}

func (d depot) attendre(voulue string) {
	d.t.Helper()
	if lue, err := d.lancer("sh", "outils/version.sh"); err != nil || lue != voulue {
		d.t.Errorf("version %q (%v) au lieu de %q", lue, err, voulue)
	}
}

func TestLaVersionCompteLesCommits(t *testing.T) {
	t.Parallel()
	d := nouveauDepot(t, "1.0\n")
	d.attendre("dev") // pas d'histoire
	d.git("init", "-q")
	d.commiter()
	d.attendre("1.0.0")
	d.commiter()
	d.commiter()
	d.attendre("1.0.2")
	d.ecrire("autre", "en cours")
	d.attendre("1.0.2-dev")
	d.commiter()
	d.attendre("1.0.3")
	d.ecrire("VERSION", "1.1\n")
	d.attendre("1.1.0-dev")
	d.commiter()
	d.attendre("1.1.0")
}

func TestVersionRefusee(t *testing.T) {
	t.Parallel()
	d := nouveauDepot(t, "1.0.4\n")
	d.git("init", "-q")
	d.commiter()
	if sortie, err := d.lancer("sh", "outils/version.sh"); err == nil {
		t.Errorf("trois nombres acceptés : %q", sortie)
	}
	d.ecrire("VERSION", "1.0\n")
	d.commiter()
	d.git("clone", "-q", "--depth=1", "file://"+d.dossier, "copie")
	if sortie, err := d.lancer("sh", "copie/outils/version.sh"); err == nil {
		t.Errorf("copie partielle acceptée : %q", sortie)
	}
}

func TestLeFichierVersionSeLit(t *testing.T) {
	t.Parallel()
	contenu, err := os.ReadFile("../VERSION")
	if err != nil {
		t.Fatal(err)
	}
	d := nouveauDepot(t, string(contenu))
	d.git("init", "-q")
	d.commiter()
	d.attendre(strings.TrimSpace(string(contenu)) + ".0")
}
