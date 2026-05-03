package handlers

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"net/http"
	"strings"
	_ "strings"
	"time"

	"forum/internals/models"
	"forum/internals/services"
	"forum/internals/utils"
)

// Initialize struct and assign it posts
var data struct {
	Posts []models.Post
}

func CreatePostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		// 1. If the user is just trying to VIEW the page (clicking the link)
		if r.Method == http.MethodGet {
			cookie, err := r.Cookie("user_session")
			if err != nil || cookie.Value == "" {
				http.Redirect(w, r, "/login", http.StatusSeeOther)
				return
			}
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

			cookieString, _ := base64.StdEncoding.DecodeString(cookie.Value)
			cookies := struct {
				Cookie_id string
				User      models.User
			}{}
			json.Unmarshal([]byte(cookieString), &cookies)

			newPost := models.Post{
				PostID:    utils.GenerateUUID(),
				UserID:    cookies.User.UserID,
				Title:     r.FormValue("title"),
				Content:   r.FormValue("content"),
				Category:  r.FormValue("category"),
				CreatedAt: time.Now().Format("2006-01-02 15:04:05"), // Format time as string
				Image:     r.FormValue("image"),
			}

			// Attempt writeDB function to write to table posts. Err will be nil if successful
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

func AllPostsHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			http.NotFound(w, r)
			return
		}

		if data.Posts == nil {
			// Get all posts from DB
			posts, err := services.ViewPost(db)
			if err != nil {
				http.Error(w, "Database error", http.StatusInternalServerError)
				return
			}
			data.Posts = posts
		}
		tmpl, err := template.ParseFiles("web/pages/base.html", "web/pages/home.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		// Execute template and pass in data
		tmpl.Execute(w, data.Posts)
	}
}

func FilterByCategory(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("web/pages/base.html", "web/pages/home.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		data.Posts, _ = services.ViewPost(db)
		_ = tmpl

		filtered := []models.Post{}

		category := r.URL.Query().Get("q")

		for _, v := range data.Posts {
			if strings.Contains(strings.ToLower(v.Category), strings.ToLower(category)) {
				filtered = append(filtered, v)
			}
		}
		isLoggedIn, _ := r.Cookie("user_session")

		data := models.ResponseData{IsLoggedIn: isLoggedIn == nil, Posts: filtered}

		// Execute template and pass in data
		renderTemplate(w, "home", data)
	}
}

func SortByLikes(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("web/pages/base.html", "web/pages/home.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		data.Posts, _ = services.ViewPost(db)
		_ = tmpl

		filtered := []models.Post{}

		category := r.URL.Query().Get("q")

		for _, v := range data.Posts {
			if strings.Contains(strings.ToLower(v.Category), strings.ToLower(category)) {
				filtered = append(filtered, v)
			}
		}
		isLoggedIn, _ := r.Cookie("user_session")

		data := models.ResponseData{IsLoggedIn: isLoggedIn == nil, Posts: filtered}

		// Execute template and pass in data
		renderTemplate(w, "home", data)
	}
}

func SortByComments(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		tmpl, err := template.ParseFiles("web/pages/base.html", "web/pages/home.html")
		if err != nil {
			http.Error(w, "Template error", http.StatusInternalServerError)
			return
		}

		data.Posts, _ = services.ViewPost(db)
		_ = tmpl

		filtered := []models.Post{}

		category := r.URL.Query().Get("q")

		for _, v := range data.Posts {
			if strings.Contains(strings.ToLower(v.Category), strings.ToLower(category)) {
				filtered = append(filtered, v)
			}
		}
		isLoggedIn, _ := r.Cookie("user_session")

		data := models.ResponseData{IsLoggedIn: isLoggedIn == nil, Posts: filtered}

		// Execute template and pass in data
		renderTemplate(w, "home", data)
	}
}
