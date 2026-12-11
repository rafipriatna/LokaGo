package provider

import (
	"github.com/lokago/lokago/pkg/config"
	"github.com/lokago/lokago/pkg/container"
	"github.com/lokago/lokago/pkg/logging"
)

// Provider participates in application lifecycle.
type Provider interface {
	Register(app App) error
	Boot(app App) error
}

// App is the minimal application surface providers need.
// This avoids an import cycle with the app package.
type App interface {
	Container() *container.Container
	Config() *config.Config
	Logger() logging.Logger
}
