package http

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"strings"
	"testing"
)

func TestRouterParamsAndGroup(t *testing.T) {
	r := NewRouter()
	r.Get("/hello", func(c *Context) error { return c.String(200, "ok") })
	api := r.Group("/api")
	api.Get("/users/{id}", func(c *Context) error {
		return c.JSON(200, map[string]any{"id": c.Param("id")})
	})

	req := httptest.NewRequest(http.MethodGet, "/api/users/42", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	got := w.Body.String()
	if !strings.Contains(got, "\"id\":\"42\"") {
		t.Fatalf("body=%q", got)
	}
}

func TestNotFound(t *testing.T) {
	r := NewRouter()
	req := httptest.NewRequest(http.MethodGet, "/missing", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 404 {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestStaticServesFile(t *testing.T) {
	dir := t.TempDir()
	if err := os.WriteFile(filepath.Join(dir, "hello.txt"), []byte("hello"), 0o644); err != nil {
		t.Fatal(err)
	}
	r := NewRouter()
	r.Static("/public", dir)
	req := httptest.NewRequest(http.MethodGet, "/public/hello.txt", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
	if w.Body.String() != "hello" {
		t.Fatalf("body=%q", w.Body.String())
	}
}
