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
	defer db.Close()

	fmt.Println("Initializing tables...")
	DB.InitTables(db)

	fmt.Println("Populating users...")
	DB.AddUser(db)

	fmt.Println("Retrieve users...")
	DB.ViewUsers(db)


	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))
	http.HandleFunc("/login", handlers.LoginHandler)
	http.HandleFunc("/register", handlers.RegisterHandler)
	http.HandleFunc("/post/create", handlers.CreatePostHandler(db))
	http.HandleFunc("/posts", handlers.AllPostsHandler(db))
	http.HandleFunc("/", handlers.HomeHandler)
	

	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
