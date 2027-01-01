.PHONY: installer jouer construire dev dev-serveur dev-page contrat carte-france temoin verifier verifier-go verifier-web failles mesurer image

# La version affichée dans le jeu (décision 0008), donnée à Vite.
AVEC_VERSION = version=$$(../outils/version.sh) && VITE_APP_VERSION="$$version"

AIR = go run github.com/air-verse/air@v1.68.0

installer: ## une fois, après avoir récupéré le projet
	go mod download
	cd web && npm ci
	@if command -v pre-commit > /dev/null; then pre-commit install; \
	else echo "pre-commit manque : les secrets ne sont pas cherchés avant vos commits (https://pre-commit.com, puis make installer)"; fi

construire: ## la page, puis le programme qui l'embarque
	cd web && $(AVEC_VERSION) npm run build
	go build -o bin/archipel .

jouer: construire ## http://localhost:8080
	./bin/archipel

dev: ## http://localhost:5173, page et serveur rechargés à chaque modification
	$(MAKE) --no-print-directory -j2 dev-serveur dev-page

dev-serveur:
	$(AIR) -c .air.toml

dev-page:
	cd web && $(AVEC_VERSION) npm run dev -- --clearScreen false

contrat: ## les types TypeScript de la page, depuis ceux du serveur
	ECRIRE_CONTRAT=1 go test -count=1 ./internal/infrastructure/contrat

temoin: ## garde une partie du format actuel, après l'avoir augmenté dans sqlite.go
	ECRIRE_FORMAT=1 go test -count=1 -run ChaqueFormat ./internal/infrastructure/sqlite

carte-france: ## réécrit cartes/france.yaml et ses deux images depuis les données ouvertes ; ARGS="-villes 50" pour la régler
	go run ./outils/france $(ARGS)

verifier: verifier-go verifier-web ## à faire passer avant chaque commit

SOURCES_GO = main.go cartes config internal outils web/embed.go

verifier-go:
	@test -z "$$(gofmt -l $(SOURCES_GO))" || { gofmt -l $(SOURCES_GO); exit 1; }
	go vet ./...
	go test ./...

verifier-web:
	cd web && npm run verifier

failles: ## les failles connues des bibliothèques, avec Internet
	go run golang.org/x/vuln/cmd/govulncheck@v1.11.0 ./...
	cd web && npm audit --audit-level=high

mesurer: ## le temps d'un jour de jeu : moins de 10 ms sur la France (décision 0007)
	go test -run '^$$' -bench Journee -benchtime 200x ./internal/infrastructure/catalogue

image: ## le conteneur, comme la CI le construit
	docker build --build-arg APP_VERSION="$$(outils/version.sh)" -t archipel .
