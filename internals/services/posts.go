 package services
 func GetPosts(db *sql.DB)([]models.Post,error){
	query :=`
	SELECT P.id,p.user_id,p.title,p.content,p.category,p.created_at,u.username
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
		err := rows.Scan(&p.ID,&p.UserID,&p.Title,&p.Content,&p.Category,&p.CreatedAt,&p.Username)
		if err !=nil{
			return nil,err
		}
		posts=append(posts,p)
	}
	return posts,nil
}