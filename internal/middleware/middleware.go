package middleware

import (
	"log" //
	"net/http"
	"runtime/debug" //
	"time"
)

// runtime/debug when panic occurs then from debug.Stack() we can trace exact file and line number where panic occurred. This is useful for debugging and identifying the root cause of the panic in the code.

// log print log in terminal/docker

// time -> time.Since(start) gives the duration it took to process the request, which is useful for performance monitoring and identifying slow endpoints.

// statusRecorder wraps http.ResponseWriter so we can capture the HTTP status code
// sent by the handler (since standard ResponseWriter doesn't expose it).
type statusRecorder struct {
	http.ResponseWriter
	statusCode int
}

// WriteHeader intercepts the status code before passing it to the underlying ResponseWriter.
func (rec *statusRecorder) WriteHeader(code int) {
	rec.statusCode = code
	rec.ResponseWriter.WriteHeader(code)
}

// Logger logs the HTTP method, path, response status code, and latency for every request.
func Logger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()

		// Default status is 200 OK in case the handler writes body directly without calling WriteHeader.
		rec := &statusRecorder{
			ResponseWriter: w,
			statusCode:     http.StatusOK,
		}

		// Pass the wrapped ResponseWriter to the next handler in the chain.
		next.ServeHTTP(rec, r)

		// Log details after the handler finishes processing the request.
		log.Printf("%s %s %d %s", r.Method, r.URL.Path, rec.statusCode, time.Since(start))
	})
}

// Recoverer catches any unexpected panic inside handlers so the server stays alive
// and returns a clean 500 Internal Server Error instead of crashing.
func Recoverer(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		defer func() {
			if err := recover(); err != nil {
				// Log the panic value and stack trace for debugging.
				log.Printf("PANIC RECOVERED: %v\n%s", err, debug.Stack())

				// Return a clean JSON 500 error to the client.
				w.Header().Set("Content-Type", "application/json")
				w.WriteHeader(http.StatusInternalServerError)
				_, _ = w.Write([]byte(`{"error":"internal server error"}`))
			}
		}()

		next.ServeHTTP(w, r)
	})
}
