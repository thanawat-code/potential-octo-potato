package handlers

import (
	"log"
	"net/http"

	"github.com/thanawat-code/potential-octo-potato/internal/db"
	"github.com/thanawat-code/potential-octo-potato/internal/httpserver"
)

// GetOffers returns a handler that fetches special offers.
func GetOffers(dbClient *db.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Fetch all offers
		offers, err := dbClient.Prisma.Offer.FindMany().Exec(ctx)
		if err != nil {
			log.Printf("failed to fetch offers: %v", err)
			httpserver.Error(w, http.StatusInternalServerError, "Internal server error")
			return
		}

		if offers == nil {
			httpserver.JSON(w, http.StatusOK, []interface{}{})
			return
		}

		httpserver.JSON(w, http.StatusOK, offers)
	}
}
