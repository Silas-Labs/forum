package models

import (
	
	"forum/pkg/utils"
)

type ResponseData struct {
	IsLoggedIn bool
	Posts      []Post
	Likes      []Like
	Comments   []Comment
	Error string
}

type PostPageData struct {
	IsLoggedIn bool
	Post       Post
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
	CreatedAt string
	Image     string
}

type Comment struct {
	CommentID string
	UserID    string
	PostID    string
	Content   string
	CreatedAt string
}

type Like struct {
	LikeID string
	Counts int
}

var Data = ResponseData{
	IsLoggedIn: false,
}

var CurrentUser = User{
	UserID: utils.GenerateUUID(),
}
