// Commande archipel : elle assemble le jeu et ouvre son serveur.
package main

import (
	"context"
	"errors"
	"flag"
	"fmt"
	"io/fs"
	"log"
	"math/rand/v2"
	"net"
	"net/http"
	"os"
	"os/signal"
	"path/filepath"
	"syscall"
	"time"

	"github.com/yroffin/archipel/cartes"
	"github.com/yroffin/archipel/config"
	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/infrastructure/api"
	"github.com/yroffin/archipel/internal/infrastructure/catalogue"
	"github.com/yroffin/archipel/internal/infrastructure/horloge"
	"github.com/yroffin/archipel/internal/infrastructure/sqlite"
	"github.com/yroffin/archipel/web"
)

func main() {
	// Il n'y a pas de compte : par défaut, le jeu n'est ouvert qu'à cet ordinateur.
	adresse := flag.String("adresse", "127.0.0.1:8080", "adresse d'écoute")
	fichier := flag.String("partie", "donnees/partie.db", "fichier de la partie")
	dossier := flag.String("cartes", "cartes", "dossier des maps")
	flag.Parse()
	if err := lancer(*adresse, *fichier, *dossier); err != nil {
		log.Fatal(err)
	}
}

func lancer(adresse, fichier, dossier string) (err error) {
	ctx, oublier := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer oublier()

	produits, err := catalogue.Lire(config.Produits, config.Batiments, config.Evenements, config.Fournisseurs, config.Commandes, config.Banque, config.Transport, config.Bourse, config.Publicite, config.Caracteres, config.Placement, config.Gisements)
	if err != nil {
		return fmt.Errorf("dossier config : %w", err)
	}
	// Les maps du dossier passent devant celles du programme : on peut en créer sans rien reconstruire.
	maps := catalogue.Cartes{Produits: produits, Dossiers: []fs.FS{cartes.Fichiers, os.DirFS(dossier)}}
	pages, err := web.Pages()
	if err != nil {
		return err
	}
	if err := os.MkdirAll(filepath.Dir(fichier), 0o755); err != nil {
		return err
	}
	depot, err := sqlite.Ouvrir(ctx, fichier)
	if err != nil {
		return err
	}
	defer func() { err = errors.Join(err, depot.Fermer()) }()
	monde, err := application.Reveiller(ctx, depot, produits, maps, rand.Uint64)
	if err != nil {
		return err
	}
	ecoute, err := net.Listen("tcp", adresse)
	if err != nil {
		return err
	}
	arreter := horloge.Demarrer(monde, func(err error) { log.Print(err) })
	defer func() { err = errors.Join(err, arreter(context.Background())) }()

	serveur := &http.Server{Handler: api.Routes(monde, maps.Image, pages), ReadHeaderTimeout: 5 * time.Second,
		BaseContext: func(net.Listener) context.Context { return ctx }} // l'arrêt coupe aussi le direct
	fini := make(chan error, 1)
	go func() { fini <- serveur.Serve(ecoute) }()
	log.Printf("Pignon sur rue : http://%s (Ctrl+C pour arrêter et enregistrer)", ecoute.Addr())
	select {
	case err := <-fini:
		return err
	case <-ctx.Done():
	}
	fin, annuler := context.WithTimeout(context.Background(), 3*time.Second)
	defer annuler()
	return serveur.Shutdown(fin)
}
