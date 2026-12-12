package middleware

import (
	"context"
	"fmt"
	"net/http"
	"strings"

	"github.com/golang-jwt/jwt/v5"
)

// contextKey is a custom unexported type for context keys to prevent collisions with other packages.
type contextKey string

const userIDKey contextKey = "user_id"

// GetUserID extracts the authenticated user's ID from the request context.
func GetUserID(ctx context.Context) (int64, bool) {
	userID, ok := ctx.Value(userIDKey).(int64)
	return userID, ok
}

// RequireAuth validates the Bearer JWT token and attaches user_id to the request context.
func RequireAuth(jwtSecret string) func(http.Handler) http.Handler {
	secretBytes := []byte(jwtSecret)

	return func(next http.Handler) http.Handler {
		return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
			// 1. Read the Authorization header
			authHeader := r.Header.Get("Authorization")
			if authHeader == "" {
				writeAuthError(w, "missing authorization header")
				return
			}

			// 2. Expect format: "Bearer <token>"
			parts := strings.SplitN(authHeader, " ", 2)
			if len(parts) != 2 || !strings.EqualFold(parts[0], "Bearer") || strings.TrimSpace(parts[1]) == "" {
				writeAuthError(w, "invalid authorization header format")
				return
			}

			tokenString := strings.TrimSpace(parts[1])

			// 3. Parse and validate JWT signature + expiration
			token, err := jwt.Parse(tokenString, func(t *jwt.Token) (any, error) {
				// Ensure the signing algorithm is HMAC (HS256)
				if _, ok := t.Method.(*jwt.SigningMethodHMAC); !ok {
					return nil, fmt.Errorf("unexpected signing method: %v", t.Header["alg"])
				}
				return secretBytes, nil
			})
			if err != nil || !token.Valid {
				writeAuthError(w, "invalid or expired token")
				return
			}

			// 4. Extract user_id from token claims (JWT numbers decode as float64 by default)
			claims, ok := token.Claims.(jwt.MapClaims)
			if !ok {
				writeAuthError(w, "invalid token claims")
				return
			}

			rawUserID, exists := claims["user_id"]
			if !exists {
				writeAuthError(w, "user_id missing in token")
				return
			}

			userIDFloat, ok := rawUserID.(float64)
			if !ok || int64(userIDFloat) <= 0 {
				writeAuthError(w, "invalid user_id in token")
				return
			}

			// 5. Store user_id in request context and pass control to the next handler
			ctx := context.WithValue(r.Context(), userIDKey, int64(userIDFloat))
			next.ServeHTTP(w, r.WithContext(ctx))
		})
	}
}

func writeAuthError(w http.ResponseWriter, message string) {
	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusUnauthorized)
	_, _ = w.Write([]byte(`{"error":"` + message + `"}`))
}
