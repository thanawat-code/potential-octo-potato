package httpserver

import (
	"net/http"

	"github.com/go-chi/chi/v5"
	"github.com/thanawat-code/potential-octo-potato/internal/config"
	"github.com/thanawat-code/potential-octo-potato/internal/db"
	"github.com/thanawat-code/potential-octo-potato/internal/handlers"
)

// SetupRouter initializes the chi router, attaches global middleware,
// and mounts all application routes.
func SetupRouter(cfg *config.Config, dbClient *db.Client) *chi.Mux {
	r := chi.NewRouter()

	// Apply Middlewares
	r.Use(RequestLogger)
	r.Use(CORSMiddleware(cfg))

	// Healthcheck endpoint
	r.Get("/healthz", func(w http.ResponseWriter, r *http.Request) {
		if err := dbClient.Ping(r.Context()); err != nil {
			Error(w, http.StatusServiceUnavailable, "Database unavailable")
			return
		}
		JSON(w, http.StatusOK, map[string]string{"status": "ok"})
	})

	// Mount API v1 routes
	r.Route("/api/v1", func(r chi.Router) {
		r.Get("/airports", handlers.GetAirports(dbClient))
		r.Get("/trending", handlers.GetTrendingDestinations(dbClient))
		r.Get("/offers", handlers.GetOffers(dbClient))
		r.Get("/lifestyle", handlers.GetLifestylePosts(dbClient))
	})

	return r
}
