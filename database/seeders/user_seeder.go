package seeders

import (
	"context"
	"database/sql"
	"time"

	"github.com/lokago/lokago/pkg/auth"
)

type UserSeeder struct{}

func (UserSeeder) Name() string { return "UserSeeder" }

func (UserSeeder) Run(ctx context.Context, db *sql.DB) error {
	// idempotent-ish: only insert if empty
	var count int
	if err := db.QueryRowContext(ctx, `SELECT COUNT(1) FROM users`).Scan(&count); err != nil {
		return err
	}
	if count > 0 {
		return nil
	}
	hash, err := auth.HashPassword("password123")
	if err != nil {
		return err
	}
	now := time.Now().UTC()
	_, err = db.ExecContext(ctx, `INSERT INTO users (name,email,password,created_at,updated_at) VALUES (?,?,?,?,?)`,
		"Admin", "admin@example.com", hash, now, now)
	return err
}
