package config

import (
	"os"
	"path/filepath"
	"testing"
)

func TestLoadAndGet(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.yaml"), []byte("name: lokago\nenv: test\nport: 8080\ndebug: true\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := Get[string](cfg, "app.name"); got != "lokago" {
		t.Fatalf("name=%q", got)
	}
	if got := Get[int](cfg, "app.port"); got != 8080 {
		t.Fatalf("port=%d", got)
	}
	if got := Get[bool](cfg, "app.debug"); !got {
		t.Fatalf("debug=%v", got)
	}
}

func TestEnvOverride(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "app.yaml"), []byte("name: lokago\n"), 0o644); err != nil {
		t.Fatal(err)
	}
	t.Setenv("APP_NAME", "from-env")
	cfg, err := Load(dir)
	if err != nil {
		t.Fatal(err)
	}
	if got := Get[string](cfg, "app.name"); got != "from-env" {
		t.Fatalf("name=%q", got)
	}
}

func TestSetAndLookup(t *testing.T) {
	cfg := New()
	cfg.Set("db.host", "localhost")
	v, ok := Lookup[string](cfg, "db.host")
	if !ok || v != "localhost" {
		t.Fatalf("got %q ok=%v", v, ok)
	}
}
