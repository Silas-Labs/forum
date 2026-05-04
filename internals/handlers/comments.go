package handlers

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"net/http"
	"strings"
	"time"

	"forum/internals/models"
	"forum/internals/services"
	"forum/internals/utils"
)

// listen for both get and post requests
func CommentHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			// must not be able to comment if not logged in, so check for session cookie
			cookie, err := r.Cookie("user_session")
			if err != nil {
				// fmt.Fprintln(w, "You must be logged in to comment: ", http.StatusUnauthorized)
				http.Error(w, "You must be logged in to comment", http.StatusUnauthorized)
				return
			}

			// parse to []bytes
			decoded, _ := base64.StdEncoding.DecodeString(cookie.Value)
			// Unmarshall to struct
			cookies := struct {
				Cookie_id string
				User      models.User
			}{}
			json.Unmarshal([]byte(decoded), &cookies)
			// Get user
			user := cookies.User

			commentText := r.FormValue("comment")
			postID := r.FormValue("post-id")
			if postID == "" {
				// fmt.Fprintln(w, "Post ID is required: ", http.StatusBadRequest)
				http.Error(w, "Post ID is required", http.StatusBadRequest)
				return
			}
			if strings.TrimSpace(commentText) == "" {
				// fmt.Fprintln(w, "Comment content can't be empty: ", http.StatusBadRequest)
				http.Error(w, "Comment content can't be empty", http.StatusBadRequest)
				return
			} else {
				comment := models.Comment{
					CommentID: utils.GenerateUUID(),
					UserID:    user.UserID,
					PostID:    postID,
					Content:   strings.TrimSpace(commentText),
					CreatedAt: time.Now().Format("2006-01-02 15:04:05"),
				}
				err := services.AddComment(db, comment)
				if err != nil {
					// fmt.Fprintln(w, "Error adding comment: ", err.Error(), http.StatusInternalServerError)
					http.Error(w, "Error adding comment: "+err.Error(), http.StatusInternalServerError)
					return
				}
				http.Redirect(w, r, "/", http.StatusSeeOther)
			}

		}
	}
}
