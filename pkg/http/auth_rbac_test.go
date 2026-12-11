package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lokago/lokago/pkg/auth"
)

func TestRequirePermission(t *testing.T) {
	secret := []byte("secret")
	gate := auth.NewRBAC()
	gate.GrantPermission("admin", "users.read")
	gate.AssignRole("u1", "admin")

	r := NewRouter()
	r.Use(AuthBearer(secret))
	r.Use(RequirePermission(gate, "users.read"))
	r.Get("/ok", func(c *Context) error { return c.String(200, "ok") })

	tok, err := auth.SignJWT(auth.NewClaims("u1", time.Hour), secret)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	// forbidden
	gate2 := auth.NewRBAC()
	r2 := NewRouter()
	r2.Use(AuthBearer(secret))
	r2.Use(RequirePermission(gate2, "users.read"))
	r2.Get("/ok", func(c *Context) error { return c.String(200, "ok") })
	req2 := httptest.NewRequest(http.MethodGet, "/ok", nil)
	req2.Header.Set("Authorization", "Bearer "+tok)
	w2 := httptest.NewRecorder()
	r2.ServeHTTP(w2, req2)
	if w2.Code != http.StatusForbidden {
		t.Fatalf("status=%d body=%s", w2.Code, w2.Body.String())
	}
}
