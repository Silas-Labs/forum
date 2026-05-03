package services

import (
	"database/sql"
	"errors"
	"fmt"

	"forum/internals/models"
)

// Comment start
func AddComment(db *sql.DB, comment models.Comment) error {
	addComment, err := db.Prepare("INSERT INTO COMMENTS(commentId,userId,postId,content,createdAt) VALUES(?,?,?,?,?)")
	if err != nil {
		return errors.New("Error adding comment: " + err.Error())
	}
	defer addComment.Close()
	result, err := addComment.Exec(comment.CommentID, comment.UserID, comment.PostID, comment.Content, comment.CreatedAt)
	if err != nil {
		return errors.New("Error creating table to add comment: " + err.Error())
	}
	fmt.Println(result.LastInsertId())
	return nil
}

func ViewComment(db *sql.DB) ([]models.Post, error) {
	viewComment, err := db.Prepare(`SELECT 
    p.postId,
    p.userId,
    p.title,
    p.content,
    p.category,
    p.createdAt,
    p.image,
    COUNT(c.commentId) AS comment_count
FROM posts p
LEFT JOIN comments c 
    ON p.postId = c.postId
GROUP BY 
    p.postId, p.userId, p.title, p.content, 
    p.category, p.createdAt, p.image
ORDER BY comment_count DESC;`)
	if err != nil {
		fmt.Println("Error editing comment: ", err)
		return nil, err
	}
	defer viewComment.Close()
	comments, err := viewComment.Query()
	if err != nil {
		fmt.Println("Error retrieving users: ", err)
		return nil, err
	}

	posts := []models.Post{}
	for comments.Next() {
		var p models.Post
		var commentCount int

		err := comments.Scan(&p.PostID,
			&p.UserID,
			&p.Title,
			&p.Content,
			&p.Category,
			&p.CreatedAt,
			&p.Image,
			&commentCount)
		if err != nil {
			return nil, err
		}
		posts = append(posts, p)

	}
	return posts, nil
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

// Comment End
