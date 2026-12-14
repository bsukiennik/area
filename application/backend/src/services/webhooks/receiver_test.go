package webhooks

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"net/http/httptest"
	"strings"
	"testing"

	"github.com/gin-gonic/gin"
	"main.go/contracts"
	githubadapter "main.go/services/webhooks/github"
)

const testWebhookSecret = "a-random-webhook-secret"

type recordingDispatcher struct {
	events []contracts.Event
}

func (d *recordingDispatcher) Dispatch(event contracts.Event) bool {
	d.events = append(d.events, event)
	return true
}

func signBody(body []byte, secret string) string {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return "sha256=" + hex.EncodeToString(mac.Sum(nil))
}

const pushPayload = `{"repository":{"id":123,"full_name":"alice/repo"}}`

func githubRegistry() *Registry {
	registry := NewRegistry()
	registry.Register(githubadapter.NewReceiver(testWebhookSecret), nil)
	return registry
}

func newReceiverRouter(registry *Registry, dispatcher Dispatcher) *gin.Engine {
	gin.SetMode(gin.TestMode)
	router := gin.New()
	router.POST("/webhooks/github", GithubWebhookReceiver(registry, dispatcher, "GitHub"))
	router.POST("/webhooks/:service", WebhookReceiver(registry, dispatcher, ""))
	return router
}

func deliveryRequest(path, body, signature, event, deliveryID string) *http.Request {
	req := httptest.NewRequest(http.MethodPost, path, strings.NewReader(body))
	req.Header.Set("Content-Type", "application/json")
	if signature != "" {
		req.Header.Set("X-Hub-Signature-256", signature)
	}
	if event != "" {
		req.Header.Set("X-GitHub-Event", event)
	}
	if deliveryID != "" {
		req.Header.Set("X-GitHub-Delivery", deliveryID)
	}
	return req
}

func TestWebhookReceiverWithGitHubAdapter(t *testing.T) {
	t.Run("accepts a valid signature and normalizes the event", func(t *testing.T) {
		dispatcher := &recordingDispatcher{}
		rec := httptest.NewRecorder()
		newReceiverRouter(githubRegistry(), dispatcher).ServeHTTP(rec,
			deliveryRequest("/webhooks/github", pushPayload, signBody([]byte(pushPayload), testWebhookSecret), "push", "delivery-1"))

		if rec.Code != http.StatusAccepted {
			t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusAccepted, rec.Body.String())
		}
		if len(dispatcher.events) != 1 {
			t.Fatalf("dispatched %d events, want 1", len(dispatcher.events))
		}
		event := dispatcher.events[0]
		if event.Service != "GitHub" || event.Type != "push" || event.DeliveryID != "delivery-1" {
			t.Fatalf("unexpected event metadata: %+v", event)
		}
		if event.ResourceID != "123" || event.ResourceName != "alice/repo" {
			t.Fatalf("unexpected resource identity: %+v", event)
		}
	})

	t.Run("parses pull request attributes", func(t *testing.T) {
		dispatcher := &recordingDispatcher{}
		body := `{"repository":{"id":123,"full_name":"alice/repo"},"pull_request":{"number":42,"base":{"ref":"main"}}}`
		rec := httptest.NewRecorder()
		newReceiverRouter(githubRegistry(), dispatcher).ServeHTTP(rec,
			deliveryRequest("/webhooks/github", body, signBody([]byte(body), testWebhookSecret), "pull_request", "delivery-pr"))

		if rec.Code != http.StatusAccepted || len(dispatcher.events) != 1 {
			t.Fatalf("status = %d, events = %d; body = %s", rec.Code, len(dispatcher.events), rec.Body.String())
		}
		event := dispatcher.events[0]
		if event.Attributes[contracts.AttrPullRequestNumber] != 42 || event.Attributes[contracts.AttrBaseRef] != "main" {
			t.Fatalf("unexpected pull request attributes: %+v", event.Attributes)
		}
	})

	t.Run("rejects an invalid signature without parsing the payload", func(t *testing.T) {
		dispatcher := &recordingDispatcher{}
		rec := httptest.NewRecorder()
		newReceiverRouter(githubRegistry(), dispatcher).ServeHTTP(rec,
			deliveryRequest("/webhooks/github", "{not json", "sha256=deadbeef", "push", "delivery-2"))

		if rec.Code != http.StatusUnauthorized || len(dispatcher.events) != 0 {
			t.Fatalf("status = %d, events = %d; body = %s", rec.Code, len(dispatcher.events), rec.Body.String())
		}
	})

	t.Run("rejects a missing signature", func(t *testing.T) {
		dispatcher := &recordingDispatcher{}
		rec := httptest.NewRecorder()
		newReceiverRouter(githubRegistry(), dispatcher).ServeHTTP(rec,
			deliveryRequest("/webhooks/github", pushPayload, "", "push", "delivery-3"))

		if rec.Code != http.StatusUnauthorized || len(dispatcher.events) != 0 {
			t.Fatalf("status = %d, events = %d; body = %s", rec.Code, len(dispatcher.events), rec.Body.String())
		}
	})

	t.Run("rejects invalid JSON after signature verification", func(t *testing.T) {
		dispatcher := &recordingDispatcher{}
		body := `{not json`
		rec := httptest.NewRecorder()
		newReceiverRouter(githubRegistry(), dispatcher).ServeHTTP(rec,
			deliveryRequest("/webhooks/github", body, signBody([]byte(body), testWebhookSecret), "push", "delivery-4"))

		if rec.Code != http.StatusBadRequest || len(dispatcher.events) != 0 {
			t.Fatalf("status = %d, events = %d; body = %s", rec.Code, len(dispatcher.events), rec.Body.String())
		}
	})

	t.Run("ignores unsupported events", func(t *testing.T) {
		dispatcher := &recordingDispatcher{}
		body := `{"repository":{"id":123,"full_name":"alice/repo"}}`
		rec := httptest.NewRecorder()
		newReceiverRouter(githubRegistry(), dispatcher).ServeHTTP(rec,
			deliveryRequest("/webhooks/github", body, signBody([]byte(body), testWebhookSecret), "issues", "delivery-5"))

		if rec.Code != http.StatusAccepted || len(dispatcher.events) != 0 {
			t.Fatalf("status = %d, events = %d; body = %s", rec.Code, len(dispatcher.events), rec.Body.String())
		}
		if !strings.Contains(rec.Body.String(), "ignored") {
			t.Errorf("response should report the event was ignored: %s", rec.Body.String())
		}
	})

	t.Run("does not leak the secret in responses", func(t *testing.T) {
		rec := httptest.NewRecorder()
		newReceiverRouter(githubRegistry(), &recordingDispatcher{}).ServeHTTP(rec,
			deliveryRequest("/webhooks/github", pushPayload, signBody([]byte(pushPayload), testWebhookSecret), "push", "d"))

		if strings.Contains(rec.Body.String(), testWebhookSecret) {
			t.Fatalf("webhook secret leaked in response: %q", rec.Body.String())
		}
	})
}

// fakeReceiver proves a second service can be plugged in without changing the
// webhooks core or its handler.
type fakeReceiver struct{}

func (fakeReceiver) Service() string { return "Calendar" }

func (fakeReceiver) Verify(body []byte, _ http.Header) (contracts.Event, error) {
	var payload struct {
		ID string `json:"id"`
	}
	if err := jsonUnmarshal(body, &payload); err != nil {
		return contracts.Event{}, contracts.ErrInvalidPayload
	}
	return contracts.Event{
		Service: "Calendar", Type: "event.created", DeliveryID: payload.ID,
		ResourceID: payload.ID, ResourceName: "calendar/primary",
	}, nil
}

func (fakeReceiver) Supports(event contracts.Event) bool { return event.Type == "event.created" }

func jsonUnmarshal(body []byte, out any) error {
	return json.Unmarshal(body, out)
}

func TestWebhookReceiverWithAnotherService(t *testing.T) {
	registry := NewRegistry()
	registry.Register(fakeReceiver{}, nil)
	dispatcher := &recordingDispatcher{}
	body := `{"id":"cal-1"}`
	rec := httptest.NewRecorder()
	newReceiverRouter(registry, dispatcher).ServeHTTP(rec,
		deliveryRequest("/webhooks/calendar", body, "", "", "cal-1"))

	if rec.Code != http.StatusAccepted || len(dispatcher.events) != 1 {
		t.Fatalf("status = %d, events = %d; body = %s", rec.Code, len(dispatcher.events), rec.Body.String())
	}
	if dispatcher.events[0].Service != "Calendar" || dispatcher.events[0].DeliveryID != "cal-1" {
		t.Fatalf("unexpected event: %+v", dispatcher.events[0])
	}
}

func TestWebhookReceiverUnknownService(t *testing.T) {
	rec := httptest.NewRecorder()
	newReceiverRouter(githubRegistry(), &recordingDispatcher{}).ServeHTTP(rec,
		deliveryRequest("/webhooks/unknown", pushPayload, "", "", "d"))
	if rec.Code != http.StatusNotFound {
		t.Fatalf("status = %d, want %d; body = %s", rec.Code, http.StatusNotFound, rec.Body.String())
	}
}
