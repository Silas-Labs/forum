package services

import (
	"errors"
	"database/sql"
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

func GetCommentsByPostID(db *sql.DB, postID string) ([]models.Comment, error) {
	getComment, err := db.Prepare("SELECT * FROM COMMENTS WHERE postId=?")
	if err != nil {
		return nil, errors.New("Error retrieving comment: " + err.Error())
	}
	defer getComment.Close()
	rows, err := getComment.Query(postID)
	if err != nil {
		return nil, errors.New("Error retrieving comment: " + err.Error())
	}
	var comments []models.Comment
	for rows.Next() {
		var c models.Comment
		err := rows.Scan(&c.CommentID, &c.UserID, &c.PostID, &c.Content, &c.CreatedAt)
		if err != nil {
			return nil, errors.New("Error scanning comment: " + err.Error())
		}
		comments = append(comments, c)
	}
	return comments, nil
}

//Comment End
