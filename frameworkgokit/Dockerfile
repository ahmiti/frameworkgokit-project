# Multi-stage build pour FrameworkGokit

# Étape 1: Build
FROM golang:1.21-alpine AS builder

WORKDIR /app

# Copier les fichiers de dépendances
COPY go.mod go.sum ./
RUN go mod download

# Copier le code source
COPY . .

# Compiler le binaire
RUN CGO_ENABLED=0 GOOS=linux go build -ldflags="-s -w" -o frameworkgokit ./...

# Étape 2: Runtime
FROM gcr.io/distroless/static-debian12:nonroot

WORKDIR /

# Copier le binaire depuis l'étape builder
COPY --from=builder /app/frameworkgokit .

# Exposer le port
EXPOSE 8080

# Utilisateur non-root
USER nonroot:nonroot

# Entrypoint
ENTRYPOINT ["./frameworkgokit"]
