package http

import (
	"time"

	"github.com/lokago/lokago/pkg/logging"
)

// LoggerWith logs requests using the framework logger.
func LoggerWith(log logging.Logger) Middleware {
	return func(next HandlerFunc) HandlerFunc {
		return func(c *Context) error {
			start := time.Now()
			err := next(c)
			log.Info("http request",
				"method", c.Method(),
				"path", c.Path(),
				"status", c.StatusCode(),
				"duration_ms", time.Since(start).Milliseconds(),
				"ip", c.ClientIP(),
			)
			return err
		}
	}
}
