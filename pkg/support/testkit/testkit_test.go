package testkit

import (
	"testing"

	lokagohttp "github.com/lokago/lokago/pkg/http"
)

func TestApp(t *testing.T) {
	ta := New()
	ta.App.RouterTyped().Get("/ping", func(c *lokagohttp.Context) error {
		return c.JSON(200, map[string]any{"ok": true})
	})
	res := ta.Get("/ping")
	res.AssertStatus(t, 200)
	body := res.JSON(t)
	if body["ok"] != true {
		t.Fatalf("body=%v", body)
	}
}
