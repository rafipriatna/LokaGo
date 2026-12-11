package commands

import (
	"context"
	"fmt"

	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/database/seeders"
	"github.com/lokago/lokago/pkg/config"
	"github.com/lokago/lokago/pkg/database"
	"github.com/lokago/lokago/pkg/database/seed"
	"github.com/spf13/cobra"
	_ "modernc.org/sqlite"
)

func DBSeedCmd(newApp func() *app.Application) *cobra.Command {
	return &cobra.Command{
		Use:   "db:seed",
		Short: "Run database seeders",
		RunE: func(_ *cobra.Command, _ []string) error {
			a := newApp()
			_ = a.Boot()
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
			db, err := database.Open(database.Config{Driver: driver, DSN: dsn})
			if err != nil {
				return err
			}
			defer db.Close()
			all := seeders.All()
			all = append(all, a.Seeders()...)
			r := seed.New(db.SQL, all...)
			if err := r.Run(context.Background()); err != nil {
				return err
			}
			fmt.Println("Seeding completed.")
			return nil
		},
	}
}
