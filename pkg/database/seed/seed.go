package seed

import (
	"context"
	"database/sql"
)

type Seeder interface {
	Name() string
	Run(ctx context.Context, db *sql.DB) error
}

type Runner struct {
	db      *sql.DB
	seeders []Seeder
}

func New(db *sql.DB, seeders ...Seeder) *Runner { return &Runner{db: db, seeders: seeders} }

func (r *Runner) Run(ctx context.Context) error {
	for _, s := range r.seeders {
		if err := s.Run(ctx, r.db); err != nil {
			return err
		}
	}
	return nil
}
