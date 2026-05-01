package db

import (
	"database/sql"
	"fmt"
	"forum/internals/models"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func InitTables(db *sql.DB) {
	createUsers := `CREATE TABLE IF NOT EXISTS users(
		userId TEXT PRIMARY KEY NOT NULL, email TEXT NOT NULL UNIQUE, 
		username TEXT NOT NULL, password TEXT NOT NULL, profile TEXT
	)`

	createComments := `CREATE TABLE IF NOT EXISTS comments(
		commentId TEXT PRIMARY KEY NOT NULL,
		userId TEXT NOT NULL,
		postId TEXT NOT NULL,
		content TEXT NOT NULL,
		createdAt TEXT NOT NULL
	)`

	createPosts := `CREATE TABLE IF NOT EXISTS posts(
		postId TEXT PRIMARY KEY NOT NULL,
		userId TEXT NOT NULL,
		title TEXT NOT NULL,
		content TEXT NOT NULL,
		category TEXT NOT NULL,
		createdAt TEXT NOT NULL,
		comments TEXT
	)`
	users, err := db.Prepare(createUsers)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	comments, err := db.Prepare(createComments)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	posts, err := db.Prepare(createPosts)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer users.Close()
	defer comments.Close()
	defer posts.Close()

	result, err := users.Exec()
	_ = result
	if err != nil {
		fmt.Println("Error creating table USERS: ", err)
		return
	}
	fmt.Println("Table Users created...")

	result, err = comments.Exec()
	if err != nil {
		fmt.Println("Error creating table COMMENTS: ", err)
		return
	}
	fmt.Println("Table Comments created...")

	result, err = posts.Exec()
	if err != nil {
		fmt.Println("Error creating table POSTS: ", err)
		return
	}
	fmt.Println("Table Posts created...")

	rows, err := db.Query("select name from sqlite_master where type='table'")
	if err != nil {
		fmt.Println("Could not get tables")
		return
	}
	defer rows.Close()

}
