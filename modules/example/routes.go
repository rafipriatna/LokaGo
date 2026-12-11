package example

import (
	"github.com/lokago/lokago/modules/example/presentation"
	"github.com/lokago/lokago/pkg/container"
	"github.com/lokago/lokago/pkg/module"
)

func (Module) Routes(app module.App) error {
	ctrl, err := container.Resolve[*presentation.Controller](app.Container())
	if err != nil {
		return err
	}

	r := app.Router()
	r.Get("/api/example", ctrl.Index)
	r.Get("/api/example/ping", ctrl.Ping)
	r.Post("/api/example", ctrl.Created)
	r.Get("/api/example/message", ctrl.Message)
	r.Get("/api/example/success", ctrl.SuccessEnvelope)
	r.Get("/api/example/paginated", ctrl.SuccessWithMeta)
	r.Get("/api/example/fail", ctrl.Fail)
	return nil
}
