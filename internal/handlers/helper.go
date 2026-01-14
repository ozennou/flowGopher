package handlers

import (
	"io"
	"log"
	"net/http"
	"strings"

	"flowGopher/internal/database"
	"flowGopher/internal/middleware"
)

func getUser(w http.ResponseWriter, r *http.Request) *database.User {
	user, ok := r.Context().Value(middleware.UserKey).(*database.User)

	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
		return nil
	}
	return user
}

func getBody(w http.ResponseWriter, r *http.Request) []byte {
	ct := r.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
		return nil
	}

	const maxBodyBytes = int64(2 << 20) // 2MB
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("read body error: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return nil
	}
	return body
}