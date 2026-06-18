package handlers

import (
	"log"
	"net/http"

	"github.com/thanawat-code/potential-octo-potato/internal/db"
	"github.com/thanawat-code/potential-octo-potato/internal/httpserver"
)

// GetAirports returns a handler that fetches all airports.
// We stream or fetch all airports depending on dataset size.
// Since the number of airports is reasonably small, we fetch all.
func GetAirports(dbClient *db.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Fetch all airports from the database
		airports, err := dbClient.Prisma.Airport.FindMany().Exec(ctx)
		if err != nil {
			log.Printf("failed to fetch airports: %v", err)
			httpserver.Error(w, http.StatusInternalServerError, "Internal server error")
			return
		}

		// Return an empty array instead of null if no results
		if airports == nil {
			httpserver.JSON(w, http.StatusOK, []interface{}{})
			return
		}

		httpserver.JSON(w, http.StatusOK, airports)
	}
}
