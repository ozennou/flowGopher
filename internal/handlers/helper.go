package handlers

import (
	"fmt"
	"io"
	"log"
	"net/http"
	"os"
	"strings"

	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/middleware"
	"flowGopher/internal/tools"

	gitlab "gitlab.com/gitlab-org/api/client-go"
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

func WebhookSubscribeHelper(w http.ResponseWriter, r *http.Request, user *database.User, projectID int, gitClient *gitlab.Client) bool {
	webhookSecret := os.Getenv("GITLAB_WEBHOOK_SECRET")
	if webhookSecret == "" {
		log.Printf("[webhook] missing GITLAB_WEBHOOK_SECRET env")
		http.Error(w, "Server not configured", http.StatusInternalServerError)
		return false
	}

	baseURL := os.Getenv("BASEURL")
	if baseURL == "" {
		log.Printf("[webhook] missing BASEURL env")
		http.Error(w, "Server not configured", http.StatusInternalServerError)
		return false
	}
	webhookURL := fmt.Sprintf("%s/webhooks/gitlab", baseURL)

	hook := tools.IsWebhookExist(gitClient, projectID, webhookURL)
	webhookExistInGitlab := hook != nil
	_ = webhookExistInGitlab
	webhookExistInDb := database.IsWebhookExistInDatabase(user.GitlabID, projectID)
	_ = webhookExistInDb

	if !webhookExistInGitlab {
		var err error
		hook, err = gitlabTools.AddProjectWebhook(gitClient, projectID, webhookURL, webhookSecret)
		if err != nil {
			log.Printf("[webhook] failed to add webhook to project %d: %v", projectID, err)
			http.Error(w, "Failed to add webhook", http.StatusInternalServerError)
			return false
		}
	} else if !webhookExistInDb {
		err := database.SubscribeUserToProject(user.GitlabID, projectID, hook.ID, gitlabTools.GetProjectById(gitClient, projectID))
		if err != nil {
			log.Printf("[webhook] failed to subscribe user %d to project %d: %v", user.GitlabID, projectID, err)
			http.Error(w, "Failed to subscribe to project", http.StatusInternalServerError)
			return false
		}
	}

	return !webhookExistInDb
}
