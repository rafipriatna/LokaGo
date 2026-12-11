package migrations

import (
	"context"
	"database/sql"
)

type CreateUsersTable struct{}

func (CreateUsersTable) Name() string { return "001_create_users_table" }

func (CreateUsersTable) Up(ctx context.Context, db *sql.DB) error {
	ddl := `CREATE TABLE IF NOT EXISTS users (
		id INTEGER PRIMARY KEY AUTOINCREMENT,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		created_at DATETIME,
		updated_at DATETIME,
		deleted_at DATETIME
	)`
	if isPostgres(db) {
		ddl = `CREATE TABLE IF NOT EXISTS users (
		id BIGSERIAL PRIMARY KEY,
		name TEXT NOT NULL,
		email TEXT NOT NULL UNIQUE,
		password TEXT NOT NULL,
		created_at TIMESTAMPTZ,
		updated_at TIMESTAMPTZ,
		deleted_at TIMESTAMPTZ
	)`
	}
	_, err := db.ExecContext(ctx, ddl)
	return err
}

func (CreateUsersTable) Down(ctx context.Context, db *sql.DB) error {
	_, err := db.ExecContext(ctx, `DROP TABLE IF EXISTS users`)
	return err
}

func isPostgres(db *sql.DB) bool {
	// Lightweight driver detection: Postgres supports this function.
	var v string
	if err := db.QueryRowContext(context.Background(), "SELECT current_setting('server_version')").Scan(&v); err == nil && v != "" {
		return true
	}
	return false
}
