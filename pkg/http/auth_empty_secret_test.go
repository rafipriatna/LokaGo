package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
)

func TestAuthBearerRejectsEmptySecret(t *testing.T) {
	r := NewRouter()
	r.Use(AuthBearer(nil))
	r.Get("/x", func(c *Context) error { return c.String(200, "ok") })
	req := httptest.NewRequest(http.MethodGet, "/x", nil)
	req.Header.Set("Authorization", "Bearer something")
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("status=%d body=%s", w.Code, w.Body.String())
	}
}
