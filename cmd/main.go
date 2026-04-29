package main

import (
	"fmt"
	"net/http"

	"forum/internals/db"
	"forum/internals/handlers"
)

func main() {
	fmt.Println("Starting server...")

	db, err := db.InitDB("data/forum.db")
	if err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}
	defer db.Close()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/post/create", handlers.CreatePostHandler(db))
	http.HandleFunc("/posts", handlers.AllPostsHandler(db))
	http.HandleFunc("/post-comment", handlers.PostComments)

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
