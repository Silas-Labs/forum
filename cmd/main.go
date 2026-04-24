package main

import (
	"fmt"
	"net/http"
	"forum/internals/handlers"
)

func main() {
	fs := http.FileServer(http.Dir("./web/static/"))
	http.Handle("/static/", http.StripPrefix("/static/", fs))
	http.HandleFunc("/", handlers.Login)
	fmt.Println("server listening on port 8080")
	http.ListenAndServe(":8080", nil)
}
