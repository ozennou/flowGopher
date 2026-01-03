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

func GetProjects(git *gitlab.Client) {
	owned := true
	projects, _, err := git.Projects.ListProjects(&gitlab.ListProjectsOptions{
		Owned: &owned,
	})
	if err != nil {
		log.Printf("Failed to list projects: %v", err)
		return
	}

	log.Printf("Found %d personal repositories:", len(projects))
	for _, project := range projects {
		log.Printf("- ID: %d, Name: %s, Path: %s, URL: %s",
			project.ID, project.Name, project.PathWithNamespace, project.WebURL)
	}
}
