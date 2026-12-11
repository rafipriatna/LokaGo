package http

import (
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"github.com/lokago/lokago/pkg/auth/session"
)

func TestSessionAuthLoginFlow(t *testing.T) {
	store := session.NewMemoryStore()
	r := NewRouter()
	r.Group("/auth", func(ar *Router) {
		ar.Use(SessionAuth(store))
		ar.Use(CSRF())
		ar.Post("/login", func(c *Context) error {
			_, err := LoginSession(c, store, "admin-1", time.Hour)
			if err != nil {
				return err
			}
			return c.JSON(200, map[string]any{"ok": true})
		})
		ar.Group("", func(priv *Router) {
			priv.Use(RequireSession())
			priv.Get("/me", func(c *Context) error {
				s, _ := SessionFromContext(c)
				return c.JSON(200, map[string]any{"user_id": s.UserID})
			})
			priv.Post("/logout", func(c *Context) error { return LogoutSession(c, store) })
		})
	})

	// login should fail without CSRF
	req := httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	w := httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusForbidden {
		t.Fatalf("expected 403, got %d", w.Code)
	}

	// get csrf
	req = httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	w = httptest.NewRecorder()
	r.ServeHTTP(w, req)
	if w.Code != http.StatusUnauthorized {
		t.Fatalf("expected 401, got %d", w.Code)
	}
	// fetch csrf cookie by hitting a GET on a CSRF-protected group route
	r2 := NewRouter()
	r2.Group("/auth", func(ar *Router) {
		ar.Use(SessionAuth(store))
		ar.Use(CSRF())
		ar.Get("/csrf", func(c *Context) error {
			tkn, _ := c.GetCookie(CSRFCookieName)
			return c.JSON(200, map[string]any{"csrf": tkn})
		})
		ar.Post("/login", func(c *Context) error {
			_, err := LoginSession(c, store, "admin-1", time.Hour)
			if err != nil {
				return err
			}
			return c.JSON(200, map[string]any{"ok": true})
		})
		ar.Group("", func(priv *Router) {
			priv.Use(RequireSession())
			priv.Get("/me", func(c *Context) error {
				s, _ := SessionFromContext(c)
				return c.JSON(200, map[string]any{"user_id": s.UserID})
			})
		})
	})
	req = httptest.NewRequest(http.MethodGet, "/auth/csrf", nil)
	w = httptest.NewRecorder()
	r2.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("csrf status=%d", w.Code)
	}
	cookies := w.Result().Cookies()
	var csrf *http.Cookie
	for _, ck := range cookies {
		if ck.Name == CSRFCookieName {
			csrf = ck
		}
	}
	if csrf == nil {
		t.Fatal("missing csrf cookie")
	}

	// login with csrf
	req = httptest.NewRequest(http.MethodPost, "/auth/login", nil)
	req.AddCookie(csrf)
	req.Header.Set(CSRFHeaderName, csrf.Value)
	w = httptest.NewRecorder()
	r2.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("login status=%d body=%s", w.Code, w.Body.String())
	}
	var sessCookie *http.Cookie
	for _, ck := range w.Result().Cookies() {
		if ck.Name == SessionCookieName {
			sessCookie = ck
		}
	}
	if sessCookie == nil {
		t.Fatal("missing session cookie")
	}

	// me with session
	req = httptest.NewRequest(http.MethodGet, "/auth/me", nil)
	req.AddCookie(sessCookie)
	req.AddCookie(csrf)
	w = httptest.NewRecorder()
	r2.ServeHTTP(w, req)
	if w.Code != 200 {
		t.Fatalf("me status=%d body=%s", w.Code, w.Body.String())
	}
}
