package models

import "time"

type Post struct {
	PostID    int
	UserID    int
	Title     string
	Content   string
	Category  string
	Username  string
	CreatedAt time.Time
}
