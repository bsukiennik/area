// Package github is the GitHub adapter for the service-agnostic webhooks core.
// All GitHub-specific configuration, signature handling, payload parsing and
// REST calls live here.
package github

import (
	"errors"
	"net/url"
	"os"
	"strings"
)

const APIVersion = "2022-11-28"

type Config struct {
	WebhookURL    string
	WebhookSecret string
	APIURL        string
}

func LoadConfig() (Config, error) {
	cfg := Config{
		WebhookURL:    strings.TrimSpace(os.Getenv("GITHUB_WEBHOOK_URL")),
		WebhookSecret: os.Getenv("GITHUB_WEBHOOK_SECRET"),
		APIURL:        strings.TrimSpace(os.Getenv("GITHUB_API_URL")),
	}
	if cfg.APIURL == "" {
		cfg.APIURL = "https://api.github.com"
	}
	if cfg.WebhookURL == "" || cfg.WebhookSecret == "" {
		return Config{}, errors.New("GITHUB_WEBHOOK_URL and GITHUB_WEBHOOK_SECRET must be configured")
	}
	parsed, err := url.ParseRequestURI(cfg.WebhookURL)
	if err != nil || (parsed.Scheme != "https" && parsed.Scheme != "http") || parsed.Host == "" {
		return Config{}, errors.New("GITHUB_WEBHOOK_URL must be an absolute http(s) URL")
	}
	return cfg, nil
}

var validEvents = map[string]bool{
	"push":         true,
	"pull_request": true,
}
