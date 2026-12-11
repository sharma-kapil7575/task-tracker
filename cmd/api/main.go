package main

import (
	"log"
	"net/http"
	"os"
	"task-tracker/internal/app"
	"task-tracker/internal/database"
	"task-tracker/internal/repository"
	"task-tracker/internal/router"

	"github.com/joho/godotenv"
)

func main() {
	// Load .env file if present (ignored in production/Docker where env vars are injected directly)
	_ = godotenv.Load()

	port := os.Getenv("PORT")
	if port == "" {
		port = "8080"
	}

	dsn := os.Getenv("MYSQL_DSN")
	if dsn == "" {
		log.Fatal("MYSQL_DSN environment variable is required")
	}

	db, err := database.NewMySQLConnection(dsn)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()
	log.Println("Connected to MySQL successfully!")

	taskRepo := repository.NewTaskRepository(db)
	application := app.NewApplication(taskRepo)
	mux := router.SetupRoutes(application)

	log.Printf("Starting Task Tracker server on :%s...", port)
	if err := http.ListenAndServe(":"+port, mux); err != nil {
		log.Fatalf("Server failed: %v", err)
	}
}
