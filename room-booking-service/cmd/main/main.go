package main

import (
	"log"
	"room-booking-service/internal/app"
	"room-booking-service/internal/config"
)

func main() {
	conf, err := config.LoadConfig()
	if err != nil {
		log.Fatalf("Failed to load config: %v", err)
	}

	application := app.NewApp(conf)
	if err := application.Run(); err != nil {
		log.Fatalf("Application error: %v", err)
	}
}
