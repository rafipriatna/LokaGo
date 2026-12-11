package app

import (
	lokagohttp "github.com/lokago/lokago/pkg/http"
)

// MountHealth registers health endpoints.
func (a *Application) MountHealth() {
	r := a.RouterTyped()
	r.Get("/health", func(c *lokagohttp.Context) error {
		ready := a.health.IsReady()
		status := 200
		bodyStatus := "ok"
		if !ready {
			status = 503
			bodyStatus = "degraded"
		}
		return c.JSONSuccess(status, bodyStatus, map[string]any{
			"checks": map[string]any{"ready": ready},
		}, nil)
	})
	r.Get("/health/live", func(c *lokagohttp.Context) error {
		return c.JSONOK(map[string]any{"status": "ok"})
	})
	r.Get("/health/ready", func(c *lokagohttp.Context) error {
		if !a.health.IsReady() {
			return c.JSONFail(503, "not_ready", "service not ready", nil)
		}
		return c.JSONOK(map[string]any{"status": "ready"})
	})
}
