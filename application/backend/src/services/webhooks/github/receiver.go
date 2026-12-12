package github

import (
	"crypto/hmac"
	"crypto/sha256"
	"encoding/hex"
	"encoding/json"
	"net/http"
	"strconv"
	"strings"

	"main.go/contracts"
)

const (
	serviceName     = "GitHub"
	signaturePrefix = "sha256="
)

type repositoryPayload struct {
	ID       int64  `json:"id"`
	FullName string `json:"full_name"`
}

type pullRequestPayload struct {
	Number int `json:"number"`
	Base   struct {
		Ref string `json:"ref"`
	} `json:"base"`
}

type deliveryPayload struct {
	Repository  repositoryPayload  `json:"repository"`
	PullRequest pullRequestPayload `json:"pull_request"`
}

// Receiver verifies GitHub deliveries using X-Hub-Signature-256.
type Receiver struct {
	secret string
}

func NewReceiver(secret string) *Receiver {
	return &Receiver{secret: secret}
}

func (r *Receiver) Service() string { return serviceName }

func (r *Receiver) Verify(body []byte, headers http.Header) (contracts.Event, error) {
	if !verifySignature(body, headers.Get("X-Hub-Signature-256"), r.secret) {
		return contracts.Event{}, contracts.ErrInvalidSignature
	}

	var payload deliveryPayload
	if err := json.Unmarshal(body, &payload); err != nil {
		return contracts.Event{}, contracts.ErrInvalidPayload
	}

	return contracts.Event{
		Service:      serviceName,
		Type:         headers.Get("X-GitHub-Event"),
		DeliveryID:   headers.Get("X-GitHub-Delivery"),
		ResourceID:   strconv.FormatInt(payload.Repository.ID, 10),
		ResourceName: payload.Repository.FullName,
		Attributes: map[string]any{
			contracts.AttrPullRequestNumber: payload.PullRequest.Number,
			contracts.AttrBaseRef:           payload.PullRequest.Base.Ref,
		},
	}, nil
}

func (r *Receiver) Supports(event contracts.Event) bool {
	return validEvents[event.Type]
}

// verifySignature checks GitHub's HMAC-SHA256 signature against the raw body.
func verifySignature(body []byte, signature, secret string) bool {
	if secret == "" || signature == "" || !strings.HasPrefix(signature, signaturePrefix) {
		return false
	}
	provided, err := hex.DecodeString(strings.TrimPrefix(signature, signaturePrefix))
	if err != nil {
		return false
	}
	mac := hmac.New(sha256.New, []byte(secret))
	mac.Write(body)
	return hmac.Equal(mac.Sum(nil), provided)
}
