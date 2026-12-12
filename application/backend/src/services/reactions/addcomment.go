// Package reactions contains the reactions that workflows can select. Each
// handler is registered at the composition root and knows nothing about
// webhook delivery or workflow matching.
package reactions

import (
	"context"
	"errors"
	"strings"

	"main.go/contracts"
	"main.go/services/githubapi"
)

const (
	// AddCommentName matches the catalog reaction name seeded in the database.
	AddCommentName = "Add comment"
	// HelloWorldBody is the fixed body of the seeded demo reaction.
	HelloWorldBody = "Hello World!"
)

// AddComment posts a comment on the pull request that triggered the workflow.
type AddComment struct {
	GitHub *githubapi.Client
}

func NewAddComment(client *githubapi.Client) *AddComment {
	return &AddComment{GitHub: client}
}

func (h *AddComment) Name() string { return AddCommentName }

func (h *AddComment) Execute(ctx context.Context, rc contracts.ReactionContext) error {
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
	return h.GitHub.CreateIssueComment(ctx, rc.Token, owner, repo, number, HelloWorldBody)
}

func splitGitHubResource(fullName string) (owner, repo string, ok bool) {
	parts := strings.SplitN(fullName, "/", 2)
	if len(parts) != 2 || parts[0] == "" || parts[1] == "" {
		return "", "", false
	}
	return parts[0], parts[1], true
}
