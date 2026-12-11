package app_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"
	"time"

	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/app/providers"
	"github.com/lokago/lokago/modules/example"
	"github.com/lokago/lokago/pkg/auth"
	lokagohttp "github.com/lokago/lokago/pkg/http"
)

func TestFrameworkAuthzOnExampleEndpoints(t *testing.T) {
	dir := t.TempDir()
	cfg := []byte(`app:
  name: test
  env: test
  log_level: error
  log_format: text
http:
  trusted_proxies: []
auth:
  enabled: true
  jwt_secret: "0123456789abcdef0123456789abcdef"
  issuer: "lokago"
  audience: "lokago-api"
  bootstrap_admin_subjects: "admin-1"
db:
  enabled: false
`)
	if err := os.WriteFile(filepath.Join(dir, "app.yaml"), cfg, 0o644); err != nil {
		t.Fatal(err)
	}
	a := app.New(app.WithConfig(dir), app.WithEnv(filepath.Join(dir, ".env")))
	a.MountHealth()
	a.RegisterProvider(providers.MiddlewareProvider{})
	a.RegisterProvider(providers.SecurityProvider{})
	a.RegisterProvider(providers.AppProvider{})
	if err := a.Register(example.Module{}); err != nil {
		t.Fatal(err)
	}
	// Protected example endpoint (framework middleware stack applies globally in real app; here we mount manually).
	a.Router().Group("/protected", func(r *lokagohttp.Router) {
		r.Use(lokagohttp.AuthBearerWithOptions([]byte("0123456789abcdef0123456789abcdef"), auth.ParseOptions{Issuer: "lokago", Audience: "lokago-api"}))
		r.Get("/", func(c *lokagohttp.Context) error { return c.String(200, "ok") })
	})
	if err := a.Boot(); err != nil {
		t.Fatal(err)
	}

	// 401 missing token
	req := httptest.NewRequest(http.MethodGet, "/protected", nil)
	w := httptest.NewRecorder()
	a.Router().ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d body=%s", w.Code, w.Body.String())
	}

	// 200 valid admin token
	claims := auth.NewClaims("admin-1", time.Hour)
	claims.Issuer = "lokago"
	claims.Extra = map[string]any{"aud": "lokago-api"}
	tok, err := auth.SignJWT(claims, []byte("0123456789abcdef0123456789abcdef"))
	if err != nil {
		t.Fatal(err)
	}
	req3 := httptest.NewRequest(http.MethodGet, "/protected", nil)
	req3.Header.Set("Authorization", "Bearer "+tok)
	w3 := httptest.NewRecorder()
	a.Router().ServeHTTP(w3, req3)
	if w3.Code != http.StatusOK {
		t.Fatalf("expected 200, got %d body=%s", w3.Code, w3.Body.String())
	}
}
