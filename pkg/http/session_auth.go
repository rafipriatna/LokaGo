package http

import (
	"net/http"
	"time"

	"github.com/lokago/lokago/pkg/auth/session"
	apperrors "github.com/lokago/lokago/pkg/support/errors"
)

const ContextSessionKey = "auth.session"

// SessionAuth loads a session from cookie and stores it in context.
// It does not reject anonymous requests; use RequireSession for protection.
func SessionAuth(store session.Store) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if store == nil {
				return next(c)
			}
			raw, err := c.GetCookie(SessionCookieName)
			if err != nil || raw == "" {
				return next(c)
			}
			sess, err := store.Resolve(raw)
			if err != nil {
				// Clear invalid/expired cookies to avoid sticky bad state.
				c.SetCookie(SessionCookieName, "", -1, true)
				return next(c)
			}
			c.Set(ContextSessionKey, sess)
			return next(c)
		}
	}
}

// RequireSession rejects unauthenticated requests.
func RequireSession() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			_, ok := SessionFromContext(c)
			if !ok {
				return apperrors.Unauthorized("authentication required")
			}
			return next(c)
		}
	}
}

func SessionFromContext(c *Context) (session.Session, bool) {
	v, ok := c.Get(ContextSessionKey)
	if !ok {
		return session.Session{}, false
	}
	s, ok := v.(session.Session)
	return s, ok
}

// LoginSession creates a server-side session and sets cookie.
func LoginSession(c *Context, store session.Store, userID string, ttl time.Duration) (session.Session, error) {
	if store == nil {
		return session.Session{}, apperrors.Internal("session store not configured", nil)
	}
	raw, sess, err := store.Create(userID, c.ClientIP(), c.Header("User-Agent"), ttl)
	if err != nil {
		return session.Session{}, apperrors.Internal("failed to create session", err)
	}
	c.SetCookie(SessionCookieName, raw, int(ttl.Seconds()), true)
	c.Set(ContextSessionKey, sess)
	return sess, nil
}

// LogoutSession revokes current session and clears cookie.
func LogoutSession(c *Context, store session.Store) error {
	if raw, err := c.GetCookie(SessionCookieName); err == nil && raw != "" && store != nil {
		_ = store.Revoke(raw)
	}
	c.SetCookie(SessionCookieName, "", -1, true)
	return c.NoContent(http.StatusNoContent)
}
