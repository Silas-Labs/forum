package handlers

import (
	"database/sql"
	"net/http"

	"forum/internals/models"
	"forum/internals/services"
)

func SearchHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		query := r.URL.Query().Get("q")

		posts, err := services.SearchPosts(db, query)
		if err != nil {
			http.Error(w, "Error searching posts", http.StatusInternalServerError)
			return
		}

		data := struct {
			Posts []models.Post
		}{
			Posts: posts,
		}

		renderTemplate(w, "home", models.ResponseData{Posts: data.Posts})
	}
}
