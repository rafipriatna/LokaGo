<p align="center">
  <img src="public/LokaGo.png" width="420" alt="LokaGo Logo">
</p>

<p align="center">
  <strong>A modular Go framework for building reliable web applications.</strong>
</p>

<p align="center">
  <a href="docs/html/index.html">Documentation</a>
  ·
  <a href="#quick-start">Quick Start</a>
  ·
  <a href="#cli">CLI</a>
  ·
  <a href="#project-structure">Project Structure</a>
</p>

## About LokaGo

LokaGo is a modular monolith framework for Go, designed for teams that want a clean developer experience without giving up explicit, idiomatic Go. It provides a practical foundation for building web applications and APIs with clear boundaries, predictable behavior, and production-minded defaults.

LokaGo focuses on the fundamentals that matter in real projects:

- Clear application lifecycle and boot order.
- A modular structure that scales well as features grow.
- A small, composable HTTP layer with middleware support.
- A consistent JSON response envelope for APIs.
- Configuration through YAML and environment variables.
- Optional database support with migrations and seeders.
- Built-in CLI commands for common development tasks.
- Secure-by-default framework behavior with explicit configuration.

## Quick Start

Run the starter application (no database required):

```bash
go run .
# open http://localhost:8080
```

Useful starter endpoints:

- `GET /` — Welcome page
- `GET /health` — Health status
- `GET /api/example` — Example JSON response
- `GET /public/*` — Public static assets

## Containerized Development with Podman

This project is configured for containerized development using Podman, with a `Containerfile` and `compose.yaml` provided out of the box.

### Start the Development Server

Run the development server with hot-reloading enabled via `lokago serve --watch`. The source code is mounted directly from the host machine, so changes are automatically detected.

```bash
# Using podman compose (v4+) or podman-compose
make podman-dev

# Or run directly:
podman compose -f compose.yaml up --build
```

### Useful Commands

```bash
make podman-logs    # Stream application logs
make podman-shell   # Open an interactive shell inside the container
make podman-down    # Stop and remove containers
```

### Configuration Notes

- **Port forwarding:** The default application port (`8080`) is exposed on the host at `http://localhost:8080`.
- **Environment variables:** The `.env` file is automatically loaded through `env_file`.
- **Live reloading:** The project source directory is bind-mounted into the container, allowing `lokago serve --watch` to detect code changes and automatically restart the development server.
- **Build cache persistence:** Go module cache (`/go/pkg/mod`) and build cache (`/root/.cache/go-build`) are persisted in named volumes to speed up subsequent builds and restarts.
- **SELinux compatibility:** On Fedora/RHEL-based systems, volume mounts use the `:Z` suffix for proper SELinux labeling. This is already configured in `compose.yaml`.

### Production Image

A production-ready image can also be built using the `runtime` target:

```bash
podman build --target runtime -t lokago:prod -f Containerfile .
```

## Documentation

The full framework guide is available in [docs/index.html](docs/index.html).

It covers routing, controllers, modules, configuration, database and migrations, security defaults, static files, CLI usage, testing, and best practices.

## Project Structure

```text
.
├── app/                  # Application wiring, controllers, middleware, providers
├── cmd/lokago/           # LokaGo CLI
├── config/               # YAML configuration
├── database/             # Migrations and seeders
├── docs/html/            # Framework documentation (HTML)
├── modules/              # Business modules (modular monolith)
│   └── example/          # Public example module
├── pkg/                  # Framework core packages
├── public/               # Public static assets
├── storage/              # Runtime storage
├── tests/                # Tests
├── main.go
└── go.mod
```

## Core Concepts

### Application Lifecycle

LokaGo boots in a deterministic order so infrastructure is ready before modules mount routes:

1. Load `.env`
2. Load configuration
3. Register providers
4. Register modules
5. Boot providers
6. Boot modules
7. Mount module routes

### Modules

LokaGo is built for modular monolith development. Each module can own its routes, wiring, and internal layers. A DDD-friendly layout works naturally:

```text
modules/user/
├── domain/
├── application/
├── infrastructure/
├── presentation/
└── module.go
```

### JSON Responses

APIs can use a standard response envelope for consistency:

```go
func (c *Controller) Show(ctx *lokagohttp.Context) error {
    return ctx.JSONOK(map[string]any{"id": 1, "name": "Alice"})
}
```

Available helpers include `JSONOK`, `JSONCreated`, `JSONMessage`, `JSONSuccess`, and `JSONFail`.

## Configuration

Application configuration lives in `config/app.yaml` and can be overridden with environment variables.

```yaml
name: lokago
env: local
port: 8080

db:
  enabled: false
  driver: postgres
  dsn: ""
  auto_migrate: false
```

Environment keys follow the config path in uppercase form, for example:

- `app.name` → `APP_NAME`
- `http.cors_origin` → `HTTP_CORS_ORIGIN`
- `db.dsn` → `DB_DSN`

## Database

The database is optional and disabled by default. To enable PostgreSQL:

```yaml
db:
  enabled: true
  driver: pgx
  dsn: "postgres://user:password@localhost:5432/app?sslmode=disable"
  auto_migrate: false
```

Register the PostgreSQL driver in your build when needed (for example `github.com/jackc/pgx/v5/stdlib`).

## CLI

```bash
go run ./cmd/lokago --help
go run ./cmd/lokago serve
go run ./cmd/lokago serve --watch
go run ./cmd/lokago module:list
go run ./cmd/lokago make:module blog
go run ./cmd/lokago make:migration create_posts_table
go run ./cmd/lokago migrate
go run ./cmd/lokago migrate:status
go run ./cmd/lokago migrate:rollback
go run ./cmd/lokago db:seed
```

For development auto-restart (watch mode):

```bash
go run ./cmd/lokago serve --watch --watch-cmd "go run ." --watch-interval 800ms
```

## Development

```bash
gofmt -w .
go vet ./...
go test ./...
```

## Security

If you discover a security issue, please report it privately to the maintainers before disclosing it publicly.

## License

LokaGo is open-source software licensed under the [MIT license](LICENSE).
