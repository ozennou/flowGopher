package handlers

import (
	"encoding/json"
	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/middleware"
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
