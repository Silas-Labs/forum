package services

import (
	"database/sql"
	"forum/internals/models"
)

func AddDislike(db *sql.DB, dislike models.Dislike) error {
	dislikee, err := db.Prepare("INSERT INTO dislikes (dislikeId, counts, userId, postId) VALUES (?, ?, ?, ?)")
	if err != nil {
		return err
	}
	defer dislikee.Close()

	_, err = dislikee.Exec(dislike.DislikeID, dislike.Counts, dislike.UserID, dislike.PostID)
	if err != nil {
		return err
	}

	return nil
}

func GetDislikeCount(db *sql.DB, postID string) (int, error) {
	var count int
	err := db.QueryRow("SELECT SUM(counts) FROM dislikes WHERE postId = ?", postID).Scan(&count)
	if err != nil {
		return 0, err
	}
	return count, nil
}
