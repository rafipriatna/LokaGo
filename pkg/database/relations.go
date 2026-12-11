package database

import (
	"context"
	"fmt"
	"reflect"
	"strings"
)

// LoadHasMany loads a has-many relation for parent structs.
// parents must be a slice pointer-like element list; setter is called per parent.
func LoadHasMany[P any, R any](ctx context.Context, db *DB, parents []P, localKey, foreignKey string, assign func(*P, []R)) error {
	if len(parents) == 0 {
		return nil
	}
	ids := make([]any, 0, len(parents))
	index := map[string][]int{}
	for i := range parents {
		id := fieldValueAny(&parents[i], localKey)
		if id == nil {
			continue
		}
		k := fmt.Sprint(id)
		index[k] = append(index[k], i)
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := DBModel[R](db).WhereIn(foreignKey, ids).Get(ctx)
	if err != nil {
		return err
	}
	grouped := map[string][]R{}
	for _, row := range rows {
		fk := fieldValueAny(&row, foreignKey)
		k := fmt.Sprint(fk)
		grouped[k] = append(grouped[k], row)
	}
	for i := range parents {
		id := fieldValueAny(&parents[i], localKey)
		k := fmt.Sprint(id)
		assign(&parents[i], grouped[k])
	}
	return nil
}

// LoadBelongsTo loads a belongs-to relation.
func LoadBelongsTo[P any, R any](ctx context.Context, db *DB, parents []P, foreignKey, ownerKey string, assign func(*P, *R)) error {
	if len(parents) == 0 {
		return nil
	}
	ids := []any{}
	seen := map[string]bool{}
	for i := range parents {
		id := fieldValueAny(&parents[i], foreignKey)
		if id == nil {
			continue
		}
		k := fmt.Sprint(id)
		if seen[k] {
			continue
		}
		seen[k] = true
		ids = append(ids, id)
	}
	if len(ids) == 0 {
		return nil
	}
	rows, err := DBModel[R](db).WhereIn(ownerKey, ids).Get(ctx)
	if err != nil {
		return err
	}
	byID := map[string]R{}
	for _, row := range rows {
		id := fieldValueAny(&row, ownerKey)
		byID[fmt.Sprint(id)] = row
	}
	for i := range parents {
		fk := fieldValueAny(&parents[i], foreignKey)
		k := fmt.Sprint(fk)
		if v, ok := byID[k]; ok {
			vv := v
			assign(&parents[i], &vv)
		}
	}
	return nil
}

func fieldValueAny(v any, name string) any {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil
	}
	// try exact field name
	f := rv.FieldByName(name)
	if f.IsValid() {
		return f.Interface()
	}
	// try common ID variants
	if name == "id" || name == "ID" {
		f = rv.FieldByName("ID")
		if f.IsValid() {
			return f.Interface()
		}
	}
	// try by db/json tag or snake mapping
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		sf := rt.Field(i)
		col := columnName(sf)
		if col == name || strings.EqualFold(sf.Name, name) {
			return rv.Field(i).Interface()
		}
	}
	return nil
}
