package services

import (
	"encoding/base64"
	"encoding/json"
	"net/http"

	"forum/internals/models"
)

func GetCookieValue(r *http.Request, name string) (struct {
	Cookie_id string
	User      models.User
}, error,
) {
	cookie, err := r.Cookie(name)

	if err != nil || cookie.Value == "" {
		return struct {
			Cookie_id string
			User      models.User
		}{}, err
	}

	cookieString, _ := base64.StdEncoding.DecodeString(cookie.Value)
	cookies := struct {
		Cookie_id string
		User      models.User
	}{}
	json.Unmarshal([]byte(cookieString), &cookies)

	return cookies, nil
}
