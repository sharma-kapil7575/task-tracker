package main

import (
	"context"
	"errors"
	"log"
	"net/http"
	"os"
	"os/signal"
	"syscall"
	"task-tracker/internal/app"
	"task-tracker/internal/database"
	"task-tracker/internal/middleware"
	"task-tracker/internal/repository"
	"task-tracker/internal/router"
	"time"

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

	jwtSecret := os.Getenv("JWT_SECRET")
	if jwtSecret == "" {
		log.Fatal("JWT_SECRET environment variable is required")
	}

	db, err := database.NewMySQLConnection(dsn)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()
	log.Println("Connected to MySQL successfully!")

	taskRepo := repository.NewTaskRepository(db)
	userRepo := repository.NewUserRepository(db)
	application := app.NewApplication(taskRepo, userRepo, jwtSecret)
	mux := router.SetupRoutes(application)

	// Wrap routes with middlewares:
	// Request flow: Client -> Recoverer -> Logger -> mux (Routes)
	handler := middleware.Recoverer(middleware.Logger(mux))

	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second,
		WriteTimeout: 10 * time.Second,
		IdleTimeout:  60 * time.Second,
	}

	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	go func() {
		log.Printf("Starting Task Tracker server on :%s...", port)
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	<-ctx.Done()
	log.Println("Shutdown signal received, gracefully stopping server...")

	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)
	}

	log.Println("Server stopped cleanly.")
}
