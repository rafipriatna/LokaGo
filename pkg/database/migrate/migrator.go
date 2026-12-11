package migrate

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"
	"time"
)

var identRE = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*$`)

// Migration is a database migration.
type Migration interface {
	Name() string
	Up(ctx context.Context, db *sql.DB) error
	Down(ctx context.Context, db *sql.DB) error
}

// Migrator runs migrations.
type Migrator struct {
	db         *sql.DB
	migrations []Migration
	table      string
	driver     string
}

func New(db *sql.DB, migrations ...Migration) *Migrator {
	return &Migrator{db: db, migrations: migrations, table: "lokago_migrations"}
}

func NewWithDriver(db *sql.DB, driver string, migrations ...Migration) *Migrator {
	return &Migrator{db: db, migrations: migrations, table: "lokago_migrations", driver: driver}
}

func (m *Migrator) safeTable() (string, error) {
	if !identRE.MatchString(m.table) {
		return "", fmt.Errorf("migrate: unsafe migrations table name %q", m.table)
	}
	return m.table, nil
}

func (m *Migrator) rebind(q string) string {
	d := m.driver
	if d != "postgres" && d != "pgx" && d != "postgresql" {
		return q
	}
	var b strings.Builder
	b.Grow(len(q) + 8)
	n := 1
	for i := 0; i < len(q); i++ {
		if q[i] == '?' {
			b.WriteString(fmt.Sprintf("$%d", n))
			n++
			continue
		}
		b.WriteByte(q[i])
	}
	return b.String()
}

func (m *Migrator) ensureTable(ctx context.Context) error {
	table, err := m.safeTable()
	if err != nil {
		return err
	}
	// Portable schema (works on SQLite/Postgres/MySQL-compatible basics).
	_, err = m.db.ExecContext(ctx, fmt.Sprintf(`CREATE TABLE IF NOT EXISTS %s (name VARCHAR(255) PRIMARY KEY, applied_at TIMESTAMP NOT NULL)`, table))
	return err
}

func (m *Migrator) applied(ctx context.Context) (map[string]bool, error) {
	table, err := m.safeTable()
	if err != nil {
		return nil, err
	}
	rows, err := m.db.QueryContext(ctx, fmt.Sprintf(`SELECT name FROM %s`, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	out := map[string]bool{}
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out[name] = true
	}
	return out, rows.Err()
}

// Up runs pending migrations.
func (m *Migrator) Up(ctx context.Context) error {
	if err := m.ensureTable(ctx); err != nil {
		return err
	}
	table, err := m.safeTable()
	if err != nil {
		return err
	}
	applied, err := m.applied(ctx)
	if err != nil {
		return err
	}
	sorted := append([]Migration{}, m.migrations...)
	sort.Slice(sorted, func(i, j int) bool { return sorted[i].Name() < sorted[j].Name() })
	for _, mig := range sorted {
		if applied[mig.Name()] {
			continue
		}
		if err := mig.Up(ctx, m.db); err != nil {
			return fmt.Errorf("migrate up %s: %w", mig.Name(), err)
		}
		q := fmt.Sprintf(`INSERT INTO %s (name, applied_at) VALUES (?, ?)`, table)
		q = m.rebind(q)
		if _, err := m.db.ExecContext(ctx, q, mig.Name(), time.Now().UTC()); err != nil {
			return err
		}
	}
	return nil
}

// Down rolls back the last migration.
func (m *Migrator) Down(ctx context.Context) error {
	if err := m.ensureTable(ctx); err != nil {
		return err
	}
	table, err := m.safeTable()
	if err != nil {
		return err
	}
	row := m.db.QueryRowContext(ctx, fmt.Sprintf(`SELECT name FROM %s ORDER BY applied_at DESC, name DESC LIMIT 1`, table))
	var name string
	if err := row.Scan(&name); err != nil {
		if err == sql.ErrNoRows {
			return nil
		}
		return err
	}
	for _, mig := range m.migrations {
		if mig.Name() == name {
			if err := mig.Down(ctx, m.db); err != nil {
				return fmt.Errorf("migrate down %s: %w", name, err)
			}
			q := fmt.Sprintf(`DELETE FROM %s WHERE name = ?`, table)
			q = m.rebind(q)
			_, err := m.db.ExecContext(ctx, q, name)
			return err
		}
	}
	return fmt.Errorf("migration %q not found in registry", name)
}

// Status returns applied migration names.
func (m *Migrator) Status(ctx context.Context) ([]string, error) {
	if err := m.ensureTable(ctx); err != nil {
		return nil, err
	}
	table, err := m.safeTable()
	if err != nil {
		return nil, err
	}
	rows, err := m.db.QueryContext(ctx, fmt.Sprintf(`SELECT name FROM %s ORDER BY applied_at ASC, name ASC`, table))
	if err != nil {
		return nil, err
	}
	defer rows.Close()
	var out []string
	for rows.Next() {
		var name string
		if err := rows.Scan(&name); err != nil {
			return nil, err
		}
		out = append(out, name)
	}
	return out, rows.Err()
}
