package app

import "task-tracker/internal/repository"

type Application struct {
	TaskRepo *repository.TaskRepository
}

func NewApplication(taskRepo *repository.TaskRepository) *Application {
	return &Application{
		TaskRepo: taskRepo,
	}
}
