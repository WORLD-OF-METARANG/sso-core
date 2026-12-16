package httpapi

import (
	"net/http"
	"strings"
)

func redirect(w http.ResponseWriter, target string, status int) {
	if target == "" || strings.ContainsAny(target, "\r\n") {
		http.Error(w, "invalid redirect", http.StatusInternalServerError)
		return
	}
	w.Header().Set("Location", target)
	w.WriteHeader(status)
}
