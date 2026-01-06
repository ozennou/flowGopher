package main

import (
	"log"
	"net/http"

	"flowGopher/internal/auth"
	"flowGopher/internal/database"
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
}

func main() {
	r := setupRouter()
	log.Println("Starting server on :8080")
	http.ListenAndServe(":8080", r)
}
