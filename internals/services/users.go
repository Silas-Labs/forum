package services

import (
	"database/sql"
	"fmt"
	"forum/internals/models"
)

type User struct {
	Email    string
	Password string
	UserId   string
}

func AddUser(db *sql.DB, user models.User) {
	addUser, err := db.Prepare("INSERT INTO USERS VALUES(?,?,?,?,?)")
	if err != nil {
		fmt.Println("Error adding user: ", err)
		return
	}
	defer addUser.Close()
	result, err := addUser.Exec(user.UserID, user.Email, user.Username, user.Password, user.ProfilePicture)
	if err != nil {
		fmt.Println("Error creating table: ", err)
		return
	}
	fmt.Println(result.LastInsertId())
}

func GetUser(db *sql.DB, email string) (*User, error) {
	user := &User{}
	viewUsers, err := db.Prepare("SELECT userId, email,password FROM USERS WHERE email=?")
	if err != nil {
		fmt.Println("Error retrieving user: ", err)
		return nil, err
	}
	defer viewUsers.Close()
	users, err := viewUsers.Query(email)
	if err != nil {
		fmt.Println("Error retrieving users: ", err)
		return nil, err
	}
	for users.Next() {
		err = users.Scan(&user.UserId, &user.Email, &user.Password)
		if err != nil {
			return nil, err
		}
	}
	return user, nil
}

func EditUsers(db *sql.DB, user models.User) {
	editUser, err := db.Prepare("UPDATE USERS SET userId=?, email=?, username=?,password=?,profile=? WHERE userId=?")
	if err != nil {
		fmt.Println("Error updating user: ", err)
		return
	}
	defer editUser.Close()
	users, err := editUser.Exec()
	if err != nil {
		fmt.Println("Error retrieving users: ", err)
		return
	}
	fmt.Println(users.RowsAffected())
}

//End User
