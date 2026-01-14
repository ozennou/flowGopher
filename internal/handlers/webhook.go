package handlers

import (
	"encoding/json"
	"flowGopher/internal/gitlabTools"
	"fmt"
	"log"
	"net/http"
	"os"
	"strconv"
	"strings"

	"github.com/go-chi/chi/v5"
)

// GitLabPipelineEvent models the subset of fields we care about from GitLab's Pipeline Hook payload.
type GitLabPipelineEvent struct {
	ObjectKind       string `json:"object_kind"`
	ObjectAttributes struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
		Ref    string `json:"ref"`
		SHA    string `json:"sha"`
		Source string `json:"source"`
		// Timestamps are strings in webhook payloads; keep them as-is to avoid parse errors.
		CreatedAt  string `json:"created_at"`
		FinishedAt string `json:"finished_at"`
	} `json:"object_attributes"`
	Project struct {
		ID                int    `json:"id"`
		Name              string `json:"name"`
		PathWithNamespace string `json:"path_with_namespace"`
		WebURL            string `json:"web_url"`
	} `json:"project"`
	User struct {
		ID       int    `json:"id"`
		Name     string `json:"name"`
		Username string `json:"username"`
		Email    string `json:"email"`
	} `json:"user"`
	Commit struct {
		ID        string `json:"id"`
		Message   string `json:"message"`
		Timestamp string `json:"timestamp"`
		URL       string `json:"url"`
		Author    struct {
			Name  string `json:"name"`
			Email string `json:"email"`
		} `json:"author"`
	} `json:"commit"`
}

var pipelineEventsCh chan GitLabPipelineEvent

// InitWebhookProcessor initializes the buffered queue and starts the processor goroutine.
func InitWebhookProcessor() {
	if pipelineEventsCh != nil {
		return
	}
	pipelineEventsCh = make(chan GitLabPipelineEvent, 100)
	go processPipelineEvents()
}

func processPipelineEvents() {
	for evt := range pipelineEventsCh {
		// Minimal processing for now: log pipeline updates.
		log.Printf("[webhook] pipeline_id=%d project_id=%d status=%s ref=%s sha=%s",
			evt.ObjectAttributes.ID,
			evt.Project.ID,
			evt.ObjectAttributes.Status,
			evt.ObjectAttributes.Ref,
			evt.ObjectAttributes.SHA,
		)
		// TODO: persist/update state, notify subscribers, etc.
	}
}

func GitLabWebhookHandler(w http.ResponseWriter, r *http.Request) {
	secret := os.Getenv("GITLAB_WEBHOOK_SECRET")
	if secret == "" {
		log.Printf("[webhook] missing GITLAB_WEBHOOK_SECRET env")
		http.Error(w, "Server not configured", http.StatusInternalServerError)
		return
	}

	token := r.Header.Get("X-Gitlab-Token")
	if token == "" || token != secret {
		log.Printf("[webhook] invalid secret token")
		http.Error(w, "Invalid signature", http.StatusUnauthorized)
		return
	}

	event := r.Header.Get("X-Gitlab-Event")
	if event == "" || event != "Pipeline Hook" {
		log.Printf("[webhook] unsupported event: %s", event)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ignored"))
		return
	}

	body := getBody(w, r)
	if body == nil {
		return
	}

	var payload GitLabPipelineEvent
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("[webhook] json unmarshal error: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	if strings.ToLower(payload.ObjectKind) != "pipeline" {
		log.Printf("[webhook] object_kind not pipeline: %s", payload.ObjectKind)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ignored"))
		return
	}

	// Enqueue without blocking. If full, drop and log to avoid webhook timeout.
	select {
	case pipelineEventsCh <- payload:
		// ok
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("ok"))
	default:
		log.Printf("[webhook] queue full, dropping event pipeline_id=%d", payload.ObjectAttributes.ID)
		w.WriteHeader(http.StatusOK)
		w.Write([]byte("queuedropped"))
	}
}

func WebhookSubscribeHandler(w http.ResponseWriter, r *http.Request) {
	projectIdStr := chi.URLParam(r, "projectID")
	if projectIdStr == "" {
		http.Error(w, "Missing project_id in URL path", http.StatusBadRequest)
		return
	}

	projectID, err := strconv.Atoi(projectIdStr)
	if err != nil {
		http.Error(w, "Invalid project_id in URL path", http.StatusBadRequest)
		return
	}

	user := getUser(w, r)
	if user == nil {
		return
	}

	webhookSecret := os.Getenv("GITLAB_WEBHOOK_SECRET")
	if webhookSecret == "" {
		log.Printf("[webhook] missing GITLAB_WEBHOOK_SECRET env")
		http.Error(w, "Server not configured", http.StatusInternalServerError)
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to connect to GitLab", http.StatusInternalServerError)
		return
	}

	baseURL := os.Getenv("BASEURL")
	if baseURL == "" {
		baseURL = "http://localhost:8080" // fallback for development
	}
	webhookURL := fmt.Sprintf("%s/webhooks/gitlab", baseURL)

	hook, err := gitlabTools.AddProjectWebhook(gitClient, projectID, webhookURL, webhookSecret)
	if err != nil {
		log.Printf("Failed to add webhook to project %d: %v", projectID, err)
		http.Error(w, "Failed to add webhook", http.StatusInternalServerError)
		return
	}

	if hook == nil {
		http.Error(w, "Webhook already exists", http.StatusConflict)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Webhook successfully created",
		"hook": map[string]interface{}{
			"id":  hook.ID,
			"url": hook.URL,
		},
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}

func WebhookUnsubscribeHandler(w http.ResponseWriter, r *http.Request) {
	projectIdStr := chi.URLParam(r, "projectID")
	if projectIdStr == "" {
		http.Error(w, "Missing project_id in URL path", http.StatusBadRequest)
		return
	}

	projectID, err := strconv.Atoi(projectIdStr)
	if err != nil {
		http.Error(w, "Invalid project_id in URL path", http.StatusBadRequest)
		return
	}

	baseURL := os.Getenv("BASEURL")
	if baseURL == "" {
		baseURL = "http://localhost:8080" // fallback for development
	}
	webhookURL := fmt.Sprintf("%s/webhooks/gitlab", baseURL)

	user := getUser(w, r)
	if user == nil {
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to connect to GitLab", http.StatusInternalServerError)
		return
	}

	err = gitlabTools.RemoveProjectWebhooks(gitClient, projectID, webhookURL)
	if err != nil {
		log.Printf("Failed to remove webhooks from project %d: %v", projectID, err)
		http.Error(w, "Failed to remove webhooks", http.StatusInternalServerError)
		return
	}

	response := map[string]interface{}{
		"success": true,
		"message": "Webhooks successfully removed",
	}

	w.Header().Set("Content-Type", "application/json")
	json.NewEncoder(w).Encode(response)
}
