package main

import (
	"log"
	"os"

	"github.com/joho/godotenv"

	"go-gin-boilerplate/internal/app"
)

func main() {
	if err := godotenv.Load(); err != nil {
		log.Printf("load .env: %v", err)
	}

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
