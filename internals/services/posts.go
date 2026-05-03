package services

import (
	"database/sql"
	"fmt"
	"forum/internals/models"
)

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

func GetPostById(db *sql.DB, postId string) (*models.Post, error) {
	post := &models.Post{}
	viewPost, err := db.Prepare("SELECT * FROM POSTS WHERE postId=?")
	if err != nil {
		fmt.Println("Error retrieving post: ", err)
		return nil, err
	}
	defer viewPost.Close()
	posts, err := viewPost.Query(postId)
	if err != nil {
		fmt.Println("Error retrieving post: ", err)
		return nil, err
	}
	for posts.Next() {
		err = posts.Scan(&post.PostID, &post.UserID, &post.Title, &post.Content, &post.Category, &post.CreatedAt, &post.Image)
		if err != nil {
			return nil, err
		}
	}
	return post, nil
}
