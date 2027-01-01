package outils

import (
	"encoding/json"
	"io/fs"
	"net/url"
	"os"
	"path/filepath"
	"regexp"
	"slices"
	"strings"
	"testing"
)

// licences sont celles que l'on accepte, telles qu'elles commencent dans CREDITS.md.
var licences = []string{"Licence Ouverte", "Domaine public", "CC0", "CC-BY 4.0", "OFL"}

// oeuvres sont les fichiers que l'on ne dessine pas dans le code.
var oeuvres = []string{".png", ".jpg", ".jpeg", ".webp", ".glb", ".gltf", ".hdr", ".mp3", ".ogg", ".wav", ".ttf", ".otf", ".woff", ".woff2", ".bin"}

var adresse = regexp.MustCompile(`https?://[^\s"'` + "`" + `)]+`)

// sources liste ce qui vient d'ailleurs : les adresses lues par les outils, les polices, les images et les sons.
func sources(t *testing.T) []string {
	t.Helper()
	var out []string
	for _, racine := range []string{".", "../web/src", "../web/public", "../cartes", "../config"} {
		err := filepath.WalkDir(racine, func(f string, d fs.DirEntry, err error) error {
			if err != nil || d.IsDir() {
				return err
			}
			if slices.Contains(oeuvres, strings.ToLower(filepath.Ext(f))) {
				out = append(out, strings.TrimPrefix(filepath.ToSlash(f), "../"))
			}
			if racine == "." && strings.HasSuffix(f, ".go") && !strings.HasSuffix(f, "_test.go") {
				code, err := os.ReadFile(f)
				if err != nil {
					return err
				}
				for _, a := range adresse.FindAllString(string(code), -1) {
					u, err := url.Parse(a)
					if err != nil {
						return err
					}
					out = append(out, u.Host)
				}
			}
			return nil
		})
		if err != nil {
			t.Fatal(err)
		}
	}
	brut, err := os.ReadFile("../web/package.json")
	if err != nil {
		t.Fatal(err)
	}
	var page struct{ Dependencies map[string]string }
	if err := json.Unmarshal(brut, &page); err != nil {
		t.Fatal(err)
	}
	for nom := range page.Dependencies {
		if strings.HasPrefix(nom, "@fontsource") {
			out = append(out, nom)
		}
	}
	return out
}

// fautesDeCredit dit ce qui manque au tableau : | Œuvre | Source | Auteur | Licence | Usage |
func fautesDeCredit(credits string, sources []string) (fautes []string) {
	var citees string
	for ligne := range strings.Lines(credits) {
		if !strings.HasPrefix(ligne, "| [") {
			continue
		}
		cases := strings.Split(ligne, "|")
		if len(cases) != 7 || slices.ContainsFunc(cases[1:6], func(c string) bool { return strings.TrimSpace(c) == "" }) {
			fautes = append(fautes, "ligne incomplète : "+ligne)
			continue
		}
		citees += cases[2]
		licence := strings.TrimLeft(cases[4], " [")
		if !slices.ContainsFunc(licences, func(l string) bool { return strings.HasPrefix(licence, l) }) {
			fautes = append(fautes, "licence refusée : "+ligne)
		}
	}
	for _, s := range sources {
		if !strings.Contains(citees, "`"+s+"`") {
			fautes = append(fautes, "absent de CREDITS.md : "+s)
		}
	}
	return fautes
}

func TestToutCeQuiVientDAilleursEstCite(t *testing.T) {
	credits, err := os.ReadFile("../CREDITS.md")
	if err != nil {
		t.Fatal(err)
	}
	trouvees := sources(t)
	if len(trouvees) < 3 {
		t.Fatalf("sources mal lues : %v", trouvees)
	}
	for _, f := range fautesDeCredit(string(credits), trouvees) {
		t.Error(f)
	}
}

func TestLaVerificationDesCreditsVoitLesFautes(t *testing.T) {
	const bonne = "| [A](https://a.example) | `a.example` | X | Domaine public | fond |\n"
	for nom, cas := range map[string]struct {
		credits string
		sources []string
		fautes  int
	}{
		"tout est cité":      {bonne, []string{"a.example"}, 0},
		"source oubliée":     {bonne, []string{"a.example", "web/src/b.png"}, 1},
		"usage non autorisé": {strings.Replace(bonne, "Domaine public", "CC BY-NC 4.0", 1), []string{"a.example"}, 1},
		"sans auteur":        {strings.Replace(bonne, " X ", " ", 1), nil, 1},
	} {
		if f := fautesDeCredit(cas.credits, cas.sources); len(f) != cas.fautes {
			t.Errorf("%s : %v", nom, f)
		}
	}
}
