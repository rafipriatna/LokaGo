package observability

import (
	"encoding/json"
	"net/http"
	"sync/atomic"
)

// Health holds service health state.
type Health struct {
	ready atomic.Bool
}

func NewHealth() *Health { return &Health{} }

func (h *Health) SetReady(v bool) { h.ready.Store(v) }
func (h *Health) IsReady() bool   { return h.ready.Load() }

func (h *Health) LiveHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ok"})
	}
}

func (h *Health) ReadyHandler() http.HandlerFunc {
	return func(w http.ResponseWriter, _ *http.Request) {
		w.Header().Set("Content-Type", "application/json")
		if !h.IsReady() {
			w.WriteHeader(http.StatusServiceUnavailable)
			_ = json.NewEncoder(w).Encode(map[string]any{"status": "not_ready"})
			return
		}
		_ = json.NewEncoder(w).Encode(map[string]any{"status": "ready"})
	}
}
