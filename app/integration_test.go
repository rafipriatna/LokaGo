package app_test

import (
	"net/http"
	"net/http/httptest"
	"os"
	"path/filepath"
	"testing"

	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/app/providers"
	"github.com/lokago/lokago/modules/example"
	_ "modernc.org/sqlite"
)

func TestExampleModuleAndHealthWithSQLiteBoot(t *testing.T) {
	dir := t.TempDir()
	dbPath := filepath.ToSlash(filepath.Join(dir, "test.db"))
	cfg := []byte(`app:
  name: test
  env: test
  log_level: error
  log_format: text
http:
  max_body_bytes: 1048576
  request_timeout_seconds: 5
  rate_limit: 100
  rate_window_seconds: 60
  trusted_proxies: []
auth:
  enabled: false
db:
  enabled: true
  driver: sqlite
  dsn: "` + dbPath + `"
  auto_migrate: false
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
	if err := a.Boot(); err != nil {
		t.Fatal(err)
	}

	req := httptest.NewRequest(http.MethodGet, "/api/example", nil)
	w := httptest.NewRecorder()
	a.Router().ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("example status=%d body=%s", w.Code, w.Body.String())
	}
	if !bytesContains(w.Body.Bytes(), "public example module is active") || !bytesContains(w.Body.Bytes(), "\"success\":true") {
		t.Fatalf("unexpected body: %s", w.Body.String())
	}

	// created example
	reqCreated := httptest.NewRequest(http.MethodPost, "/api/example", nil)
	wCreated := httptest.NewRecorder()
	a.Router().ServeHTTP(wCreated, reqCreated)
	if wCreated.Code != 201 || !bytesContains(wCreated.Body.Bytes(), "resource created (example)") {
		t.Fatalf("created status=%d body=%s", wCreated.Code, wCreated.Body.String())
	}

	// fail example
	reqFail := httptest.NewRequest(http.MethodGet, "/api/example/fail", nil)
	wFail := httptest.NewRecorder()
	a.Router().ServeHTTP(wFail, reqFail)
	if wFail.Code != 400 || !bytesContains(wFail.Body.Bytes(), "\"code\":\"bad_request\"") {
		t.Fatalf("fail status=%d body=%s", wFail.Code, wFail.Body.String())
	}

	req2 := httptest.NewRequest(http.MethodGet, "/health", nil)
	w2 := httptest.NewRecorder()
	a.Router().ServeHTTP(w2, req2)
	if w2.Code != 200 {
		t.Fatalf("health status=%d body=%s", w2.Code, w2.Body.String())
	}
}

func bytesContains(b []byte, s string) bool {
	return len(s) == 0 || (len(b) >= len(s) && (string(b) == s || (func() bool { return bytesIndex(string(b), s) >= 0 })()))
}
func bytesIndex(s, sub string) int {
	for i := 0; i+len(sub) <= len(s); i++ {
		if s[i:i+len(sub)] == sub {
			return i
		}
	}
	return -1
}
