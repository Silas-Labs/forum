package handlers

import (
	"database/sql"
	"fmt"
	"forum/internals/models"
	"forum/internals/services"
	"forum/pkg/utils"
	"net/http"
	"time"
)

// listen for both get and post requests
func CommentHandler(db *sql.DB) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// must not be able to comment if not logged in, so check for session cookie
			_, err := r.Cookie("user_session")
			if err != nil {
				fmt.Fprintln(w, "You must be logged in to comment: ", http.StatusUnauthorized)
				return
			}

			commentText := r.FormValue("comment")
			postID := r.FormValue("post-id")
			if postID == "" {
				fmt.Fprintln(w, "Post ID is required: ", http.StatusBadRequest)
				return
			}
			post, err := services.GetPostById(db, postID)
			if err != nil {
				fmt.Fprintln(w, "Error fetching post: ", err.Error(), http.StatusInternalServerError)
				return
			}
			if commentText == "" {
				fmt.Fprintln(w, "Comment content can't be empty: ", http.StatusBadRequest)
				return
			} else {
				comment := models.Comment{
					CommentID: utils.GenerateUUID(),
					UserID:    post.UserID,
					PostID:    post.PostID,
					Content:   commentText,
					CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
				}
				err := services.AddComment(db, comment)
				if err != nil {
					fmt.Fprintln(w, "Error adding comment: ", err.Error(), http.StatusInternalServerError)
					return
				}
				http.Redirect(w, r, "/", http.StatusSeeOther)
			}

		}
	}
}

