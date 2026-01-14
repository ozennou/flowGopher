package handlers

import (
	"encoding/json"
	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/middleware"
	"io"
	"log"
	"net/http"
	"strconv"
	"strings"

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

	user, body := handlerHelper(w, r)
	if user == nil || body == nil {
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
		http.Error(w, "Failed to rerun the latest pipeline", http.StatusInternalServerError)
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

	user, body := handlerHelper(w, r)
	if user == nil || body == nil {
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
		http.Error(w, "Failed to run the pipeline", http.StatusInternalServerError)
		return
	}

	w.Header().Set("Content-Type", "application/json")
	w.WriteHeader(http.StatusOK)
	json.NewEncoder(w).Encode(map[string]string{
		"message": "Pipeline run successfully triggered",
	})
}

func handlerHelper(w http.ResponseWriter, r *http.Request) (*database.User, []byte) {
	user, ok := r.Context().Value(middleware.UserKey).(*database.User)

	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
		return nil, nil
	}

	ct := r.Header.Get("Content-Type")
	if !strings.HasPrefix(ct, "application/json") {
		http.Error(w, "Unsupported Media Type", http.StatusUnsupportedMediaType)
		return nil, nil
	}

	const maxBodyBytes = int64(2 << 20) // 2MB
	r.Body = http.MaxBytesReader(w, r.Body, maxBodyBytes)
	defer r.Body.Close()

	body, err := io.ReadAll(r.Body)
	if err != nil {
		log.Printf("read body error: %v", err)
		http.Error(w, "Bad Request", http.StatusBadRequest)
		return nil, nil
	}
	return user, body
}
