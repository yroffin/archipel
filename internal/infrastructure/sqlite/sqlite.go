// Package sqlite garde la partie dans un seul fichier SQLite, sans serveur ni bibliothèque C.
package sqlite

import (
	"context"
	"database/sql"
	"embed"
	"encoding/json"
	"errors"
	"fmt"
	"io/fs"
	"net/url"
	"path/filepath"

	_ "modernc.org/sqlite"

	"github.com/yroffin/archipel/internal/domaine"
)

// format est la forme du monde enregistré. L'augmenter, et convertir l'ancien, quand elle change.
const format = 28

// Un fichier par changement de schéma, joué une fois, dans l'ordre. Un fichier publié ne change plus.
//
//go:embed *.sql
var migrations embed.FS

// Depot est la partie enregistrée.
type Depot struct{ base *sql.DB }

// Ouvrir ouvre ou crée le fichier, et le garde pour lui : un second serveur sur la même partie est refusé.
func Ouvrir(ctx context.Context, fichier string) (*Depot, error) {
	chemin, err := filepath.Abs(fichier)
	if err != nil {
		return nil, err
	}
	adresse := url.URL{Scheme: "file", OmitHost: true, Path: filepath.ToSlash(chemin),
		RawQuery: "_pragma=busy_timeout(500)&_pragma=locking_mode(EXCLUSIVE)&_pragma=synchronous(FULL)&_txlock=exclusive"}
	base, err := sql.Open("sqlite", adresse.String())
	if err != nil {
		return nil, err
	}
	base.SetMaxOpenConns(1) // le verrou exclusif est celui d'une connexion
	d := &Depot{base: base}
	if err := d.migrer(ctx); err != nil {
		return nil, errors.Join(fmt.Errorf("ouvrir %s (un autre serveur l'utilise peut-être) : %w", chemin, err), base.Close())
	}
	return d, nil
}

// Fermer rend le fichier.
func (d *Depot) Fermer() error { return d.base.Close() }

func (d *Depot) migrer(ctx context.Context) error {
	fichiers, err := fs.Glob(migrations, "*.sql") // rendus dans l'ordre des noms
	if err != nil {
		return err
	}
	tx, err := d.base.BeginTx(ctx, nil)
	if err != nil {
		return err
	}
	defer tx.Rollback() // sans effet après Commit
	var faites int
	if err := tx.QueryRowContext(ctx, "PRAGMA user_version").Scan(&faites); err != nil {
		return err
	}
	if faites > len(fichiers) {
		return errors.New("la base vient d'une version plus récente du jeu")
	}
	for _, nom := range fichiers[faites:] {
		schema, err := migrations.ReadFile(nom)
		if err != nil {
			return err
		}
		if _, err := tx.ExecContext(ctx, string(schema)); err != nil {
			return fmt.Errorf("%s : %w", nom, err)
		}
	}
	if _, err := tx.ExecContext(ctx, fmt.Sprintf("PRAGMA user_version = %d", len(fichiers))); err != nil {
		return err
	}
	return tx.Commit()
}

// Charger rend la partie enregistrée, s'il y en a une.
func (d *Depot) Charger(ctx context.Context) (m domaine.Monde, trouve bool, err error) {
	var forme int
	var texte string
	err = d.base.QueryRowContext(ctx, "SELECT format, monde FROM partie WHERE id = 1").Scan(&forme, &texte)
	if errors.Is(err, sql.ErrNoRows) {
		return m, false, nil
	}
	if err != nil {
		return m, false, err
	}
	// Les formats 1 et 2 n'avaient pas de map : application.Reveiller leur donne la première.
	// Le format 3 n'avait ni fond de carte ni ville pour les bâtiments : lus vides, ils donnent la même map, à un seul niveau.
	// Le format 4 n'avait pas de relief : application.Reveiller lui donne celui que sa map a reçu.
	// Le format 5 n'avait pas d'historique des comptes : lu vide, il commence au prochain jour.
	// Le format 6 n'avait qu'un produit par boutique, et des montants cinq fois plus grands : donnerDesRayons.
	// Le format 7 n'avait ni lien ouvert ou coupé par le joueur, ni bâtiment revendu : lus vides, le graphe reste celui de la map.
	// Le format 8 n'avait pas de gisement : lu vide, rien n'est sorti du sol.
	// Le format 9 n'avait pas d'atelier prioritaire : lu vide, chacun partage à égalité.
	// Le format 10 n'avait pas d'événement : DonnerUnSort lui donne son propre hasard, et rien n'est encore annoncé.
	// Le format 11 n'avait ni achat ni valeur pour les stocks : application.Reveiller les estime au coût du catalogue.
	// Le format 12 n'avait pas de commande : DonnerUnCarnet lui donne leur propre hasard, et aucune offre n'attend.
	// Le format 13 n'avait pas de comptes par produit : lus vides, ils commencent au prochain jour. Ce qu'une commande a déjà reçu est estimé.
	// Le format 14 n'avait pas de banque : lu vide, le joueur ne doit rien.
	// Le format 15 n'avait pas de route : lu vide, aucune n'est ouverte. Ses villes ont l'échelle de la France, et application.Reveiller donne la
	// qualité d'un achat à ce qui était en route.
	// Le format 16 n'avait pas de vente en gros : lu vide, chaque maison se réserve tout.
	// Le format 17 ne gardait ni la part d'un client à venir, ni les étapes d'un coût : lue nulle, la demande repart de zéro ; sans étapes, ce qui est en
	// réserve compte en une seule, jusqu'à ce que l'atelier le remplace.
	// Le format 18 n'avait pas d'objectif : lu vide, sa map reste libre, et les commandes déjà livrées ne se comptent pas.
	// Le format 19 n'avait pas de bourse : OuvrirLaBourse lui donne son propre hasard, et les concurrents y entrent à leur première publication.
	// Le format 20 n'avait pas de notoriété : FaireConnaitre rend chaque maison connue là où elle vend déjà.
	// Le format 21 n'avait pas de caractère : lu vide, ses concurrents sont prudents. Seul le joueur avait des routes : RendreLesRoutes les lui donne.
	// Le format 22 ne laissait pas entrer le joueur en bourse : lu sans cotation, il a toute sa maison. CompterLesActions dit combien les autres en avaient.
	// Le format 23 livrait toute commande au plus vite : lu sans ce choix, ce qui reste à livrer suit son rythme.
	// Le format 24 n'avait pas de bâtiment posé : lu vide, chacun garde le nœud de la map où il est. Les terrains sans gisement ne se vendent plus, leur sol est libre.
	// Le format 25 fermait un site dont le gisement était vide : Rouvrir le rend au travail.
	// Le format 26 laissait finir chaque contrat : lu sans reconduction, il finit le jour prévu.
	// Le format 27 ne vendait en gros que dans une ville, et n'en excluait aucune : lu vide, rien n'est en route et tout le monde peut acheter.
	if forme < 1 || forme > format {
		return m, false, fmt.Errorf("la partie est au format %d, ce jeu lit le format %d", forme, format)
	}
	if err := json.Unmarshal([]byte(texte), &m); err != nil {
		return m, true, err
	}
	if forme < 7 {
		err = donnerDesRayons([]byte(texte), &m)
	}
	if forme < 11 {
		m.DonnerUnSort()
	}
	if forme < 13 {
		m.DonnerUnCarnet()
	}
	if forme < 20 {
		m.OuvrirLaBourse()
	}
	if forme < 21 {
		m.FaireConnaitre()
	}
	if forme < 22 {
		m.RendreLesRoutes()
	}
	if forme < 23 {
		m.CompterLesActions()
	}
	if forme < 26 {
		m.Rouvrir()
	}
	return m, true, err
}

// Sauver remplace la partie enregistrée.
func (d *Depot) Sauver(ctx context.Context, m domaine.Monde) error {
	texte, err := json.Marshal(m)
	if err != nil {
		return err
	}
	_, err = d.base.ExecContext(ctx, `INSERT INTO partie (id, format, monde) VALUES (1, ?, ?)
		ON CONFLICT (id) DO UPDATE SET format = excluded.format, monde = excluded.monde, enregistree_le = datetime('now')`, format, string(texte))
	return err
}
