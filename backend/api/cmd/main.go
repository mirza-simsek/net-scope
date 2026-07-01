package main

import (
	"log"

	"github.com/mirza-simsek/net-scope/backend/api/router"
	"github.com/mirza-simsek/net-scope/backend/pkg/app"
	"github.com/mirza-simsek/net-scope/backend/pkg/config"
)

func main() {
	cfg := config.Load()
	r := router.NewAPIRouter()
	a := app.New(r, cfg)

	if err := a.Start(); err != nil {
		log.Fatal(err)
	}
}
