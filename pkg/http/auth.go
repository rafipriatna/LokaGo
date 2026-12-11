package http

import (
	"strings"

	"github.com/lokago/lokago/pkg/auth"
	apperrors "github.com/lokago/lokago/pkg/support/errors"
)

const ContextUserKey = "auth.user"

// AuthBearer validates a Bearer JWT and stores claims in context.
func AuthBearer(secret []byte) Middleware {
	return AuthBearerWithOptions(secret, auth.ParseOptions{})
}

// AuthBearerWithOptions validates a Bearer JWT with claim policy options.
func AuthBearerWithOptions(secret []byte, opts auth.ParseOptions) Middleware {
	return AuthBearerWithSecrets(secret, nil, "", opts)
}

// AuthBearerWithSecrets validates a Bearer JWT using either a single secret or a key set.
// If secrets map is provided, key id ("kid") is used for rotation.
func AuthBearerWithSecrets(secret []byte, secrets map[string][]byte, defaultKeyID string, opts auth.ParseOptions) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if len(secret) == 0 && len(secrets) == 0 {
				return apperrors.Unauthorized("authentication is not configured")
			}
			h := c.Header("Authorization")
			if h == "" || !strings.HasPrefix(h, "Bearer ") {
				return apperrors.Unauthorized("missing bearer token")
			}
			token := strings.TrimSpace(strings.TrimPrefix(h, "Bearer "))
			if len(secrets) > 0 {
				opts.Secrets = secrets
				opts.DefaultKeyID = defaultKeyID
			}
			claims, err := auth.ParseJWTWithOptions(token, secret, opts)
			if err != nil {
				if err == auth.ErrExpiredToken {
					return apperrors.Unauthorized("token expired")
				}
				return apperrors.Unauthorized("invalid token")
			}
			c.Set(ContextUserKey, claims)
			return next(c)
		}
	}
}

// Claims returns auth claims from context.
func Claims(c *Context) (*auth.Claims, bool) {
	v, ok := c.Get(ContextUserKey)
	if !ok {
		return nil, false
	}
	claims, ok := v.(*auth.Claims)
	return claims, ok
}

// RequirePermission enforces RBAC permission for the authenticated subject.
// It expects AuthBearer to run before it.
func RequirePermission(gate auth.Gate, permission string) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			claims, ok := Claims(c)
			if !ok || claims.Subject == "" {
				return apperrors.Unauthorized("authentication required")
			}
			if gate == nil || !gate.Allows(claims.Subject, permission, nil) {
				return apperrors.Forbidden("forbidden")
			}
			return next(c)
		}
	}
}
