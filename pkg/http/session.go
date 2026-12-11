package http

import (
	"crypto/hmac"
	"crypto/rand"
	"crypto/sha256"
	"encoding/base64"
	"encoding/hex"
	"net/http"
	"strings"
	"time"
)

const (
	SessionCookieName = "lokago_session"
	CSRFCookieName    = "lokago_csrf"
	CSRFHeaderName    = "X-CSRF-Token"
)

// SetCookie sets a secure cookie (Secure is enabled when request is TLS; for local dev it can be off).
func (c *Context) SetCookie(name, value string, maxAge int, httpOnly bool) {
	secure := c.Request.TLS != nil
	if !secure && c.isTrustedProxy(c.remoteIP()) {
		secure = strings.EqualFold(c.Header("X-Forwarded-Proto"), "https")
	}
	http.SetCookie(c.Writer, &http.Cookie{
		Name:     name,
		Value:    value,
		Path:     "/",
		MaxAge:   maxAge,
		HttpOnly: httpOnly,
		Secure:   secure,
		SameSite: http.SameSiteLaxMode,
	})
}

func (c *Context) GetCookie(name string) (string, error) {
	ck, err := c.Request.Cookie(name)
	if err != nil {
		return "", err
	}
	return ck.Value, nil
}

func (c *Context) ClearCookie(name string) {
	c.SetCookie(name, "", -1, true)
}

// CSRF issues a CSRF token cookie and validates it on unsafe methods.
func CSRF() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			token, _ := c.GetCookie(CSRFCookieName)
			if token == "" {
				token = randomToken(32)
				c.SetCookie(CSRFCookieName, token, int((12 * time.Hour).Seconds()), false)
			}
			switch c.Method() {
			case http.MethodGet, http.MethodHead, http.MethodOptions, http.MethodTrace:
				return next(c)
			default:
				header := c.Header(CSRFHeaderName)
				form := c.Request.Header.Get("X-XSRF-Token")
				if form != "" && header == "" {
					header = form
				}
				if header == "" || !secureCompare(header, token) {
					return c.JSONFail(http.StatusForbidden, "csrf_invalid", "invalid csrf token", nil)
				}
				return next(c)
			}
		}
	}
}

func randomToken(n int) string {
	b := make([]byte, n)
	if _, err := rand.Read(b); err != nil {
		return base64.RawURLEncoding.EncodeToString([]byte(time.Now().String()))
	}
	return hex.EncodeToString(b)
}

func secureCompare(a, b string) bool {
	ah := sha256.Sum256([]byte(a))
	bh := sha256.Sum256([]byte(b))
	return hmac.Equal(ah[:], bh[:])
}
