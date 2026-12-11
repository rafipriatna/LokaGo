package example

import (
	"github.com/lokago/lokago/modules/example/presentation"
	"github.com/lokago/lokago/pkg/container"
	"github.com/lokago/lokago/pkg/module"
)

type Module struct{}

func (Module) Name() string { return "example" }

func (Module) Register(app module.App) error {
	container.Bind[*presentation.Controller](app.Container(), func(_ *container.Container) (*presentation.Controller, error) {
		return presentation.NewController(), nil
	})
	return nil
}
