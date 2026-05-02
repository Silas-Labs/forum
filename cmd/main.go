package main

import (
	"fmt"
	"net/http"

	DB "forum/internals/db"
	"forum/internals/handlers"
	m "forum/internals/middleware"
	"forum/internals/repository"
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
	repo := &repository.ForumRepository{Repo: db}
	handlerConn := &handlers.ConsumeRepo{Repo:repo}
	defer db.Close()

	http.Handle("/static/", http.StripPrefix("/static/", http.FileServer(http.Dir("web/static/"))))
	http.HandleFunc("/", handlers.HomeHandler)
	http.HandleFunc("/login", handlerConn.LoginHandler)
	http.HandleFunc("/register", handlerConn.RegisterHandler)
	http.HandleFunc("/logout", handlers.Logout)
	http.HandleFunc("/post/create", m.Authorize(handlerConn.CreatePostHandler))
	http.HandleFunc("/posts", handlerConn.AllPostsHandler)
	http.HandleFunc("/post-comment", m.Authorize(handlers.PostComments))
	http.HandleFunc("/like-post", m.Authorize(handlerConn.AddLike))
	http.HandleFunc("/dislike-post", m.Authorize(handlerConn.DisLike))


	fmt.Println("Server is running on http://localhost:8080")
	http.ListenAndServe(":8080", nil)
}
