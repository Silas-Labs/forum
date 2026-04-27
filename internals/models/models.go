package models

import (
	"time"

	"forum/internals/utils"
)

type ResponseData struct {
	IsLoggedIn bool
	Posts      []Post
	Likes      []Like
	Comments   []Comment
}

type User struct {
	UserID         string
	Email          string
	Username       string
	Password       string
	ProfilePicture string
}

type Post struct {
	PostID    string
	UserID    string
	Title     string
	Content   string
	Category  string
	CreatedAt time.Time
	Image     string
	Comments  []Comment
}

type Comment struct {
	CommentID string
	UserID    string
	PostID    string
	Content   string
	CreatedAt time.Time
}

type Like struct {
	LikeID string
	Counts int
}

var Data = ResponseData{
	IsLoggedIn: false,
}

var CurrentUser = User{
	UserID: utils.GenerateID(),
}
