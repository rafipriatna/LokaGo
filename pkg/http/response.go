package http

import "net/http"

// APIResponse is the standard JSON envelope for framework responses.
// Use it directly or via Context helper methods for consistency.
type APIResponse[T any] struct {
	Success   bool      `json:"success"`
	Message   string    `json:"message,omitempty"`
	Data      T         `json:"data,omitempty"`
	Meta      any       `json:"meta,omitempty"`
	Error     *APIError `json:"error,omitempty"`
	RequestID string    `json:"request_id,omitempty"`
}

// APIError is the standard error payload.
type APIError struct {
	Code    string `json:"code"`
	Message string `json:"message"`
	Details any    `json:"details,omitempty"`
}

// PaginationMeta is an optional meta shape for paginated list responses.
type PaginationMeta struct {
	Page       int   `json:"page"`
	PerPage    int   `json:"per_page"`
	Total      int64 `json:"total"`
	TotalPages int   `json:"total_pages"`
}

func SuccessResponse[T any](data T) APIResponse[T] {
	return APIResponse[T]{Success: true, Data: data}
}

func MessageResponse(message string) APIResponse[any] {
	return APIResponse[any]{Success: true, Message: message}
}

func ErrorResponse(code, message string, details any) APIResponse[any] {
	return APIResponse[any]{
		Success: false,
		Error:   &APIError{Code: code, Message: message, Details: details},
	}
}

// JSONOK writes a standard success response (200).
func (c *Context) JSONOK(data any) error {
	return c.JSONSuccess(http.StatusOK, "", data, nil)
}

// JSONCreated writes a standard success response (201).
func (c *Context) JSONCreated(data any) error {
	return c.JSONSuccess(http.StatusCreated, "", data, nil)
}

// JSONMessage writes a standard success response with a message.
func (c *Context) JSONMessage(status int, message string) error {
	return c.JSONSuccess(status, message, nil, nil)
}

// JSONSuccess writes a standard success envelope.
func (c *Context) JSONSuccess(status int, message string, data any, meta any) error {
	return c.JSON(status, APIResponse[any]{
		Success:   true,
		Message:   message,
		Data:      data,
		Meta:      meta,
		RequestID: c.RequestID(),
	})
}

// JSONFail writes a standard error envelope.
func (c *Context) JSONFail(status int, code, message string, details any) error {
	if code == "" {
		code = "error"
	}
	if message == "" {
		message = http.StatusText(status)
	}
	return c.JSON(status, APIResponse[any]{
		Success:   false,
		Error:     &APIError{Code: code, Message: message, Details: details},
		RequestID: c.RequestID(),
	})
}
