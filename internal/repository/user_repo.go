package repository

import (
	"context"
	"database/sql"
	"errors"
	"strings"
	"task-tracker/internal/model"
)

// Sentinel errors so handlers can return clean HTTP status codes (409 Conflict / 404 Not Found).
var (
	ErrEmailAlreadyExists = errors.New("email already exists")
	ErrUserNotFound       = errors.New("user not found")
)

// UserRepository handles all MySQL queries related to the users table.
type UserRepository struct {
	db *sql.DB
}

// NewUserRepository creates a new instance of UserRepository.
func NewUserRepository(db *sql.DB) *UserRepository {
	return &UserRepository{db: db}
}

// CreateUser inserts a new user with a hashed password into MySQL.
func (r *UserRepository) CreateUser(ctx context.Context, email, passwordHash string) (model.User, error) {
	query := `INSERT INTO users (email, password_hash) VALUES (?, ?)`

	result, err := r.db.ExecContext(ctx, query, email, passwordHash)
	if err != nil {
		// MySQL error 1062 indicates a duplicate entry on the UNIQUE email column.
		if strings.Contains(err.Error(), "1062") || strings.Contains(strings.ToLower(err.Error()), "duplicate") {
			return model.User{}, ErrEmailAlreadyExists
		}
		return model.User{}, err
	}

	id, err := result.LastInsertId()
	if err != nil {
		return model.User{}, err
	}

	return model.User{
		ID:    id,
		Email: email,
	}, nil
}

// GetUserByEmail fetches a user record by email (used during login to verify password).
func (r *UserRepository) GetUserByEmail(ctx context.Context, email string) (model.User, error) {
	query := `SELECT id, email, password_hash, created_at FROM users WHERE email = ?`

	var user model.User
	err := r.db.QueryRowContext(ctx, query, email).Scan(
		&user.ID,
		&user.Email,
		&user.PasswordHash,
		&user.CreatedAt,
	)
	if err != nil {
		if errors.Is(err, sql.ErrNoRows) {
			return model.User{}, ErrUserNotFound
		}
		return model.User{}, err
	}

	return user, nil
}
