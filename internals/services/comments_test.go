package services

import (
	"database/sql"
	"testing"

	"forum/internals/models"
	
	_ "github.com/mattn/go-sqlite3"
)


var testDBPath = "./internals/db/data/forum.db"
var db, err = sql.Open("sqlite3", testDBPath)
var testComment = models.Comment{
	CommentID: "test-comment-id",
	UserID:    "test-user-id",
	PostID:    "test-post-id",
	Content:   "This is a test comment.",
	CreatedAt: "2024-06-01 12:00:00",
}

func TestInitDB(t *testing.T) {
	_, _  = sql.Open("sqlite3", testDBPath)
	if err != nil {
		t.Error("Error testing: ", err)
	}
}

// func TestAddComment(t *testing.T) {
// 	db := TestInitDB(t)
// 	if db == nil {
// 		t.Fatal("Failed to initialize database")
// 	}
// 	var want error = nil
// 	got := AddComment(db, testComment)
// 	if got != want {
// 		t.Errorf("AddComment() = %v, want %v", got, want)
// 	}
// }
