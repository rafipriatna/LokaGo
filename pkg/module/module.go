package module

import (
	"context"

	"github.com/lokago/lokago/pkg/config"
	"github.com/lokago/lokago/pkg/container"
	"github.com/lokago/lokago/pkg/database/migrate"
	"github.com/lokago/lokago/pkg/database/seed"
	lokagohttp "github.com/lokago/lokago/pkg/http"
	"github.com/lokago/lokago/pkg/logging"
)

// Module is a self-contained business capability.
type Module interface {
	Name() string
}

// Describer optionally declares metadata.
type Describer interface {
	Description() string
}

// Depender optionally declares module dependencies by name.
type Depender interface {
	DependsOn() []string
}

// Registrar optionally registers services/bindings.
type Registrar interface {
	Register(app App) error
}

// Booter optionally boots the module after all registrations.
type Booter interface {
	Boot(app App) error
}

// Shutdowner optionally releases resources on shutdown.
type Shutdowner interface {
	Shutdown(ctx context.Context) error
}

// MigrationProvider optionally contributes migrations.
type MigrationProvider interface {
	Migrations() []migrate.Migration
}

// SeederProvider optionally contributes seeders.
type SeederProvider interface {
	Seeders() []seed.Seeder
}

// RouteProvider optionally mounts routes.
type RouteProvider interface {
	Routes(app App) error
}

// App is the minimal surface modules need.
type App interface {
	Container() *container.Container
	Config() *config.Config
	Logger() logging.Logger
	Router() *lokagohttp.Router
}

// Info describes a registered module.
type Info struct {
	Name        string   `json:"name"`
	Description string   `json:"description,omitempty"`
	DependsOn   []string `json:"depends_on,omitempty"`
	Enabled     bool     `json:"enabled"`
}
