package commands

import (
	"context"
	"fmt"

	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/database/migrations"
	"github.com/lokago/lokago/pkg/config"
	"github.com/lokago/lokago/pkg/database"
	"github.com/lokago/lokago/pkg/database/migrate"
	"github.com/spf13/cobra"
	_ "modernc.org/sqlite"
)

func openDB(a *app.Application) (*database.DB, error) {
	cfg := a.ConfigTyped()
	driver := config.Get[string](cfg, "db.driver")
	dsn := config.Get[string](cfg, "db.dsn")
	if driver == "" {
		driver = "sqlite"
	}
	if dsn == "" {
		dsn = "storage/app.db"
	}
	if driver == "sqlite3" {
		driver = "sqlite"
	}
	return database.Open(database.Config{Driver: driver, DSN: dsn})
}

func MigrateCmd(newApp func() *app.Application) *cobra.Command {
	cmd := &cobra.Command{
		Use:   "migrate",
		Short: "Run database migrations",
		RunE: func(_ *cobra.Command, _ []string) error {
			a := newApp()
			if err := a.Boot(); err != nil {
				// Boot may already migrate in dev; still allow explicit command.
				fmt.Println("boot warning:", err)
			}
			db, err := openDB(a)
			if err != nil {
				return err
			}
			defer db.Close()
			all := migrations.All()
			all = append(all, a.Migrations()...)
			m := migrate.NewWithDriver(db.SQL, db.Driver, all...)
			if err := m.Up(context.Background()); err != nil {
				return err
			}
			fmt.Println("Migrations completed.")
			return nil
		},
	}
	return cmd
}

func MigrateRollbackCmd(newApp func() *app.Application) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate:rollback",
		Short: "Rollback the last migration",
		RunE: func(_ *cobra.Command, _ []string) error {
			a := newApp()
			_ = a.Boot()
			db, err := openDB(a)
			if err != nil {
				return err
			}
			defer db.Close()
			all := migrations.All()
			all = append(all, a.Migrations()...)
			m := migrate.NewWithDriver(db.SQL, db.Driver, all...)
			if err := m.Down(context.Background()); err != nil {
				return err
			}
			fmt.Println("Rollback completed.")
			return nil
		},
	}
}

func MigrateStatusCmd(newApp func() *app.Application) *cobra.Command {
	return &cobra.Command{
		Use:   "migrate:status",
		Short: "Show migration status",
		RunE: func(_ *cobra.Command, _ []string) error {
			a := newApp()
			_ = a.Boot()
			db, err := openDB(a)
			if err != nil {
				return err
			}
			defer db.Close()
			all := migrations.All()
			all = append(all, a.Migrations()...)
			m := migrate.NewWithDriver(db.SQL, db.Driver, all...)
			names, err := m.Status(context.Background())
			if err != nil {
				return err
			}
			if len(names) == 0 {
				fmt.Println("No migrations applied.")
				return nil
			}
			for _, n := range names {
				fmt.Println("applied:", n)
			}
			return nil
		},
	}
}
