package repository

import (
	"context"
	"database/sql"
	"errors"
	"fmt"
	"strings"
	"task-tracker/internal/model"
)

var ErrTaskNotFound = errors.New("task not found")

type TaskRepository struct {
	db *sql.DB
}

func NewTaskRepository(db *sql.DB) *TaskRepository {
	return &TaskRepository{db: db}
}

// GetAll fetches tasks belonging only to the authenticated userID, with optional filters and pagination.
func (r *TaskRepository) GetAll(ctx context.Context, userID int64, filter model.TaskFilter) ([]model.Task, error) {
	var queryBuilder strings.Builder
	queryBuilder.WriteString(`SELECT id, user_id, title, completed, created_at, updated_at FROM tasks WHERE user_id = ?`)

	// userID is always the first condition so users only see their own tasks
	args := []any{userID}

	if filter.Completed != nil {
		queryBuilder.WriteString(" AND completed = ?")
		args = append(args, *filter.Completed)
	}

	if filter.Search != "" {
		queryBuilder.WriteString(" AND title LIKE ?")
		args = append(args, "%"+filter.Search+"%")
	}

	queryBuilder.WriteString(" ORDER BY created_at DESC LIMIT ? OFFSET ?")
	args = append(args, filter.Limit, filter.Offset)

	rows, err := r.db.QueryContext(ctx, queryBuilder.String(), args...)
	if err != nil {
		return nil, fmt.Errorf("query all tasks: %w", err)
	}
	defer rows.Close()

	tasks := make([]model.Task, 0)
	for rows.Next() {
		var t model.Task
		if err := rows.Scan(&t.ID, &t.UserID, &t.Title, &t.Completed, &t.CreatedAt, &t.UpdatedAt); err != nil {
			return nil, fmt.Errorf("scan task: %w", err)
		}
		tasks = append(tasks, t)
	}

	if err := rows.Err(); err != nil {
		return nil, fmt.Errorf("rows iteration: %w", err)
	}

	return tasks, nil
}

// GetByID fetches a single task only if it belongs to userID.
func (r *TaskRepository) GetByID(ctx context.Context, userID, id int64) (model.Task, error) {
	query := `SELECT id, user_id, title, completed, created_at, updated_at FROM tasks WHERE id = ? AND user_id = ?`

	var t model.Task
	err := r.db.QueryRowContext(ctx, query, id, userID).Scan(&t.ID, &t.UserID, &t.Title, &t.Completed, &t.CreatedAt, &t.UpdatedAt)
	if errors.Is(err, sql.ErrNoRows) {
		return model.Task{}, ErrTaskNotFound
	}
	if err != nil {
		return model.Task{}, fmt.Errorf("get task by id: %w", err)
	}

	return t, nil
}

// Create inserts a new task owned by userID.
func (r *TaskRepository) Create(ctx context.Context, userID int64, title string) (model.Task, error) {
	query := `INSERT INTO tasks (user_id, title, completed) VALUES (?, ?, false)`

	res, err := r.db.ExecContext(ctx, query, userID, title)
	if err != nil {
		return model.Task{}, fmt.Errorf("insert task: %w", err)
	}

	id, err := res.LastInsertId()
	if err != nil {
		return model.Task{}, fmt.Errorf("last insert id: %w", err)
	}

	return r.GetByID(ctx, userID, id)
}

// Update modifies a task only if it belongs to userID.
func (r *TaskRepository) Update(ctx context.Context, userID, id int64, req model.UpdateTaskRequest) (model.Task, error) {
	existing, err := r.GetByID(ctx, userID, id)
	if err != nil {
		return model.Task{}, err
	}

	if req.Title != nil {
		existing.Title = *req.Title
	}
	if req.Completed != nil {
		existing.Completed = *req.Completed
	}

	query := `UPDATE tasks SET title = ?, completed = ? WHERE id = ? AND user_id = ?`
	if _, err := r.db.ExecContext(ctx, query, existing.Title, existing.Completed, id, userID); err != nil {
		return model.Task{}, fmt.Errorf("update task: %w", err)
	}

	return r.GetByID(ctx, userID, id)
}

// Delete removes a task only if it belongs to userID.
func (r *TaskRepository) Delete(ctx context.Context, userID, id int64) error {
	query := `DELETE FROM tasks WHERE id = ? AND user_id = ?`

	res, err := r.db.ExecContext(ctx, query, id, userID)
	if err != nil {
		return fmt.Errorf("delete task: %w", err)
	}

	rowsAffected, err := res.RowsAffected()
	if err != nil {
		return fmt.Errorf("rows affected: %w", err)
	}

	if rowsAffected == 0 {
		return ErrTaskNotFound
	}

	return nil
}
