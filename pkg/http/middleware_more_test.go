package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

func TestCORSDisabledByDefault(t *testing.T) {
	r := NewRouter()
	r.Use(CORS(""))
	r.Get("/x", func(c *Context) error { return c.String(200, "ok") })
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Origin", "https://evil.example")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if got := w.Header().Get("Access-Control-Allow-Origin"); got != "" {
		t.Fatalf("expected no CORS header, got %q", got)
	}
}

func TestRateLimiter(t *testing.T) {
	rl := NewRateLimiter(2, time.Minute)
	r := NewRouter()
	r.Use(rl.Middleware())
	r.Get("/", func(c *Context) error { return c.String(200, "ok") })

	for i := 0; i < 2; i++ {
		w := httptest.NewRecorder()
		req := httptest.NewRequest(http.MethodGet, "/", nil)
		req.RemoteAddr = "1.2.3.4:1234"
		r.ServeHTTP(w, req)
		if w.Code != 200 {
			t.Fatalf("i=%d status=%d", i, w.Code)
		}
	}
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodGet, "/", nil)
	req.RemoteAddr = "1.2.3.4:1234"
	r.ServeHTTP(w, req)
	if w.Code != http.StatusTooManyRequests {
		t.Fatalf("status=%d", w.Code)
	}
}

func TestSecureHeaders(t *testing.T) {
	r := NewRouter()
	r.Use(SecureHeaders())
	r.Get("/", func(c *Context) error { return c.String(200, "ok") })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/", nil))
	if w.Header().Get("X-Frame-Options") != "DENY" {
		t.Fatalf("missing header")
	}
}

func TestBodyLimit(t *testing.T) {
	r := NewRouter()
	r.Use(BodyLimit(5))
	r.Post("/", func(c *Context) error {
		var v map[string]any
		if err := c.BindJSON(&v); err != nil {
			return c.JSON(400, map[string]any{"error": err.Error()})
		}
		return c.JSON(200, v)
	})
	w := httptest.NewRecorder()
	req := httptest.NewRequest(http.MethodPost, "/", strings.NewReader(`{"name":"toolong"}`))
	r.ServeHTTP(w, req)
	if w.Code != 400 {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}
