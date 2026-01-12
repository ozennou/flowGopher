package gitlabTools

import (
	"log"

	gitlab "gitlab.com/gitlab-org/api/client-go"
	"golang.org/x/oauth2"
)

type GitlabUser struct {
	ID       int
	Username string
	Email    string
}

func Connect(token string) *gitlab.Client {
	ts := oauth2.StaticTokenSource(
		&oauth2.Token{AccessToken: token},
	)
	git, err := gitlab.NewAuthSourceClient(gitlab.OAuthTokenSource{TokenSource: ts})
	if err != nil {
		log.Printf("Failed to create client: %v", err)
		return nil
	}
	log.Printf("Successfully connected to GitLab")
	return git
}

func GetUserInfo(git *gitlab.Client) (*GitlabUser, error) {
	user, _, err := git.Users.CurrentUser()
	if err != nil {
		return nil, err
	}

	return &GitlabUser{
		ID:       int(user.ID),
		Username: user.Username,
		Email:    user.Email,
	}, nil
}

func GetProjects(git *gitlab.Client) []*gitlab.Project {
	membership := true
	minAccessLevel := gitlab.ReporterPermissions // 20 - can read/run CI pipelines
	projects, _, err := git.Projects.ListProjects(&gitlab.ListProjectsOptions{
		Membership:     &membership,
		MinAccessLevel: &minAccessLevel,
	})
	if err != nil {
		log.Printf("Failed to list projects: %v", err)
		return nil
	}
	return projects
}

func GetPipelines(git *gitlab.Client, projectID int) []*gitlab.PipelineInfo {
	pipelines, _, err := git.Pipelines.ListProjectPipelines(projectID, &gitlab.ListProjectPipelinesOptions{})
	if err != nil {
		log.Printf("Failed to list pipelines for project %d: %v", projectID, err)
		return nil
	}
	return pipelines
}

// AddProjectWebhook creates a webhook for the specified project.
// hookURL is the URL that will receive webhook events (e.g., https://yourdomain.com/webhooks/gitlab)
// token is the secret token used to validate webhook requests
func AddProjectWebhook(git *gitlab.Client, projectID int, hookURL string, token string) (*gitlab.ProjectHook, error) {
	name := "flowGopher Webhook"
	pipelineEvents := true
	enableSSLVerification := false
	options := &gitlab.AddProjectHookOptions{
		Name:                  &name,
		URL:                   &hookURL,
		Token:                 &token,
		PipelineEvents:        &pipelineEvents,
		EnableSSLVerification: &enableSSLVerification,
	}

	hook, _, err := git.Projects.AddProjectHook(projectID, options)
	if err != nil {
		return nil, err
	}

	log.Printf("Successfully added webhook for project %d: hook_id=%d url=%s", projectID, hook.ID, hook.URL)
	return hook, nil
}
