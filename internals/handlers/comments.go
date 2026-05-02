package handlers

import (
	"fmt"
	"forum/internals/services"
	"net/http"
)

func PostComments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fmt.Fprintln(w, "Method not allowd", http.StatusMethodNotAllowed)
		return
	}
	comment := r.FormValue("comment")

	err := services.PostCommentService(comment)

	if err != nil {
		fmt.Fprintln(w, "Missing a comment", http.StatusBadRequest)
		return
	}
	fmt.Println(comment)
	http.Redirect(w, r, "/", http.StatusSeeOther)
}
