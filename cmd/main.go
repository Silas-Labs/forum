package main

import (
	"fmt"
	"net/http"

	DB "forum/internals/db"
	"forum/internals/handlers"
	"forum/internals/middleware"
)

func main() {
	fmt.Println("Starting server...")

	fmt.Println("Initializing DB...")
	db, err := DB.InitDB("./internals/db/data/forum.db")
	if err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}
	defer db.Close()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))
	http.HandleFunc("/", handlers.HomeHandler(db))
	http.HandleFunc("/login", handlers.LoginHandler(db))
	http.HandleFunc("/register", handlers.RegisterHandler(db))
	http.HandleFunc("/logout", handlers.Logout)
	http.HandleFunc("/post/create", handlers.CreatePostHandler(db))
	http.HandleFunc("/posts", handlers.AllPostsHandler(db))
	http.HandleFunc("/post-comment", middleware.Authorize(middleware.Handler(handlers.CommentHandler(db))))
	http.HandleFunc("/comments", handlers.ViewPostHandler(db))

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
