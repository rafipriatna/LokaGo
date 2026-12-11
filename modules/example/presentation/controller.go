package presentation

import (
	"time"

	lokagohttp "github.com/lokago/lokago/pkg/http"
)

type Controller struct{}

func NewController() *Controller { return &Controller{} }

func (c *Controller) Index(ctx *lokagohttp.Context) error {
	return ctx.JSONOK(map[string]any{
		"module":  "example",
		"message": "public example module is active",
		"time":    time.Now().UTC().Format(time.RFC3339),
	})
}

func (c *Controller) Ping(ctx *lokagohttp.Context) error {
	return ctx.JSONOK(map[string]any{"status": "ok", "pong": true})
}

func (c *Controller) Created(ctx *lokagohttp.Context) error {
	return ctx.JSONCreated(map[string]any{
		"id":      1,
		"message": "resource created (example)",
	})
}

func (c *Controller) Message(ctx *lokagohttp.Context) error {
	return ctx.JSONMessage(200, "operation completed")
}

func (c *Controller) SuccessEnvelope(ctx *lokagohttp.Context) error {
	return ctx.JSONSuccess(200, "custom success envelope", map[string]any{"items": []string{"a", "b"}}, map[string]any{"count": 2})
}

func (c *Controller) SuccessWithMeta(ctx *lokagohttp.Context) error {
	return ctx.JSONSuccess(200, "paginated example", []map[string]any{{"id": 1, "name": "Alice"}}, lokagohttp.PaginationMeta{
		Page:       1,
		PerPage:    10,
		Total:      1,
		TotalPages: 1,
	})
}

func (c *Controller) Fail(ctx *lokagohttp.Context) error {
	return ctx.JSONFail(400, "bad_request", "invalid request example", map[string]any{"field": "name"})
}
