package gitlabTools

import (
	"log"

	gitlab "gitlab.com/gitlab-org/api/client-go"
)

func isWebhookExist(git *gitlab.Client, projectID int, hookURL string) *gitlab.ProjectHook {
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

func AddProjectWebhook(git *gitlab.Client, projectID int, hookURL string, token string) (*gitlab.ProjectHook, error) {
	if isWebhookExist(git, projectID, hookURL) != nil {
		log.Printf("Webhook already exists for project %d with URL %s", projectID, hookURL)
		return nil, nil
	}
	name := "flowGopher Webhook"
	pushEvents := false
	pipelineEvents := true
	enableSSLVerification := false
	options := &gitlab.AddProjectHookOptions{
		Name:                  &name,
		URL:                   &hookURL,
		Token:                 &token,
		PushEvents:            &pushEvents,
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

func RemoveProjectWebhooks(git *gitlab.Client, projectID int, hookURL string) error {
	hook := isWebhookExist(git, projectID, hookURL)
	if hook == nil {
		log.Printf("No webhooks found for project %d to remove", projectID)
		return nil
	}

	_, err := git.Projects.DeleteProjectHook(projectID, hook.ID)
	if err != nil {
		return err
	}

	log.Printf("Successfully removed webhook for project %d: hook_id=%d url=%s", projectID, hook.ID, hook.URL)
	return nil
}

func RerunLatestPipeline(git *gitlab.Client, projectID int, pipelineID int) error {
	_, _, err := git.Pipelines.RetryPipelineBuild(projectID, int64(pipelineID))

	if err != nil {
		log.Printf("Failed to rerun pipeline %d: %v", pipelineID, err)
		return err
	}

	log.Printf("Successfully triggered rerun for pipeline %d", pipelineID)
	return nil
}

func ReRunPipeline(git *gitlab.Client, projectID int, pipelineID int64) (*gitlab.Pipeline, error) {
	pipeline, _, err := git.Pipelines.RetryPipelineBuild(projectID, pipelineID)
	if err != nil {
		return nil, err
	}

	return pipeline, nil
}

func RunPipeline(git *gitlab.Client, projectID int, ref string) (*gitlab.Pipeline, error) {
	options := &gitlab.CreatePipelineOptions{
		Ref: &ref,
	}

	pipeline, _, err := git.Pipelines.CreatePipeline(projectID, options)
	if err != nil {
		return nil, err
	}

	return pipeline, nil
}

func CancelPipeline(git *gitlab.Client, projectID int, pipelineID int64) (*gitlab.Pipeline, error) {
	pipeline, _, err := git.Pipelines.CancelPipelineBuild(projectID, pipelineID)
	if err != nil {
		return nil, err
	}

	return pipeline, nil
}

func DeletePipeline(git *gitlab.Client, projectID int, pipelineID int64) error {
	_, err := git.Pipelines.DeletePipeline(projectID, pipelineID)
	if err != nil {
		return err
	}

	return nil
}
