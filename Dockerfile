# 1. La page
FROM node:22-alpine AS page
WORKDIR /src/web
COPY web/package.json web/package-lock.json ./
RUN npm ci --no-audit --no-fund
COPY web/ ./
# Affichée dans le jeu (décision 0008) : .git n'est pas envoyé ici, outils/version.sh tourne donc dehors.
ARG APP_VERSION=dev
RUN VITE_APP_VERSION="${APP_VERSION}" npm run build

# 2. Le programme, qui embarque la page
FROM golang:1.27-alpine AS programme
WORKDIR /src
COPY go.mod go.sum ./
RUN go mod download
COPY . .
COPY --from=page /src/web/dist web/dist
RUN CGO_ENABLED=0 go build -trimpath -ldflags="-s -w" -o /archipel .

# 3. L'image : le programme seul
FROM alpine:3.23
ARG UID=1000
RUN adduser -D -u "${UID}" jeu && mkdir /donnees && chown jeu /donnees
COPY --from=programme /archipel /usr/local/bin/archipel
USER jeu
VOLUME /donnees
EXPOSE 8080
HEALTHCHECK --interval=30s --timeout=3s CMD wget -qO /dev/null http://127.0.0.1:8080/ || exit 1
# Des maps ajoutées dans /donnees/cartes passent devant celles du programme.
ENTRYPOINT ["archipel", "-adresse", "0.0.0.0:8080", "-partie", "/donnees/partie.db", "-cartes", "/donnees/cartes"]
