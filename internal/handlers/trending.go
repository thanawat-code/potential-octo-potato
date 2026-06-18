package handlers

import (
	"log"
	"net/http"

	"github.com/thanawat-code/potential-octo-potato/internal/db"
	"github.com/thanawat-code/potential-octo-potato/internal/httpserver"
)

// GetTrendingDestinations returns a handler that fetches trending destinations.
func GetTrendingDestinations(dbClient *db.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Fetch all trending destinations
		destinations, err := dbClient.Prisma.TrendingDestination.FindMany().Exec(ctx)
		if err != nil {
			log.Printf("failed to fetch trending destinations: %v", err)
			httpserver.Error(w, http.StatusInternalServerError, "Internal server error")
			return
		}

		if destinations == nil {
			httpserver.JSON(w, http.StatusOK, []interface{}{})
			return
		}

		httpserver.JSON(w, http.StatusOK, destinations)
	}
}
