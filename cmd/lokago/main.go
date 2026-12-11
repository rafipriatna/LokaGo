package main

import (
	"fmt"
	"os"

	"github.com/lokago/lokago/app"
	"github.com/lokago/lokago/app/bootstrap"
	"github.com/lokago/lokago/pkg/cli/commands"
)

func main() {
	// Use the same bootstrap wiring as the application runtime.
	c := commands.NewRoot(func() *app.Application {
		return bootstrap.New()
	})
	if len(os.Args) > 1 && os.Args[1] == "version" {
		fmt.Println("lokago v0.1.0")
		return
	}
	c.Execute()
}
