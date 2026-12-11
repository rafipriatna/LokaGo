package database

import (
	"context"
	"fmt"
	"os"
	"testing"
)

func TestPostgresIntegration_OpenAndQuery(t *testing.T) {
	dsn := os.Getenv("LOKAGO_TEST_POSTGRES_DSN")
	if dsn == "" {
		t.Skip("LOKAGO_TEST_POSTGRES_DSN not set")
	}
	db, err := Open(Config{Driver: "pgx", DSN: dsn})
	if err != nil {
		t.Fatalf("open postgres: %v (ensure pgx driver is available in build)", err)
	}
	defer db.Close()
	if _, err := db.Exec(context.Background(), "CREATE TABLE IF NOT EXISTS lokago_it_users (id BIGSERIAL PRIMARY KEY, name TEXT)"); err != nil {
		t.Fatal(err)
	}
	if err := db.Table("lokago_it_users").Insert(context.Background(), map[string]any{"name": "alice"}); err != nil {
		t.Fatal(err)
	}
	row, err := db.Table("lokago_it_users").Where("name", "alice").First(context.Background())
	if err != nil {
		t.Fatal(err)
	}
	if row == nil || fmt.Sprint(row["name"]) != "alice" {
		t.Fatalf("unexpected row: %#v", row)
	}
}
