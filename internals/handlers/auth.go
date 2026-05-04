package handlers

import (
	"database/sql"
	"encoding/base64"
	"encoding/json"
	"fmt"
	"html/template"
	"net/http"
	"strings"
	"time"
	"unicode"

	"forum/internals/models"
	"forum/internals/services"
	"forum/internals/utils"

	"github.com/gofrs/uuid"
)

func LoginHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			email := r.FormValue("email")
			password := r.FormValue("password")
			// get user from db
			user, err := services.GetUser(db, email)
			if err != nil {
				RenderError(w, http.StatusInternalServerError, "We couldn't access your account data right now.")
				return
			}
			// compare password and hash
			if !utils.ComparePass(password, user.Password) {
				error := "Incorrect username or password"
				renderTemplate(w, "login", map[string]any{"Error": error})
				return
			}
			// Login successfull, populate user struct, cookie and redirect to home page
			var currentUser models.User
			currentUser.Email = user.Email
			currentUser.Password = user.Password
			currentUser.ProfilePicture = user.ProfilePicture
			currentUser.UserID = user.UserID
			currentUser.Username = user.Username

			// check if session already exists
			var existingSession string

			err = db.QueryRow(
				"SELECT sessionId FROM sessions WHERE userId = ?",
				user.UserID,
			).Scan(&existingSession)

			if err == nil {
				// session exists
				w.WriteHeader(http.StatusConflict)
				w.Write([]byte("Another session is already active. Please log out first."))
				return
			}

			if err != nil && err != sql.ErrNoRows {
				// real database error
				http.Error(w, "Internal server error", http.StatusInternalServerError)
				fmt.Println("DB error:", err)
				return
			}

			cookie := struct {
				Cookie_id string
				User      models.User
			}{}
			cookie_id, _ := uuid.NewV4()

			_, err = db.Exec(`
    INSERT INTO sessions (sessionId, userId, createdAt, expiresAt)
    VALUES (?, ?, ?, ?)
`, cookie_id.String(), user.UserID, time.Now(), time.Now().Add(6*time.Hour))
			if err != nil {
				fmt.Println("Error creating session:", err)
				return
			}

			cookie.Cookie_id = cookie_id.String()
			cookie.User = currentUser
			// parse to byte slice
			data, _ := json.Marshal(cookie)
			encoded := base64.StdEncoding.EncodeToString(data)
			http.SetCookie(w, &http.Cookie{
				Name:    "user_session",
				Value:   encoded,
				Path:    "/",
				Expires: time.Now().Add(6 * time.Hour),
			})
			println(string(data))
			fmt.Println("cookie set redirecting to home")
			http.Redirect(w, r, "/", http.StatusSeeOther)
			return
		}else if r.Method=="GET" {
			renderTemplate(w, "login", models.ResponseData{IsLoggedIn: false}) 
		}else {
			RenderError(w,http.StatusBadRequest,"Bad request")
		}
	}
}

func RegisterHandler(database *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.Method == "POST" {
			email := r.FormValue("email")
			username := r.FormValue("username")
			password := r.FormValue("password")
			confirmPassword := r.FormValue("confirm_password")

			// Validate input format

			if err := utils.ValidateEmail(email); err != nil {
				RenderError(w, http.StatusBadRequest, err.Error())
				return
			}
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

			hashedPass, _ := utils.HashPass(password)

			newuser := models.User{
				Username:       username,
				Password:       hashedPass,
				Email:          strings.ToLower(email),
				UserID:         utils.GenerateUUID(),
				ProfilePicture: "",
			}

			err:=services.AddUser(database, newuser)
if err != nil {
    RenderError(w, http.StatusInternalServerError, "Failed to create your account. Please try again.")
    return
}
			// Registration successful (temp credentials)
			http.Redirect(w, r, "/login", http.StatusSeeOther)
			return
		} else if r.Method == "GET" {
			renderTemplate(w, "register", models.ResponseData{IsLoggedIn: false})
			return
		} else {
			RenderError(w, http.StatusBadRequest, "Invalid Request Method")			
			return
		}
	}
}

func Logout(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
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
		_, err = db.Exec("DELETE FROM sessions WHERE userId = ?", cookies.User.UserID)

		http.SetCookie(w, &http.Cookie{
			Name:    "user_session",
			Value:   "",
			Path:    "/",
			MaxAge:  -1,
			Expires: time.Unix(0, 0),
		})
		http.Redirect(w, r, "/", http.StatusSeeOther)
	}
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

func HomeHandler(db *sql.DB) http.HandlerFunc {
	return func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/" {
			RenderError(w, http.StatusNotFound, "The page you are looking for does not exist.")
			return
		}
		_, err := r.Cookie("user_session")
		isLoggedIn := err == nil

		initialPosts, err := services.ViewPost(db) // pass db, not nil
if err != nil {
    RenderError(w, http.StatusInternalServerError, "Database connection failed.")
    return
}
		if isLoggedIn {
			// get cookie
			cookie, _ := r.Cookie("user_session")
			// parse to []bytes
			decoded, _ := base64.StdEncoding.DecodeString(cookie.Value)
			// Unmarshall to struct
			cookies := struct {
				Cookie_id string
				User      models.User
			}{}
			json.Unmarshal([]byte(decoded), &cookies)
			// Get user
			user := cookies.User
			initials := ""
			// Get first Letter and change it to caps
			for _, v := range user.Username {
				if unicode.IsLetter(v) {
					initials += strings.ToUpper(string(v))
					break
				}
			}
			// dpass template data to page
			data := models.ResponseData{IsLoggedIn: isLoggedIn, Posts: initialPosts, User: user, Initials: initials}
			renderTemplate(w, "home", data)
		} else {
			data := models.ResponseData{IsLoggedIn: isLoggedIn, Posts: initialPosts}
			renderTemplate(w, "home", data)
		}
	}
}


func RenderError(w http.ResponseWriter, status int, message string) {
    // If no message is provided, use the official HTTP text
    if message == "" {
        message = http.StatusText(status)
    }

    data := models.ResponseData{
        IsLoggedIn: false,
        StatusCode: status,
        Error:      message,
    }

    // Set the actual HTTP header status
    w.WriteHeader(status)
    // Render the new error page
    renderTemplate(w, "error", data)
}