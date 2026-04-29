package handlers


import (
	"fmt"
	"net/http"
)

func PostComments(w http.ResponseWriter, r *http.Request) {
	if r.Method != http.MethodPost {
		fmt.Fprintln(w, "Method not allowd", http.StatusMethodNotAllowed)
		return
	}
	fmt.Println(r)
}
