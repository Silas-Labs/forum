package handlers

import (
	"database/sql"
	"net/http"
	"strings"
	"unicode"

	"forum/internals/models"
	"forum/internals/services"
	"forum/internals/utils"
)

func LikeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postID := r.FormValue("post_id")
			userID := r.FormValue("user_id")

			// check if user had already disliked the post, if so remove the dislike before ading the like
			hasDisliked, err := services.HasUserDisliked(db, userID, postID)
			if err != nil {
				http.Error(w, "Failed to check dislike status", http.StatusInternalServerError)
				return
			}
			if hasDisliked {
				err := services.RemoveDislike(db, userID, postID)
				if err != nil {
					http.Error(w, "Failed to remove dislike", http.StatusInternalServerError)
					return
				}
			}

			// also eliminates double likes
			hasLiked, err := services.HasUserLiked(db, userID, postID)
			if err != nil {
				http.Error(w, "Failed to check like status", http.StatusInternalServerError)
				return
			}
			if hasLiked {
				err := services.RemoveLike(db, userID, postID)
				if err != nil {
					http.Error(w, "Failed to remove like", http.StatusInternalServerError)
					return
				}
			}

			like := models.Like{
				LikeID: utils.GenerateUUID(),
				PostID: postID,
				UserID: userID,
				Counts: 1,
			}

			err = services.AddLike(db, like)
			if err != nil {
				http.Error(w, "Failed to add like", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func DislikeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == http.MethodPost {
			postID := r.FormValue("post_id")
			userID := r.FormValue("user_id")

			// check if user had already liked the post, if so remove the like before ading the dislike
			hasLiked, err := services.HasUserLiked(db, userID, postID)
			if err != nil {
				http.Error(w, "Failed to check like status", http.StatusInternalServerError)
				return
			}
			if hasLiked {
				err := services.RemoveLike(db, userID, postID)
				if err != nil {
					http.Error(w, "Failed to remove like", http.StatusInternalServerError)
					return
				}
			}

			// no double dislikes
			hasDisliked, err := services.HasUserDisliked(db, userID, postID)
			if err != nil {
				http.Error(w, "Failed to check dislike status", http.StatusInternalServerError)
				return
			}
			if hasDisliked {
				err := services.RemoveDislike(db, userID, postID)
				if err != nil {
					http.Error(w, "Failed to remove dislike", http.StatusInternalServerError)
					return
				}
			}

			dislike := models.Dislike{
				DislikeID: utils.GenerateUUID(),
				PostID:    postID,
				UserID:    userID,
				Counts:    1,
			}

			err = services.AddDislike(db, dislike)
			if err != nil {
				http.Error(w, "Failed to add dislike", http.StatusInternalServerError)
				return
			}
			http.Redirect(w, r, "/", http.StatusSeeOther)
		}
	}
}

func MyLikesHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			cookie, err := services.GetCookieValue(r, "user_session")
			if err != nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			posts, err := services.GetMyLikes(db, cookie.User.UserID)
			if err != nil {
				RenderError(w, http.StatusInternalServerError, err.Error())
				return
			}

			initials := ""
			for _, v := range cookie.User.Username {
				if unicode.IsLetter(v) {
					initials += strings.ToUpper(string(v))
					break
				}
			}

			data := models.ResponseData{
				IsLoggedIn: true,
				Posts:      posts,
				User:       cookie.User,
				Initials:   initials,
			}
			renderTemplate(w, "home", data)
		} else {
			RenderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
			return
		}
	}
}

func MyPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "GET" {
			cookie, err := services.GetCookieValue(r, "user_session")
			if err != nil {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			posts, err := services.GetMyPosts(db, cookie.User.UserID)
			if err != nil {
				RenderError(w, http.StatusInternalServerError, err.Error())
				return
			}

			initials := ""
			for _, v := range cookie.User.Username {
				if unicode.IsLetter(v) {
					initials += strings.ToUpper(string(v))
					break
				}
			}

			data := models.ResponseData{
				IsLoggedIn: true,
				Posts:      posts,
				User:       cookie.User,
				Initials:   initials,
			}
			renderTemplate(w, "home", data)
		} else {
			RenderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
			return
		}
	}
}
