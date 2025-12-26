package main

import (
	"log"
	"os"

	"go-gin-boilerplate/internal/app"
)

func main() {
	application, err := app.New()
	if err != nil {
		log.Fatalf("init app: %v", err)
	}

	addr := ":8080"
	if port := os.Getenv("PORT"); port != "" {
		addr = ":" + port
	}

	if err := application.Run(addr); err != nil {
		log.Fatalf("run server: %v", err)
	}
}
