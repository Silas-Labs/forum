package handlers

import (
	"database/sql"
	"forum/internals/models"
	"forum/internals/services"
	"forum/pkg/utils"
	"html/template"
	"net/http"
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
			newPost := models.Post{
				UserID:   utils.GenerateUUID(),
				Title:    r.FormValue("title"),
				Content:  r.FormValue("content"),
				Category: r.FormValue("category"),
			}
			
			//Attempt writeDB function to write to table posts. Err will be nil if successful
			err:=services.AddPost(db, newPost)
			if err != nil {
				http.Error(w, "Could not save post", http.StatusInternalServerError)
				return
			}

			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}

		// Catch-all for other methods
		http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
	}
}

func AllPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		//Get all posts from DB
		 posts,err := services.ViewPost(db)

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
