package router

import (
	"net/http"
	"task-tracker/internal/app"
	"task-tracker/internal/handler"
	"task-tracker/internal/middleware"
)

func SetupRoutes(a *app.Application) *http.ServeMux {
	mux := http.NewServeMux()

	taskHandler := handler.NewTaskHandler(a)
	authHandler := handler.NewAuthHandler(a.UserRepo, a.JWTSecret)

	// Public routes (no JWT required)
	mux.HandleFunc("GET /health", handler.HealthCheck)
	mux.HandleFunc("POST /register", authHandler.Register)
	mux.HandleFunc("POST /login", authHandler.Login)

	// Protected routes (JWT required via RequireAuth middleware)
	protectedMux := http.NewServeMux()
	protectedMux.HandleFunc("GET /tasks", taskHandler.GetTasks)
	protectedMux.HandleFunc("POST /tasks", taskHandler.CreateTask)
	protectedMux.HandleFunc("GET /tasks/{id}", taskHandler.GetTaskByID)
	protectedMux.HandleFunc("PUT /tasks/{id}", taskHandler.UpdateTask)
	protectedMux.HandleFunc("DELETE /tasks/{id}", taskHandler.DeleteTask)

	authMiddleware := middleware.RequireAuth(a.JWTSecret)
	mux.Handle("/tasks", authMiddleware(protectedMux))
	mux.Handle("/tasks/", authMiddleware(protectedMux))

	return mux
}
