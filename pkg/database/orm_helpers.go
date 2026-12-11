package database

import (
	"fmt"
	"reflect"
	"strings"
	"time"
)

func tableName[T any]() string {
	var v T
	t := reflect.TypeOf(v)
	if t == nil {
		return "records"
	}
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	rv := reflect.New(t)
	if tn, ok := rv.Interface().(interface{ TableName() string }); ok {
		return tn.TableName()
	}
	name := t.Name()
	if name == "" {
		return "records"
	}
	return toSnake(pluralize(name))
}

func pluralize(s string) string {
	if strings.HasSuffix(s, "s") {
		return s + "es"
	}
	if strings.HasSuffix(s, "y") && len(s) > 1 {
		return s[:len(s)-1] + "ies"
	}
	return s + "s"
}

func toSnake(s string) string {
	var out []rune
	for i, r := range s {
		if i > 0 && r >= 'A' && r <= 'Z' {
			out = append(out, '_')
		}
		out = append(out, rune(strings.ToLower(string(r))[0]))
	}
	return string(out)
}

func structToMap(v any, skipZeroID bool) (map[string]any, error) {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil, fmt.Errorf("orm: expected struct, got %s", rv.Kind())
	}
	rt := rv.Type()
	out := map[string]any{}
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		col := columnName(f)
		if col == "-" {
			continue
		}
		fv := rv.Field(i)
		if skipZeroID && col == "id" && isZero(fv) {
			continue
		}
		out[col] = fv.Interface()
	}
	return out, nil
}

func columnName(f reflect.StructField) string {
	if tag := f.Tag.Get("db"); tag != "" {
		return strings.Split(tag, ",")[0]
	}
	if tag := f.Tag.Get("json"); tag != "" && tag != "-" {
		return strings.Split(tag, ",")[0]
	}
	return toSnake(f.Name)
}

func isZero(v reflect.Value) bool {
	if !v.IsValid() {
		return true
	}
	return reflect.DeepEqual(v.Interface(), reflect.Zero(v.Type()).Interface())
}

func scanMapIntoStruct(m map[string]any, dst any) error {
	rv := reflect.ValueOf(dst)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return fmt.Errorf("orm: dst must be pointer to struct")
	}
	rv = rv.Elem()
	rt := rv.Type()
	for i := 0; i < rt.NumField(); i++ {
		f := rt.Field(i)
		if !f.IsExported() {
			continue
		}
		col := columnName(f)
		val, ok := m[col]
		if !ok {
			val, ok = m[f.Name]
			if !ok {
				continue
			}
		}
		if val == nil {
			continue
		}
		fv := rv.Field(i)
		if !fv.CanSet() {
			continue
		}
		if err := setValue(fv, val); err != nil {
			continue
		}
	}
	return nil
}

func setValue(fv reflect.Value, val any) error {
	rv := reflect.ValueOf(val)
	if rv.IsValid() && rv.Type().AssignableTo(fv.Type()) {
		fv.Set(rv)
		return nil
	}
	switch fv.Kind() {
	case reflect.Int, reflect.Int64, reflect.Int32, reflect.Int16, reflect.Int8:
		switch n := val.(type) {
		case int64:
			fv.SetInt(n)
			return nil
		case int:
			fv.SetInt(int64(n))
			return nil
		case int32:
			fv.SetInt(int64(n))
			return nil
		case float64:
			fv.SetInt(int64(n))
			return nil
		}
	case reflect.Uint, reflect.Uint64, reflect.Uint32:
		switch n := val.(type) {
		case int64:
			fv.SetUint(uint64(n))
			return nil
		case float64:
			fv.SetUint(uint64(n))
			return nil
		}
	case reflect.String:
		fv.SetString(fmt.Sprint(val))
		return nil
	case reflect.Bool:
		if b, ok := val.(bool); ok {
			fv.SetBool(b)
			return nil
		}
	case reflect.Struct:
		if fv.Type() == reflect.TypeOf(time.Time{}) {
			switch t := val.(type) {
			case time.Time:
				fv.Set(reflect.ValueOf(t))
				return nil
			case string:
				for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05", "2006-01-02"} {
					parsed, err := time.Parse(layout, t)
					if err == nil {
						fv.Set(reflect.ValueOf(parsed))
						return nil
					}
				}
			}
		}
	case reflect.Pointer:
		// handle *time.Time
		if fv.Type().Elem() == reflect.TypeOf(time.Time{}) {
			switch t := val.(type) {
			case time.Time:
				fv.Set(reflect.ValueOf(&t))
				return nil
			case string:
				for _, layout := range []string{time.RFC3339Nano, time.RFC3339, "2006-01-02 15:04:05"} {
					parsed, err := time.Parse(layout, t)
					if err == nil {
						fv.Set(reflect.ValueOf(&parsed))
						return nil
					}
				}
			}
		}
	}
	if rv.IsValid() && rv.Type().ConvertibleTo(fv.Type()) {
		fv.Set(rv.Convert(fv.Type()))
		return nil
	}
	return fmt.Errorf("cannot set %s from %T", fv.Type(), val)
}

func setIfField(v any, field string, value any) {
	rv := reflect.ValueOf(v)
	if rv.Kind() != reflect.Pointer || rv.Elem().Kind() != reflect.Struct {
		return
	}
	rv = rv.Elem()
	f := rv.FieldByName(field)
	if !f.IsValid() || !f.CanSet() {
		return
	}
	rval := reflect.ValueOf(value)
	if !rval.IsValid() {
		return
	}
	if rval.Type().AssignableTo(f.Type()) {
		if field == "UpdatedAt" || isZero(f) {
			f.Set(rval)
		}
		return
	}
	if rval.Type().ConvertibleTo(f.Type()) {
		f.Set(rval.Convert(f.Type()))
	}
}

func getIDValue(v any) any {
	rv := reflect.ValueOf(v)
	if rv.Kind() == reflect.Pointer {
		rv = rv.Elem()
	}
	if rv.Kind() != reflect.Struct {
		return nil
	}
	f := rv.FieldByName("ID")
	if !f.IsValid() {
		f = rv.FieldByName("Id")
	}
	if !f.IsValid() {
		return nil
	}
	return f.Interface()
}

func hasField[T any](name string) bool {
	var v T
	t := reflect.TypeOf(v)
	if t.Kind() == reflect.Pointer {
		t = t.Elem()
	}
	if t.Kind() != reflect.Struct {
		return false
	}
	_, ok := t.FieldByName(name)
	return ok
}
