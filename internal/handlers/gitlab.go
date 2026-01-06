package handlers

import (
	"encoding/json"
	"flowGopher/internal/database"
	"flowGopher/internal/gitlabTools"
	"flowGopher/internal/middleware"
	"net/http"
)

func ListProjectsHandler(w http.ResponseWriter, r *http.Request) {
	user, ok := r.Context().Value(middleware.UserKey).(*database.User)

	if !ok || user == nil {
		http.Error(w, "User not found in context", http.StatusInternalServerError)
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
