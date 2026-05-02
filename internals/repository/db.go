package repository

import (
	"database/sql"
)

type ForumRepository struct {
	Repo *sql.DB
}
