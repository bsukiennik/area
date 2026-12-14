package reactions

import (
	"context"
	"errors"

	"main.go/contracts"
	"main.go/services/githubapi"
)

// ApprovePullRequestName matches the catalog reaction name seeded in the
// database.
const ApprovePullRequestName = "Approve pull request"

// ApprovePullRequest approves the pull request that triggered the workflow.
type ApprovePullRequest struct {
	GitHub *githubapi.Client
}

func NewApprovePullRequest(client *githubapi.Client) *ApprovePullRequest {
	return &ApprovePullRequest{GitHub: client}
}

func (h *ApprovePullRequest) Name() string { return ApprovePullRequestName }

func (h *ApprovePullRequest) Execute(ctx context.Context, rc contracts.ReactionContext) error {
	if h == nil || h.GitHub == nil {
		return errors.New("github client is not configured")
	}
	number, _ := rc.Attributes[contracts.AttrPullRequestNumber].(int)
	if number <= 0 {
		return errors.New("delivery has no pull request number")
	}
	owner, repo, ok := splitGitHubResource(rc.Event.ResourceName)
	if !ok {
		return errors.New("delivery has no usable resource name")
	}
	return h.GitHub.ApprovePullRequest(ctx, rc.Token, owner, repo, number)
}
