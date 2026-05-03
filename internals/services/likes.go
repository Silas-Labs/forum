package services

import (
	"database/sql"
	"forum/internals/models"
)

func AddLike(db *sql.DB, like models.Like) error {
	likee, err := db.Prepare("INSERT INTO likes (likeId, counts, userId, postId) VALUES (?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer likee.Close()

	_, err = likee.Exec(like.LikeID, like.Counts, like.UserID, like.PostID)
	if err != nil {
		return err
	}

	return nil
}

func GetLikeCount(db *sql.DB, postID string) (int, error) {
	var count int
	err := db.QueryRow("SELECT SUM(counts) FROM likes WHERE postId = ?", postID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
