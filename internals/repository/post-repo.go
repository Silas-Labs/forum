package repository

import (
	"fmt"
	"forum/internals/models"
)

func (fd *ForumRepository) AddPost(post models.Post) {
	addPost, err := fd.Repo.Prepare("INSERT INTO POST(postId, userid, title, content, category, createdAt, image, comments) VALUES('?','?','?','?','?','?','?','?')")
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

func (fd *ForumRepository) ViewPost() {
	viewPost, err := fd.Repo.Prepare("SELECT * FROM POST")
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

func (fd *ForumRepository) EditPost(post models.Post) {
	editPost, err := fd.Repo.Prepare("UPDATE POST SET postId=?, userid=?, title=?, content=? , category=?, createdAt=?, image=?, comments=? WHERE postid=?")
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

func (fd *ForumRepository) CreatePost(post models.Post) error {

	query := `
	INSERT INTO posts (user_id,title,contents,category)
	VALUES (?,?,?,?)

	`

	_, err := fd.Repo.Exec(query, post.UserID, post.Title, post.Content, post.Category)

	if err != nil {
		return err
	}
	return nil
}

func (fd *ForumRepository) GetPosts() ([]models.Post, error) {
	query := `
	SELECT P.id,p.user_id,p.title,p.contents,p.category,p.created_at
	FROM posts p
	JOIN users u ON p.user_id = u.id
	ORDER BY p.created_at DESC
	`
	rows, err := fd.Repo.Query(query)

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
