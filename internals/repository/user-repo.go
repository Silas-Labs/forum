package repository

import (
	"errors"
	"fmt"
	"forum/internals/models"
)

func (fdb *ForumRepository) AddUser(user models.User) error {

	addUser, err := fdb.Repo.Prepare("INSERT INTO USERS VALUES(?,?,?,?,?)")
	if err != nil {
		return errors.New("Error adding user: " + err.Error())
	}
	defer addUser.Close()
	result, err := addUser.Exec(user.UserID, user.Email, user.Username, user.Password, user.ProfilePicture)
	if err != nil {
		return errors.New("Error adding user: " + err.Error())
	}
	fmt.Println(result.LastInsertId())
	return nil
}

func (fdb *ForumRepository) GetUser(email string) (*models.User, error) {
	user := &models.User{}
	viewUsers, err := fdb.Repo.Prepare("SELECT userId, email,password FROM USERS WHERE email=?")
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
		err = users.Scan(&user.UserID, &user.Email, &user.Password)
		if err != nil {
			return nil, err
		}
	}
	return user, nil
}

func (fdb *ForumRepository) EditUsers(user models.User) {
	editUser, err := fdb.Repo.Prepare("UPDATE USERS SET userId=?, email=?, username=?,password=?,profile=? WHERE userId=?")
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
