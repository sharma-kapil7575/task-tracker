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

	db, err := database.NewMySQLConnection(dsn)
	if err != nil {
		log.Fatalf("Database connection failed: %v", err)
	}
	defer db.Close()
	log.Println("Connected to MySQL successfully!")

	taskRepo := repository.NewTaskRepository(db)
	application := app.NewApplication(taskRepo)
	mux := router.SetupRoutes(application)

	// Wrap routes with middlewares:
	// Request flow: Client -> Recoverer -> Logger -> mux (Routes)
	// Recoverer is outermost so it catches panics from both Logger and handlers.
	handler := middleware.Recoverer(middleware.Logger(mux))

	// Configure http.Server explicitly so we can control timeouts and call Shutdown()
	srv := &http.Server{
		Addr:         ":" + port,
		Handler:      handler,
		ReadTimeout:  10 * time.Second, // Max time to read request headers/body
		WriteTimeout: 10 * time.Second, // Max time to write response
		IdleTimeout:  60 * time.Second, // Max time to keep idle keep-alive connections open
	}

	// Listen for OS interrupt/termination signals (Ctrl+C = SIGINT, Docker stop = SIGTERM)
	ctx, stop := signal.NotifyContext(context.Background(), os.Interrupt, syscall.SIGTERM)
	defer stop()

	// Start the HTTP server in a background goroutine so main() doesn't block here
	go func() {
		log.Printf("Starting Task Tracker server on :%s...", port)
		// http.ErrServerClosed is expected when Shutdown() is called; any other error is fatal
		if err := srv.ListenAndServe(); err != nil && !errors.Is(err, http.ErrServerClosed) {
			log.Fatalf("Server failed: %v", err)
		}
	}()

	// Block main() until SIGINT or SIGTERM is received
	<-ctx.Done()
	log.Println("Shutdown signal received, gracefully stopping server...")

	// Give active (in-flight) requests up to 10 seconds to finish before forcing close
	shutdownCtx, cancel := context.WithTimeout(context.Background(), 10*time.Second)
	defer cancel()

	if err := srv.Shutdown(shutdownCtx); err != nil {
		log.Printf("Graceful shutdown failed: %v", err)
	}

	log.Println("Server stopped cleanly.")
}
