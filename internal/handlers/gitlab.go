package handlers

import (
	"encoding/json"
	"flowGopher/internal/auth"
	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/middleware"
	"log"
	"net/http"
	"strconv"
	"time"

	"github.com/go-chi/chi/v5"
	"golang.org/x/oauth2"
)

func ensureValidGitlabToken(user *database.User, r *http.Request) error {
	if user.TokenExpiry.After(time.Now().Add(5 * time.Minute)) {
		return nil
	}

	log.Printf("GitLab token expired or expiring soon for user %s, refreshing...", user.Username)

	if user.RefreshToken == "" {
		return &TokenRefreshError{Message: "No refresh token available"}
	}

	token := &oauth2.Token{
		AccessToken:  user.AccessToken,
		RefreshToken: user.RefreshToken,
		Expiry:       user.TokenExpiry,
	}

	newToken, err := auth.GetGitlabOauthConfig().TokenSource(r.Context(), token).Token()
	if err != nil {
		log.Printf("Failed to refresh GitLab token: %v", err)
		return &TokenRefreshError{Message: "Failed to refresh token", Err: err}
	}

	user.AccessToken = newToken.AccessToken
	user.RefreshToken = newToken.RefreshToken
	user.TokenExpiry = newToken.Expiry
	user.LastTokenRefresh = time.Now()

	if err := database.DB.Save(user).Error; err != nil {
		log.Printf("Failed to save refreshed tokens: %v", err)
		return err
	}

	log.Printf("Successfully refreshed GitLab token for user %s", user.Username)
	return nil
}

type TokenRefreshError struct {
	Message string
	Err     error
}

func (e *TokenRefreshError) Error() string {
	if e.Err != nil {
		return e.Message + ": " + e.Err.Error()
	}
	return e.Message
}

func ListProjectsHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserKey).(*database.User)

	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
		return
	}

	if err := ensureValidGitlabToken(user, r); err != nil {
		if _, ok := err.(*TokenRefreshError); ok {
			http.Error(w, "GitLab token expired. Please re-authenticate", http.StatusUnauthorized)
		} else {
			http.Error(w, "Failed to refresh token", http.StatusInternalServerError)
		}
		return
	}

	gitlabToolsClient := gitlabTools.Connect(user.AccessToken)
	if gitlabToolsClient == nil {
		http.Error(w, "Failed to create GitLab client", http.StatusInternalServerError)
		return
	}

	projects := gitlabTools.GetProjects(gitlabToolsClient)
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

	if err := ensureValidGitlabToken(user, r); err != nil {
		if _, ok := err.(*TokenRefreshError); ok {
			http.Error(w, "GitLab token expired. Please re-authenticate", http.StatusUnauthorized)
		} else {
			http.Error(w, "Failed to refresh token", http.StatusInternalServerError)
		}
		return
	}

	gitlabToolsClient := gitlabTools.Connect(user.AccessToken)
	if gitlabToolsClient == nil {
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

	pipelines := gitlabTools.GetPipelines(gitlabToolsClient, projectID)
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
