package routes

import (
	"flowGopher/internal/auth"
	"flowGopher/internal/handlers"
	"flowGopher/internal/middleware"

	"github.com/go-chi/chi/v5"
)

func MountHandler(r *chi.Mux) {
	r.Route("/webhooks", func(r chi.Router) {
		r.Post("/gitlab", handlers.GitLabWebhookHandler)
	})

	r.Route("/auth", func(r chi.Router) {
		r.Get("/gitlab", auth.GitlabLoginHandler)
		r.Get("/gitlab/callback", auth.GitlabCallbackHandler)
		r.Post("/refresh", auth.RefreshTokenHandler)
	})
	r.Route("/api", func(r chi.Router) {
		r.Use(middleware.AuthMiddleware)

		r.Get("/projects", handlers.ListProjectsHandler)
		r.Get("/projects/{projectID}/pipelines", handlers.GetPipelinesHandler) //TODO useless endpoint?

		r.Get("/subscribe/{projectID}", handlers.WebhookSubscribeHandler)

		r.Get("/unsubscribe/{projectID}", handlers.WebhookUnsubscribeHandler)

		r.Get("/subscriptions", handlers.ListSubscriptionsHandler)

		r.Route("/pipelines", func(r chi.Router) {
			r.Post("/rerun", handlers.RerunPipelineHandler)
			r.Post("/run", handlers.RunPipeline)
			r.Post("/cancel", handlers.CancelPipelineHandler)
			r.Post("/delete", handlers.DeletePipelineHandler)
		})

		r.Get("/me", handlers.GetMeHandler) //TODO remove this test endpoint later
	})
}
