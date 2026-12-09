package main

import (
	"log"
	"net/http"
	"os"
	"task-tracker/internal/app"
	"task-tracker/internal/router"
)

func main() {
	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	application := app.NewApplication()
	mux := router.SetupRoutes(application)

	log.Printf("Starting Task Tracker server on :%s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
