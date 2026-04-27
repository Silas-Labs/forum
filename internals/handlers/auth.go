package handlers

import (
	"html/template"
	"net/http"
	"time"

	"forum/internals/models"
	"forum/internals/utils"
	"github.com/gofrs/uuid"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Validate using temp credentials
		emailErr := utils.VerifyEmail(email)
		passwordErr := utils.VerifyPassword(password)

		if emailErr != nil || passwordErr != nil {
			error := "Invalid credentials"
			if emailErr != nil {
				error = emailErr.Error()
			} else if passwordErr != nil {
				error = passwordErr.Error()
			}
			renderTemplate(w, "login", map[string]interface{}{"Error": error})
			return
		}

		// Login successfull, populate user struct, cookie and redirect to home page
		models.CurrentUser.Email = email
		models.CurrentUser.Username = username
		models.CurentUser.Password = password

		cookie_id, _ := uuid.NewV4()
		http.SetCookie(w, &http.Cookie{
			Name:    models.CurrentUser.UserID,
			Value:   cookie_id.String(),
			Path:    "/",
			Expires: time.Now().Add(6 * time.Hour),
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	models.Data.IsLoggedIn = true

	renderTemplate(w, "login", models.Data)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		// Validate input format
		if err := utils.ValidateEmail(email); err != nil {
			renderTemplate(w, "register", map[string]interface{}{"Error": err.Error()})
			return
		}
		if err := utils.ValidateUsername(username); err != nil {
			renderTemplate(w, "register", map[string]interface{}{"Error": err.Error()})
			return
		}
		if err := utils.ValidatePassword(password); err != nil {
			renderTemplate(w, "register", map[string]interface{}{"Error": err.Error()})
			return
		}

		if password != confirmPassword {
			renderTemplate(w, "register", map[string]interface{}{"Error": "Passwords do not match"})
			return
		}

		// Registration successful (temp credentials)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	}

	renderTemplate(w, "register", models.Data)
}

// Helper function to render templates to avoid code duplication
func renderTemplate(w http.ResponseWriter, tmpl string, data interface{}) {
	// You must parse the base and the specific page together
	files := []string{"web/pages/base.html", "web/pages/" + tmpl + ".html"}

	ts, err := template.ParseFiles(files...)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
		return
	}

	// We execute "base" because that's the wrapper defined in base.html
	err = ts.ExecuteTemplate(w, "base", data)
	if err != nil {
		http.Error(w, err.Error(), http.StatusInternalServerError)
	}
}

func HomeHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "home", nil)
}
