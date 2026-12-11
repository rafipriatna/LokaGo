package http

import (
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
)

func TestJSONSuccessEnvelope(t *testing.T) {
	r := NewRouter()
	r.Get("/ok", func(c *Context) error {
		return c.JSONOK(map[string]any{"hello": "world"})
	})
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/ok", nil))
	if w.Code != 200 {
		t.Fatalf("status=%d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{`"success":true`, `"data":{"hello":"world"}`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}

func TestJSONFailEnvelope(t *testing.T) {
	r := NewRouter()
	r.Get("/bad", func(c *Context) error { return c.JSONFail(http.StatusBadRequest, "bad_request", "bad input", nil) })
	w := httptest.NewRecorder()
	r.ServeHTTP(w, httptest.NewRequest(http.MethodGet, "/bad", nil))
	if w.Code != 400 {
		t.Fatalf("status=%d", w.Code)
	}
	body := w.Body.String()
	for _, want := range []string{`"success":false`, `"code":"bad_request"`, `"message":"bad input"`} {
		if !strings.Contains(body, want) {
			t.Fatalf("missing %s in %s", want, body)
		}
	}
}
