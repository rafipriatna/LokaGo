package main

import (
	"log"

	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/modules/example"
	lokagohttp "github.com/lokago/lokago/pkg/http"
)

func main() {
	a := app.New(app.WithConfig("examples/hello/config"))
	if err := a.Register(example.Module{}); err != nil {
		log.Fatal(err)
	}

	r := a.RouterTyped()
	r.Get("/", func(c *lokagohttp.Context) error {
		return c.JSON(200, map[string]any{"message": "Welcome to LokaGo"})
	})

	if err := a.Boot(); err != nil {
		log.Fatal(err)
	}
	if err := a.Listen(":8080"); err != nil {
		log.Fatal(err)
	}
}
