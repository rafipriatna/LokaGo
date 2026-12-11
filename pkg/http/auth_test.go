package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lokago/lokago/pkg/auth"
)

func TestAuthBearer(t *testing.T) {
	secret := []byte("secret")
	r := NewRouter()
	r.Get("/me", func(c *Context) error {
		claims, _ := Claims(c)
		return c.JSON(200, map[string]any{"sub": claims.Subject})
	}).Name("me")
	// wrap with middleware via group
	r2 := NewRouter()
	r2.Use(AuthBearer(secret))
	r2.Get("/me", func(c *Context) error {
		claims, _ := Claims(c)
		return c.JSON(200, map[string]any{"sub": claims.Subject})
	})

	// missing token
	w := httptest.NewRecorder()
	r2.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/me", nil))
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}

	// valid token
	tok, err := auth.SignJWT(auth.NewClaims("u1", time.Hour), secret)
	if err != nil {
		t.Fatal(err)
	}
	req := httptest.NewRequest(http.MethodGet, "/me", nil)
	req.Header.Set("Authorization", "Bearer "+tok)
	w2 := httptest.NewRecorder()
	r2.ServeHTTP(w2, req)
	if w2.Code != 200 {
		t.Fatalf("status=%d body=%s", w2.Code, w2.Body.String())
	}
}
