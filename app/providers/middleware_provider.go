package providers

import (
	"fmt"

	appmiddleware "github.com/lokago/lokago/app/middleware"
	"github.com/lokago/lokago/pkg/config"
	lokagohttp "github.com/lokago/lokago/pkg/http"
	"github.com/lokago/lokago/pkg/logging"
	"github.com/lokago/lokago/pkg/provider"
)

type MiddlewareProvider struct{}

type middlewareApp interface {
	ConfigTyped() *config.Config
	LoggerTyped() logging.Logger
	Use(...lokagohttp.Middleware)
}

func (MiddlewareProvider) Register(p provider.App) error {
	a, ok := p.(middlewareApp)
	if !ok {
		return fmt.Errorf("middleware provider: app does not expose typed middleware dependencies")
	}
	a.Use(appmiddleware.Default(a.ConfigTyped(), a.LoggerTyped())...)
	return nil
}

func (MiddlewareProvider) Boot(_ provider.App) error { return nil }
