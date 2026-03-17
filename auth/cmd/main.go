package main

import (
	"log"
	"os"

	app2 "github.com/Egor4iksls4/DiscordEquivalent/backend/auth/internal/app"
	"github.com/Egor4iksls4/DiscordEquivalent/backend/auth/internal/config"
)

func main() {
	cfg := config.Load(os.Getenv("CONFIG_PATH"))

	app, err := app2.NewApp(cfg)
	if err != nil {
		log.Fatalf("failed to init app: %v", err)
	}

	if err := app.Run(cfg.HTTP.Port); err != nil {
		log.Fatalf("server error: %v", err)
	}
}
