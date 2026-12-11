package http

import (
	stderrors "errors"
	"net/http"

	apperrors "github.com/lokago/lokago/pkg/support/errors"
)

// ErrorHandler returns the default error handler.
func ErrorHandler() func(*Context, error) {
	return func(c *Context, err error) {
		var httpErr *apperrors.HTTPError
		if stderrors.As(err, &httpErr) {
			msg := httpErr.Message
			if msg == "" {
				msg = http.StatusText(httpErr.Status)
			}
			code := httpErr.Code
			// Avoid leaking internal error details for 5xx.
			if httpErr.Status >= 500 && code == "" {
				code = "internal_error"
			}
			if httpErr.Status >= 500 {
				msg = "internal server error"
			}
			_ = c.JSONFail(httpErr.Status, code, msg, nil)
			return
		}
		_ = c.JSONFail(http.StatusInternalServerError, "internal_error", "internal server error", nil)
	}
}
