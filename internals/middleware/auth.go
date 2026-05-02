package middleware

// import (
// 	"net/http"
// )

import (
	"net/url"
	"net/http"
)

type Handler func(http.ResponseWriter, *http.Request)

func Authorize(next Handler) Handler {
	return func(w http.ResponseWriter, r *http.Request) {
		cookie, err := r.Cookie("user_session")

		if err != nil || cookie.Value == "" {
			nextURL := url.QueryEscape(r.URL.RequestURI())
			http.Redirect(w, r, "/login?next="+nextURL, http.StatusSeeOther)
			return
		}

		next(w, r)
	}
}


// func Authorize(next Handler) Handler {
// 	return func(w http.ResponseWriter, r *http.Request) {
// 		cookie, err := r.Cookie("user_session")

// 		if err != nil || cookie.Value == "" {
// 			http.Redirect(w, r, "/login", http.StatusSeeOther)
// 			return
// 		}
// 		next(w, r)
// 	}
// }
