package http

import (
	"context"
	"encoding/json"
	"io"
	"net"
	"net/http"
	"strconv"
	"strings"
)

const RequestIDKey = "request_id"

// Context wraps an HTTP request/response.
type Context struct {
	Writer  http.ResponseWriter
	Request *http.Request
	params  map[string]string
	status  int
	store   map[string]any
}

// NewContext creates a new framework context.
func NewContext(w http.ResponseWriter, r *http.Request, params map[string]string) *Context {
	if params == nil {
		params = map[string]string{}
	}
	return &Context{
		Writer:  w,
		Request: r,
		params:  params,
		status:  200,
		store:   map[string]any{},
	}
}

func (c *Context) Context() context.Context       { return c.Request.Context() }
func (c *Context) SetContext(ctx context.Context) { c.Request = c.Request.WithContext(ctx) }
func (c *Context) Param(name string) string       { return c.params[name] }
func (c *Context) Query(name string) string       { return c.Request.URL.Query().Get(name) }
func (c *Context) QueryDefault(name, def string) string {
	v := c.Request.URL.Query().Get(name)
	if v == "" {
		return def
	}
	return v
}
func (c *Context) Header(name string) string   { return c.Request.Header.Get(name) }
func (c *Context) Set(key string, value any)   { c.store[key] = value }
func (c *Context) Get(key string) (any, bool)  { v, ok := c.store[key]; return v, ok }
func (c *Context) GetString(key string) string { v, _ := c.store[key].(string); return v }

func (c *Context) Status(code int) *Context {
	c.status = code
	c.Writer.WriteHeader(code)
	return c
}

func (c *Context) JSON(code int, v any) error {
	c.status = code
	c.Writer.Header().Set("Content-Type", "application/json; charset=utf-8")
	c.Writer.WriteHeader(code)
	return json.NewEncoder(c.Writer).Encode(v)
}

func (c *Context) String(code int, s string) error {
	c.status = code
	c.Writer.Header().Set("Content-Type", "text/plain; charset=utf-8")
	c.Writer.WriteHeader(code)
	_, err := io.WriteString(c.Writer, s)
	return err
}

func (c *Context) NoContent(code int) error {
	c.status = code
	c.Writer.WriteHeader(code)
	return nil
}

func (c *Context) BindJSON(dst any) error {
	dec := json.NewDecoder(c.Request.Body)
	dec.DisallowUnknownFields()
	return dec.Decode(dst)
}

func (c *Context) Method() string  { return c.Request.Method }
func (c *Context) Path() string    { return c.Request.URL.Path }
func (c *Context) StatusCode() int { return c.status }

// ClientIP returns the remote IP (does not trust proxy headers by default).
func (c *Context) remoteIP() string {
	host, _, err := net.SplitHostPort(c.Request.RemoteAddr)
	if err == nil && host != "" {
		return host
	}
	return c.Request.RemoteAddr
}

// ClientIP returns the best-effort client IP.
// It only trusts proxy headers when the immediate peer is a trusted proxy.
func (c *Context) ClientIP() string {
	remote := c.remoteIP()
	if !c.isTrustedProxy(remote) {
		return remote
	}
	if xff := c.Header("X-Forwarded-For"); xff != "" {
		parts := strings.Split(xff, ",")
		if len(parts) > 0 {
			ip := strings.TrimSpace(parts[0])
			if ip != "" {
				return ip
			}
		}
	}
	if xr := strings.TrimSpace(c.Header("X-Real-IP")); xr != "" {
		return xr
	}
	return remote
}

// ClientIPFromProxy returns X-Forwarded-For/X-Real-IP when behind a trusted proxy.
// Only use this when the app is deployed behind a trusted reverse proxy.
func (c *Context) ClientIPFromProxy() string { return c.ClientIP() }

func (c *Context) isTrustedProxy(remote string) bool {
	v, ok := c.Get("trusted_proxies")
	if !ok {
		return false
	}
	list, ok := v.([]string)
	if !ok || len(list) == 0 {
		return false
	}
	ip := net.ParseIP(remote)
	for _, entry := range list {
		entry = strings.TrimSpace(entry)
		if entry == "" {
			continue
		}
		if strings.Contains(entry, "/") {
			_, cidr, err := net.ParseCIDR(entry)
			if err == nil && ip != nil && cidr.Contains(ip) {
				return true
			}
			continue
		}
		if entry == remote {
			return true
		}
	}
	return false
}

func (c *Context) ParamInt(name string) (int, error) { return strconv.Atoi(c.Param(name)) }

func (c *Context) RequestID() string { return c.GetString(RequestIDKey) }
