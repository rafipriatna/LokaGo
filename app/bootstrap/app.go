package bootstrap

import (
	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/app/controllers"
	"github.com/lokago/lokago/app/providers"
	"github.com/lokago/lokago/modules/example"
)

// New creates the application with default wiring.
func New() *app.Application {
	application := app.New(
		app.WithConfig("config"),
		app.WithEnv(".env"),
	)

	application.MountHealth()
	application.RegisterProvider(providers.MiddlewareProvider{})
	application.RegisterProvider(providers.SecurityProvider{})
	application.RegisterProvider(providers.AppProvider{})

	_ = application.Register(
		example.Module{},
	)

	return application
}

// RegisterRoutes mounts app routes.
func RegisterRoutes(a *app.Application) {
	welcome := controllers.NewWelcomeController(a.ConfigTyped())
	r := a.RouterTyped()
	r.Get("/", welcome.Index)
	// Public static assets (./public -> /public/*)
	r.Static("/public", "./public")
}
