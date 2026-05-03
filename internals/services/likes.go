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

func RemoveLike(db *sql.DB, userID string, postID string) error {
	_, err := db.Exec("DELETE FROM likes WHERE userId = ? AND postId = ?", userID, postID)
	if err != nil {
		return err
	}

	return nil
}

func HasUserLiked(db *sql.DB, userID string, postID string) (bool, error) {
	var likeID string
	err := db.QueryRow("SELECT likeId FROM likes WHERE userId = ? AND postId = ?", userID, postID).Scan(&likeID)
	if err != nil {
		if err == sql.ErrNoRows {
			return false, nil
		}
		return false, err
	}
	return true, nil
}	

func GetLikeCount(db *sql.DB, postID string) (int, error) {
	var count int
	err := db.QueryRow("SELECT SUM(*) FROM likes WHERE postId = ?", postID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
