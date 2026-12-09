package main

import (
	"log"
	"os"

	"bukus/config"
	"bukus/internal/app"
)

func main() {
	cfg, err := config.NewConfig()
	if err != nil {
		log.Fatalf("Config error: %s", err)
	}

	if len(os.Args) > 1 {
		switch os.Args[1] {
		case "migrate":
			app.Migrate(cfg)
		default:
			log.Fatalf("unknown command: %s", os.Args[1])
		}

		return
	}

	app.Run(cfg)
}
