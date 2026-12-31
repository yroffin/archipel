.PHONY: installer jouer construire dev dev-serveur dev-page contrat verifier

AIR = go run github.com/air-verse/air@v1.68.0

installer: ## une fois, après avoir récupéré le projet
	go mod download
	cd web && npm ci

construire: ## la page, puis le programme qui l'embarque
	cd web && npm run build
	go build -o bin/archipel .

jouer: construire ## http://localhost:8080
	./bin/archipel

dev: ## http://localhost:5173, page et serveur rechargés à chaque modification
	$(MAKE) --no-print-directory -j2 dev-serveur dev-page

dev-serveur:
	$(AIR) -c .air.toml

dev-page:
	cd web && npm run dev -- --clearScreen false

contrat: ## les types TypeScript de la page, depuis ceux du serveur
	ECRIRE_CONTRAT=1 go test -count=1 ./internal/infrastructure/contrat

verifier: ## à faire passer avant chaque commit
	@test -z "$$(gofmt -l main.go config internal web/embed.go)" || { gofmt -l main.go config internal web/embed.go; exit 1; }
	go vet ./...
	go test ./...
	cd web && npm run verifier
