package http

import (
	"fmt"
	"io"
	"net/http"
	"sort"
	"strings"
	"sync"
)

// HandlerFunc is a framework handler.
type HandlerFunc func(*Context) error

// Middleware wraps a handler.
type Middleware func(HandlerFunc) HandlerFunc

type route struct {
	method      string
	pattern     string
	segments    []segment
	handler     HandlerFunc
	name        string
	middlewares []Middleware
}

type segment struct {
	literal string
	param   string
	wild    bool
}

// Router is a simple HTTP router with groups and middleware.
type Router struct {
	mu          sync.RWMutex
	routes      []*route
	prefix      string
	middlewares []Middleware
	named       map[string]*route
	parent      *Router
	root        *Router
	notFound    HandlerFunc
	onError     func(*Context, error)
}

func NewRouter() *Router {
	r := &Router{named: map[string]*route{}}
	r.root = r
	r.notFound = func(c *Context) error {
		return c.JSONFail(http.StatusNotFound, "not_found", "not found", nil)
	}
	r.onError = ErrorHandler()
	return r
}

func (r *Router) Group(prefix string, fn ...func(*Router)) *Router {
	g := &Router{
		prefix:      joinPaths(r.prefix, prefix),
		middlewares: append([]Middleware{}, r.middlewares...),
		parent:      r,
		root:        r.rootOrSelf(),
	}
	for _, f := range fn {
		f(g)
	}
	return g
}

func (r *Router) rootOrSelf() *Router {
	if r.root != nil {
		return r.root
	}
	return r
}

func (r *Router) Use(mw ...Middleware) *Router {
	r.middlewares = append(r.middlewares, mw...)
	return r
}
func (r *Router) Middleware(mw ...Middleware) *Router { return r.Use(mw...) }

func (r *Router) add(method, pattern string, h HandlerFunc) *route {
	rt := &route{
		method:      strings.ToUpper(method),
		pattern:     joinPaths(r.prefix, pattern),
		handler:     h,
		middlewares: append([]Middleware{}, r.middlewares...),
	}
	rt.segments = parsePattern(rt.pattern)
	root := r.rootOrSelf()
	root.mu.Lock()
	root.routes = append(root.routes, rt)
	root.mu.Unlock()
	return rt
}

func (r *Router) GET(path string, h HandlerFunc) *route    { return r.add(http.MethodGet, path, h) }
func (r *Router) POST(path string, h HandlerFunc) *route   { return r.add(http.MethodPost, path, h) }
func (r *Router) PUT(path string, h HandlerFunc) *route    { return r.add(http.MethodPut, path, h) }
func (r *Router) PATCH(path string, h HandlerFunc) *route  { return r.add(http.MethodPatch, path, h) }
func (r *Router) DELETE(path string, h HandlerFunc) *route { return r.add(http.MethodDelete, path, h) }
func (r *Router) OPTIONS(path string, h HandlerFunc) *route {
	return r.add(http.MethodOptions, path, h)
}

func (r *Router) Get(path string, h HandlerFunc) *route     { return r.GET(path, h) }
func (r *Router) Post(path string, h HandlerFunc) *route    { return r.POST(path, h) }
func (r *Router) Put(path string, h HandlerFunc) *route     { return r.PUT(path, h) }
func (r *Router) Patch(path string, h HandlerFunc) *route   { return r.PATCH(path, h) }
func (r *Router) Delete(path string, h HandlerFunc) *route  { return r.DELETE(path, h) }
func (r *Router) Options(path string, h HandlerFunc) *route { return r.OPTIONS(path, h) }

func (rt *route) Name(name string) *route                  { rt.name = name; return rt }
func (r *Router) SetNotFound(h HandlerFunc)                { r.rootOrSelf().notFound = h }
func (r *Router) SetErrorHandler(fn func(*Context, error)) { r.rootOrSelf().onError = fn }

func (r *Router) ServeHTTP(w http.ResponseWriter, req *http.Request) {
	root := r.rootOrSelf()
	method := req.Method
	path := cleanPath(req.URL.Path)

	root.mu.RLock()
	routes := root.routes
	root.mu.RUnlock()

	var allowed []string
	for _, rt := range routes {
		params, ok := matchSegments(rt.segments, path)
		if !ok {
			continue
		}
		if rt.method != method {
			allowed = append(allowed, rt.method)
			continue
		}
		ctx := NewContext(w, req, params)
		h := rt.handler
		for i := len(rt.middlewares) - 1; i >= 0; i-- {
			h = rt.middlewares[i](h)
		}
		if err := h(ctx); err != nil {
			root.onError(ctx, err)
		}
		return
	}

	if len(allowed) > 0 {
		sort.Strings(allowed)
		w.Header().Set("Allow", strings.Join(unique(allowed), ", "))
		ctx := NewContext(w, req, nil)
		_ = ctx.JSONFail(http.StatusMethodNotAllowed, "method_not_allowed", "method not allowed", nil)
		return
	}

	ctx := NewContext(w, req, nil)
	if err := root.notFound(ctx); err != nil {
		root.onError(ctx, err)
	}
}

func (r *Router) Routes() []map[string]string {
	root := r.rootOrSelf()
	root.mu.RLock()
	defer root.mu.RUnlock()
	out := make([]map[string]string, 0, len(root.routes))
	for _, rt := range root.routes {
		out = append(out, map[string]string{"method": rt.method, "path": rt.pattern, "name": rt.name})
	}
	return out
}

func parsePattern(pattern string) []segment {
	pattern = cleanPath(pattern)
	if pattern == "/" {
		return []segment{}
	}
	parts := strings.Split(strings.Trim(pattern, "/"), "/")
	segs := make([]segment, 0, len(parts))
	for _, p := range parts {
		if strings.HasPrefix(p, "{") && strings.HasSuffix(p, "}") {
			name := strings.TrimSuffix(strings.TrimPrefix(p, "{"), "}")
			wild := false
			if strings.HasPrefix(name, "*") {
				wild = true
				name = strings.TrimPrefix(name, "*")
			}
			segs = append(segs, segment{param: name, wild: wild})
			continue
		}
		segs = append(segs, segment{literal: p})
	}
	return segs
}

func matchSegments(segs []segment, path string) (map[string]string, bool) {
	path = cleanPath(path)
	var parts []string
	if path != "/" {
		parts = strings.Split(strings.Trim(path, "/"), "/")
	}
	params := map[string]string{}
	i := 0
	for _, s := range segs {
		if s.wild {
			params[s.param] = strings.Join(parts[i:], "/")
			return params, true
		}
		if i >= len(parts) {
			return nil, false
		}
		if s.param != "" {
			params[s.param] = parts[i]
		} else if s.literal != parts[i] {
			return nil, false
		}
		i++
	}
	if i != len(parts) {
		return nil, false
	}
	return params, true
}

func joinPaths(a, b string) string {
	a = cleanPath(a)
	b = cleanPath(b)
	if a == "/" {
		return b
	}
	if b == "/" {
		return a
	}
	return a + b
}

func cleanPath(p string) string {
	if p == "" || p == "/" {
		return "/"
	}
	if !strings.HasPrefix(p, "/") {
		p = "/" + p
	}
	for strings.Contains(p, "//") {
		p = strings.ReplaceAll(p, "//", "/")
	}
	if len(p) > 1 && strings.HasSuffix(p, "/") {
		p = strings.TrimSuffix(p, "/")
	}
	return p
}

func unique(in []string) []string {
	seen := map[string]bool{}
	out := []string{}
	for _, v := range in {
		if !seen[v] {
			seen[v] = true
			out = append(out, v)
		}
	}
	return out
}

// Static serves files from dir under the given URL prefix.
// Example: r.Static("/public", "./public") serves ./public/app.js at /public/app.js.
func (r *Router) Static(prefix, dir string) {
	prefix = cleanPath(prefix)
	base := http.Dir(dir)
	h := func(c *Context) error {
		rel := c.Param("filepath")
		if rel == "" || strings.HasSuffix(c.Path(), "/") {
			return c.JSONFail(http.StatusNotFound, "not_found", "file not found", nil)
		}
		f, err := base.Open(rel)
		if err != nil {
			return c.JSONFail(http.StatusNotFound, "not_found", "file not found", nil)
		}
		defer f.Close()
		st, err := f.Stat()
		if err != nil || st.IsDir() {
			return c.JSONFail(http.StatusNotFound, "not_found", "file not found", nil)
		}
		rs, ok := f.(io.ReadSeeker)
		if !ok {
			return c.JSONFail(http.StatusInternalServerError, "internal_error", "file not seekable", nil)
		}
		http.ServeContent(c.Writer, c.Request, st.Name(), st.ModTime(), rs)
		return nil
	}
	pattern := prefix + "/{*filepath}"
	if prefix == "/" {
		pattern = "/{*filepath}"
	}
	r.GET(pattern, h)
}

func (r *Router) URL(name string, params map[string]string) (string, error) {
	root := r.rootOrSelf()
	root.mu.RLock()
	defer root.mu.RUnlock()
	for _, rt := range root.routes {
		if rt.name == name {
			out := rt.pattern
			for k, v := range params {
				out = strings.ReplaceAll(out, "{"+k+"}", v)
			}
			if strings.Contains(out, "{") {
				return "", fmt.Errorf("http: missing params for route %q", name)
			}
			return out, nil
		}
	}
	return "", fmt.Errorf("http: route %q not found", name)
}
