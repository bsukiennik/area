package githubapi

import (
	"context"
	"encoding/json"
	"errors"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"
	"time"
)

const (
	testToken  = "gho_testtoken"
	testSecret = "webhook-secret"
)

func TestCreateHookSuccess(t *testing.T) {
	var received createHookRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost {
			t.Errorf("method = %s, want POST", r.Method)
		}
		if r.URL.Path != "/repos/alice/repo/hooks" {
			t.Errorf("path = %s", r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
			t.Errorf("authorization header = %q", got)
		}
		if got := r.Header.Get("X-GitHub-Api-Version"); got != "2022-11-28" {
			t.Errorf("api version = %q", got)
		}
		if got := r.Header.Get("Accept"); got != "application/vnd.github+json" {
			t.Errorf("accept = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode request: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":456,"active":true,"events":["push","pull_request"],"url":"https://api.github.com/repos/alice/repo/hooks/456","config":{"secret":"never-return-this"}}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL, "")
	hook, err := client.CreateHook(context.Background(), testToken, "alice", "repo",
		"https://example.ngrok-free.app/webhooks/github", testSecret, []string{"push", "pull_request"})
	if err != nil {
		t.Fatalf("CreateHook: %v", err)
	}
	if hook.ID != 456 || !hook.Active || len(hook.Events) != 2 {
		t.Fatalf("unexpected hook: %+v", hook)
	}
	if received.Config.URL != "https://example.ngrok-free.app/webhooks/github" {
		t.Errorf("webhook url = %q", received.Config.URL)
	}
	if received.Config.Secret != testSecret || received.Config.ContentType != "json" || received.Config.InsecureSSL != "0" {
		t.Errorf("unexpected config: %+v", received.Config)
	}
	if received.Name != "web" || !received.Active {
		t.Errorf("unexpected hook body: %+v", received)
	}
}

func TestCreateHookErrors(t *testing.T) {
	tests := map[string]struct {
		status  int
		body    string
		wantErr int
	}{
		"permission denied":  {http.StatusForbidden, `{"message":"Resource not accessible"}`, http.StatusForbidden},
		"repository missing": {http.StatusNotFound, `{"message":"Not Found"}`, http.StatusNotFound},
		"existing hook":      {http.StatusUnprocessableEntity, `{"message":"Hook already exists on this repository"}`, http.StatusUnprocessableEntity},
		"bad request":        {http.StatusBadRequest, `{"message":"Invalid request"}`, http.StatusBadRequest},
	}

	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			client := New(time.Second, server.URL, "")
			_, err := client.CreateHook(context.Background(), testToken, "alice", "repo", "https://example.com", testSecret, []string{"push"})
			var apiErr *APIError
			if !errors.As(err, &apiErr) {
				t.Fatalf("error = %v, want APIError", err)
			}
			if apiErr.StatusCode != tt.wantErr {
				t.Errorf("status = %d, want %d", apiErr.StatusCode, tt.wantErr)
			}
		})
	}
}

func TestValidationErrorIncludesFieldDetails(t *testing.T) {
	body := `{"message":"Validation Failed","errors":[{"resource":"Hook","field":"config.url","code":"invalid"},{"resource":"Hook","field":"events","code":"invalid","message":"Value gho_testtoken is not one of push, pull_request"}],"documentation_url":"https://docs.github.com/"}`
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusUnprocessableEntity)
		_, _ = w.Write([]byte(body))
	}))
	defer server.Close()

	client := New(time.Second, server.URL, "")
	_, err := client.CreateHook(context.Background(), testToken, "alice", "repo", "https://example.com", testSecret, []string{"push"})
	var apiErr *APIError
	if !errors.As(err, &apiErr) {
		t.Fatalf("error = %v, want APIError", err)
	}
	for _, expected := range []string{"Validation Failed", "config.url", "events"} {
		if !strings.Contains(apiErr.Message, expected) {
			t.Errorf("message %q does not contain %q", apiErr.Message, expected)
		}
	}
	if strings.Contains(err.Error(), testToken) || strings.Contains(err.Error(), testSecret) {
		t.Fatalf("credentials leaked in error: %q", err.Error())
	}
}

func TestGetRepository(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.URL.Path != "/repos/alice/repo" || r.Method != http.MethodGet {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		_, _ = w.Write([]byte(`{"id":123,"full_name":"alice/repo"}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL, "")
	repository, err := client.GetRepository(context.Background(), testToken, "alice", "repo")
	if err != nil {
		t.Fatalf("GetRepository: %v", err)
	}
	if repository.ID != 123 || repository.FullName != "alice/repo" {
		t.Fatalf("unexpected repository: %+v", repository)
	}
}

func TestCredentialsAreSanitizedInErrors(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, _ *http.Request) {
		w.WriteHeader(http.StatusForbidden)
		_, _ = w.Write([]byte(`{"message":"bad token gho_testtoken and secret webhook-secret"}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL, "")
	_, err := client.CreateHook(context.Background(), testToken, "alice", "repo", "https://example.com", testSecret, []string{"push"})
	if err == nil {
		t.Fatal("expected an error")
	}
	if strings.Contains(err.Error(), testToken) || strings.Contains(err.Error(), testSecret) {
		t.Fatalf("credentials leaked in error: %q", err.Error())
	}
	if !strings.Contains(err.Error(), "[redacted]") {
		t.Fatalf("error should mention redaction: %q", err.Error())
	}
}

func TestCreateIssueComment(t *testing.T) {
	var received createCommentRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repos/alice/repo/issues/42/comments" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
			t.Errorf("authorization = %q", got)
		}
		if got := r.Header.Get("X-GitHub-Api-Version"); got != "2022-11-28" {
			t.Errorf("api version = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode comment: %v", err)
		}
		w.WriteHeader(http.StatusCreated)
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL, "")
	if err := client.CreateIssueComment(context.Background(), testToken, "alice", "repo", 42, "Hello World!"); err != nil {
		t.Fatalf("CreateIssueComment: %v", err)
	}
	if received.Body != "Hello World!" {
		t.Errorf("comment body = %q", received.Body)
	}
	if err := client.CreateIssueComment(context.Background(), testToken, "alice", "repo", 0, "Hello World!"); err == nil {
		t.Fatal("expected an error for an invalid issue number")
	}
}

func TestApprovePullRequest(t *testing.T) {
	var received createReviewRequest
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repos/alice/repo/pulls/42/reviews" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer "+testToken {
			t.Errorf("authorization = %q", got)
		}
		if got := r.Header.Get("X-GitHub-Api-Version"); got != "2022-11-28" {
			t.Errorf("api version = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
			t.Errorf("decode review: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	defer server.Close()

	client := New(time.Second, server.URL, "")
	if err := client.ApprovePullRequest(context.Background(), testToken, "alice", "repo", 42); err != nil {
		t.Fatalf("ApprovePullRequest: %v", err)
	}
	if received.Event != "APPROVE" {
		t.Errorf("review event = %q, want APPROVE", received.Event)
	}
	if err := client.ApprovePullRequest(context.Background(), testToken, "alice", "repo", 0); err == nil {
		t.Fatal("expected an error for an invalid pull request number")
	}
}

func TestNetworkError(t *testing.T) {
	server := httptest.NewServer(http.HandlerFunc(func(http.ResponseWriter, *http.Request) {}))
	server.Close()

	client := New(100*time.Millisecond, server.URL, "")
	_, err := client.CreateHook(context.Background(), testToken, "alice", "repo", "https://example.com", testSecret, []string{"push"})
	if err == nil {
		t.Fatal("expected a network error")
	}
	var apiErr *APIError
	if errors.As(err, &apiErr) {
		t.Fatalf("network error was reported as an API error: %v", err)
	}
}
