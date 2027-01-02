// Package contrat écrit les types TypeScript de ce que le serveur envoie et reçoit : la page ne peut pas s'en écarter.
package contrat

import (
	"fmt"
	"reflect"
	"slices"
	"strings"

	"github.com/yroffin/archipel/internal/application"
	"github.com/yroffin/archipel/internal/domaine"
	"github.com/yroffin/archipel/internal/infrastructure/api"
)

// echanges liste ce qui passe sur le réseau. Les types qu'ils contiennent suivent d'eux-mêmes.
var echanges = []any{application.Etat{}, application.VueCarte{}, application.VueFicheProduit{}, application.VueBourse{}, application.VueOrdre{}, application.VueOffreAchat{}, application.VueOffreEmprunt{}, application.VueOffrePublicite{}, application.VueOffreRoute{}, application.VuePrixDeGros{}, application.VuePlace{}, application.VueDestination{}, api.DemandeAbsorption{}, api.DemandeAchat{}, api.DemandeActions{}, api.DemandeCommande{}, api.DemandeConstruction{}, api.DemandeDividende{}, api.DemandeEmprunt{}, api.DemandeFourniture{}, api.DemandeReconduction{}, api.DemandeGros{}, api.DemandeExclusion{}, api.DemandeLien{}, api.DemandeNegoce{}, api.DemandeRayonEnGros{},
	api.DemandePartie{}, api.DemandePlacement{}, api.DemandePriorite{}, api.DemandePrix{}, api.DemandeProduit{}, api.DemandePublicite{}, api.DemandeRayon{}, api.DemandeRemboursement{}, api.DemandeRoute{}, api.DemandeRythme{}, api.DemandeTravaux{}, api.DemandeVente{}, api.DemandeVitesse{}}

// valeurs donne les mots possibles des types qui n'en ont que quelques-uns.
var valeurs = map[reflect.Type]string{
	reflect.TypeFor[domaine.Genre]():         mots(append(slices.Clone(domaine.Genres), domaine.CentreVille, domaine.Libre)),
	reflect.TypeFor[application.Teinte]():    mots(application.Teintes),
	reflect.TypeFor[application.Souci]():     mots(application.Soucis),
	reflect.TypeFor[domaine.Etat]():          mots(domaine.Etats),
	reflect.TypeFor[domaine.Frein]():         mots(domaine.Freins),
	reflect.TypeFor[domaine.Sorte]():         mots(domaine.Sortes),
	reflect.TypeFor[domaine.Voie]():          mots(domaine.Voies),
	reflect.TypeFor[domaine.But]():           mots(domaine.Buts),
	reflect.TypeFor[domaine.Limite]():        mots(domaine.Limites),
	reflect.TypeFor[application.Mouvement](): mots(application.Mouvements),
	reflect.TypeFor[domaine.Regard]():        mots(domaine.Regards),
	reflect.TypeFor[domaine.Famille]():       mots(domaine.Familles),
	reflect.TypeFor[domaine.NomDeZone]():     "'' | " + mots(domaine.NomsDesZones), // vide hors de la ville
}

// noms évite que deux types Go de même nom se confondent.
var noms = map[reflect.Type]string{reflect.TypeFor[domaine.Etat](): "EtatBatiment"}

func mots[T ~string](tous []T) string {
	var out []string
	for _, m := range tous {
		out = append(out, "'"+string(m)+"'")
	}
	return strings.Join(out, " | ")
}

// TypeScript donne le fichier entier.
func TypeScript() (string, error) {
	e := ecrivain{faits: map[reflect.Type]bool{}}
	for _, x := range echanges {
		if _, err := e.nom(reflect.TypeOf(x)); err != nil {
			return "", err
		}
	}
	return "// Généré depuis les types Go par `make contrat`. Ne pas modifier.\n" + strings.Join(e.textes, ""), nil
}

type ecrivain struct {
	faits  map[reflect.Type]bool
	textes []string
}

func (e *ecrivain) nom(t reflect.Type) (string, error) {
	nom := t.Name()
	if autre, oui := noms[t]; oui {
		nom = autre
	}
	if v, oui := valeurs[t]; oui {
		if !e.faits[t] {
			e.faits[t] = true
			e.textes = append(e.textes, fmt.Sprintf("\nexport type %s = %s\n", nom, v))
		}
		return nom, nil
	}
	switch t.Kind() {
	case reflect.Pointer:
		interieur, err := e.nom(t.Elem())
		return interieur + " | null", err
	case reflect.Slice:
		interieur, err := e.nom(t.Elem())
		return "readonly " + interieur + "[]", err
	case reflect.Struct:
		return nom, e.ecrire(t, nom)
	case reflect.Bool:
		return "boolean", nil
	case reflect.Int, reflect.Int64, reflect.Float64:
		return "number", nil
	case reflect.String:
		if t.PkgPath() == "" {
			return "string", nil
		}
	}
	return "", fmt.Errorf("contrat : %s n'a pas encore de type TypeScript", t)
}

func (e *ecrivain) ecrire(t reflect.Type, nom string) error {
	if e.faits[t] {
		return nil
	}
	e.faits[t] = true
	corps := fmt.Sprintf("\nexport interface %s {\n", nom)
	for i := range t.NumField() {
		champ := t.Field(i)
		cle := champ.Tag.Get("json")
		if cle == "" || strings.Contains(cle, ",") {
			return fmt.Errorf("contrat : %s.%s doit avoir un nom json simple", t.Name(), champ.Name)
		}
		genre, err := e.nom(champ.Type)
		if err != nil {
			return err
		}
		corps += fmt.Sprintf("  readonly %s: %s\n", cle, genre)
	}
	e.textes = append(e.textes, corps+"}\n")
	return nil
}
