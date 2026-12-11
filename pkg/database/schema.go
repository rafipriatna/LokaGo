package database

import (
	"context"
	"fmt"
	"strings"
)

// Schema provides simple schema helpers.
type Schema struct {
	db *DB
}

func NewSchema(db *DB) *Schema { return &Schema{db: db} }

// CreateTable creates a table with columns (simple SQLite-friendly syntax).
// NOTE: column definitions are trusted DDL fragments; table name is validated.
func (s *Schema) CreateTable(ctx context.Context, name string, columns []string) error {
	table, err := safeIdent(name)
	if err != nil {
		return err
	}
	if len(columns) == 0 {
		return fmt.Errorf("database: no columns for table %s", table)
	}
	// Basic validation to prevent accidental unsafe fragments.
	for _, c := range columns {
		if strings.ContainsAny(c, ";\x00") {
			return fmt.Errorf("database: unsafe column definition")
		}
	}
	q := fmt.Sprintf("CREATE TABLE IF NOT EXISTS %s (%s)", table, strings.Join(columns, ", "))
	_, err = s.db.Exec(ctx, q)
	return err
}

// DropTable drops a table.
func (s *Schema) DropTable(ctx context.Context, name string) error {
	table, err := safeIdent(name)
	if err != nil {
		return err
	}
	_, err = s.db.Exec(ctx, fmt.Sprintf("DROP TABLE IF EXISTS %s", table))
	return err
}
