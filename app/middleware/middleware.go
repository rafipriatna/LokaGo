package middleware

import (
	"time"

	"github.com/lokago/lokago/pkg/config"
	lokagohttp "github.com/lokago/lokago/pkg/http"
	"github.com/lokago/lokago/pkg/logging"
)

// Default returns the default global middleware stack.
func Default(cfg *config.Config, log logging.Logger) []lokagohttp.Middleware {
	maxBody := int64(2 << 20) // 2MB
	if cfg != nil {
		if v := config.Get[int](cfg, "http.max_body_bytes"); v > 0 {
			maxBody = int64(v)
		}
	}
	reqTimeout := 30 * time.Second
	if cfg != nil {
		if v := config.Get[int](cfg, "http.request_timeout_seconds"); v > 0 {
			reqTimeout = time.Duration(v) * time.Second
		}
	}
	trusted := []string{}
	if cfg != nil {
		trusted = config.Get[[]string](cfg, "http.trusted_proxies")
	}
	mw := []lokagohttp.Middleware{
		lokagohttp.TrustedProxies(trusted),
		lokagohttp.RequestID(),
		lokagohttp.RecoverWith(log),
		lokagohttp.SecureHeaders(),
		lokagohttp.BodyLimit(maxBody),
		lokagohttp.Timeout(reqTimeout),
	}
	if log != nil {
		mw = append(mw, lokagohttp.LoggerWith(log))
	}
	if cfg != nil {
		if origin := config.Get[string](cfg, "http.cors_origin"); origin != "" {
			mw = append(mw, lokagohttp.CORS(origin))
		}
	}
	return mw
}

// API returns a safe default stack for JSON APIs.
func API(cfg *config.Config, log logging.Logger) []lokagohttp.Middleware {
	limit := 120
	window := time.Minute
	if cfg != nil {
		if v := config.Get[int](cfg, "http.rate_limit"); v > 0 {
			limit = v
		}
		if v := config.Get[int](cfg, "http.rate_window_seconds"); v > 0 {
			window = time.Duration(v) * time.Second
		}
	}
	rl := lokagohttp.NewRateLimiter(limit, window)
	return append(Default(cfg, log), rl.Middleware())
}
