package config

import (
	"fmt"
	"os"
	"path/filepath"
	"strconv"
	"strings"
	"sync"

	"gopkg.in/yaml.v3"
)

// Config holds application configuration loaded from files and environment.
type Config struct {
	mu   sync.RWMutex
	data map[string]any
}

// New creates an empty Config.
func New() *Config {
	return &Config{data: map[string]any{}}
}

// Load reads YAML files from dir (e.g. app.yaml, db.yaml) and merges them.
// Environment variables override file values using upper snake case with dots replaced
// by underscores (e.g. app.name -> APP_NAME).
func Load(dir string) (*Config, error) {
	c := New()
	if dir == "" {
		return c, nil
	}
	entries, err := os.ReadDir(dir)
	if err != nil {
		if os.IsNotExist(err) {
			return c, nil
		}
		return nil, fmt.Errorf("config: read dir %s: %w", dir, err)
	}
	for _, e := range entries {
		if e.IsDir() {
			continue
		}
		name := e.Name()
		ext := filepath.Ext(name)
		if ext != ".yaml" && ext != ".yml" {
			continue
		}
		base := strings.TrimSuffix(name, ext)
		b, err := os.ReadFile(filepath.Join(dir, name))
		if err != nil {
			return nil, fmt.Errorf("config: read %s: %w", name, err)
		}
		var raw any
		if err := yaml.Unmarshal(b, &raw); err != nil {
			return nil, fmt.Errorf("config: parse %s: %w", name, err)
		}
		m, ok := normalize(raw).(map[string]any)
		if !ok {
			return nil, fmt.Errorf("config: %s must contain a mapping", name)
		}
		c.data[base] = merge(c.getMap(base), m)
	}
	return c, nil
}

func (c *Config) getMap(key string) map[string]any {
	v, ok := c.data[key]
	if !ok {
		return map[string]any{}
	}
	m, ok := v.(map[string]any)
	if !ok {
		return map[string]any{}
	}
	return m
}

func normalize(v any) any {
	switch t := v.(type) {
	case map[string]any:
		out := make(map[string]any, len(t))
		for k, vv := range t {
			out[k] = normalize(vv)
		}
		return out
	case map[any]any:
		out := make(map[string]any, len(t))
		for k, vv := range t {
			out[fmt.Sprint(k)] = normalize(vv)
		}
		return out
	case []any:
		out := make([]any, len(t))
		for i, vv := range t {
			out[i] = normalize(vv)
		}
		return out
	default:
		return v
	}
}

func merge(dst, src map[string]any) map[string]any {
	if dst == nil {
		dst = map[string]any{}
	}
	for k, sv := range src {
		if sm, ok := sv.(map[string]any); ok {
			if dm, ok := dst[k].(map[string]any); ok {
				dst[k] = merge(dm, sm)
				continue
			}
		}
		dst[k] = sv
	}
	return dst
}

// Set sets a value by dot path (e.g. "app.name").
func (c *Config) Set(path string, value any) {
	c.mu.Lock()
	defer c.mu.Unlock()
	parts := strings.Split(path, ".")
	if len(parts) == 0 {
		return
	}
	var cur map[string]any = c.data
	for _, p := range parts[:len(parts)-1] {
		next, ok := cur[p].(map[string]any)
		if !ok {
			next = map[string]any{}
			cur[p] = next
		}
		cur = next
	}
	cur[parts[len(parts)-1]] = value
}

// Get returns a typed config value by dot path. If missing or wrong type,
// it returns the zero value.
func Get[T any](c *Config, path string) T {
	v, _ := Lookup[T](c, path)
	return v
}

// Must returns a typed config value or panics if missing/wrong type.
func Must[T any](c *Config, path string) T {
	v, ok := Lookup[T](c, path)
	if !ok {
		panic(fmt.Sprintf("config: missing or invalid key %q", path))
	}
	return v
}

// Lookup returns a typed config value and whether it was found and convertible.
func Lookup[T any](c *Config, path string) (T, bool) {
	var zero T
	// Env override takes precedence: APP_NAME for app.name
	if env, okEnv := os.LookupEnv(envKey(path)); okEnv {
		converted, ok := convert[T](env)
		if ok {
			return converted, true
		}
	}
	c.mu.RLock()
	raw, ok := lookupRaw(c.data, path)
	// Backward/ergonomic fallback: allow "db.enabled" when config is nested under "app.db.enabled".
	if !ok && !strings.HasPrefix(path, "app.") {
		raw, ok = lookupRaw(c.data, "app."+path)
	}
	c.mu.RUnlock()
	if !ok {
		return zero, false
	}
	converted, ok := convert[T](raw)
	if !ok {
		return zero, false
	}
	return converted, true
}

func lookupRaw(data map[string]any, path string) (any, bool) {
	parts := strings.Split(path, ".")
	var cur any = data
	for _, p := range parts {
		m, ok := cur.(map[string]any)
		if !ok {
			return nil, false
		}
		cur, ok = m[p]
		if !ok {
			return nil, false
		}
	}
	return cur, true
}

func envKey(path string) string {
	return strings.ToUpper(strings.ReplaceAll(path, ".", "_"))
}

func convert[T any](v any) (T, bool) {
	var zero T
	// direct type
	if typed, ok := v.(T); ok {
		return typed, true
	}
	// handle common conversions via string/int/bool
	switch any(zero).(type) {
	case string:
		return any(fmt.Sprint(v)).(T), true
	case int:
		switch n := v.(type) {
		case int:
			return any(n).(T), true
		case int64:
			return any(int(n)).(T), true
		case float64:
			return any(int(n)).(T), true
		case string:
			i, err := strconv.Atoi(strings.TrimSpace(n))
			if err != nil {
				return zero, false
			}
			return any(i).(T), true
		}
	case int64:
		switch n := v.(type) {
		case int64:
			return any(n).(T), true
		case int:
			return any(int64(n)).(T), true
		case float64:
			return any(int64(n)).(T), true
		case string:
			i, err := strconv.ParseInt(strings.TrimSpace(n), 10, 64)
			if err != nil {
				return zero, false
			}
			return any(i).(T), true
		}
	case bool:
		switch b := v.(type) {
		case bool:
			return any(b).(T), true
		case string:
			parsed, err := strconv.ParseBool(strings.TrimSpace(b))
			if err != nil {
				return zero, false
			}
			return any(parsed).(T), true
		}
	case float64:
		switch n := v.(type) {
		case float64:
			return any(n).(T), true
		case int:
			return any(float64(n)).(T), true
		case string:
			f, err := strconv.ParseFloat(strings.TrimSpace(n), 64)
			if err != nil {
				return zero, false
			}
			return any(f).(T), true
		}
	case []string:
		switch s := v.(type) {
		case []string:
			return any(s).(T), true
		case []any:
			out := make([]string, 0, len(s))
			for _, it := range s {
				out = append(out, fmt.Sprint(it))
			}
			return any(out).(T), true
		}
	}
	return zero, false
}

// All returns a copy of the underlying data.
func (c *Config) All() map[string]any {
	c.mu.RLock()
	defer c.mu.RUnlock()
	return cloneMap(c.data)
}

func cloneMap(src map[string]any) map[string]any {
	out := make(map[string]any, len(src))
	for k, v := range src {
		if m, ok := v.(map[string]any); ok {
			out[k] = cloneMap(m)
			continue
		}
		out[k] = v
	}
	return out
}
