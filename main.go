package main

import (
	"fmt"
	"log"

	"github.com/lokago/lokago/app/bootstrap"
	"github.com/lokago/lokago/pkg/config"
)

func main() {
	application := bootstrap.New()

	if err := application.Boot(); err != nil {
		log.Fatal(err)
	}

	bootstrap.RegisterRoutes(application)

	port := config.Get[int](application.ConfigTyped(), "app.port")
	if port == 0 {
		port = 8080
	}

	addr := fmt.Sprintf(":%d", port)
	if err := application.Listen(addr); err != nil {
		log.Fatal(err)
	}
}
