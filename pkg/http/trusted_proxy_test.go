package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestClientIPTrustsOnlyConfiguredProxy(t *testing.T) {
	r := NewRouter()
	r.Use(TrustedProxies([]string{"10.0.0.1"}))
	r.Get("/", func(c *Context) error { return c.String(200, c.ClientIP()) })

	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "10.0.0.1:1234"
	req.Header.Set("X-Forwarded-For", "203.0.113.9")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Body.String() != "203.0.113.9" {
		t.Fatalf("got %q", w.Body.String())
	}

	// Untrusted peer: ignore forwarded header.
	req2 := httptest.NewRequest(http.MethodGet, "/", nil)
	req2.RemoteAddr = "198.51.100.2:1234"
	req2.Header.Set("X-Forwarded-For", "203.0.113.9")
	w2 := httptest.NewRecorder()
	r.ServeHTTP(w2, req2)
	if w2.Body.String() != "198.51.100.2" {
		t.Fatalf("got %q", w2.Body.String())
	}
}
