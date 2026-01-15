package tools

import (
	"log"
	"os"

	"github.com/joho/godotenv"
	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func LoadEnv() {
	err := godotenv.Load()
	if err != nil {
		log.Printf("Error loading .env file: %v", err)
	}
	if os.Getenv("JWT_SECRET") == "" || os.Getenv("DB_URL") == "" || os.Getenv("DB_TYPE") == "" || os.Getenv("GITLAB_CLIENT_ID") == "" || os.Getenv("GITLAB_CLIENT_SECRET") == "" || os.Getenv("BASEURL") == "" {
		log.Fatal("Missing required environment variables: JWT_SECRET, DB_URL, DB_TYPE, GITLAB_CLIENT_ID, GITLAB_CLIENT_SECRET, or BASEURL")
	}
}

func IsWebhookExist(git *gitlab.Client, projectID int, hookURL string) *gitlab.ProjectHook {
	hooks, _, err := git.Projects.ListProjectHooks(projectID, &gitlab.ListProjectHooksOptions{})
	if err != nil {
		log.Printf("Failed to list webhooks for project %d: %v", projectID, err)
		return nil
	}

	for _, hook := range hooks {
		if hook.URL == hookURL {
			return hook
		}
	}
	return nil
}
