package repository

import (
	"fmt"
	"forum/internals/models"
)

func (fd *ForumRepository) AddComment(comment models.Comment) {
	addComment, err := fd.Repo.Prepare("INSERT INTO COMMENTS(commentId,userId,postId,content,createdAt) VALUES('?','?','?','?','?')")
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

func (fd *ForumRepository) ViewComment() {
	viewComment, err := fd.Repo.Prepare("SELECT * FROM COMMENT")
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

func (fd *ForumRepository) EditComment(comment models.Comment) {
	editComment, err := fd.Repo.Prepare("UPDATE COMMENT SET commentId=?, userId=?, postId=?, content=?, createdAt=? WHERE commentId=?")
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
