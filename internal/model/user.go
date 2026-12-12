package model

import "time"

// User represents a registered account in the database.
type User struct {
	ID           int64     `json:"id"`
	Email        string    `json:"email"`
	PasswordHash string    `json:"-"` // "-" ensures password hash is NEVER exposed in JSON responses
	CreatedAt    time.Time `json:"created_at"`
}

// AuthRequest represents the JSON payload for POST /register and POST /login.
type AuthRequest struct {
	Email    string `json:"email"`
	Password string `json:"password"`
}

// AuthResponse represents the JSON response returned after a successful login.
type AuthResponse struct {
	Token string `json:"token"`
	User  User   `json:"user"`
}
