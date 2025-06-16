package main

import (
	"entain/application"
	"log"
)

// @title Entain Balance API
// @version 1.0
// @description A simple Balance API service
// @host localhost:8080
// @schemes http

func main() {
	app := application.NewApp()

	if err := app.Run(); err != nil {
		log.Fatalf("App shutdown error: %v", err)
	}
}
