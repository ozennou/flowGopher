package main

import (
	"log"
	"net/http"

	"flowGopher/internal/auth"
	"flowGopher/internal/database"
	"flowGopher/internal/handlers"
	"flowGopher/internal/routes"
	"flowGopher/internal/tools"

	"github.com/go-chi/chi/v5"
	"github.com/go-chi/chi/v5/middleware"
)

func setupRouter() *chi.Mux {
	r := chi.NewRouter()

	r.Use(middleware.Logger)
	routes.MountHandler(r)

	return r
}

func init() {
	tools.LoadEnv()
	database.InitDB()
	auth.InitGitlabOauthConfig()
	// Initialize webhook processor
	handlers.InitWebhookProcessor()
}

func main() {
	r := setupRouter()
	log.Println("Starting server on :8080")
	if err := http.ListenAndServe(":8080", r); err != nil {
		log.Fatalf("Server failed to start: %v", err)
	}
}
