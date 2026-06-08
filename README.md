# FrameworkGoKit

> Une plateforme Go pour construire des microservices robustes, avec une bibliothèque de composants réutilisables et un outil CLI pour générer et faire évoluer tes services rapidement.

---

## C'est quoi ce projet ?

**FrameworkGoKit** est un kit de démarrage et un framework maison écrit en Go. Il est composé de deux parties qui fonctionnent ensemble :

- **`frameworkgokit/`** — la bibliothèque principale : le cœur du framework, que tu importes dans tes services Go.
- **`frameworkgokit-cli/`** — l'outil en ligne de commande : génère automatiquement des nouveaux services et des composants (handlers, domaines, repos, use cases...).

L'idée derrière ce projet : ne pas réécrire les mêmes briques techniques à chaque nouveau microservice. Le framework fournit tout le socle commun (serveur HTTP, base de données, cache, queue, logging, observabilité, erreurs...) et le CLI permet de scaffolder du code propre et cohérent en quelques secondes.

---

## Architecture du dépôt

```
frameworkgokit-project/
├── frameworkgokit/          ← La bibliothèque (à importer dans tes projets)
├── frameworkgokit-cli/      ← Le CLI (outil de génération de code)
├── mon-service/             ← Exemple de service généré par le CLI
├── test-service/            ← Service de test
├── test-complet/            ← Service de test complet
├── examples/                ← Exemples d'usage (API minimale, worker, cron...)
├── pkg/                     ← Drivers et intégrations supplémentaires
│   ├── cache/memcached/
│   ├── db/mysql, mongodb, sqlite/
│   ├── queue/nats, rabbitmq, redis-streams/
│   ├── secrets/vault, awssecretsmanager/
│   └── middleware/
└── cache/, db/, queue/, secrets/  ← Copies des drivers (racine du projet)
```

---

## La bibliothèque — `frameworkgokit/`

### Serveur HTTP

- Gestion des panics (recovery middleware)
- Request ID automatique sur chaque requête
- Middleware CORS
- Endpoints de health check (`/health/live`, `/health/ready`)
- Endpoint Prometheus (`/metrics`)
- Gestion d'erreur centralisée avec format JSON standardisé
- Graceful shutdown sur `SIGINT` / `SIGTERM`

```go
srv := server.New(cfg.HTTP)
srv.RegisterRoutes(func(app *fiber.App) {
    app.Get("/v1/users", usersHandler.List)
})
srv.Start(context.Background())
```


### Logger

Basé sur le package standard `log/slog`. Supporte les formats `json` et `text`, avec les niveaux `debug`, `info`, `warn`, `error`. Le logger est contextualisé avec le nom du service et l'environnement.

### Gestion des erreurs

Un type `Error` custom avec :
- Un `Kind` sémantique (`not_found`, `validation`, `conflict`, `unauthorized`, `forbidden`, `rate_limited`, `unavailable`, `internal`)
- Un `code` lisible machine
- Un `message` lisible humain
- Support des `FieldError` pour les erreurs de validation
- Conversion automatique vers le bon code HTTP

```go
return errors.New(errors.NotFound, "user_not_found", "user does not exist")
```

### Identifiants

Génération d'IDs uniques avec préfixe lisible, basés sur [ULID](https://github.com/oklog/ulid) :

```go
id.New("usr")  // → "usr_01HX9T72KQM..."
id.NewRequestID()  // → "req_01HX9T72KQM..."
```

### Base de données

Interface `db.DB` unifiée avec plusieurs drivers :

| Driver | Package |
|--------|---------|
| PostgreSQL | `db/postgres` |
| In-memory (tests) | `db/memory` |
| MySQL | `pkg/db/mysql` |
| SQLite | `pkg/db/sqlite` |
| MongoDB | `pkg/db/mongodb` |

### Cache

Interface `cache.Cache` unifiée :

| Driver | Package |
|--------|---------|
| Redis | `cache/redis` |
| In-memory | `cache/memory` |
| Memcached | `pkg/cache/memcached` |

### Queue / Message Broker

Interface `queue.Queue` unifiée pour la communication asynchrone :

| Driver | Package |
|--------|---------|
| Kafka | `queue/kafka` |
| In-memory (tests) | `queue/memory` |
| RabbitMQ | `pkg/queue/rabbitmq` |
| NATS | `pkg/queue/nats` |
| Redis Streams | `pkg/queue/redis-streams` |

### Worker

Processeur de tâches en arrière-plan. Se branche sur une queue et consomme des messages en parallèle, avec retry automatique et graceful shutdown.

```go
w := worker.New(kafkaQueue, worker.Config{Concurrency: 5}, log)
w.Register("send-email", "emails", emailHandler)
w.Start(ctx)
```

### Cron

Planificateur de jobs récurrents basé sur `robfig/cron` (supporte la syntaxe avec les secondes) :

```go
s := cron.New(log)
s.Register("cleanup", "0 3 * * *", func(ctx context.Context) error {
    return cleanupOldRecords(ctx)
})
s.Start(ctx)
```

### Observabilité

- **Métriques** : intégration Prometheus (`observability/metrics.go`)
- **Tracing** : OpenTelemetry avec export via OTLP/gRPC (`observability/tracing.go`)

### Middlewares

- **Rate limiting** : fenêtre glissante basée sur le cache
- **Auth** : middleware JWT
- **Body limit**, **compression**, **IP filter**, **timeout** (dans `pkg/middleware/`)

### Stockage de fichiers

Interface `storage.Storage` avec drivers S3 et local.

### Secrets

Interface `secrets.SecretManager` pour centraliser la gestion des secrets :

| Driver | Package |
|--------|---------|
| Variables d'env | `secrets/env` |
| HashiCorp Vault | `pkg/secrets/vault` |
| AWS Secrets Manager | `pkg/secrets/awssecretsmanager` |

---

## Le CLI — `frameworkgokit-cli`

Installé sous le nom `frameworkgokit`, il permet de :

### Créer un nouveau service

```bash
frameworkgokit new api mon-service --org github.com/monorg
```

Génère automatiquement :
- `cmd/server/main.go` — point d'entrée du service
- `config/config.yaml` — configuration par défaut
- `Makefile` — commandes `dev`, `test`, `build`, `docker`
- `go.mod` + `go get frameworkgokit` automatique

### Ajouter des composants (Clean Architecture)

```bash
frameworkgokit add domain user          # Entité domaine avec ID ULID
frameworkgokit add handler user         # Handler HTTP avec CRUD complet
frameworkgokit add usecase createUser   # Use case applicatif
frameworkgokit add repo user            # Repository avec interface + implémentation
frameworkgokit add migration create_users_table  # Fichier de migration SQL
```

Chaque commande génère du code prêt à l'emploi dans la structure `internal/` du projet courant.

### Autres commandes

```bash
frameworkgokit doctor     # Vérifie que Go, Docker, Git et Make sont installés
frameworkgokit drivers    # Liste tous les drivers disponibles (DB, cache, queue, storage, secrets)
frameworkgokit version    # Affiche la version du CLI
```

---

## Exemple de service généré

Le dossier `mon-service/` montre ce que donne un service créé avec `frameworkgokit new` :

```go
func main() {
    loader := config.NewLoader("config")
    var cfg AppConfig
    loader.Load(&cfg)

    log := logger.New(cfg.Log, cfg.Service.Name, cfg.Service.Env)
    srv := server.New(cfg.HTTP)

    srv.RegisterRoutes(func(app *fiber.App) {
        app.Get("/", func(c *fiber.Ctx) error {
            return c.JSON(fiber.Map{"message": "Hello, FrameworkGokit!"})
        })
    })

    srv.Start(context.Background())
}
```



## Lancer un service

```bash
# Depuis le dossier d'un service (ex: mon-service/)
make dev      # Lance le serveur en mode développement
make test     # Lance les tests
make build    # Compile le binaire
make docker   # Build l'image Docker

## Ce que j'ai construit

Ce projet est le résultat d'un travail de fond sur ce qui revient systématiquement dans chaque projet Go en production :

- **Éviter la duplication** : plus besoin de copier-coller le même setup serveur, logger ou config d'un projet à l'autre.
- **Standardiser les erreurs** : un format d'erreur uniforme qui se traduit automatiquement en bon code HTTP.
- **Abstraire les drivers** : changer de base de données ou de queue ne demande qu'un changement de driver, sans toucher au code métier.
- **Accélérer le démarrage** : avec le CLI, un nouveau microservice fonctionnel prend moins d'une minute à créer.
- **Suivre la Clean Architecture** : les commandes `add domain`, `add usecase`, `add repo`, `add handler` imposent naturellement une séparation claire des responsabilités.
