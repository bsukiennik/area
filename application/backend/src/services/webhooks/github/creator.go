package github

import (
	"context"
	"errors"
	"net/http"
	"regexp"
	"strconv"
	"strings"

	"main.go/contracts"
	"main.go/services/githubapi"
)

var (
	ownerPattern = regexp.MustCompile(`^[A-Za-z0-9](?:[A-Za-z0-9-]{0,37}[A-Za-z0-9])?$`)
	repoPattern  = regexp.MustCompile(`^[A-Za-z0-9_.][A-Za-z0-9_.-]{0,99}$`)
)

// Creator creates repository webhooks through GitHub's REST API.
type Creator struct {
	client     *githubapi.Client
	webhookURL string
	secret     string
}

func NewCreator(client *githubapi.Client, webhookURL, secret string) *Creator {
	return &Creator{client: client, webhookURL: webhookURL, secret: secret}
}

func (c *Creator) Service() string { return serviceName }

func (c *Creator) Validate(input contracts.CreateInput) error {
	owner, repo := ownerRepo(input)
	if !ownerPattern.MatchString(owner) {
		return errors.New("owner must be a valid GitHub account name")
	}
	if !repoPattern.MatchString(repo) || strings.Contains(repo, "..") || strings.Trim(repo, ".") == "" {
		return errors.New("repo must be a valid GitHub repository name")
	}
	if len(input.Events) == 0 {
		return errors.New("at least one event is required")
	}
	seen := make(map[string]bool, len(input.Events))
	for _, event := range input.Events {
		if !validEvents[event] {
			return errors.New("unsupported event: " + event)
		}
		if seen[event] {
			return errors.New("duplicate event: " + event)
		}
		seen[event] = true
	}
	return nil
}

func (c *Creator) Resolve(ctx context.Context, token string, input contracts.CreateInput) (contracts.Resource, error) {
	owner, repo := ownerRepo(input)
	repository, err := c.client.GetRepository(ctx, token, owner, repo)
	if err != nil {
		return contracts.Resource{}, creatorError(err)
	}
	return contracts.Resource{ID: repository.ID, Name: repository.FullName}, nil
}

func (c *Creator) Create(ctx context.Context, token string, input contracts.CreateInput, resource contracts.Resource) (contracts.CreatedWebhook, error) {
	owner, repo := ownerRepo(input)

	hook, err := c.client.CreateHook(ctx, token, owner, repo, c.webhookURL, c.secret, input.Events)
	if err != nil {
		return contracts.CreatedWebhook{}, creatorError(err)
	}
	return contracts.CreatedWebhook{
		ID:           strconv.FormatInt(hook.ID, 10),
		ResourceID:   resource.ID,
		ResourceName: resource.Name,
		Events:       hook.Events,
		Active:       hook.Active,
	}, nil
}

func ownerRepo(input contracts.CreateInput) (owner, repo string) {
	owner, _ = input.Attributes["owner"].(string)
	repo, _ = input.Attributes["repo"].(string)
	if owner != "" && repo != "" {
		return owner, repo
	}
	parts := strings.SplitN(input.Target, "/", 2)
	if len(parts) == 2 {
		return parts[0], parts[1]
	}
	return "", ""
}

// creatorError translates GitHub API failures into service-agnostic errors.
func creatorError(err error) error {
	var apiErr *githubapi.APIError
	if !errors.As(err, &apiErr) {
		return &contracts.CreatorError{Kind: contracts.KindUnavailable, Message: "could not reach GitHub"}
	}

	switch {
	case apiErr.StatusCode == http.StatusForbidden:
		return &contracts.CreatorError{
			Kind:    contracts.KindForbidden,
			Message: "insufficient GitHub permissions; reauthorize with write:repo_hook",
		}
	case apiErr.StatusCode == http.StatusUnauthorized:
		return &contracts.CreatorError{Kind: contracts.KindUnauthorized, Message: "GitHub token was rejected"}
	case apiErr.StatusCode == http.StatusNotFound:
		return &contracts.CreatorError{Kind: contracts.KindNotFound, Message: "GitHub repository not found"}
	case apiErr.StatusCode == http.StatusUnprocessableEntity && strings.Contains(strings.ToLower(apiErr.Message), "already exists"):
		return &contracts.CreatorError{Kind: contracts.KindConflict, Message: "a webhook already exists for this repository"}
	case apiErr.StatusCode >= 400 && apiErr.StatusCode < 500:
		return &contracts.CreatorError{Kind: contracts.KindBadRequest, Message: apiErr.Message}
	default:
		return &contracts.CreatorError{Kind: contracts.KindUnavailable, Message: "GitHub API error"}
	}
}
