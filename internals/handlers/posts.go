package handlers

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"html/template"
	"io"
	"net/http"
	"os"
	"path/filepath"
	"strings"
	"time"
	"unicode"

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

			// Parse multipart form (supports optional file upload)
			_ = r.ParseMultipartForm(10 << 20) // 10 MB

			newPost := models.Post{
				PostID:    utils.GenerateUUID(),
				UserID:    cookies.User.UserID,
				Title:     r.FormValue("title"),
				Content:   r.FormValue("content"),
				Category:  r.FormValue("category"),
				CreatedAt: time.Now().Format("2006-01-02 15:04:05"), // Format time as string
				Image:     "",
			}

			// Handle optional file upload named "image"
			file, header, err := r.FormFile("image")
			if err == nil {
				defer file.Close()
				// ensure uploads dir exists
				uploadDir := "web/static/uploads"
				_ = os.MkdirAll(uploadDir, 0755)

				ext := filepath.Ext(header.Filename)
				if ext == "" {
					ext = ".img"
				}
				filename := newPost.PostID + ext
				dstPath := filepath.Join(uploadDir, filename)
				dst, err := os.Create(dstPath)
				if err == nil {
					defer dst.Close()
					_, _ = io.Copy(dst, file)
					// store public path for template usage
					newPost.Image = "/static/uploads/" + filename
				}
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
		posts, err := services.ViewPost(db)
		if err != nil {
			RenderError(w, http.StatusInternalServerError, "Database error")
			return
		}

		filtered := []models.Post{}
		category := r.URL.Query().Get("q")

		for _, v := range posts {
			if strings.Contains(strings.ToLower(v.Category), strings.ToLower(category)) {
				filtered = append(filtered, v)
			}
		}

		cookie, err := services.GetCookieValue(r, "user_session")
		isLoggedIn := err == nil
		
		data := models.ResponseData{
			IsLoggedIn: isLoggedIn,
			Posts:      filtered,
			User:       cookie.User,
		}

		if isLoggedIn {
			initials := ""
			for _, v := range data.User.Username {
				if unicode.IsLetter(v) {
					initials += strings.ToUpper(string(v))
					break
				}
			}
			data.Initials = initials
		}

		renderTemplate(w, "home", data)
	}
}

func SortByLikes(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		posts, err := services.ViewByLikes(db)
		if err != nil {
			RenderError(w, http.StatusInternalServerError, "Database error")
			return
		}

		cookie, err := services.GetCookieValue(r, "user_session")
		isLoggedIn := err == nil

		data := models.ResponseData{
			IsLoggedIn: isLoggedIn,
			Posts:      posts,
			User:       cookie.User,
		}

		if isLoggedIn {
			initials := ""
			for _, v := range data.User.Username {
				if unicode.IsLetter(v) {
					initials += strings.ToUpper(string(v))
					break
				}
			}
			data.Initials = initials
		}

		renderTemplate(w, "home", data)
	}
}

func SortByComments(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		posts, err := services.ViewComment(db)
		if err != nil {
			RenderError(w, http.StatusInternalServerError, "Database error")
			return
		}

		cookie, err := services.GetCookieValue(r, "user_session")
		isLoggedIn := err == nil

		data := models.ResponseData{
			IsLoggedIn: isLoggedIn,
			Posts:      posts,
			User:       cookie.User,
		}

		if isLoggedIn {
			initials := ""
			for _, v := range data.User.Username {
				if unicode.IsLetter(v) {
					initials += strings.ToUpper(string(v))
					break
				}
			}
			data.Initials = initials
		}

		renderTemplate(w, "home", data)
	}
}

// ViewPostHandler shows a single post and its comments
func ViewPostHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodGet {
			RenderError(w, http.StatusMethodNotAllowed, "Method Not Allowed")
			return
		}

		postID := r.URL.Query().Get("id")
		if postID == "" {
			RenderError(w, http.StatusBadRequest, "post id is required")
			return
		}

		// get post
		post, err := services.GetPostById(db, postID)
		if err != nil {
			RenderError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// get comments for post
		comments, err := services.GetCommentsByPost(db, postID)
		if err != nil {
			RenderError(w, http.StatusInternalServerError, err.Error())
			return
		}

		// prepare response data
		data := models.ResponseData{
			IsLoggedIn: false,
			Posts:      []models.Post{post},
			Comments:   comments,
		}

		// If user logged in, fill IsLoggedIn and User/Initials (reuse logic from HomeHandler)
		cookie, _ := r.Cookie("user_session")
		if cookie != nil && cookie.Value != "" {
			decoded, _ := base64.StdEncoding.DecodeString(cookie.Value)
			cookies := struct {
				Cookie_id string
				User      models.User
			}{}
			json.Unmarshal([]byte(decoded), &cookies)
			data.IsLoggedIn = true
			data.User = cookies.User
			// initials
			initials := ""
			for _, v := range data.User.Username {
				if unicode.IsLetter(v) {
					initials += strings.ToUpper(string(v))
					break
				}
			}
			data.Initials = initials
		}

		renderTemplate(w, "post_view", data)
	}
}
