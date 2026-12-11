package http

import (
	"context"
	"time"
)

// Timeout enforces a per-request timeout. It sets the request context deadline.
// Handlers should observe ctx.Done(); for long-running handlers, this ensures
// downstream operations can cancel.
func Timeout(d time.Duration) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			if d <= 0 {
				return next(c)
			}
			ctx, cancel := context.WithTimeout(c.Request.Context(), d)
			defer cancel()
			c.SetContext(ctx)
			return next(c)
		}
	}
}
