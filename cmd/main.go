package main

import (
	"fmt"
	"net/http"

	DB "forum/internals/db"
	"forum/internals/handlers"
)

func main() {
	fmt.Println("Starting server...")

	fmt.Println("Initializing DB...")
	db, err := DB.InitDB("./internals/db/data/forum.db")
	if err != nil {
		fmt.Println("Error initializing database:", err)
		return
	}
	DB.InitTables(db)
	defer db.Close()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))
	http.HandleFunc("/login", handlers.LoginHandler(db))
	http.HandleFunc("/register", handlers.RegisterHandler(db))
	http.HandleFunc("/post/create", handlers.CreatePostHandler(db))
	http.HandleFunc("/posts", handlers.AllPostsHandler(db))
	http.HandleFunc("/", handlers.HomeHandler)

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
