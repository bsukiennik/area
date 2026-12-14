package reactions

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

func TestApprovePullRequest(t *testing.T) {
	var body struct {
		Event string `json:"event"`
	}
	server := httptest.NewServer(http.HandlerFunc(func(w http.ResponseWriter, r *http.Request) {
		if r.Method != http.MethodPost || r.URL.Path != "/repos/alice/repo/pulls/42/reviews" {
			t.Errorf("unexpected request: %s %s", r.Method, r.URL.Path)
		}
		if got := r.Header.Get("Authorization"); got != "Bearer gho_test" {
			t.Errorf("authorization = %q", got)
		}
		if err := json.NewDecoder(r.Body).Decode(&body); err != nil {
			t.Errorf("decode review: %v", err)
		}
		w.WriteHeader(http.StatusOK)
		_, _ = w.Write([]byte(`{"id":1}`))
	}))
	defer server.Close()

	handler := NewApprovePullRequest(githubapi.New(time.Second, server.URL, ""))
	if handler.Name() != ApprovePullRequestName {
		t.Fatalf("name = %q, want %q", handler.Name(), ApprovePullRequestName)
	}

	rc := contracts.ReactionContext{
		Token:      "gho_test",
		Event:      contracts.Event{ResourceName: "alice/repo"},
		Attributes: map[string]any{contracts.AttrPullRequestNumber: 42},
	}
	if err := handler.Execute(context.Background(), rc); err != nil {
		t.Fatalf("Execute: %v", err)
	}
	if body.Event != "APPROVE" {
		t.Fatalf("review event = %q, want APPROVE", body.Event)
	}

	rc.Attributes[contracts.AttrPullRequestNumber] = 0
	if err := handler.Execute(context.Background(), rc); err == nil {
		t.Fatal("expected an error for a missing pull request number")
	}

	rc.Attributes[contracts.AttrPullRequestNumber] = 42
	rc.Event.ResourceName = "not-a-repo"
	if err := handler.Execute(context.Background(), rc); err == nil {
		t.Fatal("expected an error for an invalid resource name")
	}
}
