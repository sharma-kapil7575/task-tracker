package app

import "task-tracker/internal/repository"

type Application struct {
	TaskRepo  *repository.TaskRepository
	UserRepo  *repository.UserRepository
	JWTSecret string
}

func NewApplication(taskRepo *repository.TaskRepository, userRepo *repository.UserRepository, jwtSecret string) *Application {
	return &Application{
		TaskRepo:  taskRepo,
		UserRepo:  userRepo,
		JWTSecret: jwtSecret,
	}
}
