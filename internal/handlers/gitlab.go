package handlers

import (
	"encoding/json"
	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/middleware"
	"log"
	"net/http"
	"strconv"

	"github.com/go-chi/chi/v5"
)

func ListProjectsHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserKey).(*database.User)

	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

	projects := gitlabTools.GetProjects(gitClient)
	if projects == nil {
		http.Error(w, "Failed to fetch projects from GitLab", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	type ProjectResponse struct {
		ID                int    `json:"id"`
		WebURL            string `json:"web_url"`
		Name              string `json:"name"`
		PathWithNamespace string `json:"path_with_namespace"`
	}

	var response []ProjectResponse
	for _, project := range projects {
		response = append(response, ProjectResponse{
			ID:                int(project.ID),
			WebURL:            project.WebURL,
			Name:              project.Name,
			PathWithNamespace: project.PathWithNamespace,
		})
	}

	json.NewEncoder(w).Encode(response)
}

func GetPipelinesHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserKey).(*database.User)

	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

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

	pipelines := gitlabTools.GetPipelines(gitClient, projectID)
	if pipelines == nil {
		http.Error(w, "Failed to fetch pipelines from GitLab", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	type PipelineResponse struct {
		ID     int    `json:"id"`
		Status string `json:"status"`
		Ref    string `json:"ref"`
		SHA    string `json:"sha"`
	}

	var response []PipelineResponse
	for _, pipeline := range pipelines {
		response = append(response, PipelineResponse{
			ID:     int(pipeline.ID),
			Status: pipeline.Status,
			Ref:    pipeline.Ref,
			SHA:    pipeline.SHA,
		})
	}

	json.NewEncoder(w).Encode(response)
}

func RerunPipelineHandler(w http.ResponseWriter, r *http.Request) {
	type GitlabRerunPipelinePayload struct {
		ID        int64 `json:"id"`
		ProjectId int   `json:"project_id"`
	}

	user := getUser(w, r)
	if user == nil {
		return
	}

	body := getBody(w, r)
	if body == nil {
		return
	}

	var payload GitlabRerunPipelinePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("json unmarshal error: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	pipelineID := payload.ID
	projectID := payload.ProjectId
	if pipelineID == 0 || projectID == 0 {
		http.Error(w, "Missing pipeline ID or project ID in request body", http.StatusBadRequest)
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

	_, err := gitlabTools.ReRunPipeline(gitClient, projectID, pipelineID)
	if err != nil {
		log.Printf("Failed to run pipeline: %v", err)
		http.Error(w, "Failed to rerun the latest pipeline: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Pipeline rerun successfully triggered",
	})
}

func RunPipeline(w http.ResponseWriter, r *http.Request) {
	type GitlabRunPipelinePayload struct {
		ProjectId int    `json:"project_id"`
		Ref       string `json:"ref"`
	}

	user := getUser(w, r)
	if user == nil {
		return
	}

	body := getBody(w, r)
	if body == nil {
		return
	}

	var payload GitlabRunPipelinePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("json unmarshal error: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	projectID := payload.ProjectId
	ref := payload.Ref
	if projectID == 0 || ref == "" {
		http.Error(w, "Missing project ID or ref in request body", http.StatusBadRequest)
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

	_, err := gitlabTools.RunPipeline(gitClient, projectID, ref)
	if err != nil {
		log.Printf("Failed to run pipeline: %v", err)
		http.Error(w, "Failed to run the pipeline: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Pipeline run successfully triggered",
	})
}

func CancelPipelineHandler(w http.ResponseWriter, r *http.Request) {
	type GitlabCancelPipelinePayload struct {
		ID        int64 `json:"id"`
		ProjectId int   `json:"project_id"`
	}

	user := getUser(w, r)
	if user == nil {
		return
	}

	body := getBody(w, r)
	if body == nil {
		return
	}

	var payload GitlabCancelPipelinePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("json unmarshal error: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	pipelineID := payload.ID
	projectID := payload.ProjectId
	if pipelineID == 0 || projectID == 0 {
		http.Error(w, "Missing pipeline ID or project ID in request body", http.StatusBadRequest)
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

	_, err := gitlabTools.CancelPipeline(gitClient, projectID, pipelineID)
	if err != nil {
		log.Printf("Failed to cancel pipeline: %v", err)
		http.Error(w, "Failed to cancel the pipeline: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Pipeline canceled successfully",
	})
}

func DeletePipelineHandler(w http.ResponseWriter, r *http.Request) {
	type GitlabDeletePipelinePayload struct {
		ID        int64 `json:"id"`
		ProjectId int   `json:"project_id"`
	}

	user := getUser(w, r)
	if user == nil {
		return
	}

	body := getBody(w, r)
	if body == nil {
		return
	}

	var payload GitlabDeletePipelinePayload
	if err := json.Unmarshal(body, &payload); err != nil {
		log.Printf("json unmarshal error: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return
	}

	pipelineID := payload.ID
	projectID := payload.ProjectId
	if pipelineID == 0 || projectID == 0 {
		http.Error(w, "Missing pipeline ID or project ID in request body", http.StatusBadRequest)
		return
	}

	gitClient := gitlabTools.Connect(user.AccessToken)
	if gitClient == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

	err := gitlabTools.DeletePipeline(gitClient, projectID, pipelineID)
	if err != nil {
		log.Printf("Failed to delete pipeline: %v", err)
		http.Error(w, "Failed to delete the pipeline: "+err.Error(), http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Pipeline deleted successfully",
	})
}

func ListSubscriptionsHandler(w http.ResponseWriter, r *http.Request) {
	user := getUser(w, r)
	if user == nil {
		return
	}

	subscriptions, err := database.GetSubscriptionsByUserID(user.GitlabID)
	if err != nil {
		log.Printf("Failed to get subscriptions: %v", err)
		http.Error(w, "Failed to get subscriptions: "+err.Error(), http.StatusInternalServerError)
		return
	}

	type SubscriptionResponse struct {
		ProjectID   int    `json:"project_id"`
		WebhookID   int64  `json:"webhook_id"`
		ProjectPath string `json:"project_path"`
	}

	var response []SubscriptionResponse
	for _, sub := range subscriptions {
		response = append(response, SubscriptionResponse{
			ProjectID:   sub.ProjectID,
			WebhookID:   sub.WebhookID,
			ProjectPath: sub.ProjectPath,
		})
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(response)
}
