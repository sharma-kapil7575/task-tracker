package app

import (
	"sync"
	"task-tracker/internal/model"
)

// Application holds all dependencies (later MySQL & Redis clients will live here)
type Application struct {
	Mu    sync.RWMutex
	Tasks []model.Task
}

func NewApplication() *Application {
	return &Application{
		Tasks: []model.Task{},
	}
}
