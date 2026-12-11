package providers

import (
	"context"
	"fmt"
	"os"
	"path/filepath"
	"time"

	"github.com/lokago/lokago/database/migrations"
	"github.com/lokago/lokago/pkg/config"
	"github.com/lokago/lokago/pkg/container"
	"github.com/lokago/lokago/pkg/database"
	"github.com/lokago/lokago/pkg/database/migrate"
	"github.com/lokago/lokago/pkg/logging"
	"github.com/lokago/lokago/pkg/provider"
	_ "modernc.org/sqlite" // sqlite driver (optional)
)

type AppProvider struct{}

func (AppProvider) Register(_ provider.App) error { return nil }

type dbApp interface {
	ConfigTyped() *config.Config
	ContainerTyped() *container.Container
	LoggerTyped() logging.Logger
}

func (AppProvider) Boot(p provider.App) error {
	fa, ok := p.(dbApp)
	if !ok {
		return fmt.Errorf("app provider: app does not expose typed config/container/logger")
	}
	cfg := fa.ConfigTyped()
	if cfg == nil {
		return fmt.Errorf("app provider: config is nil")
	}

	enabled := config.Get[bool](cfg, "db.enabled")
	driver := config.Get[string](cfg, "db.driver")
	dsn := config.Get[string](cfg, "db.dsn")

	// DB is optional. Skip when disabled or not configured.
	if !enabled || driver == "" || dsn == "" {
		fa.LoggerTyped().Info("database disabled (skipping connection)", "enabled", enabled, "driver", driver)
		return nil
	}

	if driver == "sqlite" || driver == "sqlite3" {
		if dir := filepath.Dir(dsn); dir != "." && dir != "" {
			if err := os.MkdirAll(dir, 0o755); err != nil {
				return fmt.Errorf("db: create sqlite dir: %w", err)
			}
		}
		driver = "sqlite"
	}

	db, err := database.Open(database.Config{
		Driver:          driver,
		DSN:             dsn,
		MaxOpenConns:    25,
		MaxIdleConns:    5,
		ConnMaxLifetime: 5 * time.Minute,
	})
	if err != nil {
		return fmt.Errorf("db open: %w", err)
	}
	container.Instance[*database.DB](fa.ContainerTyped(), db)

	autoMigrate := config.Get[bool](cfg, "db.auto_migrate")
	if autoMigrate {
		all := migrations.All()
		if mp, ok := p.(interface{ Migrations() []migrate.Migration }); ok {
			all = append(all, mp.Migrations()...)
		}
		m := migrate.NewWithDriver(db.SQL, db.Driver, all...)
		if err := m.Up(context.Background()); err != nil {
			_ = db.Close()
			return fmt.Errorf("migrate: %w", err)
		}
		fa.LoggerTyped().Info("database migrated", "driver", driver, "count", len(all))
	}
	fa.LoggerTyped().Info("database connected", "driver", driver)
	return nil
}
