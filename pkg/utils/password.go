package utils

import "golang.org/x/crypto/bcrypt"

func HashPass(password string) (string, error) {
	hash, err := bcrypt.GenerateFromPassword([]byte(password), 10)
	if err != nil {
		return "Error", err
	}
	return string(hash), nil
}

func ComparePass(password, hash string) bool {
	hashed := bcrypt.CompareHashAndPassword([]byte(hash), []byte(password))
	return hashed == nil
}
