package main

import (
	"log"
	"net/http"

	"flowGopher/internal/auth"
	"flowGopher/internal/database"

	"github.com/go-chi/chi/v5"
)

func setupRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Get("/auth/gitlab", auth.GitlabLoginHandler)
	r.Get("/auth/gitlab/callback", auth.GitlabCallbackHandler)

	return r
}

func main() {
	r := setupRouter()
	database.InitDB()
	log.Println("Starting server on :8080")
	http.ListenAndServe(":8080", r)
}
