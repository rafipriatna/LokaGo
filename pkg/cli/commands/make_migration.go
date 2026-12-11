package commands

import (
	"fmt"
	"os"
	"path/filepath"
	"strings"
	"time"

	"github.com/spf13/cobra"
)

func MakeMigrationCmd() *cobra.Command {
	return &cobra.Command{
		Use:   "make:migration [name]",
		Short: "Create a migration file",
		Args:  cobra.ExactArgs(1),
		RunE: func(_ *cobra.Command, args []string) error {
			name := strings.TrimSpace(args[0])
			if name == "" {
				return fmt.Errorf("migration name is required")
			}
			ts := time.Now().UTC().Format("20060102150405")
			safe := strings.ReplaceAll(strings.ToLower(name), " ", "_")
			file := filepath.Join("database", "migrations", ts+"_"+safe+".go")
			if err := os.MkdirAll(filepath.Dir(file), 0o755); err != nil {
				return err
			}
			content := fmt.Sprintf(`package migrations

import (
	"context"
	"database/sql"

	"github.com/lokago/lokago/pkg/database/migrate"
)

type %s struct{}

func (%s) Name() string { return "%s_%s" }
func (%s) Up(ctx context.Context, db *sql.DB) error { _ = ctx; _ = db; return nil }
func (%s) Down(ctx context.Context, db *sql.DB) error { _ = ctx; _ = db; return nil }

func init() { _ = migrate.Migration(nil) }
`, toCamel(safe), toCamel(safe), ts, safe, toCamel(safe), toCamel(safe))
			return os.WriteFile(file, []byte(content), 0o644)
		},
	}
}

func toCamel(s string) string {
	parts := strings.Split(s, "_")
	out := ""
	for _, p := range parts {
		if p == "" {
			continue
		}
		out += strings.ToUpper(p[:1]) + p[1:]
	}
	if out == "" {
		out = "Migration"
	}
	return out
}
