package app

import (
	"net/http"

	lokagohttp "github.com/lokago/lokago/pkg/http"
)

// Router returns the application's HTTP router, creating one if needed.
// Global middleware is configured by bootstrap/app wiring to avoid duplication.
func (a *Application) RouterTyped() *lokagohttp.Router {
	a.mu.Lock()
	defer a.mu.Unlock()
	if a.router == nil {
		a.router = lokagohttp.NewRouter()
	}
	if r, ok := a.router.(*lokagohttp.Router); ok {
		return r
	}
	// If a non-router handler was set, replace with a fresh router.
	r := lokagohttp.NewRouter()
	a.router = r
	return r
}

// Use adds global middleware to the app router.
func (a *Application) Use(mw ...lokagohttp.Middleware) {
	a.RouterTyped().Use(mw...)
}

// Handle registers a raw http.Handler at a path via the router fallback is not supported;
// this helper mounts the router as the main handler.
func (a *Application) HTTPHandler() http.Handler {
	return a.RouterTyped()
}
