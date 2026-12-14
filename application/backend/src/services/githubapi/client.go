// Package githubapi contains the small subset of the GitHub REST API needed by
// the webhook integration. Keeping HTTP calls here makes them easy to mock in
// tests and keeps credentials out of the HTTP handlers.
package githubapi

import (
	"bytes"
	"context"
	"encoding/json"
	"errors"
	"fmt"
	"io"
	"net/http"
	"net/url"
	"strings"
	"time"
)

const defaultAPIVersion = "2022-11-28"

// APIError describes a non-2xx reply from GitHub. Message is sanitized before
// it is stored here so it can never leak a token or a webhook secret.
type APIError struct {
	StatusCode int
	Message    string
}

func (e *APIError) Error() string {
	return fmt.Sprintf("github api returned status %d: %s", e.StatusCode, e.Message)
}

// Repository is the authoritative repository identity returned by GitHub.
type Repository struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
}

// Hook is the non-sensitive subset of a created webhook. The webhook secret
// returned by GitHub (if any) is deliberately not exposed.
type Hook struct {
	ID     int64    `json:"id"`
	URL    string   `json:"url"`
	Active bool     `json:"active"`
	Events []string `json:"events"`
}

// Client talks to the GitHub REST API.
type Client struct {
	httpClient *http.Client
	baseURL    string
	apiVersion string
}

// New builds a Client. baseURL may be overridden in tests to point at a mock
// server; an empty value uses the public GitHub API.
func New(timeout time.Duration, baseURL, apiVersion string) *Client {
	if timeout <= 0 {
		timeout = 10 * time.Second
	}
	if baseURL == "" {
		baseURL = "https://api.github.com"
	}
	baseURL = strings.TrimRight(baseURL, "/")
	if apiVersion == "" {
		apiVersion = defaultAPIVersion
	}
	return &Client{
		httpClient: &http.Client{Timeout: timeout},
		baseURL:    baseURL,
		apiVersion: apiVersion,
	}
}

type hookConfig struct {
	URL         string `json:"url"`
	ContentType string `json:"content_type"`
	Secret      string `json:"secret"`
	InsecureSSL string `json:"insecure_ssl"`
}

type createHookRequest struct {
	Name   string     `json:"name"`
	Active bool       `json:"active"`
	Events []string   `json:"events"`
	Config hookConfig `json:"config"`
}

type createCommentRequest struct {
	Body string `json:"body"`
}

type createReviewRequest struct {
	Event string `json:"event"`
	Body  string `json:"body,omitempty"`
}

// GetRepository validates that the repository exists and returns its stable
// id and full name. Repository identity is never taken from the client.
func (c *Client) GetRepository(ctx context.Context, token, owner, repo string) (*Repository, error) {
	path := fmt.Sprintf("/repos/%s/%s", url.PathEscape(owner), url.PathEscape(repo))
	req, err := c.newRequest(ctx, http.MethodGet, path, token, nil)
	if err != nil {
		return nil, err
	}

	var repository Repository
	if err := c.do(req, token, &repository); err != nil {
		return nil, err
	}
	if repository.ID == 0 || repository.FullName == "" {
		return nil, errors.New("github repository response is missing identity fields")
	}
	return &repository, nil
}

// CreateHook creates a JSON webhook on a repository using the supplied OAuth
// access token.
func (c *Client) CreateHook(ctx context.Context, token, owner, repo, webhookURL, secret string, events []string) (*Hook, error) {
	body := createHookRequest{
		Name:   "web",
		Active: true,
		Events: append([]string(nil), events...),
		Config: hookConfig{
			URL:         webhookURL,
			ContentType: "json",
			Secret:      secret,
			InsecureSSL: "0",
		},
	}

	path := fmt.Sprintf("/repos/%s/%s/hooks", url.PathEscape(owner), url.PathEscape(repo))
	req, err := c.newRequest(ctx, http.MethodPost, path, token, body)
	if err != nil {
		return nil, err
	}

	var hook Hook
	if err := c.do(req, token, &hook, secret); err != nil {
		return nil, err
	}
	if hook.ID == 0 {
		return nil, errors.New("github webhook response is missing an id")
	}
	return &hook, nil
}

// CreateIssueComment posts a comment on an issue or pull request using the
// user's OAuth token. It is used by workflow reactions that post comments.
func (c *Client) CreateIssueComment(ctx context.Context, token, owner, repo string, number int, body string) error {
	if number <= 0 {
		return errors.New("invalid issue or pull request number")
	}
	path := fmt.Sprintf("/repos/%s/%s/issues/%d/comments", url.PathEscape(owner), url.PathEscape(repo), number)
	req, err := c.newRequest(ctx, http.MethodPost, path, token, createCommentRequest{Body: body})
	if err != nil {
		return err
	}
	return c.do(req, token, nil)
}

// ApprovePullRequest submits an APPROVE review on a pull request using the
// user's OAuth token.
func (c *Client) ApprovePullRequest(ctx context.Context, token, owner, repo string, number int) error {
	if number <= 0 {
		return errors.New("invalid pull request number")
	}
	path := fmt.Sprintf("/repos/%s/%s/pulls/%d/reviews", url.PathEscape(owner), url.PathEscape(repo), number)
	req, err := c.newRequest(ctx, http.MethodPost, path, token, createReviewRequest{Event: "APPROVE"})
	if err != nil {
		return err
	}
	return c.do(req, token, nil)
}

func (c *Client) newRequest(ctx context.Context, method, path, token string, body any) (*http.Request, error) {
	var reader io.Reader
	if body != nil {
		encoded, err := json.Marshal(body)
		if err != nil {
			return nil, err
		}
		reader = bytes.NewReader(encoded)
	}

	req, err := http.NewRequestWithContext(ctx, method, c.baseURL+path, reader)
	if err != nil {
		return nil, err
	}
	req.Header.Set("Authorization", "Bearer "+token)
	req.Header.Set("Accept", "application/vnd.github+json")
	req.Header.Set("X-GitHub-Api-Version", c.apiVersion)
	if body != nil {
		req.Header.Set("Content-Type", "application/json")
	}
	return req, nil
}

// do performs the request and decodes a successful JSON response. Response
// bodies are bounded and error messages are sanitized with the credentials
// used for the call before they are returned to callers.
func (c *Client) do(req *http.Request, token string, out any, sensitive ...string) error {
	resp, err := c.httpClient.Do(req)
	if err != nil {
		return fmt.Errorf("github request failed: %s", sanitizeAll(err.Error(), append(sensitive, token)...))
	}
	defer resp.Body.Close()

	body, err := io.ReadAll(io.LimitReader(resp.Body, 1<<20))
	if err != nil {
		return fmt.Errorf("could not read github response: %s", sanitizeAll(err.Error(), append(sensitive, token)...))
	}

	if resp.StatusCode < 200 || resp.StatusCode >= 300 {
		return &APIError{StatusCode: resp.StatusCode, Message: githubMessage(body, append(sensitive, token)...)}
	}
	if out == nil {
		return nil
	}
	if err := json.Unmarshal(body, out); err != nil {
		return errors.New("could not decode github response")
	}
	return nil
}

type errorDetail struct {
	Field   string `json:"field"`
	Code    string `json:"code"`
	Message string `json:"message"`
}

type errorEnvelope struct {
	Message string        `json:"message"`
	Errors  []errorDetail `json:"errors"`
}

const (
	maxErrorDetails = 5
	maxErrorPartLen = 200
)

// githubMessage extracts the message and the field-level details of a GitHub
// error response. It never returns the raw body and strips any credential
// that might appear. "Validation Failed" responses are otherwise useless to
// the person creating a webhook.
func githubMessage(body []byte, sensitive ...string) string {
	var envelope errorEnvelope
	if err := json.Unmarshal(body, &envelope); err != nil {
		return "request rejected by github"
	}

	parts := make([]string, 0, 1+len(envelope.Errors))
	if envelope.Message != "" {
		parts = append(parts, envelope.Message)
	}
	for i, detail := range envelope.Errors {
		if i >= maxErrorDetails {
			break
		}
		text := formatDetail(detail)
		if text != "" {
			parts = append(parts, text)
		}
	}
	if len(parts) == 0 {
		return "request rejected by github"
	}
	return sanitizeAll(strings.Join(parts, "; "), sensitive...)
}

func formatDetail(detail errorDetail) string {
	message := detail.Message
	if message == "" {
		message = detail.Code
	}
	if detail.Field != "" && message != "" {
		message = detail.Field + ": " + message
	} else if detail.Field != "" {
		message = detail.Field
	}
	if message == "" {
		return ""
	}
	if len(message) > maxErrorPartLen {
		message = message[:maxErrorPartLen] + "…"
	}
	return message
}

// sanitizeAll removes credentials from text that may be surfaced in an error.
// Empty values are ignored so an unset secret cannot redact every character.
func sanitizeAll(text string, sensitive ...string) string {
	for _, value := range sensitive {
		if value != "" {
			text = strings.ReplaceAll(text, value, "[redacted]")
		}
	}
	return text
}
