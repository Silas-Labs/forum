 package services

import (
	"forum/internals/models"
	"database/sql"
)

func CreatePost(db *sql.DB,post models.Post)error{


	query:=`
	INSERT INTO posts (user_id,title,contents,category)
	VALUES (?,?,?,?)

	`

	_,err:=db.Exec(query,post.UserID,post.Title,post.Content,post.Category)

	if err !=nil{
		return err
	}
	return nil
}



 func GetPosts(db *sql.DB)([]models.Post,error){
	query :=`
	SELECT P.id,p.user_id,p.title,p.contents,p.category,p.created_at,u.username
	FROM posts p
	JOIN users u ON p.user_id = u.id
	ORDER BY p.created_at DESC
	`
	rows,err :=db.Query(query)

	if err !=nil{
		return nil,err
	}
	defer rows.Close()

	var posts []models.Post

	for rows.Next(){
		var p models.Post
		err := rows.Scan(&p.ID,&p.UserID,&p.Title,&p.Contents,&p.Category,&p.CreatedAt,&p.Username)
		if err !=nil{
			return nil,err
		}
		posts=append(posts,p)
	}
	return posts,nil
}

func GetPostsBycategory(db *sql.DB,category string)([]models.Post,error){
	query:=`SELECT id, user_id,title,content,category,created_at
	FROM posts
	WHERE category = ?
	ORDER BY created_at DESC`

	rows,err:=db.Query(query,category)

	if err !=nil{
		return nil,err
	}

	defer rows.Close()

	var posts []models.Post

	for rows.Next(){
		var p models.Post
		err := rows.Scan(&p.ID, &p.UserID, &p.Title, &p.Content, &p.Category, &p.CreatedAt)
		if err !=nil{
			return nil,err
		}
		posts=append(posts,p)
	}
	return posts,nil
}