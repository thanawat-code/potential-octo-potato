package handlers

import (
	"log"
	"net/http"

	"github.com/thanawat-code/potential-octo-potato/internal/db"
	"github.com/thanawat-code/potential-octo-potato/internal/httpserver"
)

// GetLifestylePosts returns a handler that fetches lifestyle blog posts.
func GetLifestylePosts(dbClient *db.Client) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		ctx := r.Context()

		// Fetch all lifestyle posts
		posts, err := dbClient.Prisma.Lifestyle.FindMany().Exec(ctx)
		if err != nil {
			log.Printf("failed to fetch lifestyle posts: %v", err)
			httpserver.Error(w, http.StatusInternalServerError, "Internal server error")
			return
		}

		if posts == nil {
			httpserver.JSON(w, http.StatusOK, []interface{}{})
			return
		}

		httpserver.JSON(w, http.StatusOK, posts)
	}
}
