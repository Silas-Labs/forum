package handlers

import (
	"net/http"
	"html/template"
)

func LoginHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "login", nil)
}

func RegisterHandler(w http.ResponseWriter, r *http.Request) {
	renderTemplate(w, "register", nil)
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
