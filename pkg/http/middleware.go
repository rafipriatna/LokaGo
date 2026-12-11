package http

import (
	"crypto/rand"
	"encoding/hex"
	"fmt"
	"net/http"
	"runtime/debug"
	"strings"
	"time"

	"github.com/lokago/lokago/pkg/logging"
	apperrors "github.com/lokago/lokago/pkg/support/errors"
)

func Logger() Middleware {
	// Minimal structured logger fallback (stdout). Prefer LoggerWith in production wiring.
	l := logging.New(logging.Config{Level: "info", Format: "text"})
	return LoggerWith(l)
}

func Recover() Middleware { return RecoverWith(nil) }

// RecoverWith logs panics (including stack) and returns a safe 500 error to clients.
func RecoverWith(log logging.Logger) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) (err error) {
			defer func() {
				if rec := recover(); rec != nil {
					stack := string(debug.Stack())
					if log != nil {
						log.Error("panic recovered", "panic", fmt.Sprint(rec), "path", c.Path(), "method", c.Method(), "request_id", c.RequestID(), "stack", stack)
					}
					_ = stack // logged above when logger is configured
					err = apperrors.Internal("internal server error", fmt.Errorf("panic: %v", rec))
				}
			}()
			return next(c)
		}
	}
}

func CORS(allowOrigin string) Middleware {
	// Empty means CORS disabled (safe default). Use explicit origins in config.
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			origin := c.Header("Origin")
			if allowOrigin == "" || origin == "" {
				return next(c)
			}
			allowed := allowOrigin == "*" || allowOrigin == origin
			if !allowed {
				// Support comma-separated allowlist.
				for _, o := range strings.Split(allowOrigin, ",") {
					if strings.TrimSpace(o) == origin {
						allowed = true
						break
					}
				}
			}
			if allowed {
				h := c.Writer.Header()
				if allowOrigin == "*" {
					h.Set("Access-Control-Allow-Origin", "*")
				} else {
					h.Set("Access-Control-Allow-Origin", origin)
					h.Set("Vary", "Origin")
				}
				h.Set("Access-Control-Allow-Methods", "GET,POST,PUT,PATCH,DELETE,OPTIONS")
				h.Set("Access-Control-Allow-Headers", "Content-Type, Authorization, Accept, X-Request-ID, X-CSRF-Token")
				h.Set("Access-Control-Max-Age", "600")
			}
			if c.Method() == http.MethodOptions && allowed {
				return c.NoContent(http.StatusNoContent)
			}
			return next(c)
		}
	}
}

func RequestID() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			id := c.Header("X-Request-ID")
			if id == "" {
				id = newRequestID()
			}
			c.Set(RequestIDKey, id)
			c.Writer.Header().Set("X-Request-ID", id)
			return next(c)
		}
	}
}

func newRequestID() string {
	var b [16]byte
	if _, err := rand.Read(b[:]); err != nil {
		return fmt.Sprintf("%d", time.Now().UnixNano())
	}
	return hex.EncodeToString(b[:])
}
