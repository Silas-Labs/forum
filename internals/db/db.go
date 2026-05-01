package db

import (
	"database/sql"
	"fmt"
	"forum/internals/models"
	"math/rand"
	"strconv"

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
	createTable := "CREATE TABLE IF NOT EXISTS users(userId TEXT PRIMARY KEY NOT NULL, email TEXT NOT NULL, username TEXT NOT NULL, password TEXT NOT NULL, profile TEXT)"
	statement, err := db.Prepare(createTable)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer statement.Close()
	result, err := statement.Exec()
	if err != nil {
		fmt.Println("Error creating table: ", err)
	}

	fmt.Println(result.RowsAffected())
}

// User Start

func AddUser(db *sql.DB, user models.User) {
	addUser, err := db.Prepare("INSERT INTO USERS VALUES(?,?,?,?,?)")
	if err != nil {
		fmt.Println("Error adding user: ", err)
		return
	}
	defer addUser.Close()
	result, err := addUser.Exec(user.UserID, user.Email,user.Username,user.Password,user.ProfilePicture)
	if err != nil {
		fmt.Println("Error creating table: ", err)
		return
	}
	fmt.Println(result.LastInsertId())
}

func ViewUsers(db *sql.DB) {
	viewUsers, err := db.Prepare("SELECT * FROM USERS")
	if err != nil {
		fmt.Println("Error retrieving user: ", err)
		return
	}
	defer viewUsers.Close()
	users, err := viewUsers.Query()
	if err != nil {
		fmt.Println("Error retrieving users: ", err)
		return
	}
	for users.Next() {
		fmt.Println(users)
	}
}

func EditUsers(db *sql.DB, user models.User) {
	editUser, err := db.Prepare("UPDATE USERS SET userId=?, email=?, username=?,password=?,profile=? WHERE userId=?")
	if err != nil {
		fmt.Println("Error updating user: ", err)
		return
	}
	defer editUser.Close()
	users, err := editUser.Exec()
	if err != nil {
		fmt.Println("Error retrieving users: ", err)
		return
	}
	fmt.Println(users.RowsAffected())
}

//End User

//Comment start
func AddComment(db *sql.DB, comment models.Comment) {
	addComment, err := db.Prepare("INSERT INTO COMMENTS(commentId,userId,postId,content,createdAt) VALUES('?','?','?','?','?')")
	if err != nil {
		fmt.Println("Error adding comment: ", err)
		return
	}
	defer addComment.Close()
	result, err := addComment.Exec(comment.CommentID,comment.UserID, comment.PostID, comment.Content, comment.CreatedAt)
	if err != nil {
		fmt.Println("Error creating table: ", err)
		return
	}
	fmt.Println(result.LastInsertId())
}

func ViewComment(db *sql.DB) {
	viewComment, err := db.Prepare("SELECT * FROM COMMENT")
	if err != nil {
		fmt.Println("Error editing comment: ", err)
		return
	}
	defer viewComment.Close()
	comments, err := viewComment.Query()
	if err != nil {
		fmt.Println("Error retrieving users: ", err)
		return
	}
	for comments.Next() {
		fmt.Println(comments)
	}
}

func EditComment(db *sql.DB,comment models.Comment) {
	editComment, err := db.Prepare("UPDATE COMMENT SET commentId=?, userId=?, postId=?, content=?, createdAt=? WHERE commentId=?")
	if err != nil {
		fmt.Println("Error editing comment: ", err)
		return
	}
	defer editComment.Close()
	result, err := editComment.Exec(comment.CommentID,comment.UserID, comment.PostID, comment.Content, comment.CreatedAt)
	if err != nil {
		fmt.Println("Error editing comment: ", err)
	}
	fmt.Println(result.LastInsertId())
}

//Comment End


//Post start
func AddPost(db *sql.DB, post models.Post) {
	addPost, err := db.Prepare("INSERT INTO POST(postId, userid, title, content, category, createdAt, image, comments) VALUES('?','?','?','?','?','?','?','?')")
	if err != nil {
		fmt.Println("Error adding post: ", err)
		return
	}
	defer addPost.Close()
	result, err := addPost.Exec(post.PostID,post.UserID,post.Title, post.Content, post.Category,post.CreatedAt, post.Image, post.Comments)
	if err != nil {
		fmt.Println("Error creating table: ", err)
		return
	}
	fmt.Println(result.LastInsertId())
}


func ViewPost(db *sql.DB) {
	viewPost, err := db.Prepare("SELECT * FROM POST")
	if err != nil {
		fmt.Println("Error Editing post: ", err)
		return
	}
	defer viewPost.Close()
	posts, err := viewPost.Query()
	if err != nil {
		fmt.Println("Error editing post table: ", err)
		return
	}

	for posts.Next(){
		fmt.Println(posts)
	}
}

func EditPost(db *sql.DB, post models.Post) {
	editPost, err := db.Prepare("UPDATE POST SET postId=?, userid=?, title=?, content=? , category=?, createdAt=?, image=?, comments=? WHERE postid=?")
	if err != nil {
		fmt.Println("Error Editing post: ", err)
		return
	}
	defer editPost.Close()
	result, err := editPost.Exec(post.PostID,post.UserID,post.Title, post.Content, post.Category,post.CreatedAt, post.Image, post.Comments)
	if err != nil {
		fmt.Println("Error editing post table: ", err)
		return
	}
	fmt.Println(result.LastInsertId())
}

//Post End