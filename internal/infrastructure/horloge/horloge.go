// Package horloge donne son rythme au monde, et l'enregistre.
package horloge

import (
	"context"
	"time"

	"github.com/yroffin/archipel/internal/application"
)

const (
	battement = 100 * time.Millisecond
	// sauverChaque est le plus que l'on peut perdre après un arrêt brutal.
	sauverChaque = 10 * time.Second
)

// Demarrer fait vivre le monde jusqu'à l'appel d'arreter, qui l'enregistre une dernière fois.
func Demarrer(monde *application.MondeVivant, echec func(error)) (arreter func(context.Context) error) {
	fin, fini := make(chan struct{}), make(chan struct{})
	go func() {
		defer close(fini)
		temps, sauvegarde := time.NewTicker(battement), time.NewTicker(sauverChaque)
		defer temps.Stop()
		defer sauvegarde.Stop()
		for {
			select {
			case <-fin:
				return
			case <-temps.C:
				monde.Avancer(time.Now())
			case <-sauvegarde.C:
				if err := monde.Sauver(context.Background()); err != nil {
					echec(err)
				}
			}
		}
	}()
	return func(ctx context.Context) error {
		close(fin)
		<-fini
		return monde.Sauver(ctx)
	}
}
