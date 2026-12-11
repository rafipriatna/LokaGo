package database

import (
	"context"
	"database/sql"
	"fmt"
	"regexp"
	"sort"
	"strings"
)

var identRE = regexp.MustCompile(`^[a-zA-Z_][a-zA-Z0-9_]*(\.[a-zA-Z_][a-zA-Z0-9_]*)?$`)

func safeIdent(name string) (string, error) {
	if !identRE.MatchString(name) {
		return "", fmt.Errorf("database: unsafe identifier %q", name)
	}
	return name, nil
}

// Builder is a small SQL query builder.
type Builder struct {
	db      *DB
	tx      *sql.Tx
	table   string
	columns []string
	wheres  []where
	orders  []string
	limit   int
	offset  int
	err     error
}

func (b *Builder) Clone() *Builder {
	nb := &Builder{db: b.db, tx: b.tx, table: b.table, limit: b.limit, offset: b.offset, err: b.err}
	nb.columns = append([]string{}, b.columns...)
	nb.wheres = append([]where{}, b.wheres...)
	nb.orders = append([]string{}, b.orders...)
	return nb
}

// Tx binds the builder to a transaction.
func (b *Builder) Tx(tx *sql.Tx) *Builder { b.tx = tx; return b }

func (b *Builder) execer() interface {
	ExecContext(context.Context, string, ...any) (sql.Result, error)
	QueryContext(context.Context, string, ...any) (*sql.Rows, error)
} {
	if b.tx != nil {
		return b.tx
	}
	return b.db.SQL
}

type where struct {
	expr string
	args []any
}

// Table starts a query builder for a table.
func (db *DB) Table(name string) *Builder {
	b := &Builder{db: db, table: name, columns: []string{"*"}}
	if _, err := safeIdent(name); err != nil {
		b.err = err
	}
	return b
}

func (b *Builder) Select(cols ...string) *Builder {
	if len(cols) > 0 {
		out := make([]string, 0, len(cols))
		for _, c := range cols {
			if c == "*" {
				out = append(out, c)
				continue
			}
			sc, err := safeIdent(c)
			if err != nil {
				b.err = err
				return b
			}
			out = append(out, sc)
		}
		b.columns = out
	}
	return b
}

func (b *Builder) Where(column string, value any) *Builder {
	return b.WhereOp(column, "=", value)
}

func (b *Builder) WhereOp(column string, op string, value any) *Builder {
	col, err := safeIdent(column)
	if err != nil {
		b.err = err
		return b
	}
	switch op {
	case "=", "!=", "<", "<=", ">", ">=", "LIKE", "like":
	default:
		b.err = fmt.Errorf("database: unsupported operator %q", op)
		return b
	}
	b.wheres = append(b.wheres, where{expr: fmt.Sprintf("%s %s ?", col, op), args: []any{value}})
	return b
}

func (b *Builder) WhereNull(column string) *Builder {
	col, err := safeIdent(column)
	if err != nil {
		b.err = err
		return b
	}
	b.wheres = append(b.wheres, where{expr: fmt.Sprintf("%s IS NULL", col)})
	return b
}

func (b *Builder) WhereNotNull(column string) *Builder {
	col, err := safeIdent(column)
	if err != nil {
		b.err = err
		return b
	}
	b.wheres = append(b.wheres, where{expr: fmt.Sprintf("%s IS NOT NULL", col)})
	return b
}

func (b *Builder) WhereIn(column string, values []any) *Builder {
	col, err := safeIdent(column)
	if err != nil {
		b.err = err
		return b
	}
	if len(values) == 0 {
		b.wheres = append(b.wheres, where{expr: "1 = 0"})
		return b
	}
	ph := make([]string, len(values))
	for i := range values {
		ph[i] = "?"
	}
	b.wheres = append(b.wheres, where{expr: fmt.Sprintf("%s IN (%s)", col, strings.Join(ph, ",")), args: values})
	return b
}

func (b *Builder) OrderBy(column string, dir string) *Builder {
	col, err := safeIdent(column)
	if err != nil {
		b.err = err
		return b
	}
	d := strings.ToUpper(strings.TrimSpace(dir))
	if d != "DESC" {
		d = "ASC"
	}
	b.orders = append(b.orders, fmt.Sprintf("%s %s", col, d))
	return b
}

func (b *Builder) Limit(n int) *Builder  { b.limit = n; return b }
func (b *Builder) Offset(n int) *Builder { b.offset = n; return b }

func (b *Builder) toSQL() (string, []any, error) {
	if b.err != nil {
		return "", nil, b.err
	}
	q := fmt.Sprintf("SELECT %s FROM %s", strings.Join(b.columns, ", "), b.table)
	var args []any
	if len(b.wheres) > 0 {
		parts := make([]string, 0, len(b.wheres))
		for _, w := range b.wheres {
			parts = append(parts, w.expr)
			args = append(args, w.args...)
		}
		q += " WHERE " + strings.Join(parts, " AND ")
	}
	if len(b.orders) > 0 {
		q += " ORDER BY " + strings.Join(b.orders, ", ")
	}
	if b.limit > 0 {
		q += fmt.Sprintf(" LIMIT %d", b.limit)
	}
	if b.offset > 0 {
		q += fmt.Sprintf(" OFFSET %d", b.offset)
	}
	q = rebindPlaceholders(b.db, q)
	return q, args, nil
}

func (b *Builder) Get(ctx context.Context) ([]map[string]any, error) {
	q, args, err := b.toSQL()
	if err != nil {
		return nil, err
	}
	rows, err := b.execer().QueryContext(ctx, q, args...)
	if err != nil {
		return nil, err
	}
	defer rows.Close()

	cols, err := rows.Columns()
	if err != nil {
		return nil, err
	}
	var out []map[string]any
	for rows.Next() {
		values := make([]any, len(cols))
		ptrs := make([]any, len(cols))
		for i := range values {
			ptrs[i] = &values[i]
		}
		if err := rows.Scan(ptrs...); err != nil {
			return nil, err
		}
		m := map[string]any{}
		for i, c := range cols {
			v := values[i]
			if bv, ok := v.([]byte); ok {
				m[c] = string(bv)
			} else {
				m[c] = v
			}
		}
		out = append(out, m)
	}
	return out, rows.Err()
}

func (b *Builder) First(ctx context.Context) (map[string]any, error) {
	b.limit = 1
	rows, err := b.Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, nil
	}
	return rows[0], nil
}

func (b *Builder) Insert(ctx context.Context, data map[string]any) error {
	if b.err != nil {
		return b.err
	}
	cols := make([]string, 0, len(data))
	for k := range data {
		cols = append(cols, k)
	}
	sort.Strings(cols)
	safeCols := make([]string, 0, len(cols))
	placeholders := make([]string, 0, len(cols))
	args := make([]any, 0, len(cols))
	for _, k := range cols {
		col, err := safeIdent(k)
		if err != nil {
			return err
		}
		safeCols = append(safeCols, col)
		placeholders = append(placeholders, "?")
		args = append(args, data[k])
	}
	q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", b.table, strings.Join(safeCols, ", "), strings.Join(placeholders, ", "))
	q = rebindPlaceholders(b.db, q)
	_, err := b.execer().ExecContext(ctx, q, args...)
	return err
}

func (b *Builder) Update(ctx context.Context, data map[string]any) (int64, error) {
	if b.err != nil {
		return 0, b.err
	}
	if len(data) == 0 {
		return 0, nil
	}
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sets := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys))
	for _, k := range keys {
		col, err := safeIdent(k)
		if err != nil {
			return 0, err
		}
		sets = append(sets, fmt.Sprintf("%s = ?", col))
		args = append(args, data[k])
	}
	q := fmt.Sprintf("UPDATE %s SET %s", b.table, strings.Join(sets, ", "))
	if len(b.wheres) > 0 {
		parts := []string{}
		for _, w := range b.wheres {
			parts = append(parts, w.expr)
			args = append(args, w.args...)
		}
		q += " WHERE " + strings.Join(parts, " AND ")
	}
	q = rebindPlaceholders(b.db, q)
	res, err := b.execer().ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func (b *Builder) Delete(ctx context.Context) (int64, error) {
	if b.err != nil {
		return 0, b.err
	}
	q := fmt.Sprintf("DELETE FROM %s", b.table)
	args := []any{}
	if len(b.wheres) > 0 {
		parts := []string{}
		for _, w := range b.wheres {
			parts = append(parts, w.expr)
			args = append(args, w.args...)
		}
		q += " WHERE " + strings.Join(parts, " AND ")
	}
	q = rebindPlaceholders(b.db, q)
	res, err := b.execer().ExecContext(ctx, q, args...)
	if err != nil {
		return 0, err
	}
	return res.RowsAffected()
}

func rebindPlaceholders(db *DB, q string) string {
	if db == nil || (db.Driver != "postgres" && db.Driver != "pgx" && db.Driver != "postgresql") {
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
