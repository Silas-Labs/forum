package db

import (
	"database/sql"
	"errors"
	"fmt"
	"forum/internals/models"

	_ "github.com/mattn/go-sqlite3"
)

type User struct {
	Email    string
	Password string
	UserId   string
}

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func InitTables(db *sql.DB) {
	createUsers := `CREATE TABLE IF NOT EXISTS users(
		userId TEXT PRIMARY KEY NOT NULL, email TEXT NOT NULL, 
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

// User Start

func AddUser(db *sql.DB, user models.User) error {
	addUser, err := db.Prepare("INSERT INTO USERS VALUES(?,?,?,?,?)")
	if err != nil {
		return errors.New("Error adding user: " + err.Error())
	}
	defer addUser.Close()
	result, err := addUser.Exec(user.UserID, user.Email, user.Username, user.Password, user.ProfilePicture)
	if err != nil {
		return errors.New("Error adding user: " + err.Error())
	}
	fmt.Println(result.LastInsertId())
	return nil
}

func GetUser(db *sql.DB, email string) (*User, error) {
	user := &User{}
	viewUsers, err := db.Prepare("SELECT userId, email,password FROM USERS WHERE email=?")
	if err != nil {
		fmt.Println("Error retrieving user: ", err)
		return nil, err
	}
	defer viewUsers.Close()
	users, err := viewUsers.Query(email)
	if err != nil {
		fmt.Println("Error retrieving users: ", err)
		return nil, err
	}
	for users.Next() {
		err = users.Scan(&user.UserId, &user.Email, &user.Password)
		if err != nil {
			return nil, err
		}
	}
	return user, nil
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

// Comment start
func AddComment(db *sql.DB, comment models.Comment) {
	addComment, err := db.Prepare("INSERT INTO COMMENTS(commentId,userId,postId,content,createdAt) VALUES('?','?','?','?','?')")
	if err != nil {
		fmt.Println("Error adding comment: ", err)
		return
	}
	defer addComment.Close()
	result, err := addComment.Exec(comment.CommentID, comment.UserID, comment.PostID, comment.Content, comment.CreatedAt)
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

func EditComment(db *sql.DB, comment models.Comment) {
	editComment, err := db.Prepare("UPDATE COMMENT SET commentId=?, userId=?, postId=?, content=?, createdAt=? WHERE commentId=?")
	if err != nil {
		fmt.Println("Error editing comment: ", err)
		return
	}
	defer editComment.Close()
	result, err := editComment.Exec(comment.CommentID, comment.UserID, comment.PostID, comment.Content, comment.CreatedAt)
	if err != nil {
		fmt.Println("Error editing comment: ", err)
	}
	fmt.Println(result.LastInsertId())
}

//Comment End

// Post start
func AddPost(db *sql.DB, post models.Post) {
	addPost, err := db.Prepare("INSERT INTO POST(postId, userid, title, content, category, createdAt, image, comments) VALUES('?','?','?','?','?','?','?','?')")
	if err != nil {
		fmt.Println("Error adding post: ", err)
		return
	}
	defer addPost.Close()
	result, err := addPost.Exec(post.PostID, post.UserID, post.Title, post.Content, post.Category, post.CreatedAt, post.Image, post.Comments)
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

	for posts.Next() {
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
	result, err := editPost.Exec(post.PostID, post.UserID, post.Title, post.Content, post.Category, post.CreatedAt, post.Image, post.Comments)
	if err != nil {
		fmt.Println("Error editing post table: ", err)
		return
	}
	fmt.Println(result.LastInsertId())
}

//Post End
