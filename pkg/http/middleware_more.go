package http

import (
	"net/http"
	"strings"
	"sync"
	"time"
)

// RateLimiter is a simple in-memory per-IP rate limiter.
// It is safe for concurrent use. Expired entries are cleaned opportunistically.
type RateLimiter struct {
	mu     sync.Mutex
	visits map[string]*visit
	limit  int
	window time.Duration
	now    func() time.Time
}

type visit struct {
	count int
	reset time.Time
}

func NewRateLimiter(limit int, window time.Duration) *RateLimiter {
	if limit <= 0 {
		limit = 60
	}
	if window <= 0 {
		window = time.Minute
	}
	return &RateLimiter{visits: map[string]*visit{}, limit: limit, window: window, now: time.Now}
}

func (rl *RateLimiter) allow(key string) (bool, time.Duration) {
	rl.mu.Lock()
	defer rl.mu.Unlock()
	now := rl.now()
	// opportunistic cleanup when map grows
	if len(rl.visits) > 10000 {
		for k, v := range rl.visits {
			if now.After(v.reset) {
				delete(rl.visits, k)
			}
		}
	}
	v, ok := rl.visits[key]
	if !ok || now.After(v.reset) {
		rl.visits[key] = &visit{count: 1, reset: now.Add(rl.window)}
		return true, 0
	}
	if v.count >= rl.limit {
		return false, time.Until(v.reset)
	}
	v.count++
	return true, 0
}

// Middleware returns a rate-limiting middleware.
func (rl *RateLimiter) Middleware() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			ok, retryAfter := rl.allow(c.ClientIP())
			if !ok {
				if retryAfter > 0 {
					c.Writer.Header().Set("Retry-After", fmtInt(int(retryAfter.Seconds())+1))
				}
				return c.JSON(http.StatusTooManyRequests, map[string]any{
					"error": map[string]any{"code": "rate_limited", "message": "too many requests"},
				})
			}
			return next(c)
		}
	}
}

func fmtInt(n int) string {
	if n < 0 {
		n = 0
	}
	// small itoa
	if n == 0 {
		return "0"
	}
	var buf [20]byte
	i := len(buf)
	for n > 0 {
		i--
		buf[i] = byte('0' + n%10)
		n /= 10
	}
	return string(buf[i:])
}

// SecureHeaders adds basic security headers.
func SecureHeaders() Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			h := c.Writer.Header()
			h.Set("X-Content-Type-Options", "nosniff")
			h.Set("X-Frame-Options", "DENY")
			h.Set("Referrer-Policy", "no-referrer")
			h.Set("X-XSS-Protection", "0")
			return next(c)
		}
	}
}

// BodyLimit limits request body size.
func BodyLimit(maxBytes int64) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if maxBytes > 0 && c.Request.Body != nil {
				c.Request.Body = http.MaxBytesReader(c.Writer, c.Request.Body, maxBytes)
			}
			return next(c)
		}
	}
}

// TrustedProxies stores trusted proxy CIDRs/IPs in context so ClientIP can
// safely use forwarded headers only when the peer is trusted.
func TrustedProxies(proxies []string) Middleware {
	clean := make([]string, 0, len(proxies))
	for _, p := range proxies {
		p = strings.TrimSpace(p)
		if p != "" {
			clean = append(clean, p)
		}
	}
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if len(clean) > 0 {
				c.Set("trusted_proxies", clean)
			}
			return next(c)
		}
	}
}
