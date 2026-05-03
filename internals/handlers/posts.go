package handlers

import (
	"database/sql"
	"forum/internals/models"
	"forum/internals/services"
	"forum/internals/utils"
	"html/template"
	"net/http"
	"time"
)

func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. If the user is just trying to VIEW the page (clicking the link)
		if r.Method == http.MethodGet {
			// Replace "post.html" with the correct path to your template
			// Ensure you are using your template execution logic here
			renderTemplate(w, "post", nil)
			return
		}

		// 2. If the user is SUBMITTING the form
		if r.Method == http.MethodPost {
			cookie, err := r.Cookie("user_session")
			if err != nil || cookie.Value == "" {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}

			newPost := models.Post{
				PostID:    utils.GenerateUUID(),
				UserID:    utils.GenerateUUID(),
				Title:     r.FormValue("title"),
				Content:   r.FormValue("content"),
				Category:  r.FormValue("category"),
				CreatedAt: time.Now().Format("2006-01-02 15:04:05"), // Format time as string
				Image:     r.FormValue("image"),
			}

			// err := services.AddPost(db, newPost)
			
			//Attempt writeDB function to write to table posts. Err will be nil if successful
			err = services.AddPost(db, newPost)
			if err != nil {
			
				http.Error(w, "Could not save post: "+err.Error(), http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Catch-all for other methods
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}


func ViewPostHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        if r.Method != http.MethodGet {
            http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
            return
        }

        postID := r.FormValue("")
        if postID == "" {
            http.Error(w, "Missing post ID", http.StatusBadRequest)
            return
        }

        post, err := services.GetPostById(db, postID)
        if err != nil {
            http.Error(w, "Post not found: "+err.Error(), http.StatusNotFound)
            return
        }

        comments, err := services.GetCommentsByPostID(db, postID)
        if err != nil {
            http.Error(w, "Could not load comments: "+err.Error(), http.StatusInternalServerError)
            return
        }

        _, cookieErr := r.Cookie("user_session")
        data := models.PostPageData{
            IsLoggedIn: cookieErr == nil,
            Post:       post,
            Comments:   comments,
        }

        renderTemplate(w, "post", data)
    }
}

func AllPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		posts, err := services.ViewPost(db)
		//Get all posts from DB
		 posts,err = services.ViewPost(db)

		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		tmpl, err := template.ParseFiles("web/pages/base.html", "web/pages/home.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		//Initialize struct and assign it posts
		data := struct {
			Posts []models.Post
		}{Posts: posts}
		
		//Execute template and pass in data 
		tmpl.Execute(w, data)

	}
}

