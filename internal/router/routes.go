package router

import (
	"net/http"
	"task-tracker/internal/app"
	"task-tracker/internal/handler"
)

func SetupRoutes(a *app.Application) *http.ServeMux {
	mux := http.NewServeMux()
	taskHandler := handler.NewTaskHandler(a)

	// Go 1.22+ method-based routing in net/http
	mux.HandleFunc("GET /health", handler.HealthCheck)
	mux.HandleFunc("GET /tasks", taskHandler.GetTasks)
	mux.HandleFunc("POST /tasks", taskHandler.CreateTask)
	mux.HandleFunc("GET /tasks/{id}", taskHandler.GetTaskByID)
	mux.HandleFunc("PUT /tasks/{id}", taskHandler.UpdateTask)
	mux.HandleFunc("DELETE /tasks/{id}", taskHandler.DeleteTask)

	return mux
}
