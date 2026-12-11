package errors

import "net/http"

// HTTPError carries an HTTP status code.
type HTTPError struct {
	Status  int
	Code    string
	Message string
	Err     error
}

func (e *HTTPError) Error() string {
	if e.Message != "" {
		return e.Message
	}
	if e.Err != nil {
		return e.Err.Error()
	}
	return http.StatusText(e.Status)
}

func (e *HTTPError) Unwrap() error { return e.Err }

func HTTP(status int, code, message string) *HTTPError {
	return &HTTPError{Status: status, Code: code, Message: message}
}

func BadRequest(message string) *HTTPError {
	return HTTP(http.StatusBadRequest, "bad_request", message)
}
func Unauthorized(message string) *HTTPError {
	return HTTP(http.StatusUnauthorized, "unauthorized", message)
}
func Forbidden(message string) *HTTPError { return HTTP(http.StatusForbidden, "forbidden", message) }
func NotFound(message string) *HTTPError  { return HTTP(http.StatusNotFound, "not_found", message) }
func Unprocessable(message string) *HTTPError {
	return HTTP(http.StatusUnprocessableEntity, "validation_error", message)
}
func Internal(message string, err error) *HTTPError {
	return &HTTPError{Status: http.StatusInternalServerError, Code: "internal_error", Message: message, Err: err}
}
