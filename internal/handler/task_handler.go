package handler

import (
	"encoding/json"
	"net/http"
	"task-tracker/internal/app"
	"task-tracker/internal/model"
	"time"
)

type TaskHandler struct {
	App *app.Application
}

func NewTaskHandler(a *app.Application) *TaskHandler {
	return &TaskHandler{App: a}
}

func (h *TaskHandler) GetTasks(w http.ResponseWriter, r *http.Request) {
	h.App.Mu.RLock()
	defer h.App.Mu.RUnlock()

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(h.App.Tasks)
}

func (h *TaskHandler) CreateTask(w http.ResponseWriter, r *http.Request) {
	var req model.CreateTaskRequest
	if err := json.NewDecoder(r.Body).Decode(&req); err != nil || req.Title == "" {
		http.Error(w, `{"error": "title is required"}`, http.StatusBadRequest)
		return
	}

	h.App.Mu.Lock()
	task := model.Task{
		ID:        len(h.App.Tasks) + 1,
		Title:     req.Title,
		Completed: false,
		CreatedAt: time.Now(),
	}
	h.App.Tasks = append(h.App.Tasks, task)
	h.App.Mu.Unlock()

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusCreated)
	json.NewEncoder(w).Encode(task)
}
