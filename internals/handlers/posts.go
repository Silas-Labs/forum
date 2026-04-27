package handlers

import (
	"database/sql"
	"forum/internals/models"
	"forum/internals/services"
	"html/template"
	"net/http"
)

func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			http.Error(w, "Method not allowed", http.StatusMethodNotAllowed)
			return
		}
		newPost := models.Post{
			UserID:   1, // placeholder
			Title:    r.FormValue("title"),
			Content:  r.FormValue("contents"),
			Category: r.FormValue("category"),
		}
		err := services.CreatePost(db, newPost)

		if err != nil {
			http.Error(w, "Could not save post", http.StatusInternalServerError)
			return
		}
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
}

func AllPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}
		posts, err := services.GetPosts(db)

		if err != nil {
			http.Error(w, "Database error", http.StatusInternalServerError)
			return
		}
		tmpl, err := template.ParseFiles("web/pages/base.html", "web/pages/home.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		data := struct {
			Posts []models.Post
		}{Posts: posts}
		tmpl.Execute(w, data)

	}
}

func All(w http.ResponseWriter, r *http.Request) {

}
