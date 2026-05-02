package handlers

import (
	"fmt"
	"time"
	"database/sql"
	"forum/pkg/utils"
	"forum/internals/models"
	"forum/internals/services"
	"net/http"
)

func PostComments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fmt.Fprintln(w, "Method not allowd", http.StatusMethodNotAllowed)
		return
	}
	comment := r.FormValue("comment")

	err := services.PostCommentService(comment)

	if err != nil {
		fmt.Fprintln(w, "Missing a comment", http.StatusBadRequest)
		return
	}
	fmt.Println(comment)
	http.Redirect(w,r, "/", http.StatusSeeOther)
}


// listen for both get and post requests
func CommentHandler(db *sql.Db, post models.Post) http.HandlerFunc {

	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			commentText := r.FormValue("comment")
			if commentText == "" {
				fmt.Fprintln(w, "Comment content can't be empty: ", http.StatusBadRequest)
				return
			} else {
				comment := models.Comment {
					CommentID: utils.GenerateUUID(),
					UserID: post.UserID,
					PostID: post.PostID,
					Content: commentText,
					CreatedAt: time.Now(),
				}
				err := db.AddComment(db, comment)
				if err != nil {
					fmt.Fprintln(w, "Error adding comment: ", err.Error(), http.StatusInternalServerError)
					return
				}
			}
		} else if r.Method == http.MethodGet {
			// render the comment form template
			
		}
	}
}