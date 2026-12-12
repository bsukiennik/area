package github

import (
	"context"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"testing"
	"time"

	"main.go/contracts"
	"main.go/services/githubapi"
)

func createInput() contracts.CreateInput {
	return contracts.CreateInput{
		Target: "alice/repo",
		Events: []string{"push", "pull_request"},
		Attributes: map[string]any{
			"owner": "alice",
			"repo":  "repo",
		},
	}
}

func TestCreatorSuccess(t *testing.T) {
	var received struct {
		Config struct {
			URL         string `json:"url"`
			ContentType string `json:"content_type"`
			Secret      string `json:"secret"`
		} `json:"config"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Header.Get("Authorization") != "Bearer gho_test" {
			t.Errorf("authorization = %q", r.Header.Get("Authorization"))
		}
		if r.Header.Get("X-GitHub-Api-Version") != APIVersion {
			t.Errorf("api version = %q", r.Header.Get("X-GitHub-Api-Version"))
		}
		switch r.URL.Path {
		case "/repos/alice/repo":
			_, _ = w.Write([]byte(`{"id":123,"full_name":"alice/repo"}`))
		case "/repos/alice/repo/hooks":
			if err := json.NewDecoder(r.Body).Decode(&received); err != nil {
				t.Errorf("decode hook request: %v", err)
			}
			w.WriteHeader(http.StatusCreated)
			_, _ = w.Write([]byte(`{"id":456,"active":true,"events":["push","pull_request"]}`))
		default:
			w.WriteHeader(http.StatusNotFound)
		}
	}))
	defer server.Close()

	creator := NewCreator(githubapi.New(time.Second, server.URL, ""), createTestWebhookURL, testSecret)
	resource, err := creator.Resolve(context.Background(), "gho_test", createInput())
	if err != nil {
		t.Fatalf("Resolve: %v", err)
	}
	created, err := creator.Create(context.Background(), "gho_test", createInput(), resource)
	if err != nil {
		t.Fatalf("Create: %v", err)
	}
	if created.ID != "456" || created.ResourceID != 123 || created.ResourceName != "alice/repo" {
		t.Fatalf("unexpected created webhook: %+v", created)
	}
	if !created.Active || len(created.Events) != 2 {
		t.Fatalf("unexpected hook details: %+v", created)
	}
	if received.Config.URL != createTestWebhookURL || received.Config.Secret != testSecret || received.Config.ContentType != "json" {
		t.Fatalf("unexpected hook config: %+v", received.Config)
	}
}

func TestCreatorMapsErrors(t *testing.T) {
	tests := map[string]struct {
		status int
		body   string
		kind   contracts.ErrorKind
	}{
		"forbidden":   {http.StatusForbidden, `{"message":"Resource not accessible"}`, contracts.KindForbidden},
		"not found":   {http.StatusNotFound, `{"message":"Not Found"}`, contracts.KindNotFound},
		"conflict":    {http.StatusUnprocessableEntity, `{"message":"Hook already exists"}`, contracts.KindConflict},
		"bad request": {http.StatusBadRequest, `{"message":"Validation Failed"}`, contracts.KindBadRequest},
	}
	for name, tt := range tests {
		t.Run(name, func(t *testing.T) {
			server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
				if r.URL.Path == "/repos/alice/repo" {
					_, _ = w.Write([]byte(`{"id":123,"full_name":"alice/repo"}`))
					return
				}
				w.WriteHeader(tt.status)
				_, _ = w.Write([]byte(tt.body))
			}))
			defer server.Close()

			creator := NewCreator(githubapi.New(time.Second, server.URL, ""), createTestWebhookURL, testSecret)
			resource, err := creator.Resolve(context.Background(), "gho_test", createInput())
			if err != nil {
				t.Fatalf("Resolve: %v", err)
			}
			_, err = creator.Create(context.Background(), "gho_test", createInput(), resource)
			creatorErr, ok := err.(*contracts.CreatorError)
			if !ok {
				t.Fatalf("error = %v, want CreatorError", err)
			}
			if creatorErr.Kind != tt.kind {
				t.Fatalf("kind = %v, want %v", creatorErr.Kind, tt.kind)
			}
		})
	}
}

func TestCreatorValidate(t *testing.T) {
	creator := NewCreator(nil, createTestWebhookURL, testSecret)
	if err := creator.Validate(createInput()); err != nil {
		t.Fatalf("Validate: %v", err)
	}
	tests := []contracts.CreateInput{
		{Target: "../evil/repo", Events: []string{"push"}},
		{Target: "alice/repo", Events: []string{"watch"}},
		{Target: "alice/repo", Events: []string{"push", "push"}},
		{Target: "alice/repo", Events: []string{}},
	}
	for _, input := range tests {
		if err := creator.Validate(input); err == nil {
			t.Fatalf("expected validation error for %+v", input)
		}
	}
}

const createTestWebhookURL = "https://example.ngrok-free.app/webhooks/github"
