package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"net/http"
	"testing"

	"main.go/contracts"
)

const testSecret = "a-random-webhook-secret"

func signedHeaders(body []byte, secret string) http.Header {
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	headers := http.Header{}
	headers.Set("X-Hub-Signature-256", "sha256="+hex.EncodeToString(mac.Sum(nil)))
	headers.Set("X-GitHub-Event", "push")
	headers.Set("X-GitHub-Delivery", "delivery-1")
	return headers
}

func TestReceiverVerify(t *testing.T) {
	receiver := NewReceiver(testSecret)
	body := []byte(`{"repository":{"id":123,"full_name":"alice/repo"},"pull_request":{"number":42,"base":{"ref":"main"}}}`)
	headers := signedHeaders(body, testSecret)
	headers.Set("X-GitHub-Event", "pull_request")

	event, err := receiver.Verify(body, headers)
	if err != nil {
		t.Fatalf("Verify: %v", err)
	}
	if event.Service != "GitHub" || event.Type != "pull_request" || event.DeliveryID != "delivery-1" {
		t.Fatalf("unexpected event metadata: %+v", event)
	}
	if event.ResourceID != "123" || event.ResourceName != "alice/repo" {
		t.Fatalf("unexpected resource identity: %+v", event)
	}
	if event.Attributes[contracts.AttrPullRequestNumber] != 42 || event.Attributes[contracts.AttrBaseRef] != "main" {
		t.Fatalf("unexpected attributes: %+v", event.Attributes)
	}
	if !receiver.Supports(event) {
		t.Fatal("pull_request should be supported")
	}
	event.Type = "issues"
	if receiver.Supports(event) {
		t.Fatal("issues should not be supported")
	}
}

func TestReceiverRejectsBadDeliveries(t *testing.T) {
	receiver := NewReceiver(testSecret)

	if _, err := receiver.Verify([]byte(`{}`), signedHeaders([]byte(`{}`), "wrong-secret")); err != contracts.ErrInvalidSignature {
		t.Fatalf("wrong secret error = %v", err)
	}
	headers := signedHeaders([]byte(`{}`), testSecret)
	headers.Del("X-Hub-Signature-256")
	if _, err := receiver.Verify([]byte(`{}`), headers); err != contracts.ErrInvalidSignature {
		t.Fatalf("missing signature error = %v", err)
	}
	if _, err := receiver.Verify([]byte(`{not json`), signedHeaders([]byte(`{not json`), testSecret)); err != contracts.ErrInvalidPayload {
		t.Fatalf("invalid json error = %v", err)
	}
}

func TestVerifySignature(t *testing.T) {
	body := []byte(`{"a":1}`)
	valid := signedHeaders(body, testSecret).Get("X-Hub-Signature-256")
	if !verifySignature(body, valid, testSecret) {
		t.Fatal("valid signature was rejected")
	}
	if verifySignature([]byte(`{"a":2}`), valid, testSecret) {
		t.Fatal("modified body was accepted")
	}
	if verifySignature(body, "sha256=not-hex", testSecret) {
		t.Fatal("malformed signature was accepted")
	}
	if verifySignature(body, "sha1=abcdef", testSecret) {
		t.Fatal("non-sha256 signature was accepted")
	}
	if verifySignature(body, valid, "") {
		t.Fatal("empty secret was accepted")
	}
}

func TestLoadConfig(t *testing.T) {
	t.Setenv("GITHUB_WEBHOOK_URL", "https://example.ngrok-free.app/webhooks/github")
	t.Setenv("GITHUB_WEBHOOK_SECRET", "secret")
	t.Setenv("GITHUB_API_URL", "")
	cfg, err := LoadConfig()
	if err != nil {
		t.Fatalf("LoadConfig: %v", err)
	}
	if cfg.WebhookURL == "" || cfg.WebhookSecret != "secret" || cfg.APIURL != "https://api.github.com" {
		t.Fatalf("unexpected config: %+v", cfg)
	}

	t.Setenv("GITHUB_WEBHOOK_URL", "not-a-url")
	if _, err := LoadConfig(); err == nil {
		t.Fatal("expected an invalid URL error")
	}
}
