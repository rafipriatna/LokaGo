package database

import (
	"context"
	"database/sql"
	"fmt"
	"reflect"
	"sort"
	"strings"
	"time"
)

// Model provides ORM-style operations for a model type.
type Model[T any] struct {
	db          *DB
	tx          *sql.Tx
	table       string
	builder     *Builder
	err         error
	withTrashed bool
	onlyTrashed bool
	softDeletes bool
}

func DBModel[T any](db *DB) *Model[T] {
	m := &Model[T]{db: db}
	m.table = tableName[T]()
	m.builder = db.Table(m.table)
	m.softDeletes = hasField[T]("DeletedAt")
	return m
}

func (m *Model[T]) Tx(tx *sql.Tx) *Model[T] { m.tx = tx; return m }

func (m *Model[T]) Table(name string) *Model[T] {
	if _, err := safeIdent(name); err != nil {
		m.err = err
		return m
	}
	m.table = name
	m.builder = dbTable(m.db, name)
	return m
}

func dbTable(db *DB, name string) *Builder { return db.Table(name) }

func (m *Model[T]) scopedBuilder() *Builder {
	b := m.builder.Clone()
	if m.tx != nil {
		b.Tx(m.tx)
	}
	if m.softDeletes && !m.withTrashed {
		if m.onlyTrashed {
			b.WhereNotNull("deleted_at")
		} else {
			b.WhereNull("deleted_at")
		}
	}
	return b
}

func (m *Model[T]) WithTrashed() *Model[T] { m.withTrashed = true; m.onlyTrashed = false; return m }
func (m *Model[T]) OnlyTrashed() *Model[T] { m.onlyTrashed = true; m.withTrashed = false; return m }

// Query exposes the underlying builder for advanced cases.
func (m *Model[T]) Query() *Builder { return m.scopedBuilder() }

func (m *Model[T]) FirstOrFail(ctx context.Context) (*T, error) {
	v, err := m.First(ctx)
	if err != nil {
		return nil, err
	}
	return v, nil
}

func (m *Model[T]) Update(ctx context.Context, data map[string]any) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	b := m.scopedBuilder()
	if _, ok := data["updated_at"]; !ok && hasField[T]("UpdatedAt") {
		data["updated_at"] = time.Now().UTC()
	}
	return b.Update(ctx, data)
}

func (m *Model[T]) Delete(ctx context.Context) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	b := m.scopedBuilder()
	if m.softDeletes && !m.withTrashed {
		return b.Update(ctx, map[string]any{"deleted_at": time.Now().UTC(), "updated_at": time.Now().UTC()})
	}
	return b.Delete(ctx)
}

func (m *Model[T]) ForceDelete(ctx context.Context) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	return m.scopedBuilder().Delete(ctx)
}

func (m *Model[T]) Restore(ctx context.Context) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	b := m.builder.Clone()
	b.WhereNotNull("deleted_at")
	return b.Update(ctx, map[string]any{"deleted_at": nil, "updated_at": time.Now().UTC()})
}

func (m *Model[T]) Where(column string, value any) *Model[T] {
	m.builder.Where(column, value)
	return m
}
func (m *Model[T]) WhereOp(column string, op string, value any) *Model[T] {
	m.builder.WhereOp(column, op, value)
	return m
}
func (m *Model[T]) WhereIn(column string, values []any) *Model[T] {
	m.builder.WhereIn(column, values)
	return m
}
func (m *Model[T]) WhereNull(column string) *Model[T]    { m.builder.WhereNull(column); return m }
func (m *Model[T]) WhereNotNull(column string) *Model[T] { m.builder.WhereNotNull(column); return m }
func (m *Model[T]) OrderBy(column string, dir string) *Model[T] {
	m.builder.OrderBy(column, dir)
	return m
}
func (m *Model[T]) Limit(n int) *Model[T]           { m.builder.Limit(n); return m }
func (m *Model[T]) Offset(n int) *Model[T]          { m.builder.Offset(n); return m }
func (m *Model[T]) Select(cols ...string) *Model[T] { m.builder.Select(cols...); return m }

func (m *Model[T]) Get(ctx context.Context) ([]T, error) {
	if m.err != nil {
		return nil, m.err
	}
	rows, err := m.scopedBuilder().Get(ctx)
	if err != nil {
		return nil, err
	}
	out := make([]T, 0, len(rows))
	for _, row := range rows {
		var item T
		if err := scanMapIntoStruct(row, &item); err != nil {
			return nil, err
		}
		out = append(out, item)
	}
	return out, nil
}

func (m *Model[T]) First(ctx context.Context) (*T, error) {
	b := m.scopedBuilder()
	b.Limit(1)
	rows, err := b.Get(ctx)
	if err != nil {
		return nil, err
	}
	if len(rows) == 0 {
		return nil, sql.ErrNoRows
	}
	var item T
	if err := scanMapIntoStruct(rows[0], &item); err != nil {
		return nil, err
	}
	return &item, nil
}

func (m *Model[T]) Find(ctx context.Context, id any) (*T, error) {
	return m.Where("id", id).First(ctx)
}

func (m *Model[T]) Count(ctx context.Context) (int64, error) {
	if m.err != nil {
		return 0, m.err
	}
	b := m.scopedBuilder()
	b.columns = []string{"COUNT(*) as count"}
	b.orders = nil
	b.limit = 0
	b.offset = 0
	rows, err := b.Get(ctx)
	if err != nil {
		return 0, err
	}
	if len(rows) == 0 {
		return 0, nil
	}
	v := rows[0]["count"]
	switch n := v.(type) {
	case int64:
		return n, nil
	case int:
		return int64(n), nil
	case float64:
		return int64(n), nil
	case string:
		var i int64
		fmt.Sscanf(n, "%d", &i)
		return i, nil
	default:
		return 0, nil
	}
}

type Page[T any] struct {
	Items      []T   `json:"items"`
	Total      int64 `json:"total"`
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	TotalPages int   `json:"total_pages"`
}

func (m *Model[T]) Paginate(ctx context.Context, page, perPage int) (*Page[T], error) {
	if page <= 0 {
		page = 1
	}
	if perPage <= 0 {
		perPage = 20
	}
	if perPage > 100 {
		perPage = 100
	}
	total, err := m.Count(ctx)
	if err != nil {
		return nil, err
	}
	b := m.scopedBuilder()
	b.Limit(perPage).Offset((page - 1) * perPage)
	rows, err := b.Get(ctx)
	if err != nil {
		return nil, err
	}
	items := make([]T, 0, len(rows))
	for _, row := range rows {
		var item T
		if err := scanMapIntoStruct(row, &item); err != nil {
			return nil, err
		}
		items = append(items, item)
	}
	totalPages := int((total + int64(perPage) - 1) / int64(perPage))
	return &Page[T]{Items: items, Total: total, Page: page, PerPage: perPage, TotalPages: totalPages}, nil
}

func (m *Model[T]) Create(ctx context.Context, value *T) error {
	if m.err != nil {
		return m.err
	}
	now := time.Now().UTC()
	setIfField(value, "CreatedAt", now)
	setIfField(value, "UpdatedAt", now)
	data, err := structToMap(value, true)
	if err != nil {
		return err
	}
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	cols := make([]string, 0, len(keys))
	placeholders := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys))
	for _, k := range keys {
		c, err := safeIdent(k)
		if err != nil {
			return err
		}
		cols = append(cols, c)
		placeholders = append(placeholders, "?")
		args = append(args, data[k])
	}
	q := fmt.Sprintf("INSERT INTO %s (%s) VALUES (%s)", m.table, strings.Join(cols, ", "), strings.Join(placeholders, ", "))
	q = rebindPlaceholders(m.db, q)

	// Postgres drivers generally require RETURNING for ID.
	if m.db != nil && (m.db.Driver == "postgres" || m.db.Driver == "pgx" || m.db.Driver == "postgresql") {
		q += " RETURNING id"
		var id int64
		var row *sql.Row
		if m.tx != nil {
			row = m.tx.QueryRowContext(ctx, q, args...)
		} else {
			row = m.db.QueryRow(ctx, q, args...)
		}
		if err := row.Scan(&id); err != nil {
			return err
		}
		if id > 0 {
			setIfField(value, "ID", id)
			setIfField(value, "Id", id)
		}
		return nil
	}

	var res sql.Result
	if m.tx != nil {
		res, err = m.tx.ExecContext(ctx, q, args...)
	} else {
		res, err = m.db.Exec(ctx, q, args...)
	}
	if err != nil {
		return err
	}
	if id, err := res.LastInsertId(); err == nil && id > 0 {
		setIfField(value, "ID", id)
		setIfField(value, "Id", id)
	}
	return nil
}

func (m *Model[T]) Save(ctx context.Context, value *T) error {
	id := getIDValue(value)
	if id == nil || isZero(reflect.ValueOf(id)) {
		return m.Create(ctx, value)
	}
	setIfField(value, "UpdatedAt", time.Now().UTC())
	data, err := structToMap(value, false)
	if err != nil {
		return err
	}
	delete(data, "id")
	return m.UpdateByID(ctx, id, data)
}

func (m *Model[T]) UpdateByID(ctx context.Context, id any, data map[string]any) error {
	if m.err != nil {
		return m.err
	}
	if len(data) == 0 {
		return nil
	}
	if _, ok := data["updated_at"]; !ok && hasField[T]("UpdatedAt") {
		data["updated_at"] = time.Now().UTC()
	}
	keys := make([]string, 0, len(data))
	for k := range data {
		keys = append(keys, k)
	}
	sort.Strings(keys)
	sets := make([]string, 0, len(keys))
	args := make([]any, 0, len(keys)+1)
	for _, k := range keys {
		c, err := safeIdent(k)
		if err != nil {
			return err
		}
		sets = append(sets, fmt.Sprintf("%s = ?", c))
		args = append(args, data[k])
	}
	args = append(args, id)
	q := fmt.Sprintf("UPDATE %s SET %s WHERE id = ?", m.table, strings.Join(sets, ", "))
	q = rebindPlaceholders(m.db, q)
	var err error
	if m.tx != nil {
		_, err = m.tx.ExecContext(ctx, q, args...)
	} else {
		_, err = m.db.Exec(ctx, q, args...)
	}
	return err
}

func (m *Model[T]) DeleteByID(ctx context.Context, id any) error {
	if m.err != nil {
		return m.err
	}
	q := fmt.Sprintf("DELETE FROM %s WHERE id = ?", m.table)
	q = rebindPlaceholders(m.db, q)
	var err error
	if m.tx != nil {
		_, err = m.tx.ExecContext(ctx, q, id)
	} else {
		_, err = m.db.Exec(ctx, q, id)
	}
	return err
}

func (m *Model[T]) SoftDeleteByID(ctx context.Context, id any) error {
	return m.UpdateByID(ctx, id, map[string]any{"deleted_at": time.Now().UTC()})
}

func (m *Model[T]) RestoreByID(ctx context.Context, id any) error {
	return m.UpdateByID(ctx, id, map[string]any{"deleted_at": nil})
}
