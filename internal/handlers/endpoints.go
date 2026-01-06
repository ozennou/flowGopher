package handlers

import (
	"encoding/json"
	"log"
	"net/http"

	"flowGopher/internal/database"
	"flowGopher/internal/middleware"
)

func GetMeHandler(w http.ResponseWriter, r *http.Request) { //TODO remove this test endpoint later
	user, ok := r.Context().Value(middleware.UserKey).(*database.User)
	if !ok || user == nil {
		log.Printf("ok: %v, user: %v", ok, user)
		http.Error(w, "User not found in context (GetMeHandler)", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	response := map[string]interface{}{
		"gitlab_id": user.GitlabID,
		"email":     user.Email,
		"username":  user.Username,
	}
	if err := json.NewEncoder(w).Encode(response); err != nil {
		log.Printf("Failed to encode response: %v", err)
	}
}
