package services

import (
	"database/sql"
	"fmt"
	"forum/internals/models"
)

/*
func CreatePost(db *sql.DB, post models.Post) error {

	query := `
	INSERT INTO posts (user_id,title,contents,category)
	VALUES (?,?,?,?)

	`

	_, err := db.Exec(query, post.UserID, post.Title, post.Content, post.Category)

	if err != nil {
		return err
	}
	return nil
}

func GetPosts(db *sql.DB) ([]models.Post, error) {
	query := `
	SELECT P.id,p.user_id,p.title,p.contents,p.category,p.created_at
	FROM posts p
	JOIN users u ON p.user_id = u.id
	ORDER BY p.created_at DESC
	`
	rows, err := db.Query(query)

	if err != nil {
		return nil, err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next() {
		var p models.Post
		err := rows.Scan(&p.PostID, &p.UserID, &p.Title, &p.Content, &p.Category, &p.CreatedAt)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)
	}
	return posts, nil
}
*/

// Post start
func AddPost(db *sql.DB, post models.Post) error {
	addPost, err := db.Prepare("INSERT INTO POST(postId, userid, title, content, category, createdAt, image, comments) VALUES('?','?','?','?','?','?','?','?')")
	if err != nil {
		fmt.Println("Error adding post: ", err)
		return err
	}
	defer addPost.Close()
	result, err := addPost.Exec(post.PostID, post.UserID, post.Title, post.Content, post.Category, post.CreatedAt, post.Image, post.Comments)
	if err != nil {
		fmt.Println("Error creating table: ", err)
		return err
	}
	fmt.Println(result.LastInsertId())
	return nil
}

func ViewPost(db *sql.DB) error {
	viewPost, err := db.Prepare("SELECT * FROM POST")
	if err != nil {
		fmt.Println("Error Editing post: ", err)
		return err
	}
	defer viewPost.Close()
	posts, err := viewPost.Query()
	if err != nil {
		fmt.Println("Error editing post table: ", err)
		return err
	}

	for posts.Next() {
		fmt.Println(posts)
	}
	return nil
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
