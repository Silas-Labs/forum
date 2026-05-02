package handlers

import (
    "database/sql"
    "html/template"
    "net/http"
    "forum/internals/models"
    "forum/internals/services"
)

func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. If the user is just trying to VIEW the page (clicking the link)
		if r.Method == http.MethodGet {
			// Replace "post.html" with the correct path to your template
			// Ensure you are using your template execution logic here
			renderTemplate(w, "post.html", nil) 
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

			err := services.CreatePost(db, newPost)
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

func HomeHandler(db *sql.DB)http.HandlerFunc{
	return func(w http.ResponseWriter,r *http.Request){
		if r.URL.Path != "/"{
			http.NotFound(w,r)
			return
		}
		posts,err :=services.GetPosts(db)

		if err !=nil{
			http.Error(w,"Database error",http.StatusInternalServerError)
			return
		}
		tmpl,err := template.ParseFiles("web/pages/base.html","web/pages/home.html")
		if err !=nil{
			http.Error(w,"Template error",http.StatusInternalServerError)
			return
		}

		data := struct{
			Posts []models.Post
		}{Posts: posts}
		tmpl.Execute(w,data)
		
	}
}

func FilterPostsHandler(db *sql.DB) http.HandlerFunc {
    return func(w http.ResponseWriter, r *http.Request) {
        category := r.URL.Query().Get("category")
        if category == "" {
            http.Redirect(w, r, "/", http.StatusSeeOther)
            return
        }

        posts, err := services.GetPostsByCategory(db, category)
        if err != nil {
            http.Error(w, "Database error: "+err.Error(), http.StatusInternalServerError)
            return
        }

        tmpl, err := template.ParseFiles("web/pages/base.html", "web/pages/home.html")
        if err != nil {
            http.Error(w, "Template error: "+err.Error(), http.StatusInternalServerError)
            return
        }

        data := struct {
            Posts    []models.Post
            Category string
        }{
            Posts:    posts,
            Category: category,
        }

        tmpl.Execute(w, data)
    }
}