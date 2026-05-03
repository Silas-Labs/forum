package handlers

import (
	"forum/internals/models"
	"database/sql"
	"net/http"
	"forum/internals/services"
	"forum/internals/utils"
)

func LikeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postID := r.FormValue("post_id")
			userID := r.FormValue("user_id")

			like := models.Like {
				LikeID: utils.GenerateUUID(),
				PostID: postID,
				UserID: userID,
				Counts: 1,
			}

			err := services.AddLike(db, like)
			if err != nil {
				http.Error(w, "Failed to add like", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)}
	}
}

func DislikeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postID := r.FormValue("post-id")
			userID := r.FormValue("user_id")
			dislike := models.Dislike {
				DislikeID: utils.GenerateUUID(),
				PostID: postID,
				UserID: userID,
				Counts: 1,
			}

			err := services.AddDislike(db, dislike)
			if err != nil {
				http.Error(w, "Failed to add dislike", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}

	}
}

