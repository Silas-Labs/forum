package handlers

import (
	"fmt"
	"net/http"
)

func (fr *ConsumeRepo) AddLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fmt.Fprintln(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	post_id := r.URL.Query().Get("post_id")

	if post_id == "" {
		fmt.Fprintln(w, "Bad request missing post id", http.StatusBadRequest)
		return
	}
	fmt.Println(post_id)
	http.Redirect(w,r,"/", http.StatusSeeOther)
}

func (fr *ConsumeRepo) DisLike(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodGet {
		fmt.Fprintln(w, "Method not allowed", http.StatusMethodNotAllowed)
		return
	}
	post_id := r.URL.Query().Get("post_id")

	if post_id == "" {
		fmt.Fprintln(w, "Bad request missing post id", http.StatusBadRequest)
		return
	}
	fmt.Println(post_id)
	http.Redirect(w,r,"/", http.StatusSeeOther)
}