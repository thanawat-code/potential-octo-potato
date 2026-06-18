package httpserver

import (
	"log"
	"net/http"
	"time"

	"github.com/go-chi/cors"
	"github.com/thanawat-code/potential-octo-potato/internal/config"
)

// CORSMiddleware returns a configured CORS middleware based on app config.
func CORSMiddleware(cfg *config.Config) func(http.Handler) http.Handler {
	return cors.Handler(cors.Options{
		AllowedOrigins:   cfg.CORSAllowedOrigins,
		AllowedMethods:   []string{"GET", "POST", "PUT", "DELETE", "OPTIONS"},
		AllowedHeaders:   []string{"Accept", "Authorization", "Content-Type", "X-CSRF-Token"},
		ExposedHeaders:   []string{"Link"},
		AllowCredentials: true,
		MaxAge:           300, // Maximum value not ignored by any of major browsers
	})
}

// RequestLogger is a simple middleware that logs the HTTP method, path, and duration.
func RequestLogger(next http.Handler) http.Handler {
	return http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		start := time.Now()
		
		// Serve the request
		next.ServeHTTP(w, r)
		
		log.Printf("[%s] %s - %v", r.Method, r.URL.Path, time.Since(start))
	})
}
