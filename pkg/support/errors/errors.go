package errors

import (
	"errors"
	"fmt"
)

// E is a structured application error.
type E struct {
	Code    string
	Message string
	Err     error
	Meta    map[string]any
}

func (e *E) Error() string {
	if e.Err != nil {
		return fmt.Sprintf("%s: %s: %v", e.Code, e.Message, e.Err)
	}
	if e.Message != "" {
		return fmt.Sprintf("%s: %s", e.Code, e.Message)
	}
	return e.Code
}

func (e *E) Unwrap() error { return e.Err }

func New(code, message string) *E {
	return &E{Code: code, Message: message}
}

func Wrap(code, message string, err error) *E {
	if err == nil {
		return nil
	}
	return &E{Code: code, Message: message, Err: err}
}

func CodeOf(err error) string {
	var e *E
	if errors.As(err, &e) {
		return e.Code
	}
	return ""
}

func Is(err, target error) bool     { return errors.Is(err, target) }
func As(err error, target any) bool { return errors.As(err, target) }
func Join(errs ...error) error      { return errors.Join(errs...) }
