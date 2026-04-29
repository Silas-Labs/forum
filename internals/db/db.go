package db

import (
	"database/sql"
	"fmt"
	"math/rand"
	"strconv"

	_ "github.com/mattn/go-sqlite3"
)

func InitDB(dbPath string) (*sql.DB, error) {
	db, err := sql.Open("sqlite3", dbPath)
	if err != nil {
		return nil, err
	}

	return db, nil
}

func InitTables(db *sql.DB) {
	createTable := "CREATE TABLE IF NOT EXISTS users(userId TEXT PRIMARY KEY NOT NULL, email TEXT NOT NULL, username TEXT NOT NULL, password TEXT NOT NULL, profile TEXT)"
	statement, err := db.Prepare(createTable)
	if err != nil {
		fmt.Println("Error: ", err)
		return
	}
	defer statement.Close()
	result, err := statement.Exec()
	if err != nil {
		fmt.Println("Error creating table: ", err)
	}

	fmt.Println(result.RowsAffected())
}


