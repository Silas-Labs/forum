package handlers


import (
	"fmt"
	"html/template"
	"net/http"
)

func Login(w http.ResponseWriter, req *http.Request) {
	tmpl, err := template.ParseFiles("web/pages/index.html")
	if err != nil {
		fmt.Fprintf(w, "Server error: %v", http.StatusInternalServerError)
	}
	tmpl.Execute(w, "")
}