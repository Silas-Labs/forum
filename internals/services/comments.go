package services

import (
	"errors"
)

func PostCommentService(comment string) error {
	if comment == "" {
		return errors.New("Missing a comment")
	}
	return nil
}
