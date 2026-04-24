package main

import (
	"net/http"
	"html/templates"
)

func main() {
	fs := http.FileServer(http.Dir("../web/static"))

	http.Handle("/static",fs)

	http.ListenAndServe(":3000",nil)
}