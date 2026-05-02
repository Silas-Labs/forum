package handlers

import (
	"fmt"
	"html/template"
	"net/http"
	"time"

	"forum/internals/models"
	"forum/internals/repository"
	"forum/pkg/utils"
	"github.com/gofrs/uuid"
)

type ConsumeRepo struct {
	Repo *repository.ForumRepository
}

func (fr *ConsumeRepo) LoginHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		email := r.FormValue("email")
		password := r.FormValue("password")

		// Validate using temp credentials
		//emailErr := utils.VerifyEmail(email)
		//passwordErr := utils.VerifyPassword(password)

		/*if emailErr != nil || passwordErr != nil {
			error := "Invalid credentials"
			if emailErr != nil {
				error = emailErr.Error()
			} else if passwordErr != nil {
				error = passwordErr.Error()
			}
			renderTemplate(w, "login", map[string]interface{}{"Error": error})
			fmt.Println(emailErr, passwordErr)
			return
		}*/

		//get user from db
		user, err := fr.Repo.GetUser(email)
		if err != nil {
			fmt.Println("Error fetching user", err)
			return
		}

		//compare password and hash
		if !utils.ComparePass(password, user.Password) {
			error := "Incorrect username or password"
			renderTemplate(w, "login", map[string]any{"Error": error})
			return
		}

		// Login successfull, populate user struct, cookie and redirect to home page
		models.CurrentUser.Email = user.Email
		models.CurrentUser.Password = user.Password

		cookie_id, _ := uuid.NewV4()
		http.SetCookie(w, &http.Cookie{
			Name:    "user_session",
			Value:   cookie_id.String(),
			Path:    "/",
			Expires: time.Now().Add(6 * time.Hour),
		})
		fmt.Println("cookie set redirecting to home")
		http.Redirect(w, r, "/", http.StatusSeeOther)
		return
	}

	renderTemplate(w, "login", models.ResponseData{IsLoggedIn: false})
}

func (fr *ConsumeRepo) RegisterHandler(w http.ResponseWriter, r *http.Request) {
	if r.Method == "POST" {
		email := r.FormValue("email")
		username := r.FormValue("username")
		password := r.FormValue("password")
		confirmPassword := r.FormValue("confirm_password")

		// Validate input format
		if err := utils.ValidateEmail(email); err != nil {
			fmt.Println("Error validating email: ", err)
			renderTemplate(w, "register", map[string]interface{}{"Error": err.Error()})
			return
		}
		if err := utils.ValidateUsername(username); err != nil {
			fmt.Println("Error username: ", err)
			renderTemplate(w, "register", map[string]interface{}{"Error": err.Error()})
			return
		}
		if err := utils.ValidatePassword(password); err != nil {
			fmt.Println("Error password: ", err)
			renderTemplate(w, "register", map[string]interface{}{"Error": err.Error()})
			return
		}

		if password != confirmPassword {
			fmt.Println("Password does not match")
			renderTemplate(w, "register", map[string]interface{}{"Error": "Passwords do not match"})
			return
		}

		hashedPass, _ := utils.HashPass(password)

		fmt.Println("password hashed")
		newuser := models.User{
			Username:       username,
			Password:       hashedPass,
			Email:          email,
			UserID:         utils.GenerateUUID(),
			ProfilePicture: "",
		}

		fmt.Println(newuser)

		err := fr.Repo.AddUser(newuser)
		if err != nil {
			renderTemplate(w, "register", map[string]interface{}{"Error": "Error creating user: " + err.Error()})
			return
		}

		// Registration successful (temp credentials)
		http.Redirect(w, r, "/login", http.StatusSeeOther)
		return
	} else if r.Method == "GET" {
		renderTemplate(w, "register", models.ResponseData{IsLoggedIn: false})
		return
	} else {
		w.WriteHeader(http.StatusMethodNotAllowed)
		return
	}
}

func Logout(w http.ResponseWriter, r *http.Request) {
	http.SetCookie(w, &http.Cookie{
		Name:    "user_session",
		Value:   "",
		Path:    "/",
		MaxAge:  -1,
		Expires: time.Unix(0, 0),
	})
	http.Redirect(w, r, "/", http.StatusSeeOther)
	return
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
	_, err := r.Cookie("user_session")
	isLoggedIn := err == nil

	data := models.ResponseData{IsLoggedIn: isLoggedIn}
	renderTemplate(w, "home", data)
	fmt.Println("in home")
}
